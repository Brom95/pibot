package pi

import (
	"log"
	"os"
	"strings"
)

// The operator's way back to the raw event stream, and why it lives on this side.
//
// The switch existed in the centre, next to the rule about what the journal gets, because that is where
// the events arrived. Row 16.1 of layered-module-architecture moved the reading of those events here, and
// a switch that logs a thing must sit where the thing is still visible: the centre now sees closed
// notices, and no amount of switching there would bring a delta back.
//
// What the switch does not restore is the centre's record of the signals it acts on — those are written by
// the centre from the notices it received, with the conversation named, and they are never doubled by a
// line from here.

// rawEventLogOn is read once, at the start of the process: an operator reproducing a delta the reading
// mishandled sets PIBOT_LOG_AGENT_EVENTS=1 in the systemd unit and gets every event this side receives.
var rawEventLogOn = rawEventLogOnFromEnv()

// rawEventLogOnFromEnv reads the switch. Anything but a yes in the usual spellings keeps the stream out
// of the journal, which is the default the measured noise produced: 38 448 lines and 3.1 MB in one ordinary
// hour on 2026-11-06, 18 614 of them a record of a streamed delta.
func rawEventLogOnFromEnv() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("PIBOT_LOG_AGENT_EVENTS"))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

// logRawEvent writes one raw event record when the operator asked for the stream, and nothing when the
// journal is to stay a record of decisions rather than a copy of the chat. It is the one door this side's
// raw-event noise goes through, so every call site reads the same rule.
func logRawEvent(eventType string) {
	if rawEventLogOn {
		log.Printf("pibot: the live agent sent an event: type=%q", eventType)
	}
}
