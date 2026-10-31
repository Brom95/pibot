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
	"github.com/brom/pibot/internal/pi"
	"github.com/brom/pibot/internal/telegram"
)

// newLedgerBot builds a bridge whose ledger lives in a temporary state
// directory, with a harness that can be inspected from the test.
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

// promptOrderProbe wraps a harness and reports whether the ledger already held a
// record for the chat at the exact moment the prompt reached the agent.
type promptOrderProbe struct {
	fakeHarness
	peek  func(chatID int64) bool
	seen  bool
	gotID string
}

func (p *promptOrderProbe) SendPrompt(ctx context.Context, chatID int64, dir string, text string, images []pi.ImageContent, attachments []string) error {
	if p.peek != nil {
		p.seen = p.peek(chatID)
	}
	return nil
}

// 1.1: the record exists before the agent has the prompt, and it carries the chat,
// the session reference and the run identifier.
func TestRunRecordIsWrittenBeforeThePromptReachesTheAgent(t *testing.T) {
	b, _ := newLedgerBot(t)
	var seenRunID string
	probe := &promptOrderProbe{}
	probe.peek = func(chatID int64) bool {
		for _, r := range b.runs.unfinished() {
			if r.ChatID == chatID && r.RunID != "" && r.State == stateStarted {
				seenRunID = r.RunID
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
		t.Fatalf("the ledger held no started record when the prompt reached the agent")
	}

	recs := b.runs.unfinished()
	if len(recs) != 1 {
		t.Fatalf("want 1 unfinished record, got %d", len(recs))
	}
	r := recs[0]
	if r.ChatID != 4242 {
		t.Fatalf("record chat = %d, want 4242", r.ChatID)
	}
	if r.RunID == "" || r.RunID != seenRunID {
		t.Fatalf("run id not stable across the hand-off: %q vs %q", r.RunID, seenRunID)
	}
	if r.State != stateStarted {
		t.Fatalf("state = %q, want %q", r.State, stateStarted)
	}
	if _, err := os.Stat(b.runLedgerFile()); err != nil {
		t.Fatalf("ledger file missing: %v", err)
	}
}

// 1.2: content snapshotted at content boundaries is readable once the writer is gone.
func TestProgressSnapshotsOutliveTheProcessThatWroteThem(t *testing.T) {
	b, _ := newLedgerBot(t)
	runID := b.runs.start(4242, "session-ref-1", "prompt-ref-1")
	b.runs.snapshot(runID, "first half of the answer")
	accumulated := "first half of the answer\n" + strings.Repeat("s", ledgerSnapshotGrowth+16)
	b.runs.snapshot(runID, accumulated)

	// Drop every in-memory trace of the run, then read the file the way a
	// restarted daemon would.
	orphan := newRunLedger(b.runLedgerFile())
	got := orphan.find(runID)
	if got == nil {
		t.Fatalf("the record is not readable after the writer process is gone")
	}
	if got.Content != accumulated {
		t.Fatalf("content = %q…, want the accumulated answer", got.Content[:40])
	}
	if got.State != stateProgress {
		t.Fatalf("state = %q, want %q", got.State, stateProgress)
	}
}

// 1.3: a torn trailing record does not break the reader, and the intact records
// are still reconciled.
func TestTornTrailingRecordDoesNotHideTheIntactRecords(t *testing.T) {
	b, _ := newLedgerBot(t)
	keep := b.runs.start(4242, "session-ref-1", "prompt-ref-1")
	b.runs.snapshot(keep, "usable content")
	doomed := b.runs.start(99, "session-ref-2", "prompt-ref-2")
	_ = doomed

	f, err := os.OpenFile(b.runLedgerFile(), os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatalf("open ledger: %v", err)
	}
	if _, err := f.WriteString(`{"run_id":"half-written`); err != nil {
		t.Fatalf("write torn tail: %v", err)
	}
	_ = f.Close()

	restarted := newRunLedger(b.runLedgerFile())
	recs, torn := restarted.read()
	if torn == 0 {
		t.Fatalf("the reader did not notice the torn tail")
	}
	if len(recs) == 0 {
		t.Fatalf("the reader lost the intact records")
	}
	ids := map[string]struct{}{}
	for _, r := range recs {
		ids[r.RunID] = struct{}{}
	}
	if len(ids) != 2 {
		t.Fatalf("want 2 intact runs, got %d", len(ids))
	}
	unfinished := restarted.unfinished()
	if len(unfinished) != 2 {
		t.Fatalf("want 2 unfinished runs reconciled, got %d", len(unfinished))
	}
	for _, r := range unfinished {
		if r.RunID == keep && r.Content != "usable content" {
			t.Fatalf("intact run lost its content: %q", r.Content)
		}
	}
}

// 1.4: the delivered message identity is recorded before the run is finished, and
// a run already delivered is not delivered again.
func TestDeliveredAnswerIsRecordedByMessageIdentityBeforeFinish(t *testing.T) {
	b, _ := newLedgerBot(t)
	runID := b.runs.start(4242, "session-ref-1", "prompt-ref-1")
	b.runs.snapshot(runID, "the answer the chat already saw")

	if !b.runs.stampDelivery(4242, "msg-777") {
		t.Fatalf("delivery stamp found no run to attach")
	}
	afterStamp := b.runs.find(runID)
	if afterStamp.DeliveredMessageID != "msg-777" {
		t.Fatalf("message identity = %q, want msg-777", afterStamp.DeliveredMessageID)
	}
	if afterStamp.State == stateFinished {
		t.Fatalf("the run was finished before its delivery was recorded")
	}

	b.runs.finish(runID)
	finished := newRunLedger(b.runLedgerFile()).find(runID)
	if finished.State != stateFinished {
		t.Fatalf("state = %q, want %q", finished.State, stateFinished)
	}
	if finished.DeliveredMessageID != "msg-777" {
		t.Fatalf("finished record lost the message identity: %q", finished.DeliveredMessageID)
	}
	if !b.runs.alreadyDelivered(runID) {
		t.Fatalf("a delivered run must not be delivered again")
	}
	if b.runs.stampDelivery(4242, "msg-888") {
			t.Fatalf("a second delivery was allowed for a chat with no live run")
	}
}

// 1.5 plumbing: the ledger sits beside the existing state files, is private, caps
// snapshot size, throttles them, and prunes finished runs without losing the live ones.
func TestLedgerFileIsPrivateAndBesideTheStateFiles(t *testing.T) {
	b, _ := newLedgerBot(t)
	b.runs.start(4242, "session-ref-1", "prompt-ref-1")
	path := b.runLedgerFile()
	if filepath.Dir(path) != filepath.Dir(b.cfg.StateFile) {
		t.Fatalf("ledger dir %q, want beside %q", filepath.Dir(path), filepath.Dir(b.cfg.StateFile))
	}
	if filepath.Base(path) != "pibot-runs.jsonl" {
		t.Fatalf("ledger name = %q, want pibot-runs.jsonl", filepath.Base(path))
	}
	st, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat ledger: %v", err)
	}
	if perm := st.Mode().Perm(); perm != 0600 {
		t.Fatalf("ledger mode = %o, want 0600", perm)
	}
}

func TestProgressSnapshotsAreThrottledAndCapped(t *testing.T) {
	b, _ := newLedgerBot(t)
	runID := b.runs.start(4242, "session-ref-1", "prompt-ref-1")

	huge := strings.Repeat("x", ledgerContentCap+4096)
	b.runs.snapshot(runID, huge)
	r := newRunLedger(b.runLedgerFile()).find(runID)
	if len(r.Content) > ledgerContentCap {
		t.Fatalf("stored %d bytes, over the cap of %d", len(r.Content), ledgerContentCap)
	}
	if !strings.Contains(r.Content, "x") {
		t.Fatalf("capped content kept nothing usable: %q", r.Content)
	}

	// A snapshot inside the throttle window must not add another record.
	b.runs.snapshot(runID, strings.Repeat("y", 64))
	records, _ := b.runs.read()
	count := 0
	for _, rec := range records {
		if rec.RunID == runID {
			count++
		}
	}
	if count > 2 {
		t.Fatalf("snapshots were not throttled: %d records for one run", count)
	}
}

func TestRetentionPruningKeepsLiveRunsAndDropsOldFinishedOnes(t *testing.T) {
	b, _ := newLedgerBot(t)
	stale := b.runs.start(1, "old-session", "old-prompt")
	b.runs.finish(stale)
	if err := b.runs.ageRecord(stale, 48*time.Hour); err != nil {
		t.Fatalf("age the stale record: %v", err)
	}
	live := b.runs.start(2, "live-session", "live-prompt")

	if removed := b.runs.prune(24 * time.Hour); removed != 1 {
		t.Fatalf("pruned %d records, want 1", removed)
	}
	after := newRunLedger(b.runLedgerFile())
	if after.find(stale) != nil {
		t.Fatalf("the old finished run survived pruning")
	}
	got := after.find(live)
	if got == nil || got.State != stateStarted {
		t.Fatalf("the live run was damaged by pruning: %+v", got)
	}
}

// ledgerKindIsOpaqueToTheBridgeCheck: the bridge carries the session reference as
// a string and never interprets it (7.3, asserted mechanically where it can be).
func TestSessionReferenceIsCarriedAndNeverParsed(t *testing.T) {
	b, _ := newLedgerBot(t)
	weird := "opaque-handle://who-knows/what?format=is#the-adapter's-business"
	runID := b.runs.start(4242, weird, "prompt-ref-1")
	got := newRunLedger(b.runLedgerFile()).find(runID)
	if got.SessionRef != weird {
		t.Fatalf("session reference altered by the bridge: %q", got.SessionRef)
	}
}

// jsonRecord is used to confirm the ledger is one JSON object per line.
func TestLedgerIsOneJSONObjectPerLine(t *testing.T) {
	b, _ := newLedgerBot(t)
	runID := b.runs.start(4242, "session-ref-1", "prompt-ref-1")
	b.runs.snapshot(runID, "content")
	data, err := os.ReadFile(b.runLedgerFile())
	if err != nil {
		t.Fatalf("read ledger: %v", err)
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	if len(lines) < 2 {
		t.Fatalf("want at least two appended lines, got %d", len(lines))
	}
	for _, line := range lines {
		var rec RunRecord
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatalf("line is not one JSON object: %v", err)
		}
		if rec.RunID != runID {
			t.Fatalf("record belongs to another run: %q", rec.RunID)
		}
	}
}
