package telegram

import (
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// TestAStopNoticeNamesWhichStopHappened is row 5 of emergency-stop-for-runs read as wording. The change
// this row belongs to was written because one line covered every stop by telling the reader the work had
// stopped, and the four ways a stop actually ends are different facts a reader can act on or cannot: an
// agent that took the request, an agent that never answered it, a chat with nothing of ours running, an
// agent that said no. Four outcomes, four sentences, and the test fails the day they collapse into one
// comfortable wording again.
func TestAStopNoticeNamesWhichStopHappened(t *testing.T) {
	for _, c := range []struct {
		outcome contract.RunStopOutcome
		want    string
	}{
		{contract.RunStopAcknowledged, "🛑 Stopping. The agent accepted the stop."},
		{contract.RunStopUnacknowledged, "🛑 The agent did not confirm the stop - the run may still be going. /stop repeats the attempt."},
		{contract.RunStopNothingInFlight, "🛑 There is nothing to stop: this chat holds no run of mine."},
	} {
		line := StopNotice(contract.RunStopFact{Outcome: c.outcome})
		if line != c.want {
			t.Errorf("stop outcome %q is worded %q, want %q", c.outcome, line, c.want)
		}
	}

	// A refusal is worded with the agent's own reason, because "the agent refused" is not something a
	// reader can do anything about.
	refused := StopNotice(contract.RunStopFact{Outcome: contract.RunStopRefused, Reason: "нет активного запроса"})
	if !strings.Contains(refused, "нет активного запроса") {
		t.Fatalf("a refusal lost the agent's own reason: %q", refused)
	}
}

// TestNoStopNoticeClaimsTheRunEnded is the guard this change stands on, and it is the reason the notice
// exists at all. The bridge asks for a cut and hears back; the run's own end is a thing it sees later,
// as the agent's settle. A notice in the past tense would be the bridge claiming an ending it has not
// seen — which is what the reader of 2026-11-06 was told while a run stood still for four minutes.
func TestNoStopNoticeClaimsTheRunEnded(t *testing.T) {
	// Every wording this interface owns for a stop, with every clause switched on, since a claim could
	// hide in a clause rather than in the outcome's own sentence.
	facts := []contract.RunStopFact{
		{Outcome: contract.RunStopAcknowledged},
		{Outcome: contract.RunStopUnacknowledged},
		{Outcome: contract.RunStopNothingInFlight},
		{Outcome: contract.RunStopRefused, Reason: "отказ"},
		{Outcome: contract.RunStopAcknowledged, AnswerKept: true, ParkedQuestions: 3},
	}
	// The words a Russian reader would read as "it is over": past tense of the run stopping, or of the
	// work finishing. The notice may say «остановку» (the request) and «Останавливаю» (what the bridge is
	// doing now); it may not say the run stopped, because it cannot have seen that yet.
	claims := []string{"остановил", "остановился", "остановлен", "остановилось", "завершил", "завершился", "кончен", "закончил", "закончился"}
	for _, fact := range facts {
		line := StopNotice(fact)
		if line == "" {
			t.Fatalf("stop outcome %q came back with no wording at all", fact.Outcome)
		}
		lower := strings.ToLower(line)
		for _, claim := range claims {
			if strings.Contains(lower, claim) {
				t.Fatalf("the stop notice %q claims %q: the bridge has not seen the run end, and row 5 forbids saying it did", line, claim)
			}
		}
	}
}

// TestAStopNoticeSaysWhatBecameOfTheDraft answers the half of row 5 that asks what happens to a draft
// mid-delivery. It is not a promise about the future: by the time the notice is sent, the bridge has
// already turned what the reader was watching into a real message, because sending anything makes the
// draft disappear. A stop that found no draft says nothing about one — a sentence about a thing that
// never existed is how a notice starts reading like a form.
func TestAStopNoticeSaysWhatBecameOfTheDraft(t *testing.T) {
	kept := StopNotice(contract.RunStopFact{Outcome: contract.RunStopAcknowledged, AnswerKept: true})
	if !strings.Contains(kept, "What you already saw in the draft has become a message.") {
		t.Fatalf("a stop that kept a draft does not say so: %q", kept)
	}
	plain := StopNotice(contract.RunStopFact{Outcome: contract.RunStopAcknowledged})
	if strings.Contains(plain, "черновик") {
		t.Fatalf("a stop that found no draft talks about one anyway: %q", plain)
	}
}

// TestAStopNoticeCountsTheQuestionsItClosed covers the question the reader never answered. His stop is
// also the answer he is not going to give, and the keyboard of that question goes dead under his finger
// — so the notice names it, and names it with the number, because "the agent had a question" and "the
// agent was waiting on 3 of them" are different things to a reader deciding what to do next.
//
// The plural forms are this interface's own wording, which is why a count travels as a number and not
// as "3 вопроса": the digits are the centre's, the Russian is here.
func TestAStopNoticeCountsTheQuestionsItClosed(t *testing.T) {
	for _, c := range []struct {
		count int
		want  string
	}{
		{1, "1 question;"},
		{2, "2 questions;"},
		{5, "5 questions;"},
		{11, "11 questions;"},
		{21, "21 questions;"},
	} {
		line := StopNotice(contract.RunStopFact{Outcome: contract.RunStopAcknowledged, ParkedQuestions: c.count})
		if !strings.Contains(line, c.want) {
			t.Fatalf("%d questions are worded %q, which does not carry %q", c.count, line, c.want)
		}
	}
	// A stop that closed no question says nothing about questions.
	if line := StopNotice(contract.RunStopFact{Outcome: contract.RunStopAcknowledged}); strings.Contains(line, "question") {
		t.Fatalf("a stop with no parked question talks about one anyway: %q", line)
	}
}

// TestAnOutcomeThisInterfaceHasNoWordForWordsNoLine keeps the table honest the way ReportLine is: an
// outcome nobody mapped yields nothing, so it shows up as a missing notice in the journal rather than
// as an invented sentence about a stop that may not have happened.
func TestAnOutcomeThisInterfaceHasNoWordForWordsNoLine(t *testing.T) {
	for _, outcome := range []contract.RunStopOutcome{"", "acknowledged_but_who_knows", "stopped"} {
		if line := StopNotice(contract.RunStopFact{Outcome: outcome}); line != "" {
			t.Fatalf("stop outcome %q was worded %q; an unmapped outcome must produce no line at all", outcome, line)
		}
	}
}
