package telegram

import (
	"context"
	"github.com/brom/pibot/internal/contract"
	"strings"
	"testing"
)

// Rows 2.1 and 2.2 of openspec/changes/a-cut-run-comes-back-on-its-own, at the bridge's own level: the
// drain marks the conversation it cut, the next process continues that one conversation, and a stop the
// reader issued cancels a continuation the bridge still owed.

// TestTheNextProcessContinuesTheConversationTheDrainCut is row 2.1 end to end inside the bridge.
func TestTheNextProcessContinuesTheConversationTheDrainCut(t *testing.T) {
	h := &resumingHarness{}
	b, _ := newReconcileBot(t, h)
	const ref = "session-before-the-restart"
	b.runs.OpenRun(chatRef(4343), ref)

	// The centre telling the bridge which run it decided to end - the door a drain goes through.
	b.RunAboutToBeCut(contract.ConversationIDFromInt64(4343))
	if !b.runs.CloseRun(chatRef(4343)) {
		t.Fatalf("the drain's own record held no open run to close")
	}
	if !b.runs.IsResumeOwed(chatRef(4343)) {
		t.Fatalf("the drain ended this run and nothing in the record says the conversation is owed its continuation")
	}

	// The next process, reading the records this one left behind.
	restarted := newRunLedger(b.runLedgerFile())
	restarted.Load()
	b.runs = restarted
	b.ReconcileRuns(context.Background())

	if len(h.refs) != 1 || h.refs[0] != ref {
		t.Fatalf("the restarted bridge continued %v: it owes exactly one return to %q, and nothing else", h.refs, ref)
	}
	if b.runs.IsResumeOwed(chatRef(4343)) {
		t.Errorf("the continuation was still owed after it was attempted: another restart would ask for it again")
	}
	// Row 3.1: the chat hears that its conversation was carried on, with the attempts left stated, and it is
	// not asked to send anything.
	writes := chatWrites(b.tg.(*fakeTransport))
	if len(writes) == 0 {
		t.Fatalf("the chat was not told its run was carried on")
	}
	if !strings.Contains(writes[0], "carrying it on") || !strings.Contains(writes[0], "attempts left") {
		t.Errorf("the line the chat got does not state the continuation with its bound: %q", writes[0])
	}
	for _, line := range writes {
		if low := strings.ToLower(line); strings.Contains(low, "again") || strings.Contains(low, "resend") {
			t.Errorf("a cut-run line asks the reader to send something again: %q", line)
		}
	}
}

// TestAStopCancelsTheContinuationTheBridgeOwed is row 2.2. A stop is the reader taking the conversation out
// of the centre's hands: a continuation owed from an earlier cut is cancelled there, not spent later on work
// he has just told the bridge to leave alone.
func TestAStopCancelsTheContinuationTheBridgeOwed(t *testing.T) {
	h := &resumingHarness{}
	b, _ := newReconcileBot(t, h)
	b.runs.OpenRun(chatRef(4444), "session-the-reader-walked-away-from")
	b.RunAboutToBeCut(contract.ConversationIDFromInt64(4444))
	b.runs.CloseRun(chatRef(4444))
	if !b.runs.IsResumeOwed(chatRef(4444)) {
		t.Fatalf("the setup is wrong: no continuation was owed to cancel")
	}

	if err := b.stopRun(context.Background(), 4444); err != nil {
		t.Logf("stopRun reported %v - the bridge's own half still had to cancel the owed continuation", err)
	}
	if b.runs.IsResumeOwed(chatRef(4444)) {
		t.Fatalf("the reader stopped this conversation and the bridge still plans to continue it")
	}

	// And a start after that owes nothing either: the debt was cancelled, not deferred.
	b.ReconcileRuns(context.Background())
	if len(h.refs) != 0 {
		t.Fatalf("a conversation the reader stopped was continued anyway: %v", h.refs)
	}
}
