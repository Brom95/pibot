package manager

import (
	"context"
	"errors"
	"testing"
	"time"
)

// Row 2.1 of openspec/changes/a-cut-run-comes-back-on-its-own. These tests feed the recorded cut ending -
// the bridge closed the run record because its own drain ended the run, and marked the conversation as
// owing a resume - and assert what the centre does about it: the same conversation is returned to the same
// session, and the attempt budget still bounds it.

const cutReason = "the daemon restarted while this run was working"

// TestACutConversationIsReturnedToItsOwnSession is the continuation itself.
func TestACutConversationIsReturnedToItsOwnSession(t *testing.T) {
	f := newResumeFixture()
	f.runs.OpenRun(resumeTestChat, "cut-session-ref", f.clock.Now())
	if !f.runs.MarkResumeOwed(resumeTestChat, cutReason, f.clock.Now()) {
		t.Fatalf("the ledger would not mark a cut conversation owed a resume")
	}
	// What a graceful drain leaves behind: the record closed, so nothing in the next process looks
	// unfinished, and the marker saying that this bridge still owes the conversation its continuation.
	f.runs.CloseRun(resumeTestChat)

	f.director.ReconcileCuts(context.Background())

	if f.adapter.attempts() != 1 {
		t.Fatalf("a cut conversation was continued %d times, want exactly 1: the same conversation is returned to its session once per cut", f.adapter.attempts())
	}
	req := f.adapter.requests[0]
	if req.Conversation != resumeTestChat {
		t.Errorf("the resume was driven at conversation %v, want %v", req.Conversation, resumeTestChat)
	}
	if string(req.Session) != "cut-session-ref" {
		t.Errorf("the conversation was returned to session %q, want the reference the closed record held: %q", req.Session, "cut-session-ref")
	}
	if f.runs.IsResumeOwed(resumeTestChat) {
		t.Errorf("the attempt was made and the conversation is still marked owed: a restart would continue it a second time")
	}
	if len(f.chat.conversations) != 0 {
		t.Errorf("the chat was told something about a continuation it has not needed yet: %v", f.chat.conversations)
	}
}

// TestTheBoundStopsContinuingACutConversationAfterTheBudgetSpent is the bound the row names, paid in the
// centre's own ladder rather than in a wall clock: every attempt refuses, and after the burst the centre
// says so once and stops driving the adapter.
func TestTheBoundStopsContinuingACutConversationAfterTheBudgetSpent(t *testing.T) {
	f := newResumeFixture()
	f.runs.OpenRun(resumeTestChat, "cut-session-ref", f.clock.Now())
	f.runs.MarkResumeOwed(resumeTestChat, cutReason, f.clock.Now())
	f.runs.CloseRun(resumeTestChat)
	f.adapter.refusal = errors.New("the session the record named is gone")

	f.director.ReconcileCuts(context.Background())
	for i := 0; i < 6; i++ {
		if len(f.clock.booked) == 0 {
			break
		}
		f.clock.advance(time.Minute)
		f.clock.fire(t)
	}

	if got := f.adapter.attempts(); got != 3 {
		t.Fatalf("the adapter was driven %d times: the budget the ledger holds is three attempts, and a cut must not spend more", got)
	}
	if len(f.chat.conversations) != 1 {
		t.Fatalf("the chat was told about the give-up %d times, want exactly once", len(f.chat.conversations))
	}
	if f.chat.causes[0].Code != ResumeSpentBudget {
		t.Errorf("the give-up was named %q, want %q", f.chat.causes[0].Code, ResumeSpentBudget)
	}
	if f.runs.IsResumeOwed(resumeTestChat) {
		t.Errorf("the give-up left the owed marker: the next process would start the ladder again")
	}

	// A further restart asks for nothing: the debt was paid for, in attempts the conversation spent.
	f.director.ReconcileCuts(context.Background())
	if f.adapter.attempts() != 3 {
		t.Errorf("a conversation given up on was continued again: %d attempts", f.adapter.attempts())
	}
}

// TestAConversationNobodyCutIsNotContinued holds the boundary of the mechanism from this side: without the
// marker the centre does not restart a conversation on its own. Row 2.2 - a run the reader stopped himself
// is never continued - rests on this, because a stop leaves no marker behind.
func TestAConversationNobodyCutIsNotContinued(t *testing.T) {
	f := newResumeFixture()
	f.runs.OpenRun(resumeTestChat, "ordinary-session", f.clock.Now())
	f.runs.CloseRun(resumeTestChat)

	f.director.ReconcileCuts(context.Background())
	if f.adapter.attempts() != 0 {
		t.Fatalf("a run that closed without a cut marker was continued %d times", f.adapter.attempts())
	}
}

// TestACutWithNoSessionReferenceIsNamedRatherThanSilentlySkipped: the centre says which of its causes
// applies instead of dropping the conversation, and spends the marker while doing it.
func TestACutWithNoSessionReferenceIsNamedRatherThanSilentlySkipped(t *testing.T) {
	f := newResumeFixture()
	// No open record and no reference: this is a run the drain ended before the harness learned the session.
	if f.runs.MarkResumeOwed(resumeTestChat, cutReason, f.clock.Now()) {
		t.Fatalf("a marker written without a session reference reported it could resume")
	}
	f.director.ReconcileCuts(context.Background())

	if f.adapter.attempts() != 0 {
		t.Fatalf("the adapter was driven %d times with no session to return to", f.adapter.attempts())
	}
	if len(f.chat.conversations) != 1 {
		t.Fatalf("the chat was told about this %d times: a conversation nobody can return to deserves its one line", len(f.chat.conversations))
	}
	if f.chat.causes[0].Code != ResumeNoSessionRef {
		t.Errorf("the give-up was named %q, want %q", f.chat.causes[0].Code, ResumeNoSessionRef)
	}
	if f.runs.IsResumeOwed(resumeTestChat) {
		t.Errorf("the marker survived its give-up")
	}
}

// TestABookedCutAttemptWakesAndContinues proves the ladder applies to a cut as it does to an open record:
// the wait the ledger named is booked, and when it wakes the conversation is returned to its session.
func TestABookedCutAttemptWakesAndContinues(t *testing.T) {
	f := newResumeFixture()
	f.runs.OpenRun(resumeTestChat, "cut-session-ref", f.clock.Now())
	f.runs.MarkResumeOwed(resumeTestChat, cutReason, f.clock.Now())
	f.runs.CloseRun(resumeTestChat)
	// One attempt already spent and allowed only later: the first pass books the wait instead of driving.
	f.runs.ChargeResume(resumeTestChat, f.clock.Now())

	f.director.ReconcileCuts(context.Background())
	if f.adapter.attempts() != 0 {
		t.Fatalf("the centre drove the adapter %d times before its wait had passed", f.adapter.attempts())
	}
	if len(f.clock.booked) != 1 {
		t.Fatalf("the centre booked %d waits, want 1", len(f.clock.booked))
	}
	f.clock.advance(time.Minute)
	f.clock.fire(t)
	if f.adapter.attempts() != 1 {
		t.Fatalf("after its booked wait the cut was continued %d times, want 1", f.adapter.attempts())
	}
	if got := f.clock.delays(); len(got) == 0 || got[0] <= 0 {
		t.Errorf("the wait booked for a cut was %v: the same ladder an open record pays", got)
	}
	_ = time.Second
}
