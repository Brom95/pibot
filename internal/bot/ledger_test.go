package bot

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/manager"
	"github.com/brom/pibot/internal/pi"
	"github.com/brom/pibot/internal/telegram"
)

func newLedgerBot(t *testing.T) (*Bot, *fakeHarness) {
	t.Helper()
	dir := t.TempDir()
	h := &fakeHarness{}
	b := &Bot{
		cfg:            &config.Config{WorkingDir: "/tmp", StateFile: filepath.Join(dir, "pibot-state.json")},
		tg:             &fakeTransport{},
		pi:             h,
		drafts:         map[int64]*draftState{},
		batches:        map[int64]*batchState{},
		pendingDirName: map[int64]string{},
		bufferStates:   map[int64]*bufferState{},
		stoppedChats:   map[int64]bool{},
	}
	b.runs = newRunLedger(b.runLedgerFile())
	return b, h
}

// promptOrderProbe reports whether the ledger already held the session at the exact
// moment the prompt reached the agent.
type promptOrderProbe struct {
	fakeHarness
	peek func(chatID int64) bool
	seen bool
}

func (p *promptOrderProbe) SendPrompt(ctx context.Context, chatID int64, dir string, text string, images []pi.ImageContent, attachments []string) error {
	if p.peek != nil {
		p.seen = p.peek(chatID)
	}
	return nil
}

func TestOpenSessionIsRecordedBeforeThePromptReachesTheAgent(t *testing.T) {
	b, _ := newLedgerBot(t)
	probe := &promptOrderProbe{}
	probe.peek = func(chatID int64) bool {
		for _, e := range b.runs.openRuns() {
			if e.Run.ChatID == chatID {
				return true
			}
		}
		return false
	}
	b.pi = probe

	msg := &telegram.TelegramMessage{Chat: telegram.TelegramChat{ID: 4242}, Text: "do the thing"}
	if err := b.HandlePrompt(context.Background(), msg); err != nil {
		t.Fatalf("prompt dispatch failed: %v", err)
	}
	if !probe.seen {
		t.Fatalf("the ledger held no open session when the prompt reached the agent")
	}
	open := b.runs.openRuns()
	if len(open) != 1 {
		t.Fatalf("want 1 open session, got %d", len(open))
	}
	if open[0].Run.ChatID != 4242 {
		t.Fatalf("entry chat = %d, want 4242", open[0].Run.ChatID)
	}
	if open[0].Run.StartedAt.IsZero() {
		t.Fatalf("the entry does not say when the run started")
	}
}

func TestLastDeliveredMessageSurvivesTheProcessThatSentIt(t *testing.T) {
	b, _ := newLedgerBot(t)
	b.runs.openRun(4242, "session-ref-1")
	b.runs.sentMessage(4242, "111")
	b.runs.sentMessage(4242, "222")
	b.runs.sentMessage(777, "333")

	restarted := newRunLedger(b.runLedgerFile())
	restarted.load()
	if got := restarted.lastMessage(4242); got != "222" {
		t.Fatalf("last message = %q, want 222", got)
	}
	if got := restarted.lastMessage(777); got != "333" {
		t.Fatalf("other chat last message = %q, want 333", got)
	}
	open := restarted.openRuns()
	if len(open) != 1 || open[0].SessionRef != "session-ref-1" {
		t.Fatalf("open sessions after restart = %+v", open)
	}
}

func TestARunThatReportedItsEndLeavesNothingToReconcile(t *testing.T) {
	b, _ := newLedgerBot(t)
	b.runs.openRun(4242, "session-ref-1")
	b.runs.openRun(99, "session-ref-2")
	b.runs.closeRun(4242)

	restarted := newRunLedger(b.runLedgerFile())
	restarted.load()
	open := restarted.openRuns()
	if len(open) != 1 || open[0].SessionRef != "session-ref-2" {
		t.Fatalf("settled session survived: %+v", open)
	}
	if restarted.lastMessage(4242) != "" {
		t.Fatalf("a chat with no delivery reported a message")
	}
}

func TestResumeAttemptsAreBoundedWithAGrowingWait(t *testing.T) {
	b, _ := newLedgerBot(t)
	if !b.runs.resumeAllowed(4242) {
		t.Fatalf("a chat with no attempt spent was not allowed to resume")
	}

	b.runs.markResumed(4242)
	if b.runs.resumeAllowed(4242) {
		t.Fatalf("the same attempt was allowed twice")
	}
	first := b.runs.resumeDelay(4242)
	if first <= 0 {
		t.Fatalf("the next attempt was not scheduled for later")
	}

	b.runs.markResumed(4242)
	second := b.runs.resumeDelay(4242)
	if second <= first {
		t.Fatalf("the wait did not grow: %v then %v", first, second)
	}
	if b.runs.burstSpent(4242) {
		t.Fatalf("the burst was spent too early")
	}

	b.runs.markResumed(4242)
	if !b.runs.burstSpent(4242) || b.runs.resumeAllowed(4242) {
		t.Fatalf("a spent burst was not spent: %d attempts already paid for", b.runs.resumeAttempts(4242))
	}
	if b.runs.resumeAllowed(777) == b.runs.burstSpent(777) {
		t.Fatalf("another chat was charged with this burst")
	}

	restarted := newRunLedger(b.runLedgerFile())
	restarted.load()
	if !restarted.burstSpent(4242) || restarted.resumeAllowed(4242) {
		t.Fatalf("the spent burst did not survive the restart: %d attempts already paid for", restarted.resumeAttempts(4242))
	}

	// A run that settles restores the budget, the way a supervisor resets backoff after
	// a period of success.
	b.runs.openRun(4242, "session-ref-1")
	b.runs.closeRun(4242)
	if !b.runs.resumeAllowed(4242) || b.runs.burstSpent(4242) {
		t.Fatalf("a settled run did not restore the budget: %d attempts left paid for", b.runs.resumeAttempts(4242))
	}
	if delayFor(1, resumeBackoff) >= delayFor(2, resumeBackoff) || delayFor(9, resumeBackoff) > resumeBackoffCap {
		t.Fatalf("the backoff is not a growing wait with a cap: %v %v %v", delayFor(1, resumeBackoff), delayFor(2, resumeBackoff), delayFor(9, resumeBackoff))
	}
}

// TestResumeRulesComeFromTheCentrePolicy states who owns the ladder the bridge applies.
// Before this move the burst, the unit, the cap and the doubling lived in this package;
// they are the centre's now, and the names here are the centre's values. The test checks
// both halves: the names cannot drift, and what the bridge reports for a chat is what the
// centre's policy computes.
func TestResumeRulesComeFromTheCentrePolicy(t *testing.T) {
	if resumeBurst != manager.DefaultResumeBurst {
		t.Fatalf("the bridge keeps a burst of %d while the centre states %d", resumeBurst, manager.DefaultResumeBurst)
	}
	if resumeBackoff != manager.DefaultResumeUnit || resumeBackoffCap != manager.DefaultResumeCap {
		t.Fatalf("the bridge waits %v up to %v while the centre states %v up to %v", resumeBackoff, resumeBackoffCap, manager.DefaultResumeUnit, manager.DefaultResumeCap)
	}
	if noteLimit != manager.DefaultStopNoteLimit {
		t.Fatalf("the bridge keeps %d stop reasons while the centre states %d", noteLimit, manager.DefaultStopNoteLimit)
	}

	b, _ := newLedgerBot(t)
	b.runs.openRun(4242, "session-1")
	b.runs.markResumed(4242)

	policy := manager.DefaultResumePolicy()
	first := b.runs.resumeDelay(4242)
	if first <= 0 || first > policy.Delay(1) {
		t.Fatalf("the wait after the first attempt is %v, want no more than the centre's %v", first, policy.Delay(1))
	}
	if got := b.runs.resumeAttempts(4242); got != 1 {
		t.Fatalf("the ledger charged %d attempts for one resume, want 1", got)
	}
	if b.runs.resumeAllowed(4242) {
		t.Fatalf("the attempt just charged is allowed again")
	}

	// A test that shortens the ladder goes through the centre's policy, not through a
	// number this package keeps to itself. A chat whose wait has not passed is refused,
	// and the refusal says how long is left.
	b.runs.setBackoffUnit(5 * time.Millisecond)
	b.runs.setResumeBudget(4242, 1, time.Now().Add(5*time.Millisecond))
	if b.runs.resumeAllowed(4242) {
		t.Fatalf("a chat with a wait still running was allowed to resume")
	}
	if left := b.runs.resumeDelay(4242); left <= 0 || left > 5*time.Millisecond {
		t.Fatalf("the wait the centre scheduled reads %v, want at most 5ms", left)
	}
	if spent := b.runs.burstSpent(4242); spent {
		t.Fatalf("a chat with 1 attempt out of %d was reported as spent", resumeBurst)
	}
	time.Sleep(7 * time.Millisecond)
	if !b.runs.resumeAllowed(4242) {
		t.Fatalf("the chat is refused after its wait passed: %v left", b.runs.resumeDelay(4242))
	}

	b.runs.openRun(4242, "session-2")
	b.runs.closeRun(4242)
	if !b.runs.resumeAllowed(4242) || b.runs.resumeAttempts(4242) != 0 {
		t.Fatalf("a run that settled left %d paid attempts behind: the centre returns the budget", b.runs.resumeAttempts(4242))
	}
}

func TestTheLedgerHoldsNoAnswerPromptOrHistory(t *testing.T) {
	b, _ := newLedgerBot(t)
	b.runs.openRun(4242, "session-ref-1")
	b.runs.sentMessage(4242, "42")

	data, err := os.ReadFile(b.runLedgerFile())
	if err != nil {
		t.Fatalf("read ledger: %v", err)
	}
	text := string(data)
	for _, forbidden := range []string{"answer", "content", "prompt", "text", "snapshot", "transcript"} {
		if strings.Contains(strings.ToLower(text), forbidden) {
			t.Fatalf("the ledger stores %q: %s", forbidden, text)
		}
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("ledger is not one JSON document: %v", err)
	}
	for key := range doc {
		// open / last are the two facts the Master asked for, resumed is the budget that
		// bounds them, and notes are the reasons the bridge stopped for -- what the spec
		// asks to be recorded. Nothing else is allowed.
		if key != "open" && key != "last" && key != "resumed" && key != "notes" {
			t.Fatalf("the ledger grew a field nobody asked for: %q", key)
		}
	}
}

// The rename contract: a killed writer leaves the previous complete document, and a
// leftover temp file is never the source of truth.
func TestAKilledWriterLeavesACompleteDocument(t *testing.T) {
	b, _ := newLedgerBot(t)
	b.runs.openRun(4242, "session-ref-1")
	if err := os.WriteFile(b.runLedgerFile()+".tmp", []byte(`{"open":{"half-wri`), 0600); err != nil {
		t.Fatalf("plant the leftover temp file: %v", err)
	}

	restarted := newRunLedger(b.runLedgerFile())
	restarted.load()
	open := restarted.openRuns()
	if len(open) != 1 || open[0].SessionRef != "session-ref-1" {
		t.Fatalf("the temp file was read instead of the document: %+v", open)
	}

	restarted.openRun(99, "session-ref-2")
	if _, err := os.Stat(b.runLedgerFile() + ".tmp"); err == nil {
		t.Fatalf("the rewrite left a stale temp file behind")
	}
	again := newRunLedger(b.runLedgerFile())
	again.load()
	if len(again.openRuns()) != 2 {
		t.Fatalf("the rewrite lost the entry that was already open")
	}
}

func TestLedgerFileIsPrivateAndBesideTheStateFiles(t *testing.T) {
	b, _ := newLedgerBot(t)
	b.runs.openRun(4242, "session-ref-1")
	path := b.runLedgerFile()
	if filepath.Dir(path) != filepath.Dir(b.cfg.StateFile) {
		t.Fatalf("ledger dir %q, want beside %q", filepath.Dir(path), filepath.Dir(b.cfg.StateFile))
	}
	if filepath.Base(path) != "pibot-runs.json" {
		t.Fatalf("ledger name = %q, want pibot-runs.json", filepath.Base(path))
	}
	st, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat ledger: %v", err)
	}
	if perm := st.Mode().Perm(); perm != 0600 {
		t.Fatalf("ledger mode = %o, want 0600", perm)
	}
}

func TestAMalformedLedgerStartsTheBridgeWithNothingOpen(t *testing.T) {
	b, _ := newLedgerBot(t)
	if err := os.WriteFile(b.runLedgerFile(), []byte(`{"open":`), 0600); err != nil {
		t.Fatalf("plant the unreadable ledger: %v", err)
	}
	restarted := newRunLedger(b.runLedgerFile())
	restarted.load()
	if len(restarted.openRuns()) != 0 {
		t.Fatalf("an unreadable ledger was trusted")
	}
	restarted.openRun(4242, "session-ref-1")
	if len(restarted.openRuns()) != 1 {
		t.Fatalf("the ledger could not be written after an unreadable one")
	}
	if time.Now().IsZero() {
		t.Fatalf("unreachable")
	}
}
