package bot

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	tui "github.com/brom/pibot/internal/ui/telegram"
)

// TestAQuestionAskedByTheAgentReachesTheReaderAsItsOwnMessage is row 3.1: the question an agent asked
// arrives as its own message under this daemon own heading, carrying the asking side own prompt
// unchanged, one control per choice, the suggested choice marked, and one control for refusing.
func TestAQuestionAskedByTheAgentReachesTheReaderAsItsOwnMessage(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{tg: ft}
	b.renderQuestion(context.Background(), 42, "7", "Which one?", []string{"first", "second"}, "second")

	text := ""
	for _, sent := range ft.sentTexts {
		if strings.Contains(sent, "Which one?") {
			text = sent
		}
	}
	if text == "" {
		t.Fatalf("the chat was sent %v, and the question the agent asked is not among it", ft.sentTexts)
	}
	if !strings.Contains(text, tui.Sentence(tui.QuestionHeader)) {
		t.Fatalf("the question reached the chat as %q, with no heading saying what is being asked", text)
	}
	if !strings.Contains(text, "Which one?") {
		t.Fatalf("the asking side own words were rewritten: %q", text)
	}

	keyboard := readQuestionKeyboard(t, ft.lastMarkup)
	var labels, keys []string
	marked := 0
	for _, control := range keyboard {
		labels = append(labels, control[0])
		keys = append(keys, control[1])
		if strings.HasPrefix(control[0], "\u2713 ") {
			marked++
			if !strings.Contains(control[0], "second") {
				t.Fatalf("the mark landed on %q instead of the suggested choice", control[0])
			}
		}
	}
	if len(labels) != 3 {
		t.Fatalf("%d controls for two choices: %v, want one control per choice and one for refusing", len(labels), labels)
	}
	if marked != 1 {
		t.Fatalf("%d controls marked as suggested, want exactly the one the asking side named", marked)
	}
	if !strings.Contains(labels[2], tui.Sentence(tui.Cancel)) {
		t.Fatalf("the last control is %q, and refusing a question has to be something a reader can tap", labels[2])
	}
	for _, key := range keys {
		if !strings.HasPrefix(key, tui.DialogCallbackPrefix) {
			t.Fatalf("control key %q is outside the question namespace, so a tap would be read as something else", key)
		}
		if strings.Contains(key, "first") || strings.Contains(key, "second") || strings.Contains(key, "Which") {
			t.Fatalf("the words of a question became its own key: %q", key)
		}
	}
}

// readQuestionKeyboard reads the label and the callback data of every control out of the markup the
// transport was given, so the test checks what a reader would be shown instead of trusting that a
// keyboard was attached somewhere behind the message.
func readQuestionKeyboard(t *testing.T, markup map[string]any) [][2]string {
	t.Helper()
	raw, err := json.Marshal(markup)
	if err != nil {
		t.Fatalf("the keyboard that went with the question cannot be read: %v", err)
	}
	var read map[string]any
	if err := json.Unmarshal(raw, &read); err != nil {
		t.Fatalf("the keyboard is not the shape Telegram is given: %v", err)
	}
	rows, _ := read["inline_keyboard"].([]any)
	if len(rows) == 0 {
		t.Fatalf("the question reached the chat with no controls at all: %s", raw)
	}
	var out [][2]string
	for _, row := range rows {
		buttons, _ := row.([]any)
		for _, button := range buttons {
			one, _ := button.(map[string]any)
			label, _ := one["text"].(string)
			data, _ := one["callback_data"].(string)
			out = append(out, [2]string{label, data})
		}
	}
	return out
}
