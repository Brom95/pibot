package app

import (
	"strconv"
	"testing"
	"time"

	"github.com/brom/pibot/internal/manager"
	"github.com/brom/pibot/internal/pi"
)

// Row 12.5 of `emergency-stop-for-runs` put a bound the drain had never named onto its own clock: the
// give-up now sits behind the grace, the bound the request to end a turn runs inside, and the delivery
// that ended turn was promised. Two of those numbers live in different packages, and nothing in the
// compile graph joins them - which is exactly how the pair drifted apart before, when the drain waited on
// a stop job of 300 s around a window of 240 s it did not own (tasks.md 6.9). These two tests are the
// join: the number a drain counts with, and the number a deployment can afford to wait by.

// TestTheDrainsCutBoundIsTheWaitTheCutItselfUses keeps the drain's give-up arithmetic and the layer that
// performs the cut on one number. A drain that gives up on a run before the cut's own bound is spent is
// racing a mechanism it started itself, so the two numbers may not be allowed to become two opinions.
func TestTheDrainsCutBoundIsTheWaitTheCutItselfUses(t *testing.T) {
	if manager.DefaultDrainCut != time.Duration(pi.DefaultCutWait) {
		t.Fatalf("the drain counts %v of cut before it calls a run uncuttable, while the layer that performs the cut waits %v for the agent's end of work: one of the two is describing the other wrongly",
			manager.DefaultDrainCut, time.Duration(pi.DefaultCutWait))
	}
}

// TestTheInstallerExportsAWindowThatHoldsTheGiveUpPoint is the pair row 12.5 leaves behind, read from the
// one file that writes both numbers. The window is no longer patience for a run that will not end - the
// give-up ends that wait - so what it has to afford is the give-up point plus the delivery an answer in
// the water was promised. An exported window that cannot hold that is a unit whose drain would give up
// on a run only as its own window closed, which is the standing still the row removed.
func TestTheInstallerExportsAWindowThatHoldsTheGiveUpPoint(t *testing.T) {
	lines := installerSource(t)

	windowSec, err := strconv.Atoi(declaredValue(t, lines, "DRAIN_WINDOW_SECONDS"))
	if err != nil {
		t.Fatalf("DRAIN_WINDOW_SECONDS is not a number of seconds: %q", windowSec)
	}
	window := time.Duration(windowSec) * time.Second

	// The centre's own numbers, read as declared rather than resolved: a window the deployment leaves
	// half-filled resolves to exactly these three, so the give-up point they imply is what any unit has to
	// afford.
	giveUp := manager.DefaultDrainGrace + manager.DefaultDrainCut + manager.DefaultDrainDelivery
	if window <= giveUp {
		t.Fatalf("the exported window %v cannot hold the give-up point %v: a run that ignores its cut would be given up on only as the window closed", window, giveUp)
	}
	if room := window - giveUp; room < manager.DefaultDrainDelivery {
		t.Fatalf("the window leaves %v past the give-up point for an answer whose delivery is in the water, less than the %v that delivery is promised", room, manager.DefaultDrainDelivery)
	}

	t.Logf("window %v, stop deadline %v: give-up at %v, then %v for an answer in the water",
		window, window+time.Duration(mustAtoi(t, declaredValue(t, lines, "DRAIN_STOP_MARGIN_SECONDS")))*time.Second, giveUp, window-giveUp)
}

// mustAtoi reads the one declared number this test logs alongside the window, and refuses a value that is
// not a number rather than skipping the log line.
func mustAtoi(t *testing.T, raw string) int {
	t.Helper()
	n, err := strconv.Atoi(raw)
	if err != nil {
		t.Fatalf("the installer declares %q, which is not a number of seconds", raw)
	}
	return n
}
