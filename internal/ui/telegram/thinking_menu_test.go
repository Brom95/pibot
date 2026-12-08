package telegram

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
	"github.com/brom/pibot/internal/telegram"
)

// The reasoning-level choice in the chat (change pibot-selects-its-reasoning-level): /thinking draws the
// levels the conversation's model accepts with the held one marked, a tap puts the conversation on the
// tapped level and redraws the pressed message, a named level that the model does not accept is refused
// with the accepted levels named, and a bridge handed no centre says so.

// fakeThinkingDoor is the seam's reasoning-level answer: the levels this conversation's model accepts,
// the level it is on, and what a tap or a named level asked it to set - mimicking the centre's own check
// that a named level is among the ones the model accepts.
type fakeThinkingDoor struct {
	levels []string
	held   string
	setTo  string
	setErr error
}

func (f *fakeThinkingDoor) ThinkingChoice(_ context.Context, _ contract.ConversationID) (manager.ThinkingChoice, error) {
	levels := make([]agent.ThinkingLevel, 0, len(f.levels))
	for _, l := range f.levels {
		levels = append(levels, agent.ThinkingLevel(l))
	}
	return manager.ThinkingChoice{Levels: levels, Held: agent.ThinkingLevel(f.held)}, nil
}

func (f *fakeThinkingDoor) SetThinkingLevel(_ context.Context, _ contract.ConversationID, level string) error {
	if f.setErr != nil {
		return f.setErr
	}
	for _, l := range f.levels {
		if l == level {
			f.setTo = level
			f.held = level
			return nil
		}
	}
	return fmt.Errorf("the reasoning level %q is not among the levels this model accepts: %v", level, f.levels)
}

func newThinkingBot(t *testing.T, levels []string, held string) (*Bot, *fakeTransport, *fakeThinkingDoor, context.Context) {
	t.Helper()
	ft := &fakeTransport{}
	h := &stubAgent{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, h)
	door := &fakeThinkingDoor{levels: levels, held: held}
	b.thinking = door
	return b, ft, door, context.Background()
}

// TestThinkingMenuDrawsOneControlPerLevel holds the screen the reader asked for: one control per level the
// model accepts, the held one marked, the way back, and one control to a row.
func TestThinkingMenuDrawsOneControlPerLevel(t *testing.T) {
	b, ft, _, ctx := newThinkingBot(t, []string{"off", "low", "medium", "high"}, "medium")

	if err := b.SendThinkingMenu(ctx, 42, nil); err != nil {
		t.Fatalf("SendThinkingMenu: %v", err)
	}
	rows := menuRows(ft)
	for _, l := range []string{"off", "low", "medium", "high"} {
		btn, ok := menuButtonByCallback(rows, ThinkingSetActionCallback(l))
		if !ok {
			t.Fatalf("the screen offers no control for the level %q: %v", l, rows)
		}
		text, _ := btn["text"].(string)
		want := l == "medium"
		if !strings.HasPrefix(text, ControlMark(want)) {
			t.Errorf("the row for %q reads %q; the mark sits on the level the conversation is on", l, text)
		}
	}
	if len(rows) != 5 {
		t.Fatalf("the screen drew %d rows for 4 levels plus the way back: %v", len(rows), rows)
	}
}

// TestThinkingTapAppliesAndRedrawsThePressedMessage holds the tap's two answers: the conversation is put
// on the tapped level, and the message the control was pressed on carries the redraw with the mark moved.
func TestThinkingTapAppliesAndRedrawsThePressedMessage(t *testing.T) {
	b, ft, door, ctx := newThinkingBot(t, []string{"off", "low", "medium", "high"}, "medium")
	cb := &telegram.TelegramCallbackQuery{
		ID:   "thinking-tap",
		Data: ThinkingSetActionCallback("high"),
		Message: &telegram.TelegramMessage{
			ID:   7,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
		},
	}
	if err := b.HandleCallbackQuery(ctx, cb); err != nil {
		t.Fatalf("HandleCallbackQuery: %v", err)
	}
	if door.setTo != "high" {
		t.Fatalf("the conversation was put on %q, want the tapped level", door.setTo)
	}
	rows := menuRows(ft)
	btn, ok := menuButtonByCallback(rows, ThinkingSetActionCallback("high"))
	if !ok {
		t.Fatalf("the redraw offers no control for the level now held: %v", rows)
	}
	if text, _ := btn["text"].(string); !strings.HasPrefix(text, ControlMark(true)) {
		t.Errorf("the redraw marks %q, want the mark on the level now held: %q", "high", text)
	}
}

// TestThinkingNamedLevelRefusalNamesTheAcceptedLevels holds that a level the model does not accept is
// refused with the accepted levels named, and the level is not set.
func TestThinkingNamedLevelRefusalNamesTheAcceptedLevels(t *testing.T) {
	b, ft, door, ctx := newThinkingBot(t, []string{"off", "low", "medium", "high"}, "medium")

	if err := b.handleThinkingCommand(ctx, 42, []string{"bogus"}); err != nil {
		t.Fatalf("handleThinkingCommand: %v", err)
	}
	if door.setTo != "" {
		t.Fatalf("the refused level was set to %q", door.setTo)
	}
	sent := strings.Join(ft.sentTexts, "\n")
	if !strings.Contains(sent, "bogus") || !strings.Contains(sent, "medium") {
		t.Errorf("the refusal reads %q, want the refused level and the accepted ones named", sent)
	}
}

// TestThinkingWithoutACentreIsRefusedOnce holds the bridge's own refusal: no centre was handed to this
// bridge, so the reasoning levels cannot be read or set, and the reader is told that in one message.
func TestThinkingWithoutACentreIsRefusedOnce(t *testing.T) {
	ft := &fakeTransport{}
	h := &stubAgent{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, h)
	b.thinking = nil

	if err := b.handleThinkingCommand(context.Background(), 42, nil); err != nil {
		t.Fatalf("handleThinkingCommand: %v", err)
	}
	sent := strings.Join(ft.sentTexts, "\n")
	if !strings.Contains(sent, "reasoning level") {
		t.Errorf("the refusal reads %q, want the missing centre named", sent)
	}
}
