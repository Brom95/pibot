package telegram

import (
	"context"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/telegram"
)

// The harness choice in the settings menu (row 3.2 of pibot-selects-its-agent-harness): the settings menu
// offers the harnesses this machine has, the one the daemon is set to start is marked, a tap is written
// back through the settings store, and a name the machine does not have is refused rather than written.

// newHarnessMenuBot builds a bridge whose settings carry a harness selection and the harnesses the
// machine has, with the recording store that says what a tap was asked to remember.
func newHarnessMenuBot(t *testing.T, current string, installed []string) (*Bot, *fakeTransport, *recordingSettingsStore, context.Context) {
	t.Helper()
	ft := &fakeTransport{}
	h := &stubAgent{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp", Harness: current, Harnesses: installed}, tg: ft}
	wireAllPorts(b, h)
	store := &recordingSettingsStore{}
	b.store = store
	return b, ft, store, context.Background()
}

func harnessCallback(id int64, harness string) *telegram.TelegramCallbackQuery {
	return &telegram.TelegramCallbackQuery{
		ID:   "harness-tap",
		Data: HarnessSetActionCallback(harness),
		Message: &telegram.TelegramMessage{
			ID:   id,
			Chat: telegram.TelegramChat{ID: 42},
		},
	}
}

// TestTheSettingsMenuOffersTheHarnessControl is the row the reader asked for: the choice lives beside the
// statusline and the delivery control, in the settings menu, not in a file he has to open.
func TestTheSettingsMenuOffersTheHarnessControl(t *testing.T) {
	b, ft, _, ctx := newHarnessMenuBot(t, "pi", []string{"pi", "omp"})

	if err := b.SendDetailMenu(ctx, 42, nil); err != nil {
		t.Fatalf("SendDetailMenu: %v", err)
	}
	btn, ok := menuButtonByCallback(menuRows(ft), HarnessActionCallback())
	if !ok {
		t.Fatalf("the settings menu offers no harness control: %v", menuRows(ft))
	}
	if text, _ := btn["text"].(string); text != Sentence(HarnessSubmenu) {
		t.Errorf("the harness control reads %q, want the table's %q", text, Sentence(HarnessSubmenu))
	}
}

// TestTheHarnessSubmenuListsOnlyTheHarnessesTheMachineHas walks the drawn submenu against the harnesses
// the machine has: one control per harness, the one the daemon is set to start marked, and the way back.
func TestTheHarnessSubmenuListsOnlyTheHarnessesTheMachineHas(t *testing.T) {
	b, ft, _, ctx := newHarnessMenuBot(t, "pi", []string{"pi", "omp"})

	if err := b.SendHarnessMenu(ctx, 42, nil); err != nil {
		t.Fatalf("SendHarnessMenu: %v", err)
	}
	rows := menuRows(ft)
	for _, h := range []string{"pi", "omp"} {
		btn, ok := menuButtonByCallback(rows, HarnessSetActionCallback(h))
		if !ok {
			t.Fatalf("the harness submenu offers no row for the harness %q: %v", h, rows)
		}
		text, _ := btn["text"].(string)
		want := h == "pi"
		if !strings.HasPrefix(text, ControlMark(want)) {
			t.Errorf("the row for %q reads %q; the mark sits on the harness the daemon is set to start", h, text)
		}
	}
	// Two harnesses plus the way back, one control to a row.
	if len(rows) != 3 {
		t.Fatalf("the harness submenu drew %d rows for 2 harnesses plus the way back: %v", len(rows), rows)
	}
}

// TestTheHarnessSubmenuNamesTheHarnessesTheMachineHas reads the plain text a reader who cannot see the
// buttons is shown: the header, every harness the machine has, and the note that a restart applies it.
func TestTheHarnessSubmenuNamesTheHarnessesTheMachineHas(t *testing.T) {
	rung := HarnessMenu("pi", []string{"pi", "omp"})
	if !strings.Contains(rung, Sentence(HarnessMenuHeader)) {
		t.Errorf("the submenu text never names its header: %q", rung)
	}
	if !strings.Contains(rung, Sentence(HarnessRestartNote)) {
		t.Errorf("the submenu text never says a restart applies the selection: %q", rung)
	}
	if !strings.Contains(rung, ControlMark(true)+" pi") {
		t.Errorf("the submenu text never marks the harness the daemon is set to start: %q", rung)
	}
	if !strings.Contains(rung, "omp") {
		t.Errorf("the submenu text never names the harness omp: %q", rung)
	}
}

// TestTheHarnessTapIsWrittenToTheSettings holds the boundary row 3.1 drew: the bridge learns the harness
// from a tap, and the write is asked for from the side that owns the settings file.
func TestTheHarnessTapIsWrittenToTheSettings(t *testing.T) {
	b, _, store, ctx := newHarnessMenuBot(t, "pi", []string{"pi", "omp"})

	if err := b.HandleNavCallback(ctx, harnessCallback(601, "omp")); err != nil {
		t.Fatalf("HandleNavCallback: %v", err)
	}
	if len(store.harnessesKept) != 1 || store.harnessesKept[0] != "omp" {
		t.Fatalf("the tap was not written to the settings: kept %v", store.harnessesKept)
	}
	if b.cfg.Harness != "omp" {
		t.Fatalf("the bridge's own selection did not move to the tapped harness: %q", b.cfg.Harness)
	}
}

// TestTheHarnessTapRefusesAHarnessTheMachineDoesNotHave: a name outside the list the submenu was drawn
// from is refused rather than written, the way a value naming no cadence is.
func TestTheHarnessTapRefusesAHarnessTheMachineDoesNotHave(t *testing.T) {
	b, _, store, ctx := newHarnessMenuBot(t, "pi", []string{"pi"})

	if err := b.HandleNavCallback(ctx, harnessCallback(602, "claude-code")); err != nil {
		t.Fatalf("HandleNavCallback: %v", err)
	}
	if len(store.harnessesKept) != 0 {
		t.Fatalf("a harness the machine does not have was written to the settings: %v", store.harnessesKept)
	}
	if b.cfg.Harness != "pi" {
		t.Fatalf("a refused tap moved the bridge's selection: %q", b.cfg.Harness)
	}
}
