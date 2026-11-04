package bot

import (
	"context"
	tui "github.com/brom/pibot/internal/ui/telegram"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/telegram"
)

// countingTransport records how many getUpdates polls the poll loop issued, which
// is what a drain must stop doing.
type countingTransport struct {
	telegram.Transport
	polls int
}

func (c *countingTransport) GetUpdates(ctx context.Context, offset int64, limit int, timeoutSec int, allowedUpdates []string) ([]telegram.TelegramUpdate, error) {
	c.polls++
	return c.Transport.GetUpdates(ctx, offset, limit, timeoutSec, allowedUpdates)
}

func newDrainBot(t *testing.T, ft *fakeTransport) (*Bot, *countingTransport) {
	t.Helper()
	ct := &countingTransport{Transport: ft}
	agentStub := &stubAgent{}
	b := &Bot{
		cfg: &config.Config{WorkingDir: "/tmp", StateFile: t.TempDir() + "/pibot-state.json"},
		tg:  ct,

		drafts:         map[int64]*tui.Draft{},
		batches:        map[int64]*tui.BatchRun{},
		pendingDirName: map[int64]string{},
		bufferStates:   map[int64]*tui.BufferWindow{},
		stoppedChats:   map[int64]bool{}}
	wireAllPorts(b, agentStub)
	// The drain decides what is in flight by reading the centre's records, so a bridge built for a
	// drain test holds them the way a real one does.
	b.runs = newRunLedger(t.TempDir() + "/pibot-runs.json")
	return b, ct
}

// drainRunInFlight states a run in flight the way the bridge states one: a record the ledger holds
// open, and an answer this bridge has said is in the water. A drain test that only set a private flag
// would be testing a flag, not the drain.
func drainRunInFlight(b *Bot, chatID int64, ref string) {
	b.runs.OpenRun(chatRef(chatID), ref)
	b.bufferMu.Lock()
	b.bufferStates[chatID] = &tui.BufferWindow{WindowStart: time.Now()}
	b.bufferMu.Unlock()
	b.deliveryWindows.Set(contract.ConversationIDFromInt64(chatID), true)
}

// drainAnswerDelivered closes both halves, in the order a run that delivered its answer closes them.
func drainAnswerDelivered(b *Bot, chatID int64) {
	b.deliveryWindows.Set(contract.ConversationIDFromInt64(chatID), false)
	b.deliveryWindows.Settle(contract.ConversationIDFromInt64(chatID), false)
	b.runs.CloseRun(chatRef(chatID))
}

// TestDrainWithNoRunInFlightExitsAtOnce keeps the ordinary reinstall fast: a drain
// request stops polling and the poll loop returns without waiting.
func TestDrainWithNoRunInFlightExitsAtOnce(t *testing.T) {
	ft := &fakeTransport{}
	b, ct := newDrainBot(t, ft)
	b.BeginDrain()

	done := make(chan error, 1)
	go func() { done <- b.Run(context.Background()) }()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run during drain returned %v, want nil", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("drain with no run in flight did not exit promptly")
	}
	if ct.polls != 0 {
		t.Fatalf("drain issued %d polls, want 0: an unhandled update must stay unacknowledged", ct.polls)
	}
}

// TestDrainWaitsForTheRunInProgress is the whole point of the drain: the answer
// being written reaches Telegram before the process exits.
func TestDrainWaitsForTheRunInProgress(t *testing.T) {
	ft := &fakeTransport{}
	b, ct := newDrainBot(t, ft)
	drainRunInFlight(b, 42, "session-7")
	go func() {
		time.Sleep(200 * time.Millisecond)
		drainAnswerDelivered(b, 42)
	}()
	b.drainTimeout = 5 * time.Second
	b.BeginDrain()

	start := time.Now()
	if err := b.Run(context.Background()); err != nil {
		t.Fatalf("Run during drain returned %v, want nil", err)
	}
	if elapsed := time.Since(start); elapsed < 100*time.Millisecond {
		t.Fatalf("drain exited after %v without waiting for the run in flight", elapsed)
	}
	if ct.polls != 0 {
		t.Fatalf("drain issued %d polls, want 0", ct.polls)
	}
	if n := len(b.runs.OpenRuns()); n != 0 {
		t.Fatalf("drain finished while the ledger still holds %d open run(s)", n)
	}
}

// TestDrainGivesUpAtTheTimeoutAndAnnouncesTheCut: a run that outlives the drain is
// reported instead of ending the chat in silence.
func TestDrainGivesUpAtTheTimeoutAndAnnouncesTheCut(t *testing.T) {
	ft := &fakeTransport{}
	b, ct := newDrainBot(t, ft)
	drainRunInFlight(b, 42, "session-7")
	b.drainTimeout = 150 * time.Millisecond
	b.BeginDrain()

	start := time.Now()
	if err := b.Run(context.Background()); err != nil {
		t.Fatalf("Run during drain returned %v, want nil", err)
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("drain waited %v, want it to stop at its timeout", elapsed)
	}
	if ct.polls != 0 {
		t.Fatalf("drain issued %d polls, want 0", ct.polls)
	}
	var notified string
	for _, c := range ft.plainSends {
		if !c.disableNotif {
			notified = c.text
			break
		}
	}
	if notified == "" {
		t.Fatal("a run cut by the drain sent no notifying message")
	}
	if !strings.Contains(notified, "interrupt") {
		t.Fatalf("interruption notice does not name the interruption: %q", notified)
	}
}

// closingHarness counts CloseAll so the drain can be checked for the part that keeps
// the answer: the bridge closing its own agent processes after the delivery decision,
// not systemd killing them mid-run.
type closingHarness struct {
	*stubAgent
	closed int
}

func (c *closingHarness) CloseAll(ctx context.Context) { c.closed++ }

// TestDrainClosesAgentSessionsAfterWaiting: a run that finished during the drain gets
// its answer, then the agent session is closed by the bridge.
func TestDrainClosesAgentSessionsAfterWaiting(t *testing.T) {
	ft := &fakeTransport{}
	b, _ := newDrainBot(t, ft)
	h := &closingHarness{stubAgent: &stubAgent{}}
	wireAllPorts(b, h)
	drainRunInFlight(b, 7, "session-7")
	go func() {
		time.Sleep(150 * time.Millisecond)
		drainAnswerDelivered(b, 7)
	}()
	b.drainTimeout = 5 * time.Second
	b.BeginDrain()
	if err := b.Run(context.Background()); err != nil {
		t.Fatalf("Run during drain returned %v, want nil", err)
	}
	if h.closed == 0 {
		t.Fatal("the drain exited without closing the agent sessions it was waiting for")
	}
}
