package telegram

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// TestTheReportConceptIsWordedHereAndNotInherited is row 4.10: the report concept - the agent narrowed
// its context, it is retrying the step it failed, it is retrying the step that shortens its context -
// reaches this interface as a kind plus values, and the sentence is produced from this package's own
// table. Two things have to hold for the chain the Master described to mean anything: every concept the
// adapter can name has a word here, and the values the agent gave (an attempt number, its own reason or
// error text) travel through unchanged rather than being reworded into something the reader cannot trace.
func TestTheReportConceptIsWordedHereAndNotInherited(t *testing.T) {
	kinds := []contract.ReportKind{
		contract.ReportContextCompacted, contract.ReportStepRetryStarted, contract.ReportStepRetryFinished,
		contract.ReportSummaryRetryScheduled, contract.ReportSummaryRetryStarted, contract.ReportSummaryRetryFinished,
	}
	for _, kind := range kinds {
		line := ReportLine(contract.ReportInfo{Kind: kind})
		if line == "" {
			t.Fatalf("concept %q reaches this interface with no word for it, so the reader is told nothing", kind)
		}
		if strings.Contains(line, string(kind)) {
			t.Fatalf("the line for %q is the concept name printed out (%q), not a reader-facing sentence", kind, line)
		}
	}
	withValues := ReportLine(contract.ReportInfo{Kind: contract.ReportStepRetryStarted, Attempt: 3, Detail: "upstream said no"})
	if !strings.Contains(withValues, "3") || !strings.Contains(withValues, "upstream said no") {
		t.Fatalf("the values the agent gave did not survive the wording: %q", withValues)
	}
	if ReportLine(contract.ReportInfo{Kind: contract.ReportKind("something-new")}) != "" {
		t.Fatalf("an unknown concept produced a line, which lets a missing word read as a real report")
	}
}

// TestTheInterfacesWordsDoNotKnowTheAgentsEventNames is the other half of the chain: this package must
// not know how pi called the event. If an event name survives into the interface that words reports,
// the adapter is not a translator at all - the agent's private vocabulary is doing the wording from
// inside another package, and a second interface inherits it.
func TestTheInterfacesWordsDoNotKnowTheAgentsEventNames(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("the scan could not read this package: %v", err)
	}
	needles := []string{"compaction_start", "auto_retry_start", "auto_retry_end", "summarization_retry_scheduled", "summarization_retry_attempt_start", "summarization_retry_finished"}
	var found []string
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || strings.HasSuffix(name, "_test.go") || !strings.HasSuffix(name, ".go") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(".", name))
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
		t.Fatalf("the interface knows the agent's own event names, which means the adapter translated nothing: %v", found)
	}
}
