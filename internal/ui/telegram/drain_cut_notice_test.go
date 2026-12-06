package telegram

import (
	"context"
	"strings"
	"testing"
)

// TestARunTheDrainEndedAtShutdownIsToldToItsAgentAtTheNextStart is the half the Master named on
// 2026-11-03 («каждый раз, когда ран завершен некорректно»): a run the drain ended because the restart
// was already under way is closed in the record, so no start after it finds an open run to mark. The
// bridge has to leave the reason where the next process can read it, and turn it back into a notice for
// the agent of that session - once, because a note nobody consumes would tell the same cut at every
// start.
func TestARunTheDrainEndedAtShutdownIsToldToItsAgentAtTheNextStart(t *testing.T) {
	h := &resumingHarness{}
	b, _ := newReconcileBot(t, h)
	b.runs.OpenRun(chatRef(4242), "session-ref-1")
	b.markDrainCut(4242)
	b.runs.CloseRun(chatRef(4242))

	restarted := newRunLedger(b.runLedgerFile())
	restarted.Load()
	b.runs = restarted
	b.ReconcileRuns(context.Background())

	if len(h.cutChats) != 1 || h.cutChats[0] != 4242 {
		t.Fatalf("the bridge reported cut runs %v: a run the drain ended at shutdown is a run its agent was never told about", h.cutChats)
	}
	// The notice owed to the agent of that session must not travel to the chat. What the chat is allowed to hear now is the bridge's own line about carrying the run on
	// (openspec/changes/a-cut-run-comes-back-on-its-own, row 3.1), and that line is a different sentence.
	for _, line := range chatWrites(b.tg.(*fakeTransport)) {
		if strings.Contains(line, "the daemon restarted while this run was working") {
			t.Fatalf("the notice about the cut run reached the chat: %q", line)
		}
	}

	second := &resumingHarness{}
	b2, _ := newReconcileBot(t, second)
	reload := newRunLedger(b2.runLedgerFile())
	reload.Load()
	b2.runs = reload
	b2.ReconcileRuns(context.Background())
	if len(second.cutChats) != 0 {
		t.Fatalf("the same cut was told a second time: %v; the note stayed in the record after it had been carried", second.cutChats)
	}
}
