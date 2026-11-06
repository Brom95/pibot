package pi

import (
	"os"
	"strings"
	"unicode/utf8"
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
	"queue_update":         true,
	"server_error":         true,
	"auto_retry_end":       true,
	"done":                 true,
}

// worthJournaling answers whether one event type earns a record right now.
func worthJournaling(eventType string) bool {
	return agentEventsLogged || journalEventTypes[eventType]
}

// blockSummary renders a run block for one journal line: the first line of the block within a rune budget, and the
// size of what is not printed. The block body belongs to the chat, where the reader reads it; the journal only needs
// to say what kind of block went out and how big it was — which is exactly the question a thinking-block or a
// flood-shaped block asks.
func blockSummary(text string, budget int) string {
	summary := text
	suffix := ""
	if cut := strings.IndexByte(text, '\n'); cut >= 0 {
		summary = text[:cut]
		suffix = " (+more)"
	}
	trimmed := strings.TrimRight(summary, "\r")
	if utf8.RuneCountInString(trimmed+suffix) > budget {
		runes := []rune(trimmed)
		if budget > len(suffix)+1 {
			trimmed = string(runes[:budget-len(suffix)-1]) + "…"
		} else {
			trimmed = ""
		}
		summary = trimmed
	}
	return summary + suffix
}
