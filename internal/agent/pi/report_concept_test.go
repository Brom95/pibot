package pi

import (
	"os"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// TestThePiAdapterNamesTheReportConceptAndCarriesNoSentence is row 4.9: pi's own status events
// (compaction, a retry of the answer step, a retry of the step that shortens context) are the agent
// adapter's private knowledge, and what it hands the centre is a concept kind plus the values the agent
// gave - not a sentence. The contract says it plainly: a kind is a concept, its value is a name and never
// a sentence, because shared vocabulary carrying prose would force one interface's words onto every other
// one. Today reportText spells English sentences straight into Block.Text, so the adapter is the place
// where a reader's wording is decided, and a second interface would inherit Telegram-side words it never
// chose. Red here means exactly that.
func TestThePiAdapterNamesTheReportConceptAndCarriesNoSentence(t *testing.T) {
	cases := []struct {
		event   map[string]any
		want    contract.ReportKind
		attempt int
		detail  string
	}{
		{map[string]any{"type": "compaction_start", "reason": "manual"}, contract.ReportContextCompacting, 0, "manual"},
		// The two ends of one operation are two concepts, and the tense is the whole point: the start
		// says the agent is working, the end says how it ended. Which of the three endings pi meant is
		// read from the fields pi itself branches on — `aborted`, `errorMessage`, `result`.
		{map[string]any{"type": "compaction_end", "reason": "manual", "result": map[string]any{"summary": "s", "tokensBefore": float64(140000)}, "aborted": false, "willRetry": false}, contract.ReportContextCompacted, 0, "manual"},
		{map[string]any{"type": "compaction_end", "reason": "manual", "aborted": true, "willRetry": false}, contract.ReportContextCompactionCancelled, 0, "manual"},
		{map[string]any{"type": "compaction_end", "reason": "auto", "aborted": false, "willRetry": false, "errorMessage": "Auto-compaction failed: upstream said no"}, contract.ReportContextCompactionFailed, 0, "Auto-compaction failed: upstream said no"},
		// A retry pi scheduled decides nothing about the stage: the continuation opens its own start
		// event and its own end event will speak for itself.
		{map[string]any{"type": "compaction_end", "reason": "auto", "result": map[string]any{"summary": "s"}, "aborted": false, "willRetry": true}, contract.ReportContextCompacted, 0, "auto"},
		{map[string]any{"type": "auto_retry_start", "attempt": float64(2), "errorMessage": "upstream said no"}, contract.ReportStepRetryStarted, 2, "upstream said no"},
		{map[string]any{"type": "auto_retry_end"}, contract.ReportStepRetryFinished, 0, ""},
		{map[string]any{"type": "summarization_retry_scheduled"}, contract.ReportSummaryRetryScheduled, 0, ""},
		{map[string]any{"type": "summarization_retry_attempt_start"}, contract.ReportSummaryRetryStarted, 0, ""},
		{map[string]any{"type": "summarization_retry_finished"}, contract.ReportSummaryRetryFinished, 0, ""},
	}
	for _, c := range cases {
		block := ReportBlock(c.event)
		if block == nil {
			t.Fatalf("event %v produced no block at all, so the reader is told nothing about it", c.event["type"])
		}
		if block.Kind != contract.BlockReport {
			t.Fatalf("event %v produced kind %q, want a report block", c.event["type"], block.Kind)
		}
		if block.Report.Kind != c.want {
			t.Fatalf("event %v carried concept %q, want %q", c.event["type"], block.Report.Kind, c.want)
		}
		if block.Report.Attempt != c.attempt {
			t.Fatalf("event %v carried attempt %d, want %d", c.event["type"], block.Report.Attempt, c.attempt)
		}
		if block.Report.Detail != c.detail {
			t.Fatalf("event %v carried detail %q, want %q - the agent's own value, passed through", c.event["type"], block.Report.Detail, c.detail)
		}
		if block.Text != "" {
			t.Fatalf("event %v arrived as a spelled sentence %q, which is the adapter doing an interface's job: a concept kind and values, not prose", c.event["type"], block.Text)
		}
	}
}

// TestAnEndTheAgentNeverReportedNamesNoConcept is the clause «An operation that never ended never
// claims to have», applied to the wire: an end event carrying none of the three fields pi writes —
// no result, no abort, no error — says nothing, and a concept invented for it would be this daemon
// announcing a narrowing it never measured. No block is the correct answer, so the reader is not
// told a completion, and the session's own clock keeps saying the wait is a wait.
func TestAnEndTheAgentNeverReportedNamesNoConcept(t *testing.T) {
	for _, ev := range []map[string]any{
		{"type": "compaction_end"},
		{"type": "compaction_end", "reason": "auto", "willRetry": true},
		{"type": "compaction_end", "reason": "auto", "errorMessage": "   "},
	} {
		if block := ReportBlock(ev); block != nil {
			t.Fatalf("an end event carrying nothing named a concept %q; an ending the agent did not describe must not be announced", block.Report.Kind)
		}
	}
}

// TestNoReadersSentenceIsSpelledInTheAgentAdapter is the scan row 4.9 asks for: the sentences a reader
// sees must not live in the agent adapter at all. It reads the package's own sources - not its tests - and
// names every report sentence found there, so spelling one back in fails a test instead of a chat.
func TestNoReadersSentenceIsSpelledInTheAgentAdapter(t *testing.T) {
	dir := "."
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("the scan could not read the agent adapter package: %v", err)
	}
	needles := []string{
		"Context compacted", "Retrying (attempt", "Retry completed",
		"Summarization retry scheduled", "Summarization retry attempt started", "Summarization retry finished",
	}
	var found []string
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || strings.HasSuffix(name, "_test.go") || !strings.HasSuffix(name, ".go") {
			continue
		}
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("the scan could not read %s: %v", name, err)
		}
		for _, needle := range needles {
			if strings.Contains(string(raw), needle) {
				found = append(found, name+": "+needle)
			}
		}
	}
	if len(found) > 0 {
		t.Fatalf("the agent adapter spells reader-facing sentences, which belongs in an interface table: %v", found)
	}
}
