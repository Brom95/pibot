package manager

import (
	"context"
	"testing"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// Row 6.1 of openspec/changes/carry-agent-questions-to-the-interface. The Master decided on 2026-11-05
// that a choice question also takes the words the reader types (the shape dsh and opencode carry: a typed
// answer overrides the pick). Today the ledger takes typed words only for a text question
// (AnswerSoleTextQuestion filters agent.DialogText at internal/manager/dialogs.go:415), so a reader who
// writes words at a choice question is told the daemon did not take them.
//
// What stays a limit, and is named rather than widened around: the kernel facade answers a select with a
// value (docs/rpc-extension-ui.md), so which act produced that value - a press or typed words - is not
// something the kernel tells the asking side. The ledger knows the act, the interface words it, and the
// asking side receives one value either way.

// TestTypedWordsAnswerTheOneOpenChoiceQuestion: the typed words resolve the choice question, the asking
// side is released with those words, and a press that arrives afterwards answers nothing (the stale rule
// of stale-question-controls-and-late-callback-answers).
func TestTypedWordsAnswerTheOneOpenChoiceQuestion(t *testing.T) {
	hub := newRecordingHub()
	ledger := NewDialogLedger(hub)
	conv := contract.ConversationID("chat-1")
	asked := make(chan agent.DialogAnswer, 1)
	go func() {
		asked <- ledger.Ask(context.Background(), conv, agent.Dialog{
			ID: "u-1", Kind: agent.DialogChoice, Prompt: "Which one?", Options: []string{"first", "second"},
		})
	}()
	event := hub.next(t)

	opened, ok := ledger.AnswerSoleQuestion(conv, "my own words")
	if !ok || opened.Prompt != "Which one?" {
		t.Fatalf("the typed words did not answer the one open choice question: ok=%v opened=%+v", ok, opened)
	}
	if opened.Kind != agent.DialogChoice {
		t.Fatalf("the answered question came back with kind %q, want %q: the interface has to know the question had options",
			opened.Kind, agent.DialogChoice)
	}
	select {
	case got := <-asked:
		if got.Refused || got.Value != "my own words" {
			t.Fatalf("the asking side received %+v, want the words the reader typed", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("the waiting ask stayed open after typed words answered it")
	}
	if got := ledger.OpenCount(conv); got != 0 {
		t.Fatalf("%d questions still open after the typed answer, want 0: a press that arrives later must answer nothing", got)
	}
	if ledger.AnswerIndex(conv, event.AnswerToken, 0) {
		t.Fatalf("a press was accepted for the question the typed words already answered")
	}
}

// TestTypedWordsAnswerTheQuestionStandingInFrontOfTheChat keeps the rule the ledger already has, and
// widens it the way row 6.1 does. The ledger shows one question at a time, and only a question the chat
// in front of the chat and a text question still waiting its turn, the typed words close the choice
// question - the eligibility test now accepts both kinds - and the waiting question stays open.
func TestTypedWordsAnswerTheQuestionStandingInFrontOfTheChat(t *testing.T) {
	hub := newRecordingHub()
	ledger := NewDialogLedger(hub)
	conv := contract.ConversationID("chat-1")
	answers := make(chan agent.DialogAnswer, 2)
	go func() {
		answers <- ledger.Ask(context.Background(), conv, agent.Dialog{ID: "u-1", Kind: agent.DialogChoice, Prompt: "First?", Options: []string{"a", "b"}})
	}()
	hub.next(t)
	go func() {
		answers <- ledger.Ask(context.Background(), conv, agent.Dialog{ID: "u-2", Kind: agent.DialogText, Prompt: "Second?"})
	}()
	waitOpenCount(t, ledger, conv, 2)
	opened, ok := ledger.AnswerSoleQuestion(conv, "my words")
	if !ok || opened.Prompt != "First?" || opened.Kind != agent.DialogChoice {
		t.Fatalf("the typed words did not close the choice question in front of the chat: ok=%v opened=%+v", ok, opened)
	}
	if got := ledger.OpenCount(conv); got != 1 {
		t.Fatalf("%d questions open, want the waiting text question still open", got)
	}
	event := hub.next(t)
	if event.Text != "Second?" {
		t.Fatalf("the waiting question arrived as %q, want it shown after the choice question closed", event.Text)
	}
}

// TestTypedWordsDoNotAnswerAYesNoQuestion names the limit this row keeps: a yes-no question is answered by
// its own controls. Typed words are not turned into yes or no by the daemon.
func TestTypedWordsDoNotAnswerAYesNoQuestion(t *testing.T) {
	hub := newRecordingHub()
	ledger := NewDialogLedger(hub)
	conv := contract.ConversationID("chat-1")
	answers := make(chan agent.DialogAnswer, 1)
	go func() {
		answers <- ledger.Ask(context.Background(), conv, agent.Dialog{ID: "u-1", Kind: agent.DialogYesNo, Prompt: "Proceed?"})
	}()
	hub.next(t)
	if open, ok := ledger.AnswerSoleQuestion(conv, "probably yes"); ok {
		t.Fatalf("typed words answered a yes-no question: %+v", open)
	}
	if got := ledger.OpenCount(conv); got != 1 {
		t.Fatalf("%d questions open after a typed message met a yes-no question, want 1", got)
	}
}
