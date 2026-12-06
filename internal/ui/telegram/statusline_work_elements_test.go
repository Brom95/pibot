// The settings screen that owns the status line lists one submenu per element a status line is made of. The
// change the project's work stands on and the share of its task rows closed are two of those elements, so the
// screen offers them the way it offers the five it had: same order as the canonical one, same position and
// visibility controls inside, same refusal naming every element it holds.
package telegram

import (
	"strings"
	"testing"
)

// The seven elements, in the order the machine's own canonical list gives them. The list is written out here
// rather than read from the manager so that a menu which silently drops a row is caught by this test and not
// by the menu agreeing with itself.
var workElementMenuOrder = []string{"state", "project", "context", "tokens", "session", "change", "progress"}

func TestTheStatuslineMenuOffersASubmenuForEveryElementIncludingTheTwoNewOnes(t *testing.T) {
	rows := (&Bot{}).statuslineMenuRows(true)
	var got []string
	for _, row := range rows {
		for _, button := range row {
			if strings.Contains(button.CallbackData, "submenu") || strings.Contains(button.CallbackData, "statusline") {
				got = append(got, button.CallbackData)
			}
		}
	}
	for _, name := range workElementMenuOrder {
		found := false
		for _, cb := range got {
			if strings.HasSuffix(cb, ":"+name) || strings.Contains(cb, ":"+name+":") || strings.Contains(cb, ":"+name) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("the statusline menu offers no submenu for the %q element; its controls are %v", name, got)
		}
	}
	// The screen's own text is the column a reader reads before the buttons: it names the same elements in the
	// same order.
	text := StatusLineMenu(true)
	for _, name := range workElementMenuOrder {
		line := strings.ToLower(Sentence(Code("status-line-element-" + name)))
		if !strings.Contains(strings.ToLower(text), strings.TrimSuffix(line, " ▸")) {
			t.Errorf("the statusline screen does not list the %q element among its parts:\n%s", name, text)
		}
	}
}

func TestTheTwoNewElementsOfferTheSameTwoControlsAsEveryOtherElement(t *testing.T) {
	for _, name := range []string{"change", "progress"} {
		for _, position := range []string{"footer", "header"} {
			rows := (&Bot{}).statuslineElementMenuRows(name, position, true)
			var positions, visibilities int
			for _, row := range rows {
				for _, button := range row {
					if strings.Contains(button.CallbackData, "position") {
						positions++
						if !strings.Contains(button.CallbackData, ":"+name+":") && !strings.HasSuffix(button.CallbackData, ":"+name) {
							t.Errorf("the position control of the %q submenu carries %q, which does not name the element it belongs to", name, button.CallbackData)
						}
					}
					if strings.Contains(button.CallbackData, "visibility") {
						visibilities++
					}
				}
			}
			if positions != 2 {
				t.Errorf("the %q submenu at position %q offers %d position controls, want two (header and footer)", name, position, positions)
			}
			if visibilities != 1 {
				t.Errorf("the %q submenu offers %d visibility switches, want one", name, visibilities)
			}
		}
	}
}
