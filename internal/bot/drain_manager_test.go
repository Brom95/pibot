package bot

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/pi"
)

// recordingHarness is the manager the drain is allowed to ask. It records every run it was
// asked to end and never ends one on its own, which is the case the drain must survive by
// falling back to its flush-and-announce path.
type recordingHarness struct {
	fakeHarness
	mu      sync.Mutex
	aborted []int64
}

func (h *recordingHarness) Abort(ctx context.Context, chatID int64) error {
	h.mu.Lock()
	h.aborted = append(h.aborted, chatID)
	h.mu.Unlock()
	return nil
}

func (h *recordingHarness) abortedChats() []int64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]int64{}, h.aborted...)
}

// endingHarness plays a manager that does what it was asked: it ends the run's turn, which is
// what lets the run's normal delivery finish. after is how long the turn takes to end, and
// settle is how long the bridge then takes to deliver the answer and close the run's record --
// the order a reported end really takes, which the drain must outlast.
type endingHarness struct {
	recordingHarness
	b      *Bot
	after  time.Duration
	settle time.Duration
}

func (h *endingHarness) Abort(ctx context.Context, chatID int64) error {
	if err := h.recordingHarness.Abort(ctx, chatID); err != nil {
		return err
	}
	go func() {
		time.Sleep(h.after)
		h.b.beginRunSettlement(chatID)
		time.Sleep(h.settle)
		h.b.runs.sentMessage(chatID, "14086")
		h.b.runs.closeRun(chatID)
		h.b.endRunSettlement(chatID)
	}()
	return nil
}

var _ pi.Harness = (*recordingHarness)(nil)
var _ pi.Harness = (*endingHarness)(nil)

// TestDrainAsksTheManagerToFinishTheRunItCannotWaitFor is the 2026-11-01 case: the run is
// blocked inside the command that restarted the daemon, so waiting for it is a deadlock. The
// drain must ask the manager to end the turn, and it must still announce the cut when even
// that did not end the run.
func TestDrainAsksTheManagerToFinishTheRunItCannotWaitFor(t *testing.T) {
	ft := &fakeTransport{}
	b, _ := newDrainBot(t, ft)
	h := &recordingHarness{}
	b.pi = h
	b.bufferMu.Lock()
	b.bufferStates[42] = &bufferState{windowStart: time.Now(), active: true}
	b.bufferMu.Unlock()
	b.drainTimeout = 300 * time.Millisecond
	b.BeginDrain()

	start := time.Now()
	if err := b.Run(context.Background()); err != nil {
		t.Fatalf("Run during drain returned %v, want nil", err)
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("drain took %v, want it to decide inside its window", elapsed)
	}
	var got []int64
	for _, id := range h.abortedChats() {
		if id == 42 {
			got = append(got, id)
		}
	}
	if len(got) == 0 {
		t.Fatalf("drain never asked the manager to end the run in flight (aborted: %v): waiting for a run blocked in the command that restarted the daemon is a deadlock", h.abortedChats())
	}
	var notified string
	for _, c := range ft.plainSends {
		if strings.Contains(c.text, "daemon restart") {
			notified = c.text
		}
	}
	if notified == "" {
		t.Fatalf("a run the manager could not end was not announced: sends = %v", ft.plainSends)
	}
}

// TestDrainDeliversTheAnswerOfTheRunTheManagerEnded is the point of asking: once the manager
// ends the turn, the run reaches its own delivery, so the drain must finish early and must
// not send its drain-timeout announcement on top of a delivered answer.
func TestDrainDeliversTheAnswerOfTheRunTheManagerEnded(t *testing.T) {
	ft := &fakeTransport{}
	b, _ := newDrainBot(t, ft)
	h := &endingHarness{b: b, after: 50 * time.Millisecond}
	b.pi = h
	b.bufferMu.Lock()
	b.bufferStates[42] = &bufferState{windowStart: time.Now(), active: true}
	b.bufferMu.Unlock()
	b.drainTimeout = 5 * time.Second
	b.BeginDrain()

	start := time.Now()
	if err := b.Run(context.Background()); err != nil {
		t.Fatalf("Run during drain returned %v, want nil", err)
	}
	elapsed := time.Since(start)
	if len(h.abortedChats()) == 0 {
		t.Fatal("the run was still in flight past its grace and the manager was never asked to end it")
	}
	if elapsed >= b.drainTimeout {
		t.Fatalf("drain waited %v for a run whose turn the manager already ended, want it to finish once the answer is delivered", elapsed)
	}
	for _, c := range ft.plainSends {
		if strings.Contains(c.text, "drain wait") {
			t.Fatalf("the drain announced a timeout for an answer it delivered: %q", c.text)
		}
	}
	if n := b.activeRunCount(); n != 0 {
		t.Fatalf("drain exited with %d run(s) still in flight", n)
	}
}

// TestDrainDoesNotAbortARunThatFinishesDuringTheGrace protects the ordinary case: an answer
// that is nearly finished must be delivered whole, not cut by a request to end it.
func TestDrainDoesNotAbortARunThatFinishesDuringTheGrace(t *testing.T) {
	ft := &fakeTransport{}
	b, _ := newDrainBot(t, ft)
	h := &recordingHarness{}
	b.pi = h
	b.bufferMu.Lock()
	b.bufferStates[42] = &bufferState{windowStart: time.Now(), active: true}
	b.bufferMu.Unlock()
	go func() {
		time.Sleep(150 * time.Millisecond)
		b.bufferMu.Lock()
		if bs := b.bufferStates[42]; bs != nil {
			bs.active = false
		}
		b.bufferMu.Unlock()
	}()
	b.drainTimeout = 3 * time.Second
	b.BeginDrain()

	start := time.Now()
	if err := b.Run(context.Background()); err != nil {
		t.Fatalf("Run during drain returned %v, want nil", err)
	}
	if elapsed := time.Since(start); elapsed < 100*time.Millisecond {
		t.Fatalf("drain exited after %v without waiting for the answer being written", elapsed)
	}
	if got := h.abortedChats(); len(got) != 0 {
		t.Fatalf("a run that finished on its own was aborted (aborted: %v): its answer should have been delivered whole", got)
	}
}

// TestRunEndedByTheDrainNamesTheRestartInItsOutcomeLine: a chat watching a reinstall is not
// served well by "the run was interrupted". The run's one notifying line has to say what cut it.
func TestRunEndedByTheDrainNamesTheRestartInItsOutcomeLine(t *testing.T) {
	ctx := context.Background()
	ft := &fakeTransport{}
	b := &Bot{
		cfg:            &config.Config{WorkingDir: "/tmp", StateFile: t.TempDir() + "/pibot-state.json"},
		tg:             ft,
		pi:             &fakeHarness{},
		drafts:         map[int64]*draftState{},
		bufferStates:   map[int64]*bufferState{},
		batches:        map[int64]*batchState{},
		stoppedChats:   map[int64]bool{},
		pendingDirName: map[int64]string{},
	}
	b.markDrainCut(43)

	b.draftMu.Lock()
	b.drafts[43] = &draftState{draftID: "d43", liveAnswer: "💬 the streamed part"}
	b.draftMu.Unlock()
	b.bufferMu.Lock()
	b.bufferStates[43] = &bufferState{windowStart: time.Now(), active: true, blocks: []map[string]any{{"type": "text", "text": "accumulated interim work"}}}
	b.bufferMu.Unlock()

	b.StreamFinaliseHandler(ctx, 43, "the unfinished part", "")

	notify := notifyingDeliveries(ft)
	if len(notify) != 1 {
		t.Fatalf("notifying deliveries = %s, want exactly one outcome line", describeDeliveries(append(plainDeliveries(ft), richDeliveries(ft)...)))
	}
	if !strings.Contains(strings.ToLower(notify[0].text), "restart") {
		t.Fatalf("outcome line = %q, want one that names the daemon restart", notify[0].text)
	}
	if strings.Contains(notify[0].text, interruptionNotice) {
		t.Fatalf("the generic interruption line was used for a run the drain ended: %q", notify[0].text)
	}
	if b.takeDrainCut(43) {
		t.Fatal("the drain cut mark survived the run that consumed it: the next run in this chat would be told about a restart it never saw")
	}
}
