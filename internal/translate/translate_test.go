package translate

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Row 2.1 of the-readers-side-of-the-bridge-speaks-his-language. The bridge is going to hand the agent English
// prose and the reader his own language, and that rests on three facts this file holds:
//
//   1. the instruction is the publisher's own - it names the target language in full and demands nothing but the
//      translation (Hugging Face card tencent/Hy-MT3-1.8B, "Translation Task Instruction Examples"). The GGUF
//      carries no chat template (its /props answers chat_format "Content-only"), so this package spells it out.
//   2. a fenced code block is not prose: it travels byte-identical, and only the prose around it is asked for.
//   3. a translator that is not there is an answer, not a stuck chat: the original text comes back with a named
//      reason, and nothing retries.
//
// Run: go test ./internal/translate/

// recorder answers every prompt with one canned translation and keeps the prompts it was given.
type recorder struct {
	server  *httptest.Server
	prompts []string
}

func newRecorder(t *testing.T, reply string) *recorder {
	t.Helper()
	rec := &recorder{}
	rec.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		body, err := io.ReadAll(req.Body)
		if err != nil {
			t.Errorf("reading the request body: %v", err)
		}
		var payload struct {
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Errorf("the call is not the JSON the service speaks: %v", err)
		}
		for _, message := range payload.Messages {
			rec.prompts = append(rec.prompts, message.Content)
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]any{"role": "assistant", "content": reply}},
			},
		}); err != nil {
			t.Errorf("writing the answer: %v", err)
		}
	}))
	t.Cleanup(rec.server.Close)
	return rec
}

// truncationRecorder answers like a llama.cpp completion that ran out of the context: it names its
// finish_reason so the caller can tell a whole answer from half of one.
type recorderAnswer struct {
	content      string
	finishReason string
}

func newAnsweringRecorder(t *testing.T, answers ...recorderAnswer) *recorder {
	t.Helper()
	rec := &recorder{}
	call := 0
	rec.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		body, err := io.ReadAll(req.Body)
		if err != nil {
			t.Errorf("reading the request body: %v", err)
		}
		var payload struct {
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Errorf("the call is not the JSON the service speaks: %v", err)
		}
		for _, message := range payload.Messages {
			rec.prompts = append(rec.prompts, message.Content)
		}
		answer := answers[0]
		if call < len(answers) {
			answer = answers[call]
		}
		call++
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{
				"message":       map[string]any{"role": "assistant", "content": answer.content},
				"finish_reason": answer.finishReason,
			}},
		}); err != nil {
			t.Errorf("writing the answer: %v", err)
		}
	}))
	t.Cleanup(rec.server.Close)
	return rec
}

// Row 1.1 of a-long-answer-is-translated-in-chunks-or-says-so. Measured 2026-11-25 through the installed
// service (llama-server --ctx-size 4096): a 12060-character source was answered in 79.6 s with
// finish_reason "length" and 5172 characters of output - half an answer, and nothing in the chat says so.
// The client reads only the message content today, so half an answer is delivered as if it were whole.
func TestACompletionThatRanOutOfRoomIsNotAnAnswer(t *testing.T) {
	source := strings.Repeat("The bridge translates the answer back into the reader language. ", 195)
	rec := newAnsweringRecorder(t, recorderAnswer{content: "Мост переводит ответ обратно в язык читателя. ", finishReason: "length"})
	res := clientAt(rec.server.URL+"/v1/chat/completions").ToReaderLanguage(context.Background(), source)
	if res.Applied {
		t.Fatalf("the translation was applied although the model ran out of room: applied=%v out=%d bytes", res.Applied, res.OutBytes)
	}
	if !strings.Contains(res.Reason, "finish_reason") {
		t.Errorf("the reason does not name what happened: %s", res.Reason)
	}
	if res.Text != source {
		t.Errorf("the reader was given something other than the whole original text: %d bytes instead of %d", len(res.Text), len(source))
	}
	if res.SourceBytes != len([]byte(source)) {
		t.Errorf("the journal would carry the wrong size: %d", res.SourceBytes)
	}
}

// The same client keeps working when the completion is whole: finish_reason "stop" is an answer.
func TestAWholeCompletionIsStillAnAnswer(t *testing.T) {
	rec := newAnsweringRecorder(t, recorderAnswer{content: "Целиком.", finishReason: "stop"})
	res := clientAt(rec.server.URL+"/v1/chat/completions").ToReaderLanguage(context.Background(), "That is the whole of it.")
	if !res.Applied || res.Text != "Целиком." {
		t.Errorf("a whole completion was not applied: %+v", res)
	}
}

func clientAt(endpoint string) *Client {
	return New(Config{Endpoint: endpoint, ModelName: "hy-mt3", ReaderLanguage: "Russian"})
}

func TestInstructionIsThePublishersOwn(t *testing.T) {
	rec := newRecorder(t, "Hello there.")
	res := clientAt(rec.server.URL+"/v1/chat/completions").ToEnglish(context.Background(), "Привет! Нужно решить это сегодня.")
	if !res.Applied {
		t.Fatalf("the translation was not applied (%s): %s", res.Reason, res.Text)
	}
	if len(rec.prompts) != 1 {
		t.Fatalf("expected one prompt, the service got %d", len(rec.prompts))
	}
	prompt := rec.prompts[0]
	wants := []string{
		"Translate the following text into English.",
		"only output the translated result without any additional explanation",
		"Привет!",
	}
	for _, want := range wants {
		if !strings.Contains(prompt, want) {
			t.Errorf("the instruction is missing %q:\n%s", want, prompt)
		}
	}
	if res.Text != "Hello there." {
		t.Errorf("the agent would be handed %q", res.Text)
	}
}

func TestToReaderLanguageAsksForTheConfiguredLanguage(t *testing.T) {
	rec := newRecorder(t, "Привет!")
	res := clientAt(rec.server.URL+"/v1/chat/completions").ToReaderLanguage(context.Background(), "Hello there.")
	if !res.Applied {
		t.Fatalf("the translation was not applied (%s)", res.Reason)
	}
	if !strings.Contains(rec.prompts[0], "Translate the following text into Russian.") {
		t.Errorf("the reader language is not named in full:\n%s", rec.prompts[0])
	}
}

func TestFencedCodeTravelsByteIdentical(t *testing.T) {
	rec := newRecorder(t, "translated prose")
	block := "```go\nfmt.Println(\"hi\")\n```"
	source := "run this:\n\n" + block + "\n\nand then that."
	res := clientAt(rec.server.URL+"/v1/chat/completions").ToEnglish(context.Background(), source)
	if !res.Applied {
		t.Fatalf("the translation was not applied (%s)", res.Reason)
	}
	if !strings.Contains(res.Text, block) {
		t.Errorf("the fenced block did not travel byte-identical:\n%s", res.Text)
	}
	for _, prompt := range rec.prompts {
		if strings.Contains(prompt, "fmt.Println") {
			t.Errorf("the fenced block was handed to the model:\n%s", prompt)
		}
	}
}

func TestRefusedConnectionReturnsTheOriginalTextAndNamesTheReason(t *testing.T) {
	closed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {}))
	endpoint := closed.URL + "/v1/chat/completions"
	closed.Close()
	res := clientAt(endpoint).ToEnglish(context.Background(), "Текст сообщения")
	if res.Applied {
		t.Fatalf("a closed port applied a translation: %s", res.Text)
	}
	if res.Text != "Текст сообщения" {
		t.Errorf("the reader would not get his own text back: %q", res.Text)
	}
	if strings.TrimSpace(res.Reason) == "" {
		t.Errorf("the failure is unnamed")
	}
	line := res.JournalLine("reader->agent")
	wantBytes := fmt.Sprintf("%d bytes", res.SourceBytes)
	if !strings.Contains(line, "reader->agent") || !strings.Contains(line, wantBytes) || !strings.Contains(line, "connection refused") {
		t.Errorf("the journal line does not name the direction, the size and the reason: %s", line)
	}
}

func TestServiceErrorAndEmptyAnswerAreFailuresNotAnEmptyChat(t *testing.T) {
	broken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		http.Error(w, "model is busy", http.StatusInternalServerError)
	}))
	res := clientAt(broken.URL+"/v1/chat/completions").ToEnglish(context.Background(), "Что-то длинное")
	broken.Close()
	if res.Applied || res.Text != "Что-то длинное" {
		t.Errorf("a 500 answer changed the reader's text: applied=%v text=%q", res.Applied, res.Text)
	}
	if !strings.Contains(res.Reason, "500") {
		t.Errorf("the reason does not name the status: %s", res.Reason)
	}

	quiet := newRecorder(t, "   ")
	blank := clientAt(quiet.server.URL+"/v1/chat/completions").ToEnglish(context.Background(), "Пустой ответ")
	if blank.Applied || blank.Text != "Пустой ответ" {
		t.Errorf("an empty completion emptied the chat: applied=%v text=%q", blank.Applied, blank.Text)
	}
}

func TestAConfiguredNothingMakesNoCall(t *testing.T) {
	c := New(Config{ReaderLanguage: "Russian"})
	if c.Enabled() {
		t.Fatalf("a client with no endpoint claims it can translate")
	}
	res := c.ToEnglish(context.Background(), "Что-то")
	if res.Applied || res.Text != "Что-то" || !strings.Contains(res.Reason, "not configured") {
		t.Errorf("an unconfigured client changed the text: %+v", res)
	}
}

// Row 2.1, second half (the reader's word of 2026-11-25): the translator applies to prose and to questions
// only. A command is not prose, a lone word is not prose, and a message that is nothing but a fenced block has
// no prose in it - and every one of those costs a round trip to a model for no gain.
func TestCommandsAndLoneWordsAreNotTranslated(t *testing.T) {
	cases := []struct {
		name  string
		text  string
		want  string
		apply bool
	}{
		{"slash command", "/files /home/brom", "command", false},
		{"lone acknowledgement", "готово", "prose", false},
		{"code only", "```go\nfmt.Println(\"hi\")\n```", "prose", false},
		{"empty", "   ", "prose", false},
		{"sentence", "Сделано. Продолжаем?", "translated", true},
		{"lone question", "Почему?", "translated", true},
	}
	for _, c := range cases {
		rec := newRecorder(t, "translated")
		res := clientAt(rec.server.URL+"/v1/chat/completions").ToEnglish(context.Background(), c.text)
		if res.Applied != c.apply {
			t.Errorf("%s: applied=%v want %v (reason: %s)", c.name, res.Applied, c.apply, res.Reason)
		}
		if res.Applied {
			continue
		}
		if !strings.Contains(strings.ToLower(res.Reason), c.want) {
			t.Errorf("%s: the reason does not name %q: %s", c.name, c.want, res.Reason)
		}
		if len(rec.prompts) != 0 {
			t.Errorf("%s: a call was made for text that is not prose or a question: %q", c.name, rec.prompts[0])
		}
	}
}
