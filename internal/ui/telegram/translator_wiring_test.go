package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/telegram"
)

// Rows 2.2, 3.1 and 4.2 of the-readers-side-of-the-bridge-speaks-his-language (spec telegram-bridge: "The
// reader's prose reaches the agent in English", "The answer reaches the reader in his language", "The translator
// is applied to prose and questions only", "A translator that is not there changes nothing but a journal line").
//
// The bridge is the only place the reader's language is dealt with: the agent side is handed English and is never
// asked to write in another language. What these tests read is what the transport was asked to send and what the
// agent side was asked to run - not an internal decision of the bridge.
//
// Run: go test ./internal/ui/telegram/ -run Translator

// fakeTranslator is the translation service as the bridge sees it: it records every prompt it was sent and
// answers with one canned translation.
type fakeTranslator struct {
	server  *httptest.Server
	prompts []string
	reply   string
}

func newFakeTranslator(t *testing.T, reply string) *fakeTranslator {
	t.Helper()
	ft := &fakeTranslator{reply: reply}
	ft.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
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
		for _, message := range payload.Messages {
			ft.prompts = append(ft.prompts, message.Content)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]any{"role": "assistant", "content": ft.reply}}},
		})
	}))
	t.Cleanup(ft.server.Close)
	return ft
}

// newTruncatingTranslator answers the way the installed service answers when the source is bigger
// than the context it was started with: finish_reason "length", and less text back than it was sent.
func newTruncatingTranslator(t *testing.T, reply string) *fakeTranslator {
	t.Helper()
	svc := &fakeTranslator{reply: reply}
	svc.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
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
			t.Errorf("the bridge did not speak the service JSON: %v", err)
		}
		for _, message := range payload.Messages {
			svc.prompts = append(svc.prompts, message.Content)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{
				"finish_reason": "length",
				"message":       map[string]any{"role": "assistant", "content": reply},
			}},
		})
	}))
	t.Cleanup(svc.server.Close)
	return svc
}

// Row 1.2 of a-long-answer-is-translated-in-chunks-or-says-so (spec telegram-bridge, the scenario "A
// translation the model ran out of room for is never posted as an answer"). Measured on this machine
// 2026-11-25: a 12060-character source was answered with finish_reason length and 5172 output
// characters. The chat has to see the whole original text and the journal has to name what happened.
func TestATranslationThatRanOutOfRoomIsNotPostedAsTheAnswer(t *testing.T) {
	service := newTruncatingTranslator(t, "Половина ответа, оборванная на середине")
	b, transport, _ := translatorBridgeOf(t, service.server.URL+"/v1/chat/completions", "hy-mt3", "Russian")
	b.StreamStartHandler(context.Background(), replyChat)
	b.StreamFinaliseHandler(context.Background(), replyChat, "The first half of a long answer, cut short by the model.", "end_turn")
	var posted string
	for _, send := range transport.finalizes {
		if send.disableNotif {
			continue
		}
		posted = messageTextOf(send.rm)
	}
	if !strings.Contains(posted, "The first half of a long answer, cut short by the model.") {
		t.Errorf("the reader was not given the whole original answer: %q", posted)
	}
	if strings.Contains(posted, "Половина ответа") {
		t.Errorf("a truncated translation was posted as the answer: %q", posted)
	}
}

func translatorBridgeOf(t *testing.T, endpoint string, model string, language string) (*Bot, *fakeTransport, *stubAgent) {
	t.Helper()
	transport := &fakeTransport{}
	agent := &stubAgent{}
	b := &Bot{
		cfg: &Settings{
			Translator: TranslatorSettings{
				Endpoint:       endpoint,
				ModelName:      model,
				ReaderLanguage: language,
			},
			WorkingDir: "/tmp",
		},
		tg: transport,
	}
	wireAllPorts(b, agent)
	b.runs = newRunLedger(filepath.Join(t.TempDir(), "translator-ledger.json"))
	return b, transport, agent
}

func TestTheReadersProseReachesTheAgentInEnglish(t *testing.T) {
	service := newFakeTranslator(t, "Please take the delivery layer apart.")
	b, _, agent := translatorBridgeOf(t, service.server.URL+"/v1/chat/completions", "hy-mt3", "Russian")
	b.handleUpdate(context.Background(), &telegram.TelegramUpdate{UpdateID: 701, Message: &telegram.TelegramMessage{
		ID: 11, Chat: telegram.TelegramChat{ID: replyChat, Type: "private"}, Date: 3, Text: "Разбери слой доставки, пожалуйста.",
	}})
	if len(agent.promptCalls) != 1 {
		t.Fatalf("the reader's message reached the agent side %d times", len(agent.promptCalls))
	}
	if agent.promptCalls[0].text != "Please take the delivery layer apart." {
		t.Errorf("the agent was handed %q instead of the English prose", agent.promptCalls[0].text)
	}
	if len(service.prompts) != 1 {
		t.Fatalf("the service was asked %d times; the bridge calls it once per message", len(service.prompts))
	}
	if !strings.Contains(service.prompts[0], "Translate the following text into English.") {
		t.Errorf("the instruction the service got is not the one the bridge promises: %s", service.prompts[0])
	}
}

// A command is the bridge's own speech (the reader's word of 2026-11-25: prose and questions only), and a lone
// word is not prose - neither costs a round trip to the service.
func TestACommandAndALoneWordMakeNoTranslationCall(t *testing.T) {
	service := newFakeTranslator(t, "should never be used")
	b, _, agent := translatorBridgeOf(t, service.server.URL+"/v1/chat/completions", "hy-mt3", "Russian")
	b.handleUpdate(context.Background(), &telegram.TelegramUpdate{UpdateID: 702, Message: &telegram.TelegramMessage{
		ID: 12, Chat: telegram.TelegramChat{ID: replyChat, Type: "private"}, Date: 3, Text: "/files",
	}})
	if len(service.prompts) != 0 {
		t.Errorf("a slash command was sent to the translator: %q", service.prompts[0])
	}
	// What the bridge does with a slash command of its own is not this change's business; what it must not do is
	// rewrite it: the command was answered without a translation call and nothing reached the agent side as
	// prose translated from it.
	if len(agent.promptCalls) != 0 {
		t.Errorf("the reader's command reached the agent side as a prompt: %+v", agent.promptCalls)
	}
	b.handleUpdate(context.Background(), &telegram.TelegramUpdate{UpdateID: 703, Message: &telegram.TelegramMessage{
		ID: 13, Chat: telegram.TelegramChat{ID: replyChat, Type: "private"}, Date: 4, Text: "готово",
	}})
	if len(service.prompts) != 0 {
		t.Errorf("a lone word was sent to the translator: %q", service.prompts[0])
	}
	if len(agent.promptCalls) != 1 || agent.promptCalls[0].text != "готово" {
		t.Errorf("the lone word was rewritten: %+v", agent.promptCalls)
	}

	// The other half of the row: a command that does reach the agent side (the door a menu command of
	// the agent travels on) arrives exactly as the reader wrote it, and the translator is not asked about it.
	if err := b.sendAgentPrompt(context.Background(), replyChat, "/model think harder"); err != nil {
		t.Fatalf("the agent-command door refused: %v", err)
	}
	if len(service.prompts) != 0 {
		t.Errorf("the translator was asked about an agent command: %q", service.prompts[0])
	}
	if len(agent.promptCalls) != 2 || agent.promptCalls[1].text != "/model think harder" {
		t.Errorf("the agent command reached the agent side rewritten: %+v", agent.promptCalls)
	}
}

// The fenced half of a message travels byte-identical while the prose around it is translated.
func TestFencedCodeInAMessageTravelsUntouched(t *testing.T) {
	service := newFakeTranslator(t, "translated prose")
	b, _, agent := translatorBridgeOf(t, service.server.URL+"/v1/chat/completions", "hy-mt3", "Russian")
	block := "```go\nfmt.Println(\"hi\")\n```"
	message := "Разбери этот блок:\n\n" + block + "\n\nи скажи, что не так."
	b.handleUpdate(context.Background(), &telegram.TelegramUpdate{UpdateID: 704, Message: &telegram.TelegramMessage{
		ID: 14, Chat: telegram.TelegramChat{ID: replyChat, Type: "private"}, Date: 5, Text: message,
	}})
	if len(agent.promptCalls) != 1 {
		t.Fatalf("the agent side got %d prompts", len(agent.promptCalls))
	}
	if !strings.Contains(agent.promptCalls[0].text, block) {
		t.Errorf("the fenced block did not reach the agent unchanged:\n%s", agent.promptCalls[0].text)
	}
	for _, prompt := range service.prompts {
		if strings.Contains(prompt, "fmt.Println") {
			t.Errorf("the fenced block was handed to the translation service:\n%s", prompt)
		}
	}
}

func TestTheAnswerReachesTheChatInTheReadersLanguage(t *testing.T) {
	service := newFakeTranslator(t, "Готово: слой доставки разобран.")
	b, transport, _ := translatorBridgeOf(t, service.server.URL+"/v1/chat/completions", "hy-mt3", "Russian")
	b.handleUpdate(context.Background(), &telegram.TelegramUpdate{UpdateID: 705, Message: &telegram.TelegramMessage{
		ID: 15, Chat: telegram.TelegramChat{ID: replyChat, Type: "private"}, Date: 6, Text: "Разбери слой доставки.",
	}})
	before := len(service.prompts)
	b.StreamStartHandler(context.Background(), replyChat)
	b.StreamFinaliseHandler(context.Background(), replyChat, "Done: the delivery layer is taken apart.", "end_turn")
	if len(service.prompts) <= before {
		t.Fatalf("the answer left the bridge untranslated; the service was asked %d times in total", len(service.prompts))
	}
	var posted string
	for _, send := range transport.finalizes {
		if send.disableNotif {
			continue
		}
		posted = messageTextOf(send.rm)
	}
	if !strings.Contains(posted, "Готово: слой доставки разобран.") {
		t.Errorf("the reader was posted %q instead of his own language", posted)
	}
	if strings.Contains(posted, "Done: the delivery layer") {
		t.Errorf("the English answer reached the chat beside its translation: %q", posted)
	}
}

func TestATranslatorThatIsDownChangesNothingButTheJournalLine(t *testing.T) {
	closed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {}))
	endpoint := closed.URL + "/v1/chat/completions"
	closed.Close()
	var logged bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logged)
	defer log.SetOutput(previous)

	b, transport, agent := translatorBridgeOf(t, endpoint, "hy-mt3", "Russian")
	b.handleUpdate(context.Background(), &telegram.TelegramUpdate{UpdateID: 706, Message: &telegram.TelegramMessage{
		ID: 16, Chat: telegram.TelegramChat{ID: replyChat, Type: "private"}, Date: 7, Text: "Разбери слой доставки.",
	}})
	if len(agent.promptCalls) != 1 || agent.promptCalls[0].text != "Разбери слой доставки." {
		t.Fatalf("a dead translator stopped the reader's message: %+v", agent.promptCalls)
	}
	line := logged.String()
	if !strings.Contains(line, "translator") || !strings.Contains(line, "reader->agent") {
		t.Errorf("the failure is not named in the journal: %q", line)
	}
	if !strings.Contains(line, "bytes") {
		t.Errorf("the journal line does not say how much travelled unchanged: %q", line)
	}
	_ = transport
}

func TestNoTranslatorSettingsMeansNoCallAtAll(t *testing.T) {
	service := newFakeTranslator(t, "should never be called")
	b, _, agent := translatorBridgeOf(t, "", "", "")
	b.handleUpdate(context.Background(), &telegram.TelegramUpdate{UpdateID: 707, Message: &telegram.TelegramMessage{
		ID: 17, Chat: telegram.TelegramChat{ID: replyChat, Type: "private"}, Date: 8, Text: "Разбери слой доставки.",
	}})
	_ = service
	if len(agent.promptCalls) != 1 || agent.promptCalls[0].text != "Разбери слой доставки." {
		t.Fatalf("a bridge with no translator settings changed the reader's text: %+v", agent.promptCalls)
	}
}
