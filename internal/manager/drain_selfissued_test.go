package manager

import (
	"context"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

// TestARestartTheBridgeAlreadyIssuedDoesNotWaitForItsOwnAnnouncement is 6.9's red, written against
// what the live journal actually recorded (2026-11-02, chat 123456789):
//
//	07:40:30  raw update id=988561749 kind=message chatID=123456789 text="/restart"
//	07:40:30  pibot: restart requested with nothing in flight
//	07:40:30  pibot: restart unit pibot-restart-1793594430 started because the operator asked for it
//	07:40:30  telegram raw response method=sendMessage        the bridge's own answer to that command
//	07:40:31  pibot: shutdown signal received, draining the run in progress
//	07:40:31  pibot: drain requested, the poll loop will stop fetching new updates
//	...       the drain spent its whole window, and the leftover agent child was SIGKILLed at 07:44:55
//
// The door was asked because nothing was unsettled at that instant. The wait the drain then spent was
// on a record that appeared only because the restart had been issued - the delivery of the
// announcement of the restart, or the next thing the bridge opened on its way out. A drain that
// waits for it is waiting for the announcement of itself, and the window is what pays for it.
//
// The rule this test insists on, which is the decision 6.9 asks for: once a restart has been issued
// rather than held, the drain waits for what was unsettled at the moment of issuing and for nothing
// that appeared afterwards. A record that outlives the process is exactly what the durable run record
// and the resume path exist for - the design already has that route, and a drain that manufactures
// its own wait is the one case where the route is never taken.
func TestARestartTheBridgeAlreadyIssuedDoesNotWaitForItsOwnAnnouncement(t *testing.T) {
	window := DrainWindow{Total: 2 * time.Second, Grace: 150 * time.Millisecond}
	f := newDrainFixture(t, window)

	outcome, err := f.drain.RequestRestart(context.Background(), drainTestChat, contract.StopCause("operator restart with nothing in flight"))
	if err != nil {
		t.Fatalf("the request reached a door it should have had: %v", err)
	}
	if outcome != RestartIssued {
		t.Fatalf("outcome = %v, want RestartIssued: nothing was unsettled, so the door was the answer", outcome)
	}
	if got := f.door.calls(); got != 1 {
		t.Fatalf("door calls = %d, want 1", got)
	}

	// The journal's order, kept: the announcement goes out, and while that delivery is open the
	// shutdown signal arrives. Nothing else was ever unsettled in this test.
	f.windows.Set(drainTestChat, true)

	started := time.Now()
	if err := f.drain.Finish(context.Background()); err != nil {
		t.Fatalf("drain returned an error: %v", err)
	}
	spent := time.Since(started)
	if spent >= window.Total {
		t.Fatalf("the drain spent %v on a record that appeared after the restart was already issued, want no wait at all for a restart the centre itself issued (window %v)", spent, window.Total)
	}
	if got := f.driver.cutCount(); got != 0 {
		t.Fatalf("the agent was asked to end %d turn(s) for a run that never existed before the restart was issued", got)
	}
}
