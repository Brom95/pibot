package pi

import (
	"os"
	"strings"
)

// What this file decides is what the journal gets. The measured reason it needs deciding: one ordinary hour on
// 2026-11-06 wrote 38 448 lines and 3.1 MB, 18 614 of them message_update — a record for every streamed delta, each
// written twice, once by the bus fan-out and once by the handler. A reader tracing a bug could not find the decisions
// without reading the stream first, so the journal had stopped being a record of what happened and had become a copy
// of what the reader watches in the chat anyway.
//
// The rule the tests around this file pin: a signal that changes the state of a run is a journal record; progress
// inside a state is not.

// agentEventsLogged is the operator's switch, read once at start. An operator who wants the stream — reproducing a
// delta the wrapper mishandled, or answering what the agent streamed at a given moment — sets PIBOT_LOG_AGENT_EVENTS=1
// in the systemd unit, and every event is recorded as it was before this file existed.
var agentEventsLogged = agentEventsLoggedFromEnv()

// agentEventsLoggedFromEnv reads the switch. Anything but a yes in the usual spellings keeps the journal quiet.
func agentEventsLoggedFromEnv() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("PIBOT_LOG_AGENT_EVENTS"))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

// journalEventTypes are the events that change what a run is: opened, closed, settled, started a turn, opened a
// message, ran a tool, moved the queue, went wrong. The names are the harness protocol's own, and the set excludes
// what the harness marks as partial output of an in-progress item — message_update and tool_execution_update — plus
// the model's thinking deltas, which reach the wrapper as message_update too.
var journalEventTypes = map[string]bool{
	"agent_start":          true,
	"agent_end":            true,
	"agent_settled":        true,
	"turn_start":           true,
	"turn_end":             true,
	"message_start":        true,
	"message_end":          true,
	"tool_execution_start": true,
	"tool_execution_end":   true,
	// The two ends of one compaction change what a run is — the reader is told the context is being
	// narrowed, and told how it ended — so both belong to the record of decisions, not to the stream.
	"compaction_start": true,
	"compaction_end":   true,
	"queue_update":     true,
	"server_error":     true,
	"auto_retry_end":   true,
	"done":             true,
}

// worthJournaling answers whether one event type earns a record right now.
func worthJournaling(eventType string) bool {
	return agentEventsLogged || journalEventTypes[eventType]
}
