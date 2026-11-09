package telegram

import (
	"strings"
	"testing"
)

// Row 4.1 of openspec/changes/the-bridge-continues-a-silent-run.
//
// The Master named this failure three times: a run ends with its work done and no answer written, and
// the chat reads a sentence telling him to send his message again. Asking him to resend is wrong twice
// over. It is work he should not have to do - the bridge asks the agent for the words itself (the closing
// ask in internal/agent/pi, and now the settle guard in tools/agent-extensions/run-guard.ts) - and it
// reads as "there was nothing to answer", which is what the record of 2026-11-05 (Telegram message 18822)
// already argued about the other ending.
//
// So: this one line says what happened and what the bridge did about it, and never asks for a resend.
// The two endings where the reader really is the one who can restart the work - the daemon dying under a
// run, and an interrupted run - keep their own sentences and are held elsewhere.
func TestTheNoAnswerEndingNeverAsksTheReaderToResend(t *testing.T) {
	line := Sentence(RunClosedWithoutAnswer)
	for _, forbidden := range []string{"send your message again", "Send your message again", "send your message", "resend"} {
		if strings.Contains(line, forbidden) {
			t.Errorf("the no-answer ending still asks the reader: %q contains %q", line, forbidden)
		}
	}
	if !strings.HasPrefix(line, "🏁") {
		t.Errorf("the ending line lost its mark, and the bridge reads that mark when it classifies a text: %q", line)
	}
	// openspec/changes/the-call-as-text-ending-is-named-and-asked, row 3.1: the line states the ending and where
	// the work is visible, and claims nothing the bridge did not keep. The sentence used to say «It has been
	// asked once to write it»; measured 2026-11-09 it reached the chat at 18:56:59 for a run that had never
	// been asked, and the chain of asks refills itself, so no fixed number in the sentence can stay true.
	for _, claim := range []string{"asked", "once", "twice", "attempt"} {
		if strings.Contains(strings.ToLower(line), claim) {
			t.Errorf("the line claims an ask it may not have made, or counts asks it does not keep: %q contains %q", line, claim)
		}
	}
	if !strings.Contains(line, "messages above") {
		t.Errorf("the line has to say where the work is visible, not only that nothing came: %q", line)
	}
}

// TestTheNoAnswerEndingIsStillItsOwnSentence keeps the two endings apart: the call-left-as-text ending has
// its own notice, and neither one may collapse into the other - that collapse is what the Master complained
// about on 2026-11-05, when a question that was never asked was reported as "nothing to answer".
func TestTheNoAnswerEndingIsStillItsOwnSentence(t *testing.T) {
	if Sentence(RunClosedWithoutAnswer) == CallNotExecutedNotice("read") {
		t.Errorf("the two endings now say the same thing: %q", Sentence(RunClosedWithoutAnswer))
	}
	if Sentence(RunClosedWithoutAnswer) == Sentence(RunInterrupted) {
		t.Errorf("an ending where the bridge retries cannot share a line with one where the reader must restart: %q", Sentence(RunClosedWithoutAnswer))
	}
}
