package telegram

// Row 1.2 of a-blocked-wake-up-names-the-process-it-could-not-read: the sentence a conversation
// receives for a blocked wake-up carries the diagnosis the raise built - the process it started and
// what that process was doing while each state read waited - beside the control it already names.
// A reader who has to open the journal to learn whether the harness was alive or silent is not
// holding evidence the bridge already had.

import (
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

func TestABlockedWakeUpCarriesTheDiagnosisOfTheRaise(t *testing.T) {
	detail := "the harness raised for /media/brom/storage/Projects/personal/pibot answered no usable read of itself, twice " +
		"(started as pi --mode rpc --thinking high in /media/brom/storage/Projects/personal/pibot); " +
		"attempt 1 - probe asked at +0s and given 15s to answer, answered in 15.001s: the read get_state failed: pi rpc timeout: the harness did not answer the read: context deadline exceeded; " +
		"the process was alive and the channel answered with nothing; " +
		"attempt 2 - probe asked at +15.102s and given 8s to answer, answered in 8.002s: the read get_state failed: pi process exited while the request was waiting; the process had exited"
	line := ReportLine(contract.ReportInfo{
		Kind:    contract.ReportSelfRestartWakeBlocked,
		Detail:  detail,
		Control: "systemctl --user restart pibot.service",
		Elapsed: 58 * time.Second,
	})
	if line == "" {
		t.Fatal("a wake-up that could not open its session has no sentence")
	}
	for _, want := range []string{"started as pi --mode rpc", "the process was alive and the channel answered with nothing", "the process had exited", "attempt 1", "attempt 2", "given 15s to answer", "given 8s to answer"} {
		if !strings.Contains(line, want) {
			t.Errorf("the sentence for the blocked wake-up drops %q: %q", want, line)
		}
	}
}
