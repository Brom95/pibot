package telegram

import (
	"context"
	"github.com/brom/pibot/internal/contract"
	"testing"
)

// TestAChatWhoseRunARestartCutTellsTheCentreAndNotTheChat is the bridge half of row 12.7: what the
// bridge knows from its own records - this conversation had a run the restart left open - is said to the
// centre, which carries it once to the agent of that session in the agent adapter own words. Nothing of
// it is written to the chat, which is what the delta requirement keeps true for the restart line.
func TestAChatWhoseRunARestartCutTellsTheCentreAndNotTheChat(t *testing.T) {
	h := &resumingHarness{}
	b, _ := newReconcileBot(t, h)
	b.runs.OpenRun(chatRef(4242), "session-ref-1")
	b.runs.RecordDelivery(chatRef(4242), contract.DeliveryRef("13837"))
	restarted := newRunLedger(b.runLedgerFile())
	restarted.Load()
	b.runs = restarted

	b.ReconcileRuns(context.Background())

	if len(h.cutChats) != 1 || h.cutChats[0] != 4242 {
		t.Fatalf("the bridge reported cut runs %v, want the one conversation whose record was left open", h.cutChats)
	}
	if writes := chatWrites(b.tg.(*fakeTransport)); len(writes) != 0 {
		t.Fatalf("the restart notice reached the chat as a message: %+v; the notice is for the agent, not for the reader", writes)
	}
}

// TestAChatThatFinishedAndDeliveredOwesNoNotice keeps the notice away from a session that was not cut -
// a daemon that restarted after finishing its work has nothing to tell the agent about it.
func TestAChatThatFinishedAndDeliveredOwesNoNotice(t *testing.T) {
	h := &resumingHarness{}
	b, _ := newReconcileBot(t, h)
	b.runs.OpenRun(chatRef(4242), "session-ref-1")
	b.runs.CloseRun(chatRef(4242))

	b.ReconcileRuns(context.Background())

	if len(h.cutChats) != 0 {
		t.Fatalf("a finished delivered run was reported as cut: %v", h.cutChats)
	}
}
