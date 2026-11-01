package manager

import (
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

// The ledger is the centre's memory of runs that never reported their end: which chat
// is running one, why a run was given up on, and what resume budget each chat has left.
// These tests drive the rules directly, without a bridge or a file, which is only
// possible because the ledger holds facts and no I/O.

func TestOpenRunsAreHandedOutOldestFirst(t *testing.T) {
	var l RunLedger
	base := time.Now()
	l.OpenRun(contract.ConversationID("700"), "session-old", base)
	l.OpenRun(contract.ConversationID("701"), "", base.Add(2*time.Second))
	l.OpenRun(contract.ConversationID("702"), "session-middle", base.Add(time.Second))

	runs := l.OpenRuns()
	if len(runs) != 3 {
		t.Fatalf("open runs = %d, want 3: %+v", len(runs), runs)
	}
	if runs[0].Chat != "700" || runs[1].Chat != "702" || runs[2].Chat != "701" {
		t.Fatalf("open runs came out in the order %v, %v, %v, want oldest first", runs[0].Chat, runs[1].Chat, runs[2].Chat)
	}
	if runs[1].SessionRef != "session-middle" {
		t.Fatalf("the run named %q carries session %q, want the one it was opened with", runs[1].Chat, runs[1].SessionRef)
	}
}

func TestSetSessionFillsTheRunOnlyOnceTheHarnessKnowsIt(t *testing.T) {
	var l RunLedger
	l.OpenRun(contract.ConversationID("700"), "", time.Now())
	if l.SetSession(contract.ConversationID("700"), "") {
		t.Fatalf("an unknown session was reported as a change")
	}
	if !l.SetSession(contract.ConversationID("700"), "session-1") {
		t.Fatalf("the session was not recorded on a run that is open")
	}
	if l.SetSession(contract.ConversationID("700"), "session-1") {
		t.Fatalf("writing the session the run already has was reported as a change")
	}
	if l.SetSession(contract.ConversationID("777"), "session-2") {
		t.Fatalf("a chat with no open run got a session")
	}
	if got := l.OpenRuns()[0].SessionRef; got != "session-1" {
		t.Fatalf("the open run carries session %q, want session-1", got)
	}
}

func TestAChatWithAnOpenRunIsReportedAsRunningOne(t *testing.T) {
	var l RunLedger
	if l.HasOpenRun(contract.ConversationID("700")) {
		t.Fatalf("a chat nothing started was reported as running a run")
	}
	l.OpenRun(contract.ConversationID("700"), "session-1", time.Now())
	if !l.HasOpenRun(contract.ConversationID("700")) {
		t.Fatalf("a run that was opened is not reported")
	}
	if _, ok := l.CloseRun(contract.ConversationID("700")); !ok {
		t.Fatalf("closing a run that was open reported nothing closed")
	}
	if l.HasOpenRun(contract.ConversationID("700")) {
		t.Fatalf("a closed run is still open")
	}
	if _, ok := l.CloseRun(contract.ConversationID("700")); ok {
		t.Fatalf("closing the same run twice reported a second closing")
	}
}

func TestARunThatSettledBuysBackTheResumeBudget(t *testing.T) {
	var l RunLedger
	l.OpenRun(contract.ConversationID("700"), "session-1", time.Now())
	now := time.Now()
	for i := 0; i < DefaultResumeBurst; i++ {
		l.ChargeResume(contract.ConversationID("700"), now.Add(-time.Duration(DefaultResumeBurst-i)*time.Hour))
	}
	if !l.BurstSpent(contract.ConversationID("700")) {
		t.Fatalf("a chat charged %d times was not out of attempts", DefaultResumeBurst)
	}
	if _, ok := l.CloseRun(contract.ConversationID("700")); !ok {
		t.Fatalf("the open run was not closed")
	}
	if got := l.ResumeAttempts(contract.ConversationID("700")); got != 0 {
		t.Fatalf("a settled run left %d paid attempts behind, want 0: the budget is what a run that worked returns", got)
	}
	if !l.ResumeAllowed(contract.ConversationID("700"), time.Now()) {
		t.Fatalf("the next unfinished run of this chat is charged for what the settled one cost")
	}
}

func TestTheResumeLadderGrowsAndStopsAtTheCap(t *testing.T) {
	p := DefaultResumePolicy()
	first := p.Delay(1)
	second := p.Delay(2)
	third := p.Delay(3)
	if !(first < second && second < third) {
		t.Fatalf("the ladder is not growing: %v, %v, %v", first, second, third)
	}
	if p.Delay(40) > p.Cap {
		t.Fatalf("attempt 40 waits %v, past the cap of %v", p.Delay(40), p.Cap)
	}
	if p.Delay(40) != p.Cap {
		t.Fatalf("a ladder with a cap should sit at the cap once it reaches it, got %v", p.Delay(40))
	}
	if p.Delay(0) != p.Unit {
		t.Fatalf("attempt 0 waits %v, want the unit %v", p.Delay(0), p.Unit)
	}
	// The shape the bridge documented before this rule had an owner: systemd stops a
	// unit after a bounded burst, kubelet backs off up to five minutes. Both are stated
	// as a burst, a growing wait and a cap.
	if DefaultResumeBurst < 1 || DefaultResumeUnit <= 0 || DefaultResumeCap < DefaultResumeUnit {
		t.Fatalf("the default ladder is incoherent: burst %d, unit %v, cap %v", DefaultResumeBurst, DefaultResumeUnit, DefaultResumeCap)
	}
}

func TestAChatWithASpentBurstIsRefusedAndAChatWithAWaitIsRefused(t *testing.T) {
	p := DefaultResumePolicy()
	now := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)
	mark := p.Charge(ResumeMark{}, now)
	if p.Allowed(mark, now) {
		t.Fatalf("a charge let the same attempt happen twice")
	}
	if !p.Allowed(mark, mark.Next) {
		t.Fatalf("the wait was not respected: allowed before %v", mark.Next)
	}
	if got := p.Remaining(mark, now); got <= 0 {
		t.Fatalf("a chat that must wait reports %v", got)
	}
	if got := p.Remaining(mark, mark.Next.Add(time.Second)); got != 0 {
		t.Fatalf("a wait that has passed reports %v, want 0", got)
	}
	spent := ResumeMark{Attempts: p.Burst}
	if p.Allowed(spent, mark.Next.Add(time.Hour)) {
		t.Fatalf("a chat that spent every attempt was allowed another one")
	}
	if !p.Spent(spent) {
		t.Fatalf("a mark with %d attempts out of %d was not reported as spent", spent.Attempts, p.Burst)
	}
}

func TestAResumePolicyLeftHalfFilledStillStatesALadder(t *testing.T) {
	p := ResumePolicy{Unit: time.Second}
	filled := p.withDefaults()
	if filled.Burst != DefaultResumeBurst || filled.Cap != DefaultResumeCap {
		t.Fatalf("a policy that named only its unit did not get the rest of the ladder: %+v", filled)
	}
	if (ResumePolicy{}).withDefaults() != DefaultResumePolicy() {
		t.Fatalf("an empty policy defaults to %+v, want the default ladder", (ResumePolicy{}).withDefaults())
	}
	if p.Delay(2) != 2*time.Second {
		t.Fatalf("a policy that named only its unit produced %v for attempt 2, want 2s", p.Delay(2))
	}
}

func TestAnAbandonedRunKeepsItsReasonAndIsNotReopened(t *testing.T) {
	var l RunLedger
	now := time.Now()
	l.OpenRun(contract.ConversationID("700"), "session-1", now)
	l.Abandon(contract.ConversationID("700"), "the session the run belongs to is gone", now)
	if l.HasOpenRun(contract.ConversationID("700")) {
		t.Fatalf("an abandoned run is still open, so a later restart would reconcile it")
	}
	if got := l.StopReason(contract.ConversationID("700")); !strings.Contains(got, "session") {
		t.Fatalf("the closed record carries %q, want the reason it stopped for", got)
	}
	if !l.BurstSpent(contract.ConversationID("700")) {
		t.Fatalf("a chat abandoned on purpose can be resumed again: attempts %d", l.ResumeAttempts(contract.ConversationID("700")))
	}
	if l.ResumeAllowed(contract.ConversationID("700"), now) {
		t.Fatalf("the budget was not marked spent at the moment of the abandonment")
	}
}

func TestStopNotesKeepOnlyTheNewestReasons(t *testing.T) {
	var l RunLedger
	if got := l.SetStopNoteLimit(3); got != 3 {
		t.Fatalf("the limit came back as %d, want 3", got)
	}
	base := time.Now()
	kept := []string{"701", "702", "703"}
	for i, id := range []string{"700", "701", "702", "703"} {
		l.Abandon(contract.ConversationID(id), "reason "+id, base.Add(time.Duration(i)*time.Minute))
	}
	notes := l.StopNotes()
	if len(notes) != 3 {
		t.Fatalf("reasons kept = %d, want the limit 3: %+v", len(notes), notes)
	}
	if notes[0].Reason != "reason 703" || notes[2].Reason != "reason 701" {
		t.Fatalf("the reasons kept are %q .. %q, want the newest three ending with reason 701", notes[0].Reason, notes[2].Reason)
	}
	if l.StopReason(contract.ConversationID("700")) != "" {
		t.Fatalf("the oldest reason was not the one dropped")
	}
	for _, id := range kept {
		if l.StopReason(contract.ConversationID(id)) == "" {
			t.Fatalf("reason for chat %s was dropped while older ones were kept", id)
		}
	}
}

func TestALedgerNobodyInitialisedStillWorks(t *testing.T) {
	var l RunLedger
	l.OpenRun(contract.ConversationID("700"), "session-1", time.Now())
	l.ChargeResume(contract.ConversationID("700"), time.Now())
	l.Abandon(contract.ConversationID("701"), "no session to return to", time.Now())
	if !l.HasOpenRun(contract.ConversationID("700")) {
		t.Fatalf("a ledger nobody constructed lost the run it was given")
	}
	if l.ResumeAttempts(contract.ConversationID("700")) != 1 {
		t.Fatalf("the attempt was not charged: %d", l.ResumeAttempts(contract.ConversationID("700")))
	}
	if got := l.StopReason(contract.ConversationID("701")); got == "" {
		t.Fatalf("the abandonment left no reason behind")
	}
	if got := l.Policy(); got.Burst != DefaultResumeBurst || got.Unit != DefaultResumeUnit {
		t.Fatalf("a ledger nobody constructed applies %+v, want the default ladder", got)
	}
}

func TestHandedOutLedgerRecordsCannotWriteIntoTheLedger(t *testing.T) {
	var l RunLedger
	l.OpenRun(contract.ConversationID("700"), "session-1", time.Now())
	l.ChargeResume(contract.ConversationID("700"), time.Now())
	l.Abandon(contract.ConversationID("701"), "gone", time.Now())

	opens := l.OpenRecords()
	opens[contract.ConversationID("702")] = OpenRun{Chat: "702"}
	delete(opens, contract.ConversationID("700"))
	marks := l.ResumeRecords()
	marks[contract.ConversationID("700")] = ResumeMark{}
	notes := l.NoteRecords()
	delete(notes, contract.ConversationID("701"))

	if !l.HasOpenRun(contract.ConversationID("700")) {
		t.Fatalf("removing a record from the handed-out map closed the run in the ledger")
	}
	if l.HasOpenRun(contract.ConversationID("702")) {
		t.Fatalf("a record added to the handed-out map opened a run in the ledger")
	}
	if got := l.ResumeAttempts(contract.ConversationID("700")); got != 1 {
		t.Fatalf("overwriting the handed-out budget reset the ledger's budget to %d", got)
	}
	if l.StopReason(contract.ConversationID("701")) == "" {
		t.Fatalf("deleting from the handed-out reasons removed the reason the ledger holds")
	}
}

func TestLoadedRecordsFillTheLedgerWithoutDiscardingWhatItHolds(t *testing.T) {
	var l RunLedger
	l.OpenRun(contract.ConversationID("700"), "kept", time.Now())
	l.LoadOpenRuns(map[contract.ConversationID]OpenRun{
		"701": {Chat: "701", SessionRef: "loaded", StartedAt: time.Now()},
	})
	l.LoadResumeMarks(map[contract.ConversationID]ResumeMark{"701": {Attempts: 2, Next: time.Now().Add(time.Minute)}})
	l.LoadStopNotes(map[contract.ConversationID]StopNote{"701": {Reason: "from the previous process", At: time.Now()}})
	if !l.HasOpenRun(contract.ConversationID("700")) {
		t.Fatalf("loading a document discarded a run this process already opened")
	}
	if !l.HasOpenRun(contract.ConversationID("701")) {
		t.Fatalf("the loaded run is missing")
	}
	if got := l.ResumeAttempts(contract.ConversationID("701")); got != 2 {
		t.Fatalf("the loaded budget reads %d, want the 2 attempts the previous process paid for", got)
	}
	if got := l.StopReason(contract.ConversationID("701")); got == "" {
		t.Fatalf("the loaded reason is missing")
	}
	l.LoadOpenRuns(nil)
	if !l.HasOpenRun(contract.ConversationID("701")) {
		t.Fatalf("an empty load wiped the runs already here")
	}
}

func TestRunLedgerSurvivesConcurrentRunHandsAndAbandons(t *testing.T) {
	var l RunLedger
	var hands, reads sync.WaitGroup
	stop := make(chan struct{})

	for w := 0; w < 8; w++ {
		hands.Add(1)
		go func(w int) {
			defer hands.Done()
			chat := contract.ConversationIDFromInt64(int64(1000 + w%4))
			for i := 0; i < 60; i++ {
				l.OpenRun(chat, "session-hand", time.Now())
				l.SetSession(chat, "session-known")
				l.ChargeResume(chat, time.Now())
				if l.ResumeAllowed(chat, time.Now().Add(time.Hour)) {
					l.OpenRun(chat, "resumed", time.Now())
				}
				if w%2 == 0 {
					l.Abandon(chat, "hand gave up", time.Now())
				} else {
					l.CloseRun(chat)
				}
			}
		}(w)
	}

	for r := 0; r < 4; r++ {
		reads.Add(1)
		go func() {
			defer reads.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				_ = l.OpenRuns()
				_ = l.OpenRecords()
				_ = l.ResumeRecords()
				_ = l.StopNotes()
				_ = l.ResumeAttempts(contract.ConversationID("1000"))
				_ = l.ResumeDelay(contract.ConversationID("1001"), time.Now())
				_ = l.BurstSpent(contract.ConversationID("1002"))
			}
		}()
	}

	// The writers finish on their own. The readers stop only when this test tells them
	// to, and telling them twice would be a bug in the test itself, so the wait is one
	// channel and the close happens once.
	finished := make(chan struct{})
	go func() { hands.Wait(); close(finished) }()
	select {
	case <-finished:
	case <-time.After(30 * time.Second):
		t.Fatalf("the run hands never finished their work")
	}
	close(stop)
	reads.Wait()

	if notes := l.StopNotes(); len(notes) > DefaultStopNoteLimit {
		t.Fatalf("under concurrent abandonment the ledger kept %d reasons, past the limit %d", len(notes), DefaultStopNoteLimit)
	}
}

func TestDeliveryReferenceIsRememberedPerConversation(t *testing.T) {
	var d DeliveryRefs
	if got := d.Last(contract.ConversationID("700")); got != "" {
		t.Fatalf("a conversation nothing was delivered to reports %q", got)
	}
	if !d.Record(contract.ConversationID("700"), contract.DeliveryRef("13837")) {
		t.Fatalf("the first delivery was not recorded")
	}
	if d.Record(contract.ConversationID("700"), contract.DeliveryRef("13837")) {
		t.Fatalf("recording the same identity again was reported as a change")
	}
	if d.Record(contract.ConversationID("700"), "") {
		t.Fatalf("an empty identity was remembered as a delivery")
	}
	if got := d.Last(contract.ConversationID("700")); got != "13837" {
		t.Fatalf("the remembered identity is %q, want 13837", got)
	}
	d.Load(map[contract.ConversationID]contract.DeliveryRef{
		"701": "13838",
		"700": "13839",
	})
	if got := d.Last(contract.ConversationID("700")); got != "13839" {
		t.Fatalf("the loaded identity is %q, want the one the previous process wrote", got)
	}
	if got := d.Count(); got != 2 {
		t.Fatalf("conversations remembered = %d, want 2", got)
	}
}

func TestHandedOutDeliveryMapCannotWriteIntoTheRegistry(t *testing.T) {
	var d DeliveryRefs
	d.Record(contract.ConversationID("700"), "13837")
	records := d.Records()
	delete(records, contract.ConversationID("700"))
	records[contract.ConversationID("702")] = "999"
	if d.Last(contract.ConversationID("700")) == "" {
		t.Fatalf("removing a handed-out reference dropped the one the registry holds")
	}
	if d.Count() != 1 {
		t.Fatalf("a reference added to the handed-out map entered the registry: %d remembered", d.Count())
	}
}
