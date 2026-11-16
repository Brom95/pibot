package telegram

// The wording half of row 3.2 of restart-ends-the-host-and-stop-ends-the-bridge: the owed wake-up has a sentence,
// it carries the age of the ask, and it points at the journal for the unit and the control rather than inventing
// a name here.

import (
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

func TestTheOwedWakeUpIsWordedWithTheAgeOfTheAsk(t *testing.T) {
	line := ReportLine(contract.ReportInfo{Kind: contract.ReportSelfRestartWakeOwed, Elapsed: 90 * time.Second})
	if line == "" {
		t.Fatal("the owed wake-up has no sentence: the centre says the debt is owed and the chat hears nothing")
	}
	if strings.Contains(line, IntervalSlot) {
		t.Fatalf("the age of the ask never reached the sentence: %q", line)
	}
	if !strings.Contains(line, "1") {
		t.Fatalf("the sentence carries no age a reader can count on: %q", line)
	}
	if !strings.Contains(line, "журнал") && !strings.Contains(line, "журнале") {
		t.Fatalf("the sentence does not say where the unit and the control are named: %q", line)
	}
}
