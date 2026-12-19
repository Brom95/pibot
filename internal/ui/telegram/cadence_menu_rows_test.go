package telegram

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/manager"
)

// Row 2.1 of the-chat-chooses-15-or-30-second-delivery-windows: the reader chose a third row in the
// delivery submenu on 2026-12-03 (his tap: «the third option in the delivery menu»), so the control that already
// offers each block and 30-second windows must offer 15-second windows too, and it must mark the one the
// chat holds. The submenu's rows come from the same list the delivery path reads (manager.Cadences), so
// a window added in the centre appears here rather than being remembered twice.

// TestCadenceMenuListsEveryCadenceTheCentreOffers walks the drawn submenu against the cadences the
// centre offers: one control per cadence, in the centre's order, the held one marked, and the way back
// still its own row.
func TestCadenceMenuListsEveryCadenceTheCentreOffers(t *testing.T) {
	b, ft, _, ctx := newMenuCadenceBot(t, manager.CadenceWindows15)

	if err := b.SendCadenceMenu(ctx, 42, nil); err != nil {
		t.Fatalf("SendCadenceMenu: %v", err)
	}
	rows := menuRows(ft)

	for _, cadence := range manager.Cadences() {
		btn, ok := menuButtonByCallback(rows, CadenceSetActionCallback(string(cadence)))
		if !ok {
			t.Fatalf("the submenu offers no row for the cadence the centre lists, %q: %v", cadence, rows)
		}
		text, _ := btn["text"].(string)
		want := manager.CadenceWindows15 == cadence
		if !strings.HasPrefix(text, ControlMark(want)) {
			t.Errorf("the row for %q reads %q; the mark sits on the cadence this chat holds", cadence, text)
		}
	}

	// Three cadences plus the way back, one control to a row - inside the menu budget this package keeps.
	if len(rows) != len(manager.Cadences())+1 {
		t.Fatalf("the delivery submenu drew %d rows for %d cadences plus the way back: %v", len(rows), len(manager.Cadences()), rows)
	}
}

// TestCadenceMenuRungNamesTheWindowItsCadenceGathers reads the plain text a reader who cannot see the
// buttons is shown: every cadence the centre lists, named with the length that cadence gathers with, and
// the held one marked.
func TestCadenceMenuRungNamesTheWindowItsCadenceGathers(t *testing.T) {
	rung := strings.Split(CadenceMenu(CadenceWindows15), "\n")
	if len(rung) != len(manager.Cadences())+1 {
		t.Fatalf("the submenu's own text carries %d lines for %d cadences plus its header: %q", len(rung), len(manager.Cadences()), rung)
	}
	for _, cadence := range manager.Cadences() {
		window, gathers := cadence.Window()
		if !gathers {
			continue
		}
		if !strings.Contains(strings.Join(rung, "\n"), secondsInWords(window)) {
			t.Errorf("the submenu never names the %s window the cadence %q gathers: %q", window, cadence, rung)
		}
	}
}

func secondsInWords(window time.Duration) string {
	return strconv.Itoa(int(window / time.Second))
}
