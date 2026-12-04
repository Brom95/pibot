package telegram

// The wording half of row 3.2 of restart-ends-the-host-and-stop-ends-the-bridge: the owed wake-up has a sentence,
// it carries the age of the ask, and - since row 6.10 of the-bridge-says-everything-in-english-and-says-less-on-a-restart
// - it carries the control itself rather than pointing at the journal where the same control is named.

import (
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

func TestTheOwedWakeUpIsWordedWithTheAgeOfTheAsk(t *testing.T) {
	line := ReportLine(contract.ReportInfo{Kind: contract.ReportSelfRestartWakeOwed, Elapsed: 90 * time.Second,
		Control: "systemctl --user restart pibot.service"})
	if line == "" {
		t.Fatal("the owed wake-up has no sentence: the centre says the debt is owed and the chat hears nothing")
	}
	if strings.Contains(line, IntervalSlot) {
		t.Fatalf("the age of the ask never reached the sentence: %q", line)
	}
	if !strings.Contains(line, "1") {
		t.Fatalf("the sentence carries no age a reader can count on: %q", line)
	}
	// Row 6.10 moved the control into the message. The reader was being sent to the journal for a
	// control the journal line beside the report already named literally, and a pointer is not something
	// he can pull from the chat he is reading.
	if strings.Contains(line, ControlSlot) {
		t.Fatalf("the control never reached the owed sentence: %q", line)
	}
	if !strings.Contains(line, "systemctl --user restart pibot.service") {
		t.Fatalf("the owed sentence names no control the reader can pull: %q", line)
	}
}
