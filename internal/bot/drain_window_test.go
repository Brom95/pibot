package bot

import (
	"testing"
	"time"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/manager"
)

// The window a drain spends is decided by the composition root and handed to this bridge
// (Bot.SetDrainWindow): the bridge may not decide for itself how long the process it is part of waits,
// and it may not swap the window out from under a drain that is already protecting a delivery.

// The window the owner gave is the window the drain spends - not the bridge's own preference, and not a
// number repeated in two layers.
func TestTheDrainSpendsTheWindowItsOwnerGaveIt(t *testing.T) {
	b := &Bot{cfg: &config.Config{WorkingDir: t.TempDir()}, tg: &fakeTransport{}}
	b.runs = newRunLedger(t.TempDir() + "/pibot-runs.json")

	b.SetDrainWindow(manager.DrainWindow{Total: 41 * time.Second, Grace: 7 * time.Second})

	window := b.drainState().Window()
	if window.Total != 41*time.Second || window.Grace != 7*time.Second {
		t.Fatalf("the drain was built over %v instead of the window the root handed over (41s total, 7s grace)", window)
	}
}

// An owner that asked for nothing gets the centre's own default rather than the bridge's, and the
// numbers are positive: a drain with no window is a drain that never ends.
func TestADrainNobodyGaveAWindowStillHasOne(t *testing.T) {
	b := &Bot{cfg: &config.Config{WorkingDir: t.TempDir()}, tg: &fakeTransport{}}
	b.runs = newRunLedger(t.TempDir() + "/pibot-runs.json")

	window := b.drainState().Window()
	if window.Total <= 0 || window.Grace <= 0 {
		t.Fatalf("a bridge nobody gave a window to resolved to %v", window)
	}
	if window.Grace >= window.Total {
		t.Fatalf("the grace phase is not a phase of the window: grace=%v total=%v", window.Grace, window.Total)
	}
}

// A window offered after a drain exists does not replace that drain. Numbers are not the only thing a
// drain carries: what it was asked to protect is booked on it.
func TestAWindowOfferedToADrainThatExistsIsNotObeyed(t *testing.T) {
	b := &Bot{cfg: &config.Config{WorkingDir: t.TempDir()}, tg: &fakeTransport{}}
	b.runs = newRunLedger(t.TempDir() + "/pibot-runs.json")

	b.SetDrainWindow(manager.DrainWindow{Total: 41 * time.Second, Grace: 7 * time.Second})
	original := b.drainState()
	b.SetDrainWindow(manager.DrainWindow{Total: 3 * time.Second, Grace: time.Second})

	if b.drainState() != original {
		t.Fatalf("a drain was replaced by a later window: the drain in place is over %v", b.drainState().Window())
	}
	if window := b.drainState().Window(); window.Total != 41*time.Second {
		t.Fatalf("the drain in place moved to %v after a later window was offered", window)
	}
}
