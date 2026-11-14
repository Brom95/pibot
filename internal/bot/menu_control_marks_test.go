package bot

import (
	"context"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/manager"
	telegram "github.com/brom/pibot/internal/telegram"
	tui "github.com/brom/pibot/internal/ui/telegram"
)

// This file pins the marks a menu control carries (change every-menu-redrawn-in-its-message, rows 1.2-1.4):
// a switch says which state it is in by the box on its label rather than by the words for on and off, a group
// of choices marks the one the chat holds, the words a screen says about a state agree with the marks on its
// controls, and a control that wears a state changes that state when it is pressed.

// settingsHarness answers the statusline settings with state a test can move. The ordinary stub keeps what it
// was told and answers from a table, which is enough for a screen that is only shown; row 1.4 and the position
// row need the writes to land somewhere the test can read back.
type settingsHarness struct {
	*stubAgent
	enabled    bool
	positions  map[string]string
	visible    map[string]bool
	setEnabled []bool
	setPos     []string
	setVisible []bool
}

func (h *settingsHarness) StatusLineEnabled(chatID int64) bool { return h.enabled }

func (h *settingsHarness) SetStatusLineEnabled(chatID int64, enabled bool) error {
	h.enabled = enabled
	h.setEnabled = append(h.setEnabled, enabled)
	return nil
}

func (h *settingsHarness) StatusLinePosition(chatID int64, element string) string {
	if pos, ok := h.positions[element]; ok {
		return pos
	}
	return "footer"
}

func (h *settingsHarness) SetStatusLinePosition(chatID int64, element string, position string) error {
	if h.positions == nil {
		h.positions = map[string]string{}
	}
	h.positions[element] = position
	h.setPos = append(h.setPos, position)
	return nil
}

func (h *settingsHarness) StatusLineVisibility(chatID int64, element string) bool {
	if v, ok := h.visible[element]; ok {
		return v
	}
	return true
}

func (h *settingsHarness) SetStatusLineVisibility(chatID int64, element string, visible bool) error {
	if h.visible == nil {
		h.visible = map[string]bool{}
	}
	h.visible[element] = visible
	h.setVisible = append(h.setVisible, visible)
	return nil
}

// newSettingsBot wires a bridge with the movable settings harness and a transport the test reads.
func newSettingsBot(h *settingsHarness) (*Bot, *fakeTransport, context.Context) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, h)
	return b, ft, context.Background()
}

// controlText reads the label of the control the test asked about, by the callback it carries.
func controlText(t *testing.T, ft *fakeTransport, callback string) string {
	t.Helper()
	btn, ok := menuButtonByCallback(menuRows(ft), callback)
	if !ok {
		t.Fatalf("no control carries the callback %q: %v", callback, menuRows(ft))
	}
	text, _ := btn["text"].(string)
	return text
}

// lastMenuText reads the body the last menu-carrying send put in the chat.
// lastMenuText answers the body of the screen the bridge last put in the chat. A menu screen reaches the chat as
// a rich message (every-menu-redrawn-in-its-message, decision 3), and the plain shape is the second rung of the
// redraw ladder rather than the door a screen normally goes out by, so both are read here: what matters to this
// test is the words the reader is given, whichever shape carried them.
func lastMenuText(ft *fakeTransport) string {
	ft.mu.Lock()
	defer ft.mu.Unlock()
	if len(ft.finalizes) > 0 {
		return richMessageText(ft.finalizes[len(ft.finalizes)-1].rm)
	}
	if len(ft.plainSends) == 0 {
		return ""
	}
	return ft.plainSends[len(ft.plainSends)-1].text
}

// assertNoStateWordsInLabels keeps a control from stating its state in words: no "label: on" line, no state
// word hanging off the end of a label.
func assertNoStateWordsInLabels(t *testing.T, screen string, labels ...string) {
	t.Helper()
	for _, text := range labels {
		if strings.Contains(text, ":") {
			t.Fatalf("on %s a control states its state in words rather than as a mark: %q", screen, text)
		}
		if strings.HasSuffix(text, " "+tui.Sentence(tui.ToggleOn)) || strings.HasSuffix(text, " "+tui.Sentence(tui.ToggleOff)) {
			t.Fatalf("on %s a control still carries the words for on or off: %q", screen, text)
		}
	}
}

// TestASwitchControlCarriesItsStateAsAMarkAndNotAsWords: the reader sees the state of a switch on the control
// he is about to press, not under it in a sentence he has to match controls against.
func TestASwitchControlCarriesItsStateAsAMarkAndNotAsWords(t *testing.T) {
	h := &settingsHarness{stubAgent: &stubAgent{}, enabled: false, positions: map[string]string{"state": "footer"}}
	b, ft, ctx := newSettingsBot(h)

	if err := b.SendStatuslineMenu(ctx, 42, nil); err != nil {
		t.Fatalf("SendStatuslineMenu: %v", err)
	}
	enabledLabel := controlText(t, ft, tui.StatuslineEnabledActionCallback())
	if want := tui.MarkedControl(tui.Sentence(tui.StatusLineEnabled), false); enabledLabel != want {
		t.Fatalf("a switch the chat does not hold reads %q, want the mark and the switch's own word %q", enabledLabel, want)
	}
	assertNoStateWordsInLabels(t, "the statusline submenu", enabledLabel)

	// The element submenu carries a visibility switch too: the element is visible by default, so its control
	// wears the filled box.
	if err := b.SendStatuslineElementMenu(ctx, 42, "state", nil); err != nil {
		t.Fatalf("SendStatuslineElementMenu: %v", err)
	}
	visibilityLabel := controlText(t, ft, tui.StatuslineVisibilityActionCallback("state", "off"))
	if want := tui.MarkedControl(tui.Sentence(tui.StatusLineVisibility), true); visibilityLabel != want {
		t.Fatalf("a switch the chat holds reads %q, want %q", visibilityLabel, want)
	}
	assertNoStateWordsInLabels(t, "the element submenu", visibilityLabel)
}

// TestAChoiceGroupMarksTheHeldChoiceAndLeavesTheOthers: a screen that offers several values for one setting -
// a delivery cadence, a detail level, the position of a statusline element - marks exactly one of them.
func TestAChoiceGroupMarksTheHeldChoiceAndLeavesTheOthers(t *testing.T) {
	h := &settingsHarness{stubAgent: &stubAgent{}, positions: map[string]string{"state": "footer"}}
	b, ft, ctx := newSettingsBot(h)
	b.cadence = &mutableCadence{mode: manager.CadenceWindows}

	if err := b.SendCadenceMenu(ctx, 42, nil); err != nil {
		t.Fatalf("SendCadenceMenu: %v", err)
	}
	held := tui.MarkedControl(tui.Sentence(tui.CadenceWindows), true)
	left := tui.MarkedControl(tui.Sentence(tui.CadenceEachBlock), false)
	if got := controlText(t, ft, tui.CadenceSetActionCallback(string(manager.CadenceWindows))); got != held {
		t.Fatalf("the cadence the chat holds reads %q, want %q", got, held)
	}
	if got := controlText(t, ft, tui.CadenceSetActionCallback(string(manager.CadenceEachBlock))); got != left {
		t.Fatalf("the cadence the chat does not hold reads %q, want %q", got, left)
	}

	// A detail level: three values, one of them held. The chat holds no level yet, which is off.
	if err := b.SendDetailLevelMenu(ctx, 42, detailStreamThinking, nil); err != nil {
		t.Fatalf("SendDetailLevelMenu: %v", err)
	}
	marked := 0
	for _, level := range []manager.DetailLevel{manager.DetailOff, manager.DetailSummary, manager.DetailFull} {
		got := controlText(t, ft, tui.DetailLevelCallback(detailStreamThinking, string(level)))
		want := tui.MarkedControl(tui.Sentence(detailLevelCode(level)), level == manager.DetailOff)
		if got != want {
			t.Fatalf("the detail level %q reads %q, want %q", level, got, want)
		}
		if strings.HasPrefix(got, tui.ControlMark(true)) {
			marked++
		}
	}
	if marked != 1 {
		t.Fatalf("the detail-level group marks %d of its three controls, want exactly the one the chat holds", marked)
	}

	// The position of a statusline element: two values, one held, each control naming the value a press puts
	// the element into.
	if err := b.SendStatuslineElementMenu(ctx, 42, "state", nil); err != nil {
		t.Fatalf("SendStatuslineElementMenu: %v", err)
	}
	for _, position := range []string{"header", "footer"} {
		got := controlText(t, ft, tui.StatuslinePositionActionCallback("state", position))
		word := tui.Sentence(tui.PositionButtonFooter)
		if position == "header" {
			word = tui.Sentence(tui.PositionButtonHeader)
		}
		want := tui.MarkedControl(word, position == "footer")
		if got != want {
			t.Fatalf("the position control %q reads %q, want %q", position, got, want)
		}
	}
}

// TestAScreenNamesInWordsTheStateItsControlsCarryAsMarks keeps the two representations of one fact - the body
// line and the mark on the control - from drifting apart.
func TestAScreenNamesInWordsTheStateItsControlsCarryAsMarks(t *testing.T) {
	for _, enabled := range []bool{true, false} {
		h := &settingsHarness{stubAgent: &stubAgent{}, enabled: enabled, positions: map[string]string{"state": "footer"}}
		b, ft, ctx := newSettingsBot(h)
		if err := b.SendStatuslineMenu(ctx, 42, nil); err != nil {
			t.Fatalf("SendStatuslineMenu: %v", err)
		}
		body := lastMenuText(ft)
		stateWord := tui.ToggleState(enabled)
		if !strings.Contains(body, stateWord) {
			t.Fatalf("the statusline menu's body does not name the state %q the controls carry: %q", stateWord, body)
		}
		label := controlText(t, ft, tui.StatuslineEnabledActionCallback())
		if !strings.HasPrefix(label, tui.ControlMark(enabled)) {
			t.Fatalf("the body says %q while the control's mark says otherwise: %q", stateWord, label)
		}
	}

	// The delivery submenu: its body names the cadence the chat holds, and the same cadence wears the mark.
	h := &settingsHarness{stubAgent: &stubAgent{}}
	b, ft, ctx := newSettingsBot(h)
	b.cadence = &mutableCadence{mode: manager.CadenceEachBlock}
	if err := b.SendCadenceMenu(ctx, 42, nil); err != nil {
		t.Fatalf("SendCadenceMenu: %v", err)
	}
	body := lastMenuText(ft)
	heldWord := tui.Sentence(tui.CadenceEachBlock)
	if !strings.Contains(body, heldWord) {
		t.Fatalf("the delivery submenu's body does not name the cadence it holds: %q", body)
	}
	if got := controlText(t, ft, tui.CadenceSetActionCallback(string(manager.CadenceEachBlock))); !strings.HasPrefix(got, tui.ControlMark(true)) {
		t.Fatalf("the body names %q while its control carries a different mark: %q", heldWord, got)
	}
}

// TestTheStatuslineSwitchChangesTheStateItsLabelShows is the row the mark exposes rather than invents: a
// control that wears a state has to change that state when it is pressed. The enabled control carried the
// submenu's own callback, so a press re-opened the submenu and the state stayed where it was.
func TestTheStatuslineSwitchChangesTheStateItsLabelShows(t *testing.T) {
	h := &settingsHarness{stubAgent: &stubAgent{}, enabled: false, positions: map[string]string{"state": "footer"}}
	b, ft, ctx := newSettingsBot(h)

	cb := &telegram.TelegramCallbackQuery{
		ID:   "statusline-switch-1",
		Data: tui.StatuslineEnabledActionCallback(),
		Message: &telegram.TelegramMessage{
			ID:   701,
			Chat: telegram.TelegramChat{ID: 42},
		},
	}
	if err := b.HandleNavCallback(ctx, cb); err != nil {
		t.Fatalf("the switch press was not handled: %v", err)
	}
	if len(h.setEnabled) != 1 || h.setEnabled[0] != true {
		t.Fatalf("pressing the statusline switch stored %v, want one write of the state it does not hold", h.setEnabled)
	}
	if !h.enabled {
		t.Fatal("after the press the chat still holds the state it held before it")
	}
	label := controlText(t, ft, tui.StatuslineEnabledActionCallback())
	if want := tui.MarkedControl(tui.Sentence(tui.StatusLineEnabled), true); label != want {
		t.Fatalf("after the press the switch reads %q, want the mark moved: %q", label, want)
	}
}

// TestAPressNamesThePositionItPutsTheElementInto keeps a choice control from doing anything but choosing: the
// control that names the position the element already holds changes nothing, and the one that names the other
// position moves it.
func TestAPressNamesThePositionItPutsTheElementInto(t *testing.T) {
	h := &settingsHarness{stubAgent: &stubAgent{}, positions: map[string]string{"state": "footer"}}
	b, ft, ctx := newSettingsBot(h)

	if err := b.SendStatuslineElementMenu(ctx, 42, "state", nil); err != nil {
		t.Fatalf("SendStatuslineElementMenu: %v", err)
	}
	cb := &telegram.TelegramCallbackQuery{
		ID:   "statusline-position-1",
		Data: tui.StatuslinePositionActionCallback("state", "header"),
		Message: &telegram.TelegramMessage{
			ID:   702,
			Chat: telegram.TelegramChat{ID: 42},
		},
	}
	if err := b.HandleNavCallback(ctx, cb); err != nil {
		t.Fatalf("the position press was not handled: %v", err)
	}
	if got := h.StatusLinePosition(42, "state"); got != "header" {
		t.Fatalf("the position control naming %q stored %q", "header", got)
	}
	cb.ID = "statusline-position-2"
	cb.Data = tui.StatuslinePositionActionCallback("state", "header")
	if err := b.HandleNavCallback(ctx, cb); err != nil {
		t.Fatalf("the second position press was not handled: %v", err)
	}
	if got := h.StatusLinePosition(42, "state"); got != "header" {
		t.Fatalf("a press of the control naming the held position moved it to %q", got)
	}
	// The visibility switch names the state on the other side of the one its mark shows.
	vis := &telegram.TelegramCallbackQuery{
		ID:   "statusline-visibility-1",
		Data: tui.StatuslineVisibilityActionCallback("state", "off"),
		Message: &telegram.TelegramMessage{
			ID:   703,
			Chat: telegram.TelegramChat{ID: 42},
		},
	}
	if err := b.HandleNavCallback(ctx, vis); err != nil {
		t.Fatalf("the visibility press was not handled: %v", err)
	}
	if len(h.setVisible) != 1 || h.setVisible[0] != false {
		t.Fatalf("the visibility control naming %q stored %v", "off", h.setVisible)
	}
	if got := controlText(t, ft, tui.StatuslineVisibilityActionCallback("state", "on")); got != tui.MarkedControl(tui.Sentence(tui.StatusLineVisibility), false) {
		t.Fatalf("after the press the switch reads %q, want the empty box and the value on names", got)
	}
}

// keep the helpers of this file's package honest about the imports they use.
