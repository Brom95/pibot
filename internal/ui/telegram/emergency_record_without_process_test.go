package telegram

// Row 2.3 of restart-ends-the-host-and-stop-ends-the-bridge. The measured shape is the reader's emergency
// press of 2026-11-16 16:31:16: `telegram update id=988563170 kind=message chat=123456789 text="/reboot"` -
// the only trace of that press, with no line of any kind after it for the 1 min 20 s until he stopped the
// unit from a console and systemd spent the rest of the stop timeout killing the process. handleRebootCommand
// speaks in every branch it has (restart.go), so a silent press is one that never reached the branch: the
// state that can hold it is a chat ordered by a run record with no process behind it, which is what rows 2.1
// and 2.2 now prevent. What this row pins is the shape the emergency ask must always end in: the record
// given up on and the replacement asked, in the pass that was asked.

import (
	"testing"
)

// TestARebootAgainstARecordWithNoProcessBehindItStillReplacesAndClosesTheRecord presses the emergency
// control over a record the centre holds for a run whose agent is no longer running. The ask is not held
// behind that record and does not stop at announcing itself: the replacement is asked once, and the record
// stops being open, because an open record of a dead run is exactly what left the reader's own message, one
// press earlier, with nothing answering it.
func TestARebootAgainstARecordWithNoProcessBehindItStillReplacesAndClosesTheRecord(t *testing.T) {
	h := &restarterHarness{}
	b := restartBot(t, h)
	b.runs.OpenRun(chatRef(42), "ref-of-a-run-with-no-process")

	dispatchChat(b, "/reboot")

	if h.requests != 1 {
		t.Fatalf("the emergency press over a record with no process behind it asked the restart door %d time(s), want the one replacement that press asked for", h.requests)
	}
	if b.runs.HasOpenRun(chatRef(42)) {
		t.Fatalf("the record of a run with no process behind it is still open after the emergency ask: this is the state that answered the reader's 16:30:59 message with silence and his /reboot with nothing at all")
	}
}
