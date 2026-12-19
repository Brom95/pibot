package telegram

import (
	"strings"
	"testing"
)

// The reader named the start screen's three debts on 2026-12-09: «from the /start menu the
// stop and reboot items must be hidden into a management submenu; the hint text of the start menu is better replaced
// with information about the current project; the Last working session button is to be removed». These tests are the row-1
// proof of that: the text names the project, the emergency controls hide in the management submenu,
// and the last-session button is gone while its route stays.

// TestTheStartScreenTextNamesTheCurrentProject owns the text half: the help list leaves the screen
// and the project the chat is bound to stands in its place, or none is stated.
func TestTheStartScreenTextNamesTheCurrentProject(t *testing.T) {
	text := startMenuText("/srv/projects/pibot")
	if !strings.Contains(text, "pibot (/srv/projects/pibot)") {
		t.Fatalf("the start text does not name the project by its short name beside the full path: %q", text)
	}
	if strings.Contains(text, "# Help") || strings.Contains(text, "/logs") {
		t.Fatalf("the command help list still stands on the start screen: %q", text)
	}
	none := startMenuText("")
	if !strings.Contains(none, "none") {
		t.Fatalf("a chat bound to no project is not told none: %q", none)
	}
	if strings.Contains(none, "/srv") || strings.Contains(none, "/tmp") {
		t.Fatalf("a project is invented for a chat bound to none: %q", none)
	}
}

// TestTheStartScreenHidesTheEmergencyControlsAndTheLastSessionButton owns the rows half: the start
// screen carries the Management control and neither emergency control nor the last-session button,
// while the management submenu carries the two emergency controls and the way back.
func TestTheStartScreenHidesTheEmergencyControlsAndTheLastSessionButton(t *testing.T) {
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp/some-project"}, tg: &fakeTransport{}}
	rows := b.StartScreenRows(42)
	if len(rows) > MaxRows {
		t.Fatalf("the start screen grew past the row ceiling: %d rows, ceiling %d", len(rows), MaxRows)
	}
	management := 0
	for _, row := range rows {
		if len(row) != 1 {
			t.Fatalf("a start screen row carries %d controls; a menu row carries one", len(row))
		}
		switch row[0].CallbackData {
		case StopActionCallback(), RebootActionCallback():
			t.Fatalf("the start screen still carries an emergency control: %q", row[0].Text)
		case LastActionCallback():
			t.Fatalf("the start screen still carries the Last working session button")
		case ForwardCallback(ScreenManagement, ""):
			management++
			if row[0].Text != Sentence(MenuManagement) {
				t.Fatalf("the management control reads %q, want the management sentence", row[0].Text)
			}
		}
	}
	if management != 1 {
		t.Fatalf("the start screen carries %d management controls, want exactly one", management)
	}

	// The submenu carries the update control, the two doors and the way back, one control per row.
	sub := b.managementMenuRows()
	if len(sub) > MaxRows {
		t.Fatalf("the management submenu grew past the row ceiling: %d rows, ceiling %d", len(sub), MaxRows)
	}
	want := []string{UpdateActionCallback(), StopActionCallback(), RebootActionCallback(), BackCallback(ScreenManagement)}
	for i, row := range sub {
		if len(row) != 1 {
			t.Fatalf("management submenu row %d carries %d controls; a menu row carries one", i, len(row))
		}
		if row[0].CallbackData != want[i] {
			t.Fatalf("management submenu row %d answers with %q, want %q", i, row[0].CallbackData, want[i])
		}
	}
}
