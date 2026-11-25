package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Row 2.3 of a-long-answer-is-translated-in-chunks-or-says-so (design decision 5, spec telegram-bridge
// "A long answer is translated in pieces within a named budget", scenario "The budget is spent before
// the answer is whole"). When the budget does not reach the end of an answer, the reader gets the
// pieces that were translated followed by the rest exactly as the agent wrote it, and the journal
// says - in one line - how much travelled translated and how much stayed original.
//
// Run: go test ./internal/ui/telegram/ -run PartialTranslation

func paragraphsForChat(count int, words int) string {
	chunks := make([]string, 0, count)
	for index := 0; index < count; index++ {
		chunks = append(chunks, "Paragraph "+strings.Repeat("x", index+1)+": "+strings.Repeat("word ", words))
	}
	return strings.Join(chunks, "\n\n")
}

// slowTranslator answers every prompt with a numbered piece and takes a fixed time doing it, so the
// answer budget means something the test can rely on.
func slowTranslator(t *testing.T, sleep time.Duration) (*httptest.Server, *[]string) {
	t.Helper()
	prompts := &[]string{}
	call := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		var payload struct {
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
			t.Errorf("the bridge did not speak the service JSON: %v", err)
		}
		for _, message := range payload.Messages {
			*prompts = append(*prompts, message.Content)
		}
		call++
		time.Sleep(sleep)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{
				"finish_reason": "stop",
				"message":       map[string]any{"role": "assistant", "content": "кусок " + string(rune(0x30+call)) + "."},
			}},
		})
	}))
	t.Cleanup(server.Close)
	return server, prompts
}

func TestAPartialTranslationNamesWhatTravelledAndWhatStayed(t *testing.T) {
	var logged bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logged)
	defer log.SetOutput(previous)

	service, _ := slowTranslator(t, 60*time.Millisecond)
	b, transport, _ := translatorBridgeOf(t, service.URL+"/v1/chat/completions", "hy-mt3", "Russian")
	b.cfg.Translator.MaxBytesPerCall = 800
	b.cfg.Translator.AnswerBudgetMs = 150

	answer := paragraphsForChat(4, 100)
	b.StreamStartHandler(context.Background(), replyChat)
	b.StreamFinaliseHandler(context.Background(), replyChat, answer, "end_turn")

	line := logged.String()
	if !strings.Contains(line, "partially applied") {
		t.Fatalf("the journal does not say the answer was translated only partly: %q", line)
	}
	if !strings.Contains(line, "bytes translated") || !strings.Contains(line, "bytes left") {
		t.Errorf("the journal line does not name both halves of the answer: %q", line)
	}
	if !strings.Contains(line, "budget") {
		t.Errorf("the journal line does not name the budget as the reason: %q", line)
	}

	var posted string
	for _, send := range transport.finalizes {
		if send.disableNotif {
			continue
		}
		posted = messageTextOf(send.rm)
	}
	if !strings.Contains(posted, "кусок 1.") {
		t.Errorf("the translated pieces did not reach the chat: %q", posted[:80])
	}
	if !strings.Contains(posted, "Paragraph xxxx:") {
		t.Errorf("the untranslated remainder did not travel as the agent wrote it: %q", posted[len(posted)-80:])
	}
}
