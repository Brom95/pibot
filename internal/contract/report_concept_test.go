package contract

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

// TestReportConceptCarriesNoSentence is row 4.8's guard. A mid-run status report crosses a
// boundary as a concept - what happened, which attempt, and the agent's own reason or error -
// and never as a finished sentence, because the words a reader reads belong to the interface
// that shows them, and the same report reaching two interfaces is worded twice.
//
// The guard is mechanical in three parts: a kind's value must not be the implementing agent's
// own event name (the ban lists already reject those, and the six pi status events were added
// to them for this row), a kind's value must not be a sentence (a name in the shared vocabulary
// has no space in it), and the report's fields must carry values rather than wording - a field
// named after a piece of prose is how a sentence sneaks back in.
func TestReportConceptCarriesNoSentence(t *testing.T) {
	kinds := []ReportKind{
		ReportContextCompacted, ReportContextCompacting, ReportContextCompactionCancelled, ReportContextCompactionFailed,
		ReportStepRetryStarted, ReportStepRetryFinished,
		ReportSummaryRetryScheduled, ReportSummaryRetryStarted, ReportSummaryRetryFinished,
	}
	if len(kinds) != 9 {
		t.Fatalf("the report concept names %d kinds, not the nine a run can report", len(kinds))
	}
	for _, kind := range kinds {
		if problem := reportKindProblem(kind); problem != "" {
			t.Fatalf("report kind %q is not a shared concept: %s", kind, problem)
		}
	}

	// The same guard against the three shapes a later leg would be tempted to write instead.
	for _, bad := range []ReportKind{
		ReportKind("compaction_start"), ReportKind("auto_retry_start"), ReportKind("summarization_retry_finished"),
		ReportKind("Retrying (attempt 3)"), ReportKind("Context compacted (reason: threshold)"), ReportKind(""),
	} {
		if problem := reportKindProblem(bad); problem == "" {
			t.Fatalf("a report kind %q was accepted; it names the agent's own event or spells a sentence", bad)
		}
	}

	// And the ban list is what rejects a kind that is really the implementation's own event
	// renamed into a constant. The synthetic declaration is exactly what a later leg might write.
	var caught []string
	for _, leak := range checkVocabulary([]declaredName{
		{kind: "const", name: "ReportPiEvent", value: "summarization_retry_attempt_start", site: "synthetic"},
		{kind: "const", name: "ReportPiEventName", value: "auto_retry_end", site: "synthetic"},
	}) {
		caught = append(caught, leak.decl.name+":"+leak.word)
	}
	if len(caught) != 2 {
		t.Fatalf("the ban list reported %v; both constant values above are the agent's own event names and both must be reported", caught)
	}
}

// reportKindProblem names why a report kind is not a shared concept, or "" when it is one.
func reportKindProblem(kind ReportKind) string {
	value := string(kind)
	if value == "" {
		return "it names nothing"
	}
	if strings.Contains(value, " ") {
		return "it carries a sentence, and a sentence in shared vocabulary is one interface's wording forced on the others"
	}
	for _, banned := range agentProtocolVocabulary {
		if strings.EqualFold(value, banned) {
			return "it is the agent implementation's own event name, which stops at the adapter that translates it"
		}
	}
	return ""
}

// TestReportInfoCarriesValuesNotWording pins the shape the row asks for: a kind, a number and
// the agent's own detail value. The fields are read off the real struct so the check cannot pass
// on a wish.
func TestReportInfoCarriesValuesNotWording(t *testing.T) {
	info := ReportInfo{Kind: ReportStepRetryStarted, Attempt: 2, Detail: "upstream returned 502"}
	if info.Kind != ReportStepRetryStarted {
		t.Fatalf("a report lost its kind: %q", info.Kind)
	}
	if info.Attempt != 2 {
		t.Fatalf("a report lost its attempt number: %d", info.Attempt)
	}
	if info.Detail != "upstream returned 502" {
		t.Fatalf("a report lost the detail the agent gave: %q", info.Detail)
	}
	// The fields are the concept: a kind, a number, the agent's own value. A field named after prose
	// is how a sentence sneaks back in, so the set is closed rather than open to additions.
	fields := map[string]int{}
	for _, d := range collectDeclaredNames(t) {
		if strings.HasPrefix(d.name, "ReportInfo.") {
			fields[d.name]++
		}
		if d.name == "ReportInfo.Sentence" || d.name == "ReportInfo.Phrase" || d.name == "ReportInfo.Label" {
			t.Fatalf("%s declares %s, a field named after prose; the report concept carries values and the interface words them", d.kind, d.name)
		}
	}
	for _, name := range []string{"ReportInfo.Kind", "ReportInfo.Attempt", "ReportInfo.Detail", "ReportInfo.Elapsed", "ReportInfo.Control"} {
		if fields[name] != 1 {
			t.Fatalf("ReportInfo does not declare %s exactly once (found %d)", name, fields[name])
		}
	}
	if len(fields) != 5 {
		t.Fatalf("ReportInfo declares %d fields (%v); the concept is a kind, an attempt number, a detail value, a measured interval and the control the reader can pull", len(fields), fields)
	}
	// The fourth field arrived with the-bridge-waits-out-a-compaction and is worth naming: an
	// operation that ran long carries how long it ran, and the bridge is the one party that measured
	// it. It earns its place by being a duration, so no interface inherits another's words for it;
	// a field holding "3 minutes" as text would be a sentence wearing a value's clothes.
	if got := reflect.TypeOf(ReportInfo{}.Elapsed); got != reflect.TypeOf(time.Duration(0)) {
		t.Fatalf("ReportInfo.Elapsed is %v, not a time.Duration: a value is fine, a pre-rendered string would be one interface's sentence worn as a value", got)
	}
	declared := map[string]bool{}
	for _, d := range collectDeclaredNames(t) {
		declared[d.name] = true
	}
	for _, name := range []string{"ReportInfo.Kind", "ReportInfo.Attempt", "ReportInfo.Detail", "Block.Report"} {
		if !declared[name] {
			t.Fatalf("internal/contract does not declare %s, which the report concept needs", name)
		}
	}
}
