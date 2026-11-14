package telegram

// Row 8.4 of the-agent-restarts-its-own-host: the two lines of a self-restart are this package's sentences, and
// the age of the window is a value the interface lays into one of them. The reader chose the visible half of the
// act («одна строка с причиной: с возрастом окна и тем, кто его попросил»), and a sentence that says how long ago
// an ask was accepted is a different sentence from one that says only that the agent woke - which is why the
// wake-up concept has two codes here and the bridge spells neither.

import (
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

func TestTheTwoSelfRestartLinesAreWordedHereAndNotInTheCentre(t *testing.T) {
	ended := ReportLine(contract.ReportInfo{Kind: contract.ReportSelfRestartHostEnded})
	if ended == "" {
		t.Fatal("this interface has no word for a host that ended by its reader's own ask: the conversation is left with nothing, which is the act of 2026-11-14 20:42:05")
	}
	if !strings.Contains(ended, "по твоей заявке") {
		t.Fatalf("the ending line does not name whose act this was: %q", ended)
	}
	if strings.Contains(ended, IntervalSlot) {
		t.Fatalf("the ending line carries an unfilled interval slot: %q", ended)
	}

	woke := ReportLine(contract.ReportInfo{Kind: contract.ReportSelfRestartWakeUp})
	if woke == "" {
		t.Fatal("this interface has no word for an agent woken by the ask its reader made")
	}
	if strings.Contains(woke, IntervalSlot) {
		t.Fatalf("the untimed wake-up line carries an interval slot: %q", woke)
	}
	if woke == ended {
		t.Fatalf("the ending and the wake-up are one sentence, and a reader shown one word for two facts is shown a sentence the bridge cannot prove: %q", woke)
	}
}

// TestTheWakeUpLineNamesTheAgeOfTheWindowItWasGiven measures the choice the reader tapped: the age of the window
// stands beside the wake-up. The age is a duration the bridge measured - the moment the ask was accepted against
// this wake-up - and never a sentence the centre wrote.
func TestTheWakeUpLineNamesTheAgeOfTheWindowItWasGiven(t *testing.T) {
	age := 5*time.Minute + 12*time.Second
	aged := ReportLine(contract.ReportInfo{Kind: contract.ReportSelfRestartWakeUp, Elapsed: age})
	untimed := ReportLine(contract.ReportInfo{Kind: contract.ReportSelfRestartWakeUp})
	if aged == untimed {
		t.Fatalf("a wake-up with an age measured is worded exactly like one without: %q", aged)
	}
	if strings.Contains(aged, IntervalSlot) {
		t.Fatalf("the age was measured but never laid into the sentence, slot left standing: %q", aged)
	}
	want := humanInterval(age)
	if want == "" || !strings.Contains(aged, want) {
		t.Fatalf("the wake-up line %q does not carry the age this package renders for %v (%q)", aged, age, want)
	}
	if !strings.Contains(aged, "заявк") {
		t.Fatalf("the age is named but not what the age of is - whose ask, and when it was accepted: %q", aged)
	}
}
