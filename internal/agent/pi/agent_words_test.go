package pi

import (
	"strings"
	"testing"
)

// The two sentences this package speaks to the agent are agent-facing words, not reader-facing ones:
// they are never shown in a chat, and they are what the bridge has left the agent to say when the
// reader got nothing. They are pinned here because the row that uses them (12.6 and 12.7 of
// layered-module-architecture) asks the agent for words and refuses to invent them for it.
// The wording is the Master's own (2026-11-03): «You finished run without final message. Do you really
// finished it?» The ask names the message that never arrived and puts the question of whether the work is
// really done to the only party that knows the answer. It is not a demand for a recap, and it is not a
// request for another tool call: an agent whose work is genuinely unfinished is free to finish it.
func TestTheClosingAskNamesTheMissingMessageAndAsksWhetherTheRunReallyFinished(t *testing.T) {
	lowered := strings.ToLower(ClosingAsk)
	for _, needed := range []string{"without", "final message", "really finish"} {
		if !strings.Contains(lowered, needed) {
			t.Fatalf("the closing ask reads %q: it does not carry %q, which is the sentence the Master asked the agent to be asked with", ClosingAsk, needed)
		}
	}
	if !strings.Contains(lowered, "reader") {
		t.Fatalf("the closing ask reads %q: it never names the reader whose message is missing, so the agent has no reason to write one", ClosingAsk)
	}
}

// TestTheRestartNoticeSaysWhatPiOwnRecordCannotSay pins the reason 12.7 exists: pi does not persist a
// partial assistant message in the session record (docs/message-types.md), so a session reopened after
// the daemon died contains nothing about the turn the restart cut.
func TestTheRestartNoticeSaysWhatTheAgentOwnRecordCannotSay(t *testing.T) {
	lowered := strings.ToLower(RestartNotice)
	for _, needed := range []string{"restart", "not in your record"} {
		if !strings.Contains(lowered, needed) {
			t.Fatalf("the restart notice reads %q: it does not carry %q, which is the fact the session record does not hold", RestartNotice, needed)
		}
	}
}

// TestCarryRestartNoticeRefusesToGlueItselfOntoACommand: AgentFacingMessage keeps a message that
// starts with "/" unprefixed so pi own command detection keeps working, and the notice obeys the same
// rule instead of breaking it - it reports that it was not carried, which is what keeps the notice owed
// to the next work the bridge drives.
func TestCarryRestartNoticeRefusesToGlueItselfOntoACommand(t *testing.T) {
	carried, ok := CarryRestartNotice("What happened to the build?")
	if !ok || !strings.HasPrefix(carried, RestartNotice) || !strings.HasSuffix(carried, "What happened to the build?") {
		t.Fatalf("the notice was not carried in front of the agent message: ok=%v message=%q", ok, carried)
	}
	if got, carriedNow := CarryRestartNotice("/name quiet"); carriedNow || got != "/name quiet" {
		t.Fatalf("the notice was glued onto a slash command (%q, carried: %v); pi would stop seeing the command", got, carriedNow)
	}
}

// TestEndedWithNoWordsIsOnlyAFinishedEndingKeeps the ask away from endings that are not the case the
// row names: an errored run, an aborted one, or a run that did write an answer.
func TestEndedWithNoWordsIsOnlyAFinishedEnding(t *testing.T) {
	for _, stop := range []string{"stop", "end_turn", "end", "completed", "finalized", "eos", ""} {
		if !EndedWithNoWords(stop, "", "") {
			t.Fatalf("stop reason %q is one the agent finished on its own, and the row says such a run is given back to the agent", stop)
		}
	}
	for _, stop := range []string{"aborted", "error", "length", "toolUse"} {
		if EndedWithNoWords(stop, "", "") {
			t.Fatalf("stop reason %q is not a finished ending, and the ask must not fire for it", stop)
		}
	}
	if EndedWithNoWords("stop", "provider exploded", "") {
		t.Fatalf("a run that reported an error is not a run that finished without words")
	}
	if EndedWithNoWords("stop", "", "the answer is here") {
		t.Fatalf("a run that wrote an answer is not the case the row names")
	}
}
