package telegram

// A successful API call wrote its whole answer into the journal, once per call, before any of it was looked at.
// Over 12:00-13:00 on 2026-11-06 that was 255 records and 119 KB — a third of the hour's bytes for nothing that was
// wrong. A call that answers is a fact about the transport ("the answer came back, that big, that fast"); the answer
// itself is what the caller holds in memory, and a reader chasing a bug does not want to read the chat back out of
// the journal to find the one call that failed.

import (
	"bytes"
	"context"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func captureTelegramJournal(t *testing.T) *bytes.Buffer {
	t.Helper()
	var logged bytes.Buffer
	out := log.Writer()
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(out) })
	return &logged
}

func TestASuccessfulTelegramCallKeepsTheAnswerOutOfTheJournal(t *testing.T) {
	logged := captureTelegramJournal(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"ok":true,"result":{"marker":"the-answer-marker-named-once"}}`)
	}))
	defer server.Close()

	c := NewWithBase("token", server.URL)
	if err := c.SetMyCommands(context.Background(), ScopeDefault, []Command{{Command: "help", Description: "Show help"}}); err != nil {
		t.Fatalf("SetMyCommands: %v", err)
	}

	out := logged.String()
	if strings.Contains(out, "the-answer-marker-named-once") {
		t.Fatalf("a successful call wrote its answer into the journal; a call that answers gets a fact about the call, not its body.\nlogged: %s", out)
	}
	if !strings.Contains(out, "setMyCommands") {
		t.Fatalf("a successful call left no trace of which method it was: the journal cannot say what the bot asked Telegram.\nlogged: %s", out)
	}
}

// A call that fails keeps its body: that body is the diagnosis, and this is the half of the rule the quieting must
// not damage.
func TestAFailedTelegramCallStillWritesTheAnswerItGot(t *testing.T) {
	logged := captureTelegramJournal(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"ok":false,"description":"Bad Request: can't parse entities"}`)
	}))
	defer server.Close()

	c := NewWithBase("token", server.URL)
	_, err := c.SendMessage(context.Background(), 1, "<b>x", "HTML", false, 0)
	if err == nil {
		t.Fatal("a not-ok answer came back without an error")
	}

	out := logged.String()
	if !strings.Contains(out, "can't parse entities") {
		t.Fatalf("a failed call did not write the answer Telegram gave; the body is the diagnosis.\nlogged: %s", out)
	}
}
