package telegram

import (
	"context"
	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
	"path/filepath"
	"testing"
)

// A run ends in exactly one of two ways, and the centre says so in its own words: `RunEnd` when the run
// finished, `RunError` when it failed (internal/contract/events.go calls the error "a first-class kind,
// not a RunEnd"). The session picks one branch per run (internal/pi/manager.go: `errMsg != ""` →
// EmitRunError, otherwise EmitRunEnd), and a process that died mid-run picks one too. So both endings
// settle what they ended, or the record the bridge opened for the prompt stays open on a run that has
// no future.
//
// Measured live on 2026-11-07: a `/stop` cut a run at 18:42:18, pi answered the cut with
// `run_error "Request was aborted"` and settled, the chat was told the outcome, and the process went on
// believing it had nothing outstanding. At 18:43:17 the drain of the restart the same reader had asked
// for said "waiting up to 4m0s for 1 run(s) in flight", spent 1m8.7s on it and gave up - standing still
// for a run that had been over for 74 s (row 12.11).

// errorEndBridge is a bridge with a real run record and a real drain: what these rows need is not a
// mocked bookkeeping but the one the rest of the centre reads.
func errorEndBridge(t *testing.T, h allPorts) *Bot {
	t.Helper()
	return newBotWithState(filepath.Join(t.TempDir(), "pibot-state.json"), h)
}

// countedDoor is the mechanism a restart request eventually reaches. It answers, and it remembers.
type countedDoor struct {
	calls int
}

func (d *countedDoor) RequestRestart(ctx context.Context, cause contract.StopCause) error {
	d.calls++
	return nil
}

// TestARunThatEndedInErrorLeavesNoOpenRecordBehind is row 12.11 in its smallest shape: the run reported
// its end as an error, and the record the bridge opened when it sent the prompt has to be gone by that
// same act - the same as it is for a run that ended with words. The drain's own reading is asserted
// alongside, because it is the number that made the process stand still for 1m8.7s.
func TestARunThatEndedInErrorLeavesNoOpenRecordBehind(t *testing.T) {
	b := errorEndBridge(t, &stubAgent{})
	conv := chatRef(42)
	b.runs.OpenRun(conv, "session-ref-1")
	if !b.runs.HasOpenRun(conv) {
		t.Fatalf("the fixture opened no record: the ledger is not the one the bridge reads")
	}

	b.handleStreamEvent(context.Background(), contract.Event{
		Kind:         contract.RunError,
		Conversation: conv,
		Text:         "Request was aborted",
	})

	if b.runs.HasOpenRun(conv) {
		t.Fatalf("a run that reported its end as an error left its record open, and every later drain "+
			"will stand still for a run that has no future: %+v", b.runs.OpenRuns())
	}
	if n := len(b.runs.OpenRuns()); n != 0 {
		t.Fatalf("the open set still holds %d record(s) after the run ended: %+v", n, b.runs.OpenRuns())
	}
	if unsettled := b.drainState().Unsettled(); unsettled != 0 {
		t.Fatalf("the drain still counts %d unsettled conversation(s) after the run reported its end", unsettled)
	}
}

// TestARunEndingInErrorIssuesNoHeldRestart is the half that costs the reader a wait no longer: a restart
// held behind a run's record used to be issued when that run ended in error. The command that asked for a
// held restart left the menu, and the settle that issued it came down with it, so an error settle issues
// nothing - the record still closes, and nothing else follows it.
func TestARunEndingInErrorIssuesNoHeldRestart(t *testing.T) {
	door := &countedDoor{}
	b := errorEndBridge(t, &stubAgent{})
	b.SetRestartDoor(door)
	conv := chatRef(42)
	b.runs.OpenRun(conv, "session-ref-1")

	outcome, err := b.drainState().RequestRestart(context.Background(), conv, contract.StopCause("the reader asked for it"))
	if err != nil || outcome != manager.RestartHeld {
		t.Fatalf("a restart over a run in flight was not held: outcome=%v err=%v", outcome, err)
	}

	b.handleStreamEvent(context.Background(), contract.Event{
		Kind:         contract.RunError,
		Conversation: conv,
		Text:         "Request was aborted",
	})

	if door.calls != 0 {
		t.Fatalf("an error settle issued a held restart the interface no longer asks for: %d door calls", door.calls)
	}
	if b.runs.HasOpenRun(conv) {
		t.Fatalf("a run that reported its end as an error left its record open: %+v", b.runs.OpenRuns())
	}
}

// TestAStopTheAgentDidNotAcknowledgeKeepsTheRunRecordOpen holds the boundary of the fix above. An
// unacknowledged cut is the one stop outcome that does not mean the run ended: the bridge asked, and it
// heard nothing back. The record stays open, because the run may still be going, and it is the drain of
// row 12.5 - not a hopeful CloseRun - that eventually lets go of it and says so to the chat.
func TestAStopTheAgentDidNotAcknowledgeKeepsTheRunRecordOpen(t *testing.T) {
	h := &stubAgent{cutOutcome: contract.RunStopUnacknowledged}
	b := errorEndBridge(t, h)
	conv := chatRef(42)
	b.runs.OpenRun(conv, "session-ref-1")

	dispatchChat(b, "/stop")

	if len(h.abortedChats) != 1 || h.abortedChats[0] != 42 {
		t.Fatalf("the stop never reached the centre's cut: %v", h.abortedChats)
	}
	if !b.runs.HasOpenRun(conv) {
		t.Fatalf("a cut the agent did not acknowledge closed the record, which claims an ending the bridge "+
			"never heard about: %+v", b.runs.OpenRuns())
	}
}
