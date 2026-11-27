package telegram

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

import (
	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
)

// Rows 2.1, 2.2 and 2.3 of the-translator-captures-questions-and-keeps-its-own-file (spec telegram-bridge,
// "A question the agent asks reaches the reader in his language"). A question the agent asks is prose the reader
// has to read and answer, and until this change the bridge translated only the reader's own message and the
// final answer: a question reached the chat in whatever language the asking side wrote it in.
//
// Run: go test ./internal/ui/telegram/ -run QuestionTranslation

// questionFixture names what the translation service answers for each text the question below offers. The
// English half is copied from the shape the ask tool carries - a question, option labels of one line each, and
// one of them the recommended one - because a fixture written from memory agrees with whatever the un-fixed
// bridge drew.
var questionFixture = map[string]string{
	"Which name should the file carry?": "Какое имя должен носить файл?",
	"Keep the reader's name":            "Оставить имя читателя",
	"Use the session name":              "Взять имя сессии",
	// The other direction of the same three texts, because the reader answers in his own language and the agent
	// side is the one that has to be told in English.
	"Какое имя должен носить файл?": "Which name should the file carry?",
	"Оставить имя читателя":         "Keep the reader's name",
	"Взять имя сессии":              "Use the session name",
}

// questionService is the translation service as a question test sees it: it records every text it was asked
// about and answers with the fixture's translation, so a test can say which pieces of a question reached the
// service and what the chat was drawn with.
type questionService struct {
	server  *httptest.Server
	mu      sync.Mutex
	sources []string
}

func newQuestionService(t *testing.T) *questionService {
	t.Helper()
	qs := &questionService{}
	qs.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		body, err := io.ReadAll(req.Body)
		if err != nil {
			t.Errorf("reading the translation request: %v", err)
		}
		var payload struct {
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Errorf("the bridge did not speak the service's JSON: %v", err)
		}
		answer := ""
		for _, message := range payload.Messages {
			source := translationSourceOf(message.Content)
			qs.mu.Lock()
			qs.sources = append(qs.sources, source)
			qs.mu.Unlock()
			answer = questionFixture[source]
			if answer == "" {
				answer = "NOT IN THE FIXTURE: " + source
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]any{"role": "assistant", "content": answer}}},
		})
	}))
	t.Cleanup(qs.server.Close)
	return qs
}

// translationSourceOf takes the text out of the instruction the bridge wraps around it: the bridge's own
// instruction and the text it asks about are separated by a blank line.
func translationSourceOf(prompt string) string {
	cut := strings.LastIndex(prompt, "\n\n")
	if cut < 0 {
		return strings.TrimSpace(prompt)
	}
	return strings.TrimSpace(prompt[cut+2:])
}

func (qs *questionService) asked() []string {
	qs.mu.Lock()
	defer qs.mu.Unlock()
	return append([]string{}, qs.sources...)
}

// askedAbout says whether the service was asked about one exact text.
func (qs *questionService) askedAbout(text string) bool {
	for _, source := range qs.asked() {
		if source == text {
			return true
		}
	}
	return false
}

func askTheReaderAQuestion(b *Bot) {
	b.handleStreamEvent(context.Background(), contract.Event{
		Kind:         contract.QuestionAsked,
		Conversation: contract.ConversationIDFromInt64(replyChat),
		Text:         "Which name should the file carry?",
		Options:      []string{"Keep the reader's name", "Use the session name"},
		Recommended:  "Keep the reader's name",
		AnswerToken:  "41",
	})
}

// keyboardButtons flattens the controls the transport was last asked to attach, in the order the bridge laid
// them out, so a test can read a control's label and the payload a tap carries.
func keyboardButtons(t *testing.T, transport *fakeTransport) []map[string]any {
	t.Helper()
	rows, ok := transport.lastMarkup["inline_keyboard"].([][]map[string]any)
	if !ok {
		t.Fatalf("the question was drawn with no inline keyboard the test can read: %v", transport.lastMarkup)
	}
	var buttons []map[string]any
	for _, row := range rows {
		buttons = append(buttons, row...)
	}
	return buttons
}

// Row 2.1. The question the agent asked reaches the chat in the reader's language, and the controls still
// resolve by the position the asking side laid them out in - a translated label must never move an answer.
func TestQuestionTranslationDrawsTheAgentsQuestionInTheReadersLanguage(t *testing.T) {
	service := newQuestionService(t)
	b, transport, _ := translatorBridgeOf(t, service.server.URL+"/v1/chat/completions", "hy-mt3", "Russian")
	askTheReaderAQuestion(b)

	var drawn string
	for _, text := range transport.sentTexts {
		if strings.Contains(text, "Какое имя") || strings.Contains(text, "Which name") {
			drawn = text
		}
	}
	if drawn == "" {
		t.Fatalf("no question message reached the chat: %v", transport.sentTexts)
	}
	for _, want := range []string{"Какое имя должен носить файл?", "Оставить имя читателя", "Взять имя сессии"} {
		if !strings.Contains(drawn, want) {
			t.Errorf("the reader was not shown %q: %s", want, drawn)
		}
	}
	for _, source := range []string{"Which name should the file carry?", "Keep the reader's name", "Use the session name"} {
		if strings.Contains(drawn, source) {
			t.Errorf("the asking side's own words reached the chat untranslated (%q): %s", source, drawn)
		}
		if !service.askedAbout(source) {
			t.Errorf("the service was never asked about %q; it was asked about %v", source, service.asked())
		}
	}

	buttons := keyboardButtons(t, transport)
	if len(buttons) != 3 {
		t.Fatalf("the question carries %d controls, want two choices and the refusal: %v", len(buttons), buttons)
	}
	for i, want := range []string{QuestionCallback("41", 0), QuestionCallback("41", 1), RefuseQuestionCallback("41")} {
		if got, _ := buttons[i]["callback_data"].(string); got != want {
			t.Errorf("control %d carries %q, want %q", i, got, want)
		}
	}
	// The mark the asking side's recommendation earns stays on the same control, in the reader's language.
	first, _ := buttons[0]["text"].(string)
	if !strings.HasPrefix(first, "\u2713") || !strings.Contains(first, "Оставить имя читателя") {
		t.Errorf("the recommended control reads %q, want the mark and the translated choice", first)
	}
}

// Row 3.1. The words the reader types as an answer are handed to the centre translated - the agent side works
// in English - while the chat is never shown the English of his own answer.
func TestQuestionAnswerTypedByTheReaderReachesTheCentreTranslated(t *testing.T) {
	service := newQuestionService(t)
	b, transport, _ := translatorBridgeOf(t, service.server.URL+"/v1/chat/completions", "hy-mt3", "Russian")
	askTheReaderAQuestion(b)
	harness := &dialogHarness{open: []manager.OpenDialog{{Token: "41", Prompt: "Which name should the file carry?"}}}
	b.dialogs = seamDialogs{ports: harness}
	if !b.takeTextQuestionAnswer(context.Background(), replyChat, "Оставить имя читателя", false) {
		t.Fatalf("the typed message was not taken as the answer to the open question")
	}
	if harness.answerSent != "Keep the reader's name" {
		t.Errorf("the centre was handed %q, want the English translation of the reader's words", harness.answerSent)
	}
	if !service.askedAbout("Оставить имя читателя") {
		t.Errorf("the service was never asked about the reader's answer; it was asked about %v", service.asked())
	}
	for _, text := range transport.sentTexts {
		if strings.Contains(text, "Keep the reader's name") {
			t.Errorf("the English of the reader's own answer was posted back to the chat: %q", text)
		}
	}
}

// Row 2.3. When the reader answers by typing, the confirmation the chat gets names the question in the words
// the reader was shown - not in the language the asking side wrote it in.
func TestQuestionTranslationEchoesTheQuestionInTheReadersWords(t *testing.T) {
	service := newQuestionService(t)
	b, transport, _ := translatorBridgeOf(t, service.server.URL+"/v1/chat/completions", "hy-mt3", "Russian")
	askTheReaderAQuestion(b)
	harness := &dialogHarness{open: []manager.OpenDialog{{Token: "41", Prompt: "Which name should the file carry?"}}}
	b.dialogs = seamDialogs{ports: harness}
	if !b.takeTextQuestionAnswer(context.Background(), replyChat, "Это имя читателя", false) {
		t.Fatalf("the typed message was not taken as the answer to the open question")
	}
	var echo string
	for _, text := range transport.sentTexts {
		if strings.Contains(text, Sentence(QuestionAnswered)) {
			echo = text
		}
	}
	if echo == "" {
		t.Fatalf("the chat was never told which question its message answered: %v", transport.sentTexts)
	}
	if !strings.Contains(echo, "Какое имя должен носить файл?") {
		t.Errorf("the confirmation names the question in a language the reader was not shown: %q", echo)
	}
	if strings.Contains(echo, "Which name should the file carry?") {
		t.Errorf("the confirmation names the question in the asking side's own words: %q", echo)
	}
}

// Row 2.2. A bridge with no translator draws the question exactly as it was asked and asks the service nothing.
func TestQuestionTranslationAbsentDrawsTheQuestionAsItWasAsked(t *testing.T) {
	service := newQuestionService(t)
	b, transport, _ := translatorBridgeOf(t, "", "", "")
	askTheReaderAQuestion(b)

	var drawn string
	for _, text := range transport.sentTexts {
		if strings.Contains(text, "Which name") {
			drawn = text
		}
	}
	if drawn == "" {
		t.Fatalf("no question message reached the chat: %v", transport.sentTexts)
	}
	for _, want := range []string{"Which name should the file carry?", "Keep the reader's name", "Use the session name"} {
		if !strings.Contains(drawn, want) {
			t.Errorf("the asking side's words were rewritten (%q): %s", want, drawn)
		}
	}
	if asked := service.asked(); len(asked) != 0 {
		t.Errorf("a bridge with no translator asked the service about %v", asked)
	}
}
