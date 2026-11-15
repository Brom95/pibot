package manager

import (
	"context"
	"testing"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// TestARunThatEndedWithItsQuestionOpenIsNotAskedForAnAnswer is the disagreement of 2026-11-05 read from the
// other side. The turn at 08:14:39 closed with its question still outstanding: the agent had asked the
// reader something, the question was open in the centre ledger, and holdForClosingAsk read the ending as
// "no answer". The bridge sent the closing ask at 08:14:39, gave up 30s later, and the reader was handed
// the 🏁 line at 08:15:11 (message 18822) while the question the reader was meant to answer stayed open. A
// run that waits for the reader is not a run that forgot to write an answer: asking it for words competes
// with the answer the centre already waits for.
func TestARunThatEndedWithItsQuestionOpenIsNotAskedForAnAnswer(t *testing.T) {
	asks := newAskRecorder()
	m, s, _ := askTestSession(t, asks)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		_ = m.dialogLedger().Ask(ctx, s.ConvID, agent.Dialog{
			ID:      "carry-questions-open-1",
			Kind:    agent.DialogChoice,
			Prompt:  "Where must the completion criterion live?",
			Options: []string{"the centre", "an extension"},
		})
	}()
	deadline := time.Now().Add(2 * time.Second)
	for m.dialogLedger().OpenCount(s.ConvID) == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if m.dialogLedger().OpenCount(s.ConvID) != 1 {
		t.Fatal("no question is open in the centre for this chat, so this test proves nothing about an ending that leaves one open")
	}
	if s.holdForClosingAsk(endingOfHarnessEvent(assistantEnd("stop", ""))) {
		t.Fatalf("the bridge took the closing ask for a run whose question the reader has not answered yet: asks=%v", asks.all())
	}
	time.Sleep(200 * time.Millisecond)
	if got := asks.count(); got != 0 {
		t.Fatalf("the agent was asked %d time(s) (%v) while the chat had a question outstanding", got, asks.all())
	}
	if open := m.dialogLedger().OpenCount(s.ConvID); open != 1 {
		t.Fatalf("the outstanding question closed as a side effect of the ending: open=%d, wanted 1", open)
	}
	if s.heldEnd != nil {
		t.Fatal("the ending was held for an ask, so the run would still close with the outcome line a question outstanding must not produce")
	}
}

// TestARunThatAskedNothingStillTakesItsOwnEnding keeps the gate narrow: with no question outstanding, the
// ending row 12.6 is about is still held for the ask, in the sentence row 12.6 records.
func TestARunThatAskedNothingStillTakesItsOwnEnding(t *testing.T) {
	asks := newAskRecorder()
	_, s, _ := askTestSession(t, asks)
	if !s.holdForClosingAsk(endingOfHarnessEvent(assistantEnd("stop", ""))) {
		t.Fatal("a run that wrote no words and asked nothing was not held for the closing ask row 12.6 established")
	}
	waitForAsks(t, asks, 1)
	if asked := asks.all()[0]; asked.Reached != contract.RunEndingWithoutAnswerWords || asked.StoppedOn != "" {
		t.Fatalf("the ask of a run that wrote no words was handed the ending %v, want the wordless ending row 12.6 is about", asked)
	}
}

// TestARunThatClosedOnItsUnexecutedCallIsAskedAboutThatCall carries the new kind across the seam: the ask
// the agent receives names the call the bridge did not execute.
func TestARunThatClosedOnItsUnexecutedCallIsAskedAboutThatCall(t *testing.T) {
	asks := newAskRecorder()
	_, s, _ := askTestSession(t, asks)
	end := endingOfHarnessEvent(assistantEnd("stop", "<tool_call>\n<function=read>\n<parameter=path>\n/path/to/SKILL.md\n</parameter>\n</function>\n</tool_call>"))
	if !s.holdForClosingAsk(end) {
		t.Fatalf("an ending whose tool call was never executed was not held for an ask: %v", asks.all())
	}
	waitForAsks(t, asks, 1)
	// The centre hands the ending the run reached, with the call-as-text the harness wrote in its own shape;
	// naming the call inside it is the core rule the agent side applies to the same field (row 16.5).
	if asked := asks.all()[0]; asked.Reached != contract.RunEndingCallNotExecuted ||
		contract.CallAsTextToolName(asked.StoppedOn) != "read" {
		t.Fatalf("the ask was handed %v, want the unexecuted-call ending naming the call the bridge did not execute", asked)
	}
}
