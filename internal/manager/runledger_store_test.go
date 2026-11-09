package manager

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

// The assertions below are the run record's own, and they were moved here with the record
// (task 5.4 of layered-module-architecture). They say what a starting process may learn from
// the document a process that died left behind: which runs never reported their end, what was
// last delivered to a chat, what a chat's continued-run budget already paid for, and what the
// centre stopped attempting a run for. None of them can be answered from memory that no longer
// exists, which is why the record exists at all.

// chatConv names a chat the tests below write into the record by number, the way an interface
// layer that reaches chats by number names it at its boundary.
func chatConv(id int64) contract.ConversationID { return contract.ConversationIDFromInt64(id) }

// The centre's own record answers the centre's durability seam.
var _ LedgerStore = (*RunLedgerStore)(nil)

func TestLastDeliveredMessageSurvivesTheProcessThatSentIt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pibot-runs.json")
	s := NewRunLedgerStore(path)
	s.OpenRun(chatConv(4242), "session-ref-1")
	s.RecordDelivery(chatConv(4242), "111")
	s.RecordDelivery(chatConv(4242), "222")
	s.RecordDelivery(chatConv(777), "333")

	restarted := NewRunLedgerStore(path)
	restarted.Load()
	if got := restarted.LastDelivery(chatConv(4242)); got != "222" {
		t.Fatalf("last message = %q, want 222", got)
	}
	if got := restarted.LastDelivery(chatConv(777)); got != "333" {
		t.Fatalf("other chat last message = %q, want 333", got)
	}
	open := restarted.OpenRuns()
	if len(open) != 1 || open[0].SessionRef != "session-ref-1" {
		t.Fatalf("open runs after a restart = %+v", open)
	}
}

func TestARunThatReportedItsEndLeavesNothingToReconcile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pibot-runs.json")
	s := NewRunLedgerStore(path)
	s.OpenRun(chatConv(4242), "session-ref-1")
	s.OpenRun(chatConv(99), "session-ref-2")
	s.CloseRun(chatConv(4242))

	restarted := NewRunLedgerStore(path)
	restarted.Load()
	open := restarted.OpenRuns()
	if len(open) != 1 || open[0].SessionRef != "session-ref-2" {
		t.Fatalf("a run that settled survived as unfinished: %+v", open)
	}
	if restarted.LastDelivery(chatConv(4242)) != "" {
		t.Fatalf("a chat that delivered nothing reported a message")
	}
}

func TestResumeAttemptsAreBoundedWithAGrowingWait(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pibot-runs.json")
	s := NewRunLedgerStore(path)
	if !s.ResumeAllowed(chatConv(4242)) {
		t.Fatalf("a chat with no attempt spent was allowed to be continued")
	}

	s.ChargeResume(chatConv(4242))
	if s.ResumeAllowed(chatConv(4242)) {
		t.Fatalf("the same attempt was allowed twice")
	}
	first := s.ResumeDelay(chatConv(4242))
	if first <= 0 {
		t.Fatalf("the next attempt was not scheduled for later")
	}

	s.ChargeResume(chatConv(4242))
	second := s.ResumeDelay(chatConv(4242))
	if second <= first {
		t.Fatalf("the wait did not grow: %v then %v", first, second)
	}
	if s.BurstSpent(chatConv(4242)) {
		t.Fatalf("the burst was spent too early")
	}

	s.ChargeResume(chatConv(4242))
	if !s.BurstSpent(chatConv(4242)) || s.ResumeAllowed(chatConv(4242)) {
		t.Fatalf("a spent burst was not spent: %d attempts already paid for", s.ResumeAttempts(chatConv(4242)))
	}
	if s.ResumeAllowed(chatConv(777)) == s.BurstSpent(chatConv(777)) {
		t.Fatalf("another chat was charged with this burst")
	}

	restarted := NewRunLedgerStore(path)
	restarted.Load()
	if !restarted.BurstSpent(chatConv(4242)) || restarted.ResumeAllowed(chatConv(4242)) {
		t.Fatalf("the spent burst did not survive the restart: %d attempts already paid for", restarted.ResumeAttempts(chatConv(4242)))
	}

	// A run that settles restores the budget, the way a supervisor resets backoff after a period
	// of success.
	s.OpenRun(chatConv(4242), "session-ref-1")
	s.CloseRun(chatConv(4242))
	if !s.ResumeAllowed(chatConv(4242)) || s.BurstSpent(chatConv(4242)) {
		t.Fatalf("a run that settled did not restore the budget: %d attempts left paid for", s.ResumeAttempts(chatConv(4242)))
	}

	// The ladder the budget is charged on is the centre's stated one: growing, and capped.
	ladder := ResumePolicy{Unit: DefaultResumeUnit}
	if ladder.Delay(1) >= ladder.Delay(2) || ladder.Delay(9) > DefaultResumeCap {
		t.Fatalf("the backoff is not a growing wait with a cap: %v %v %v",
			ladder.Delay(1), ladder.Delay(2), ladder.Delay(9))
	}
}

// TestTheRecordChargesWithTheCentrePolicy states that the durable record applies the ladder the
// centre states, with no copy of the numbers kept anywhere a caller could drift from.
func TestTheRecordChargesWithTheCentrePolicy(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pibot-runs.json")
	s := NewRunLedgerStore(path)
	if s.Policy() != DefaultResumePolicy() {
		t.Fatalf("the record charges resumes with %+v, want the centre's %+v", s.Policy(), DefaultResumePolicy())
	}
	if s.Limits().MaxStopNotes != DefaultStopNoteLimit {
		t.Fatalf("the record keeps %d stop reasons, want the centre's %d", s.Limits().MaxStopNotes, DefaultStopNoteLimit)
	}

	s.OpenRun(chatConv(4242), "session-1")
	s.ChargeResume(chatConv(4242))

	first := s.ResumeDelay(chatConv(4242))
	if first <= 0 || first > DefaultResumePolicy().Delay(1) {
		t.Fatalf("the wait after the first attempt is %v, want no more than the centre's %v", first, DefaultResumePolicy().Delay(1))
	}
	if got := s.ResumeAttempts(chatConv(4242)); got != 1 {
		t.Fatalf("the record charged %d attempts for one continuation, want 1", got)
	}
	if s.ResumeAllowed(chatConv(4242)) {
		t.Fatalf("the attempt just charged is allowed again")
	}

	// A test that shortens the ladder shortens the centre's policy, not a number the record keeps
	// to itself. A chat whose wait has not passed is refused, and the refusal says how long is
	// left.
	s.SetBackoffUnit(5 * time.Millisecond)
	s.SetResumeBudget(chatConv(4242), 1, time.Now().Add(5*time.Millisecond))
	if s.ResumeAllowed(chatConv(4242)) {
		t.Fatalf("a chat with a wait still running was allowed to be continued")
	}
	if left := s.ResumeDelay(chatConv(4242)); left <= 0 || left > 5*time.Millisecond {
		t.Fatalf("the wait the centre scheduled reads %v, want at most 5ms", left)
	}
	if spent := s.BurstSpent(chatConv(4242)); spent {
		t.Fatalf("a chat with 1 attempt out of %d was reported as spent", DefaultResumeBurst)
	}
	time.Sleep(7 * time.Millisecond)
	if !s.ResumeAllowed(chatConv(4242)) {
		t.Fatalf("the chat is refused after its wait passed: %v left", s.ResumeDelay(chatConv(4242)))
	}

	s.OpenRun(chatConv(4242), "session-2")
	s.CloseRun(chatConv(4242))
	if !s.ResumeAllowed(chatConv(4242)) || s.ResumeAttempts(chatConv(4242)) != 0 {
		t.Fatalf("a run that settled left %d paid attempts behind: the centre returns the budget", s.ResumeAttempts(chatConv(4242)))
	}
}

func TestTheRecordHoldsNoAnswerPromptOrHistory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pibot-runs.json")
	s := NewRunLedgerStore(path)
	s.OpenRun(chatConv(4242), "session-ref-1")
	s.RecordDelivery(chatConv(4242), "42")

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read record: %v", err)
	}
	text := string(data)
	for _, forbidden := range []string{"answer", "content", "prompt", "text", "snapshot", "transcript"} {
		if strings.Contains(strings.ToLower(text), forbidden) {
			t.Fatalf("the record stores %q: %s", forbidden, text)
		}
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("the record is not one JSON document: %v", err)
	}
	for key := range doc {
		// open / last are the two facts the Master asked for, resumed is the budget that bounds
		// them, notes are the reasons the centre stopped attempting a run for, and owed is the marker a
		// drain writes for the conversation it cut - a continuation owed to the next process
		// (openspec/changes/a-cut-run-comes-back-on-its-own, row 2.1). Nothing else is allowed.
		if key != "open" && key != "last" && key != "resumed" && key != "notes" && key != "owed" {
			t.Fatalf("the record grew a field nobody asked for: %q", key)
		}
	}
}

// The rename contract: a killed writer leaves the previous complete document, and a leftover
// temp file is never the source of truth.
func TestAKilledWriterLeavesACompleteDocument(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pibot-runs.json")
	s := NewRunLedgerStore(path)
	s.OpenRun(chatConv(4242), "session-ref-1")
	if err := os.WriteFile(path+".tmp", []byte(`{"open":{"half-wri`), 0600); err != nil {
		t.Fatalf("plant the leftover temp file: %v", err)
	}

	restarted := NewRunLedgerStore(path)
	restarted.Load()
	open := restarted.OpenRuns()
	if len(open) != 1 || open[0].SessionRef != "session-ref-1" {
		t.Fatalf("the temp file was read instead of the document: %+v", open)
	}

	restarted.OpenRun(chatConv(99), "session-ref-2")
	if _, err := os.Stat(path + ".tmp"); err == nil {
		t.Fatalf("the rewrite left a stale temp file behind")
	}
	again := NewRunLedgerStore(path)
	again.Load()
	if len(again.OpenRuns()) != 2 {
		t.Fatalf("the rewrite lost the entry that was already open")
	}
}

func TestAMalformedRecordStartsWithNothingOpen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pibot-runs.json")
	if err := os.WriteFile(path, []byte(`{"open":`), 0600); err != nil {
		t.Fatalf("plant the unreadable record: %v", err)
	}
	restarted := NewRunLedgerStore(path)
	restarted.Load()
	if len(restarted.OpenRuns()) != 0 {
		t.Fatalf("an unreadable record was trusted")
	}
	restarted.OpenRun(chatConv(4242), "session-ref-1")
	if len(restarted.OpenRuns()) != 1 {
		t.Fatalf("the record could not be written after an unreadable one")
	}
}

// A store with no document path is a record nothing is written to: not a partial one, and not
// one kept in memory a caller might mistake for durable.
func TestAStoreWithNoDocumentPathRecordsNothingAtAll(t *testing.T) {
	dir := t.TempDir()
	s := NewRunLedgerStore("")
	s.OpenRun(chatConv(4242), "session-ref-1")
	if len(s.OpenRuns()) != 0 {
		t.Fatalf("a store with no document path kept a run it could not have made durable")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read the state directory: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("a store with no path wrote %d files: %v", len(entries), entries)
	}
}

// TestRecordLimitsBoundStopNotes shows the durable record applies the centre's stated budget to
// the reasons it keeps, rather than keeping every reason forever.
func TestRecordLimitsBoundStopNotes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pibot-runs.json")
	s := NewRunLedgerStore(path)
	if got := s.SetLimits(LedgerLimits{MaxStopNotes: 2}).MaxStopNotes; got != 2 {
		t.Fatalf("the limit came back as %d, want 2", got)
	}
	for _, id := range []int64{700, 701, 702} {
		s.Abandon(chatConv(id), "the run was given up on", s.now())
	}
	if notes := s.Ledger().StopNotes(); len(notes) != 2 {
		t.Fatalf("reasons kept = %d, want the limit 2: %+v", len(notes), notes)
	}
	if s.StopReason(chatConv(700)) != "" {
		t.Fatalf("the oldest reason was not the one the budget dropped")
	}
	// A half-filled budget is not a budget of zero: the centre's default stands.
	if got := s.SetLimits(LedgerLimits{}).MaxStopNotes; got != DefaultStopNoteLimit {
		t.Fatalf("an unset stop-note budget became %d, want the centre's default %d", got, DefaultStopNoteLimit)
	}
}

// TestStoreLedgerWritesWhatTheCentreHolds is the seam the agent manager is given: the centre says
// its facts changed, and the record becomes durable without the centre handing anyone a writer.
func TestStoreLedgerWritesWhatTheCentreHolds(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pibot-runs.json")
	s := NewRunLedgerStore(path)
	s.OpenRun(chatConv(4242), "session-ref-1")
	s.StoreLedger()
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("StoreLedger did not make the record durable: %v", err)
	}
	reader := NewRunLedgerStore(path)
	reader.Load()
	if len(reader.OpenRuns()) != 1 {
		t.Fatalf("what StoreLedger wrote could not be read back: %+v", reader.OpenRuns())
	}
}
