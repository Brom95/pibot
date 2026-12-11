package manager

import (
	"context"
	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// reaskHub is the output bus this test family watches: it records what the centre published and nothing
// else, because row 4.4 is about what a question survives, not about how a run is broadcast.
type reaskHub struct {
	mu     sync.Mutex
	events []contract.Event
}

func (h *reaskHub) Publish(e contract.Event) {
	h.mu.Lock()
	h.events = append(h.events, e)
	h.mu.Unlock()
}

func (h *reaskHub) Subscribe(ch chan contract.Event)   {}
func (h *reaskHub) Unsubscribe(ch chan contract.Event) {}
func (h *reaskHub) FillLevel() int                     { return 0 }

// FlushDone returns a channel that is already closed: this double records publications and
// has no drain to wait for, so there is never a pending delivery to wait on.
func (h *reaskHub) FlushDone(ch chan contract.Event) <-chan struct{} {
	c := make(chan struct{})
	close(c)
	return c
}

func (h *reaskHub) count() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.events)
}

const reaskPrompt = "Which way should the screen work go?"

var reaskOptions = []string{"the left one", "the right one"}

// waitUntilAsked gives the asking side a moment to register its question and publish it: Ask waits for
// the reader, so a test cannot call it inline and still hold the ledger.
func waitUntilAsked(t *testing.T, l *DialogLedger, conv contract.ConversationID) {
	t.Helper()
	for i := 0; i < 100; i++ {
		if l.OpenCount(conv) > 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("the question was never registered in the ledger for %v", conv)
}

// TestAnUnansweredQuestionOutlivesTheLedgerThatAskedIt is the durable half of row 4.4: this daemon
// restarts for every code change, and a question that dies with the run that asked it leaves controls
// standing on a message nothing can answer. A ledger built again over the same document has to hold the
// same question, with the handle it was issued so a tap already standing on the reader screen still
// resolves it, and the re-ask has to happen once rather than once per stale message.
func TestAnUnansweredQuestionOutlivesTheLedgerThatAskedIt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pibot-dialogs.json")
	conv := contract.ConversationIDFromInt64(42)

	first := NewDialogLedger(&reaskHub{})
	first.SetPath(path)
	go first.Ask(context.Background(), conv, agent.Dialog{ID: "q1", Kind: agent.DialogChoice, Prompt: reaskPrompt, Options: append([]string(nil), reaskOptions...), Recommended: "the right one"})
	waitUntilAsked(t, first, conv)
	token := first.OpenQuestions(conv)[0].Token
	first.MarkShown(conv, token, "message-1234")

	second := NewDialogLedger(&reaskHub{})
	second.SetPath(path)
	if got := second.Load(); got != 1 {
		t.Fatalf("a ledger built again over %s restored %d question(s), want the one the reader has not answered", path, got)
	}

	one, ok := second.TakeForReask(conv)
	if !ok {
		t.Fatal("the question the reader never answered was not offered for a re-ask")
	}
	if one.Prompt != reaskPrompt {
		t.Fatalf("the re-ask carries %q, want the question the reader was asked before", one.Prompt)
	}
	if len(one.Options) != 2 || one.Options[0] != reaskOptions[0] || one.Options[1] != reaskOptions[1] {
		t.Fatalf("the re-ask offers %q, want the same options in the same order %q", one.Options, reaskOptions)
	}
	if one.OnMessage != "message-1234" {
		t.Fatalf("the re-ask names %q as the message the old controls rode on, want it to name it so they can be taken off", one.OnMessage)
	}
	if one.Token != token {
		t.Fatalf("the re-ask carries handle %q, want the handle the centre issued for this question (%q), because a tap on the older message still has to resolve it", one.Token, token)
	}

	if _, again := second.TakeForReask(conv); again {
		t.Fatal("one open question was offered for a re-ask twice: a re-ask is one question, not one per stale message")
	}
}

// TestAQuestionTheReaderAnsweredIsNeverOfferedAgain is the other half of the same row: a re-ask must not
// reopen a question the reader already settled, and the document must not keep what the reader answered.
func TestAQuestionTheReaderAnsweredIsNeverOfferedAgain(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pibot-dialogs.json")
	conv := contract.ConversationIDFromInt64(42)

	first := NewDialogLedger(&reaskHub{})
	first.SetPath(path)
	go first.Ask(context.Background(), conv, agent.Dialog{ID: "q1", Kind: agent.DialogChoice, Prompt: reaskPrompt, Options: append([]string(nil), reaskOptions...)})
	waitUntilAsked(t, first, conv)
	token := first.OpenQuestions(conv)[0].Token
	if !first.Answer(conv, token, reaskOptions[0]) {
		t.Fatalf("the reader answered with the handle the centre issued and the ledger refused it")
	}

	second := NewDialogLedger(&reaskHub{})
	second.SetPath(path)
	if got := second.Load(); got != 0 {
		t.Fatalf("Load restored %d question(s) after the reader answered the only one, want none", got)
	}
	if _, ok := second.TakeForReask(conv); ok {
		t.Fatal("a question the reader answered was offered for a re-ask")
	}
}
