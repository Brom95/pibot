package pi

import (
	"strings"
	"testing"
)

// The operator's way back to the raw stream, and the noise it is a way back from.
//
// Measured over 12:00-13:00 on 2026-11-06, one ordinary hour of this daemon wrote 38 448 journal lines and
// 3.1 MB, 18 614 of them a record of a streamed delta. That is why the stream is off by default. It is also
// why the switch has to work: an operator reproducing a delta this reading mishandled, or answering what the
// agent streamed at a given moment, has to be able to ask for the stream again.
//
// The switch sits in this package since row 16.1 of layered-module-architecture moved the reading of the raw
// events here: a switch that records raw events belongs where the raw events still are, and the centre has
// been handed notices, where no switch can bring a delta back.

// TestTheJournalNoiseSwitchIsReadFromTheEnvironment keeps the switch a real switch: one environment name, read
// once, and an empty value that means the quiet journal rather than a second meaning of "off".
func TestTheJournalNoiseSwitchIsReadFromTheEnvironment(t *testing.T) {
	t.Setenv("PIBOT_LOG_AGENT_EVENTS", "1")
	if !rawEventLogOnFromEnv() {
		t.Fatalf("PIBOT_LOG_AGENT_EVENTS=1 did not ask for the stream, so the operator has no way back to it")
	}
	t.Setenv("PIBOT_LOG_AGENT_EVENTS", "")
	if rawEventLogOnFromEnv() {
		t.Fatalf("an empty switch asked for the stream, so the stream is back by default")
	}
}

// TestTheAgentEventSwitchRestoresTheStream is the way back itself: with the switch on, an event this reading
// says nothing about is still recorded — which is the whole point of the switch, since the events worth
// nothing to the journal are exactly the ones an operator reproducing a mishandled delta needs.
func TestTheAgentEventSwitchRestoresTheStream(t *testing.T) {
	restore := rawEventLogOn
	rawEventLogOn = true
	t.Cleanup(func() { rawEventLogOn = restore })
	logged := captureLog(t)

	NewRunReader().Read(map[string]any{"type": "message_update"})

	if n := linesNaming(logged.String(), "the live agent sent an event"); n != 1 {
		t.Fatalf("with the switch on, one raw event wrote %d records, want one:\n%s", n, logged.String())
	}
}

// TestAStreamedDeltaWritesNoRecordWhileTheJournalStaysQuiet is the default the measured noise produced: the
// reading stays silent about the stream, and the record of what a run did belongs to the centre that acts on
// it — written there once, with the conversation named.
func TestAStreamedDeltaWritesNoRecordWhileTheJournalStaysQuiet(t *testing.T) {
	restore := rawEventLogOn
	rawEventLogOn = false
	t.Cleanup(func() { rawEventLogOn = restore })
	logged := captureLog(t)

	NewRunReader().Read(map[string]any{"type": "message_update"})

	if n := linesNaming(logged.String(), "the live agent sent an event"); n != 0 {
		t.Fatalf("with the switch off, one streamed delta wrote %d records, want none:\n%s", n, logged.String())
	}
}

func linesNaming(out, want string) int {
	n := 0
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, want) {
			n++
		}
	}
	return n
}
