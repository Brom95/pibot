package pi

// A shutdown that drops a queued prompt has to say so.
//
// The reader's report of 2026-11-06 was not only a chat stuck on a phantom run: the message he sent at 10:12:31
// parked behind it, and when the daemon restarted an hour later that prompt went down with the process without a
// word. The journal showed the park and no handoff, and the only reason in it was the drain notice for a run of a
// different nature. He could not be told what happened to his own message, and neither could anyone reading the
// journal afterwards.

import (
	"bytes"
	"context"
	"log"
	"os"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/agent"
)

// TestShutdownNamesThePromptsItsQueuesStillHold is the regression for the silent loss: a queue that holds reader
// prompts when the manager closes has to name them, because this process is the only place they ever lived.
func TestShutdownNamesThePromptsItsQueuesStillHold(t *testing.T) {
	var logged bytes.Buffer
	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)

	m := NewManager("", nil, "", 2)
	s := &Session{ConvID: convOf(55), Dir: "/tmp", Status: "idle", Manager: m, ctx: context.Background()}
	s.queue.Park(agent.Prompt{Text: "первое сообщение\nвторой абзац"})
	s.queue.Park(agent.Prompt{Text: "/search-config"})
	m.sessions[convOf(55)] = s

	m.CloseAll(context.Background())

	out := logged.String()
	for _, want := range []string{"shutdown chat 55", "2 prompt(s)", "первое сообщение", "/search-config"} {
		if !strings.Contains(out, want) {
			t.Fatalf("a shutdown that drops a queued prompt did not name %q in the journal.\nlogged: %s", want, out)
		}
	}
	if strings.Contains(out, "второй абзац") {
		t.Fatalf("the line carried a prompt across more than one line and buried what follows it in the journal.\nlogged: %s", out)
	}
}

// TestShutdownNamesAQueueItCouldNotRead covers the other half of the same promise: a queue the shutdown could not
// read, because a send holds the session lock, is named as unread rather than passed over in silence - an
// unreadable queue at shutdown lost whatever it held just the same.
func TestShutdownNamesAQueueItCouldNotRead(t *testing.T) {
	var logged bytes.Buffer
	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)

	m := NewManager("", nil, "", 2)
	s := &Session{ConvID: convOf(57), Dir: "/tmp", Status: "running", Manager: m, ctx: context.Background()}
	m.sessions[convOf(57)] = s
	s.mu.Lock() // a send in flight: the lock it holds across the agent's answer
	defer s.mu.Unlock()

	m.CloseAll(context.Background())

	out := logged.String()
	if !strings.Contains(out, "shutdown chat 57") || !strings.Contains(out, "cannot be read") {
		t.Fatalf("a queue the shutdown could not read was passed over in silence.\nlogged: %s", out)
	}
}

// TestFirstLineOfKeepsOneLineInsideTheBudget pins the helper both prompt log lines share: a prompt the reader
// wrote as several paragraphs reaches the journal as its first line, shortened, never as a paragraph.
func TestFirstLineOfKeepsOneLineInsideTheBudget(t *testing.T) {
	if got := firstLineOf("первая строка\nвторая строка", 80); got != "первая строка" {
		t.Fatalf("a multi-line prompt reached the log as %q, want only its first line", got)
	}
	if got := firstLineOf("carriage\rreturn", 80); got != "carriage" {
		t.Fatalf("a prompt with a carriage return reached the log as %q, want only its first line", got)
	}
	long := strings.Repeat("а", 200)
	got := firstLineOf(long, 80)
	if r := []rune(got); len(r) > 81 || !strings.HasSuffix(got, "…") {
		t.Fatalf("a long prompt reached the log unshortened: %d runes, ending %q", len(r), got[len([]rune(got))-1:])
	}
}
