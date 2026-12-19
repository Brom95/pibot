package telegram

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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
		contract.ReportContextCompacted, contract.ReportContextCompacting, contract.ReportContextCompactionCancelled,
		contract.ReportContextCompactionFailed,
		contract.ReportStepRetryStarted, contract.ReportStepRetryFinished,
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

// TestACompactionIsWordedInTheTenseOfItsStage is what the reader of a long operation gets to read
// about it, and it is the row this whole change exists to make true. Three things are pinned here,
// each of them a message the Master has already been sent or was about to be:
//
//   - a compaction still running is never worded as a finished one. "⏳ Context compacted" (worded
//     four summarizations were still running and none of them completed — the reader asked what had
//     arrived and had nothing to point at;
//   - a completion carries how long it took, because the reader waiting through minutes is owed the
//     measure and nobody else knows it: the centre measured the interval, this table says it in words;
//   - the wait that keeps going says so again with the elapsed time and names the way out.
func TestACompactionIsWordedInTheTenseOfItsStage(t *testing.T) {
	start := ReportLine(contract.ReportInfo{Kind: contract.ReportContextCompacting, Detail: "auto"})
	if !strings.Contains(start, "Preparing to compact the context") {
		t.Fatalf("a compaction that has begun is worded %q, which does not say the agent is at work", start)
	}
	if strings.Contains(start, "Context compacted") {
		t.Fatalf("a compaction the agent has not finished is worded in the past tense: %q", start)
	}

	done := ReportLine(contract.ReportInfo{Kind: contract.ReportContextCompacted, Elapsed: 159 * time.Second})
	if done != "⏳ Context compacted in 2 min 39 s" {
		t.Fatalf("the completion does not carry the interval the centre measured: %q", done)
	}
	if noMeasure := ReportLine(contract.ReportInfo{Kind: contract.ReportContextCompacted}); !strings.HasPrefix(noMeasure, "⏳ Context compacted") || strings.Contains(noMeasure, " in ") {
		t.Fatalf("a completion with no measured interval pretends one: %q", noMeasure)
	}

	ongoing := ReportLine(contract.ReportInfo{Kind: contract.ReportContextCompacting, Elapsed: 3 * time.Minute})
	if !strings.Contains(ongoing, "3 min") || !strings.Contains(ongoing, "/stop") {
		t.Fatalf("the repeat of a long wait says neither how long it has gone nor how to stop it: %q", ongoing)
	}

	if cut := ReportLine(contract.ReportInfo{Kind: contract.ReportContextCompactionCancelled}); !strings.Contains(cut, "interrupted") || strings.Contains(cut, "Context compacted") {
		t.Fatalf("a cancelled compaction is worded as if it had finished: %q", cut)
	}

	failed := ReportLine(contract.ReportInfo{Kind: contract.ReportContextCompactionFailed, Detail: "Auto-compaction failed: upstream said no"})
	if !strings.Contains(failed, "Context compaction failed") || !strings.Contains(failed, "Auto-compaction failed: upstream said no") {
		t.Fatalf("a failed compaction does not name the failure or does not carry the agent's own reason: %q", failed)
	}
}

// TestTheAgentsOwnReasonWordStopsAtThisInterface says why the reason value is not shown for the three
// kinds that carry it as a stage label. The message the Master read on 2026-11-07, three times over,
// was «⏳ Context compacted: threshold» — and «threshold» is how the agent names to itself the rule that
// fired, not a reason anyone can act on. The value keeps travelling in the payload for an interface
// that can use it; this one declines to read the agent's private vocabulary aloud to its reader.
func TestTheAgentsOwnReasonWordStopsAtThisInterface(t *testing.T) {
	for _, kind := range []contract.ReportKind{
		contract.ReportContextCompacting, contract.ReportContextCompacted, contract.ReportContextCompactionCancelled,
	} {
		line := ReportLine(contract.ReportInfo{Kind: kind, Detail: "threshold"})
		if strings.Contains(line, "threshold") {
			t.Fatalf("concept %q reaches the reader with the agent's internal reason word in it: %q", kind, line)
		}
		if line == "" {
			t.Fatalf("concept %q was declined along with its reason, so the reader is told nothing at all", kind)
		}
	}
}

// TestHumanIntervalSaysALengthInTheWordsThisInterfaceUses keeps the duration rendering honest at the
// edges a compaction actually produces: an hour and a minute without fake seconds, a short wait that
// is still a wait, and no interval at all saying nothing.
func TestHumanIntervalSaysALengthInTheWordsThisInterfaceUses(t *testing.T) {
	cases := []struct {
		in   time.Duration
		want string
	}{
		{0, ""},
		{-time.Second, ""},
		{400 * time.Millisecond, "less than a second"},
		{40 * time.Second, "40 s"},
		{159 * time.Second, "2 min 39 s"},
		{5 * time.Minute, "5 min"},
		{3661 * time.Second, "1 h 1 min"},
	}
	for _, c := range cases {
		if got := humanInterval(c.in); got != c.want {
			t.Fatalf("humanInterval(%v) = %q, want %q", c.in, got, c.want)
		}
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
	needles := []string{"compaction_start", "compaction_end", "auto_retry_start", "auto_retry_end", "summarization_retry_scheduled", "summarization_retry_attempt_start", "summarization_retry_finished"}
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

// TestEveryEndOfACompactionRendersInTheBatchThatTellsTheReaderHowItWent closes the half of the row that
// a wording table alone cannot prove: a concept with a sentence but no renderer reaches the reader as
// nothing, which is the same silence the incident was made of. Each of the four kinds goes through the
// batch path a report really travels, and the failure keeps the agent's own text after this interface's
// escaping — the reason is what the reader can act on, so a rendering that eats it is a lost cause.
func TestEveryEndOfACompactionRendersInTheBatchThatTellsTheReaderHowItWent(t *testing.T) {
	cases := []struct {
		info contract.ReportInfo
		want string
	}{
		{contract.ReportInfo{Kind: contract.ReportContextCompacting}, "Preparing to compact"},
		{contract.ReportInfo{Kind: contract.ReportContextCompacting, Elapsed: 159 * time.Second}, "compacting for 2 min 39 s"},
		{contract.ReportInfo{Kind: contract.ReportContextCompacted, Elapsed: 159 * time.Second}, "Context compacted in 2 min 39 s"},
		{contract.ReportInfo{Kind: contract.ReportContextCompactionCancelled}, "interrupted"},
		{contract.ReportInfo{Kind: contract.ReportContextCompactionFailed, Detail: "Auto-compaction failed: <upstream> said _no_"}, "Auto-compaction failed:"},
	}
	for _, c := range cases {
		block := &contract.Block{Kind: contract.BlockReport, Report: c.info}
		rendered, shown := RenderBatchBlock(block, 60)
		if !shown {
			t.Fatalf("a report of %q rendered as nothing, so the reader was told about a compaction that never reached their screen", c.info.Kind)
		}
		if rendered["type"] != "details" {
			t.Fatalf("a compaction report rendered as %v, want the collapsible footer every other report gets", rendered["type"])
		}
		if opened, _ := rendered["is_open"].(bool); opened {
			t.Fatalf("a compaction report opened itself in the reader's chat; a report travels collapsed")
		}
		// The escaper's backslashes are stripped before reading: this test is about which sentence the
		// reader can read, not about Telegram markup rules, which the escaper has its own tests for. The
		// markup characters are still in the input above, so the rendering is exercised on text that
		// would break a report which pasted agent text into Telegram markup unescaped.
		text := strings.ReplaceAll(richTextOf(t, rendered), "\\", "")
		if !strings.Contains(text, c.want) {
			t.Fatalf("the rendered report does not say %q to the reader: %q", c.want, text)
		}
	}
}

// richTextOf pulls the paragraph text out of the details block this interface mints for a report. It is
// the Telegram form of the sentence, escaping and all, so the assertions below read for wording that
// carries no Telegram markup character — which is also the point: this interface escapes the text it
// hands over, and it is not the report's wording that gets to decide whether a reader can read it.
func richTextOf(t *testing.T, rendered map[string]any) string {
	t.Helper()
	blocks, ok := rendered["blocks"].([]map[string]any)
	if !ok || len(blocks) == 0 {
		t.Fatalf("the report footer holds no paragraph block: %v", rendered["blocks"])
	}
	text, _ := blocks[0]["text"].(string)
	if text == "" {
		t.Fatalf("the report's paragraph block carries no text: %v", blocks[0])
	}
	return text
}
