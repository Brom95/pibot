package manager

import (
	"testing"
	"time"
)

// Row 1.1 of the-chat-chooses-15-or-30-second-delivery-windows. The reader asked on 2026-12-03 for a
// 15-second window beside the standing 30-second one and chose its shape himself: a third delivery
// cadence in the same control (his tap "the delivery submenu carries a third window"). The centre owns
// the cadence (chatstate.go), so the length of the window a cadence gathers with is the cadence's own
// answer - the bridge that today compares every chat against one constant
// (internal/ui/telegram/bot.go:855) asks that question instead of keeping a figure of its own.

// TestCadenceWindowLengthsComeFromTheCadence: every cadence the menu lists answers the window it
// gathers with, and the 15-second window is a name the centre parses.
func TestCadenceWindowLengthsComeFromTheCadence(t *testing.T) {
	if _, ok := ParseCadence(string(CadenceWindows15)); !ok {
		t.Fatalf("the centre refuses %q: the 15-second window the reader asked for is no cadence it can hold", CadenceWindows15)
	}

	windows := map[Cadence]time.Duration{}
	gathered := map[Cadence]bool{}
	for _, cadence := range Cadences() {
		window, gathers := cadence.Window()
		windows[cadence] = window
		gathered[cadence] = gathers
	}

	if !gathered[CadenceWindows15] || windows[CadenceWindows15] != 15*time.Second {
		t.Fatalf("the cadence the reader asked for answers %s (gathers=%v), want a 15s window", windows[CadenceWindows15], gathered[CadenceWindows15])
	}
	if !gathered[CadenceWindows] || windows[CadenceWindows] != 30*time.Second {
		t.Fatalf("the standing window reads back as %s (gathers=%v); choosing a shorter window may not move it", windows[CadenceWindows], gathered[CadenceWindows])
	}
	if gathered[CadenceEachBlock] {
		t.Fatalf("the per-block cadence says it gathers a window of %s; its blocks are already messages of their own", windows[CadenceEachBlock])
	}
}

// TestCadenceWindowOfAChatHoldingTheStandingWindow: a chat state written before this change keeps its
// meaning. The stored name of the standing window is untouched, so the same document reads back as the
// cadence its reader chose and as the length that cadence has always had.
func TestCadenceWindowOfAChatHoldingTheStandingWindow(t *testing.T) {
	if got := string(CadenceWindows); got != "windows" {
		t.Fatalf("the stored name of the standing window is %q; a state document written before the 15-second window carries the name %q", got, "windows")
	}
	chat := NewChatState()
	chat.SetCadence(CadenceWindows)
	window, gathers := chat.DeliveryCadence().Window()
	if !gathers || window != 30*time.Second {
		t.Fatalf("a chat holding the standing window answers %s (gathers=%v), want 30s", window, gathers)
	}
	if CadenceDefault != CadenceEachBlock {
		t.Fatalf("the default cadence is %q; a chat that chose nothing still gets each block as its own message", CadenceDefault)
	}
}
