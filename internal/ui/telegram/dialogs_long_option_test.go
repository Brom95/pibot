package telegram

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

// TestALongChoiceIsReadableInFullAndStillAnswerableByPosition is row 3.2 with row 4.3: a choice longer
// than a control label can hold, and carrying markup characters and control characters of its own, still
// reaches the reader whole and still answers by position. The number printed on the line is the position
// the centre resolves, so a clipped label never costs an answer, and nothing of the choice travels inside
// a callback key - an option is the asking side words, not a handle.
func TestALongChoiceIsReadableInFullAndStillAnswerableByPosition(t *testing.T) {
	markupChoice := "a choice with *stars* [brackets](http://example.com) and _underscores_"
	// A control character sits inside a choice: it has to stay text, never markup, never a key.
	odd := "a choice	with a tab and a trailing dot."
	long := strings.Repeat("very long option ", 14)
	options := []string{markupChoice, odd, long}
	ft := &fakeTransport{}
	b := &Bot{tg: ft}
	b.renderQuestion(context.Background(), 42, "hand-1", "Which one?", options, markupChoice)

	if len(ft.sentTexts) != 1 {
		t.Fatalf("the question was sent as %v, want one message", ft.sentTexts)
	}
	body := ft.sentTexts[0]
	for i, option := range options {
		line := fmt.Sprintf("%d) %s", i+1, option)
		if !strings.Contains(body, line) {
			t.Fatalf("choice %d is not readable whole in the message (%d chars): %q", i+1, len(option), body)
		}
		if strings.Contains(body, "\r") {
			t.Fatalf("a carriage return slipped into the question text: %q", body)
		}
	}
	if got := ft.plainSends[len(ft.plainSends)-1].parseMode; got != "" {
		t.Fatalf("the question was sent with parse mode %q, so the asking side words would be read as markup", got)
	}

	keyboard := readQuestionKeyboard(t, ft.lastMarkup)
	if len(keyboard) != 4 {
		t.Fatalf("%d controls for three choices, want one control per choice plus the refusal: %v", len(keyboard), keyboard)
	}
	for i, entry := range keyboard[:3] {
		label, key := entry[0], entry[1]
		if strings.Contains(key, "long option") || strings.Contains(key, "stars") || strings.Contains(key, "tab") {
			t.Fatalf("the words of a choice became part of its key: %q", key)
		}
		if want := fmt.Sprintf("dlg:%s:%d", "hand-1", i); key != want {
			t.Fatalf("control %d is keyed %q instead of %q, so the tap cannot be read back as a position", i, key, want)
		}
		if strings.Contains(label, "\t") {
			t.Fatalf("control %d carries a live tab in its label: %q", i, label)
		}
		if want := strings.Join(strings.Fields(options[i]), " "); !strings.HasSuffix(label, want) {
			t.Fatalf("control %d reads %q instead of the choice it stands for, folded to what a control can show: %q", i, label, want)
		}
	}
}
