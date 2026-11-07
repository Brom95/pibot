package contract

import (
	"reflect"
	"strings"
	"testing"
)

// TestRunStopConceptCarriesNoSentence is the guard the stop notice stands on, and it is the same guard
// every other shared concept stands on: the shared vocabulary carries a name and a value, never a
// sentence, because the words a reader reads belong to the interface that shows them.
//
// It is not a formality here. This change exists because a stop line told its reader the work had
// stopped when nobody could say so, and the way that happens again is a value that already reads as an
// outcome — "stopped", "aborted", "done" — reaching an interface that has nothing left to decide. So
// the values of a stop outcome are checked the way a report kind is: no space, no prose, no claim.
func TestRunStopConceptCarriesNoSentence(t *testing.T) {
	outcomes := []RunStopOutcome{
		RunStopAcknowledged, RunStopUnacknowledged, RunStopNothingInFlight, RunStopRefused,
	}
	if len(outcomes) != 4 {
		t.Fatalf("the stop concept names %d outcomes, not the four a stop request can turn out to be", len(outcomes))
	}
	for _, outcome := range outcomes {
		if problem := runStopOutcomeProblem(outcome); problem != "" {
			t.Fatalf("stop outcome %q is not a shared concept: %s", outcome, problem)
		}
	}

	// The three shapes a later leg would be tempted to write instead, each of them a conclusion
	// smuggled in as a value.
	for _, bad := range []RunStopOutcome{
		RunStopOutcome("stopped"),           // a claim about the run, not about the request
		RunStopOutcome("the run has ended"), // a sentence
		RunStopOutcome("agent never acknowledged the cut and the run may still be going"),
		RunStopOutcome("aborted_by_user"), // one interface's word for every outcome at once
		RunStopOutcome(""),
	} {
		if problem := runStopOutcomeProblem(bad); problem == "" {
			t.Fatalf("a stop outcome %q was accepted; it spells a conclusion or a sentence", bad)
		}
	}
}

// runStopOutcomeProblem names why a value is not a shared concept, or "" when it is one. The two
// failures are the two ways vocabulary gets captured: prose in place of a name, and a past-tense
// verdict about the run in place of a fact about the request.
func runStopOutcomeProblem(outcome RunStopOutcome) string {
	value := string(outcome)
	if value == "" {
		return "names nothing"
	}
	if strings.ContainsAny(value, " .,;") {
		return "is a sentence, not a name"
	}
	switch value {
	case "stopped", "stop", "ended", "done", "finished", "aborted", "cancelled":
		return "concludes that the run ended, which is the one thing this concept may not claim"
	}
	// The same conclusion arrives in the shared vocabulary wearing a name rather than a sentence —
	// "aborted_by_user" is the shape a later leg reaches for when it wants the outcome to carry itself.
	// Every word of a snake_case name is checked, so the verdict is caught whichever slot it hides in.
	for _, word := range strings.Split(value, "_") {
		switch word {
		case "stopped", "stop", "ended", "done", "finished", "aborted", "abort", "cancelled", "canceled", "killed":
			return "concludes that the run ended, which is the one thing this concept may not claim"
		}
	}
	return ""
}

// TestRunStopFactCarriesValuesNotWording is the field half of the same guard: a stop fact travels with
// an outcome, two counts, a flag and the agent's own reason. A field named after a piece of prose is
// how a sentence sneaks back in after the values have been kept clean.
func TestRunStopFactCarriesValuesNotWording(t *testing.T) {
	fields := map[string]int{}
	for _, d := range collectDeclaredNames(t) {
		if strings.HasPrefix(d.name, "RunStopFact.") {
			fields[d.name]++
		}
		if d.name == "RunStopFact.Sentence" || d.name == "RunStopFact.Phrase" || d.name == "RunStopFact.Label" {
			t.Fatalf("%s declares a field named after prose; the stop fact carries values and the interface words them", d.name)
		}
	}
	for _, name := range []string{"RunStopFact.Outcome", "RunStopFact.AnswerKept", "RunStopFact.ParkedQuestions", "RunStopFact.Reason"} {
		if fields[name] != 1 {
			t.Fatalf("RunStopFact does not declare %s exactly once (found %d)", name, fields[name])
		}
	}
	if len(fields) != 4 {
		t.Fatalf("RunStopFact declares %d fields (%v); the fact is an outcome, a draft flag, a count of questions and the agent's reason", len(fields), fields)
	}
	// Two of the four earn their place by their type, the same way ReportInfo.Elapsed does: a count is a
	// number and a draft is a yes-or-no, so no interface inherits another's words for either.
	fact := RunStopFact{}
	if got := reflect.TypeOf(fact.ParkedQuestions); got.Kind() != reflect.Int {
		t.Fatalf("RunStopFact.ParkedQuestions is %v, not a number", got)
	}
	if got := reflect.TypeOf(fact.AnswerKept); got.Kind() != reflect.Bool {
		t.Fatalf("RunStopFact.AnswerKept is %v, not a yes-or-no", got)
	}
}
