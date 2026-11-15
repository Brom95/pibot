package manager

import (
	"github.com/brom/pibot/internal/contract"
	"path/filepath"
	"testing"
)

// Row 2.1 of openspec/changes/a-cut-run-comes-back-on-its-own.
//
// The resume director walks the open run records (resume.go:174) and a drain must not leave one behind:
// unsettledChats unions d.runs.OpenRuns() with the delivery windows (drain.go:363), which is exactly how a
// later drain came to stand still for 1m8.7s over a run that had been over for 74 s (measured 2026-11-07,
// quoted at the bridge's bot.go:686-691, before row 16.14 moved it). So the fact "this conversation owes a resume in the next
// process" cannot be stored as an open record. It needs a marker of its own, and these tests are the shape
// of it: written while the run is still open, outliving the close, gone when a new run starts or when the
// centre has given up on the conversation.

func TestACloseRecordCanSayItOwesAResume(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ledger.json")
	s := NewRunLedgerStore(path)
	conv := contract.ConversationIDFromInt64(4242)

	s.OpenRun(conv, "session-ref-1")
	if !s.MarkResumeOwed(conv, "the daemon restarted while this run was working") {
		t.Fatalf("MarkResumeOwed refused a conversation whose run is open with a session reference")
	}
	if !s.IsResumeOwed(conv) {
		t.Fatalf("the conversation was not marked as owed a resume")
	}

	// Closing the run - which is what a graceful drain does - must not take the marker with it.
	if !s.CloseRun(conv) {
		t.Fatalf("CloseRun found no open record to close")
	}
	owed := s.ResumeOwed()
	if len(owed) != 1 {
		t.Fatalf("after the close the ledger owes %d resumes, want 1", len(owed))
	}
	if owed[0].Chat != conv {
		t.Errorf("the owed resume belongs to conversation %v, want %v", owed[0].Chat, conv)
	}
	// The point of keeping the reference: the next process cannot ask an adapter to return to a session
	// it was never told about, and ResumeNoSessionRef (resume.go:27) is the give-up that results.
	if owed[0].SessionRef != "session-ref-1" {
		t.Errorf("the owed resume carries session reference %q, want the one the open record held: %q", owed[0].SessionRef, "session-ref-1")
	}

	// A new run supersedes the owed cut: the reader spoke again, that work is what is live now.
	s.OpenRun(conv, "session-ref-2")
	if len(s.ResumeOwed()) != 0 {
		t.Errorf("a new run did not supersede the owed resume: %+v", s.ResumeOwed())
	}

	// Giving up spends the marker. A conversation the drain gave up on - or that exhausted its budget -
	// has been told so, and a later process must not restart work nobody waits for (row 2.2 lives here).
	s.MarkResumeOwed(conv, "reason for a second cut")
	s.Abandon(conv, "the drain window ran out", s.now())
	if len(s.ResumeOwed()) != 0 {
		t.Errorf("Abandon left an owed resume behind: %+v", s.ResumeOwed())
	}
}

// TestTheOwedResumeMarkerSurvivesARestart is the whole reason the marker exists: it is read by a different
// process than the one that wrote it.
func TestTheOwedResumeMarkerSurvivesARestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ledger.json")
	s := NewRunLedgerStore(path)
	conv := contract.ConversationIDFromInt64(9090)

	s.OpenRun(conv, "session-ref-3")
	s.MarkResumeOwed(conv, "the daemon restarted while this run was working")
	s.CloseRun(conv)
	s.Save()

	next := NewRunLedgerStore(path)
	next.Load()
	if !next.IsResumeOwed(conv) {
		t.Fatalf("the restarted process does not know this conversation owes a resume")
	}
	owed := next.ResumeOwed()
	if len(owed) != 1 || owed[0].SessionRef != "session-ref-3" {
		t.Fatalf("the restarted process read %+v: the marker must come back with its session reference", owed)
	}
	if owed[0].Reason == "" {
		t.Errorf("the marker came back without the reason it was written with")
	}
	if !next.ClearResumeOwed(conv) {
		t.Errorf("ClearResumeOwed refused a marker that is there")
	}
	if len(next.ResumeOwed()) != 0 {
		t.Errorf("clearing left %+v", next.ResumeOwed())
	}
}
