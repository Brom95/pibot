package telegram

// Row 2.2 of the-self-restart-wake-up-opens-its-session: the sentence for a wake-up whose raise gave up
// carries the control the reader can pull, and the reason the harness gave is passed through as a value.

import (
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

func TestABlockedWakeUpIsWordedWithTheControlTheReaderHas(t *testing.T) {
	line := ReportLine(contract.ReportInfo{
		Kind:    contract.ReportSelfRestartWakeBlocked,
		Detail:  "the harness raised for /media/brom/storage/Projects/personal/pibot answered no usable read of itself, twice; attempt 1 - the read get_state failed",
		Control: "systemctl --user restart pibot.service",
		Elapsed: 90 * time.Second,
	})
	if line == "" {
		t.Fatal("a wake-up that could not open its session has no sentence")
	}
	if strings.Contains(line, ControlSlot) {
		t.Fatalf("the control never reached the sentence: %q", line)
	}
	if !strings.Contains(line, "systemctl --user restart pibot.service") {
		t.Fatalf("the sentence names no control the reader can pull: %q", line)
	}
	if !strings.Contains(line, "get_state") {
		t.Fatalf("the reason the harness gave never reached the reader: %q", line)
	}
}
