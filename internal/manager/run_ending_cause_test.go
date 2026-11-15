package manager

import (
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// Row 8.1 of openspec/changes/carry-agent-questions-to-the-interface.
//
// The adapter measures which ending a run reached (agentpi.EndingKind) and already names it to the agent in
// the closing ask. The interface reads the same ending, and until this row it measured it again from the
// text the run-end carried. design.md decision D8 sends the adapter's name instead, on the cause the event
// already carries, so the door signature stays as it is and only one place decides.

// piMarkupFixture is a tool call the harness wrote as text: pi reported stop "stop" and executed nothing,
// the shape measured on 2026-11-05 (the turn at 08:14:39, Telegram message 18822).
const piMarkupFixture = "<tool_call>\n<function=read>\n<parameter=path>\n/path/to/SKILL.md\n</parameter>\n</function>\n</tool_call>"

// closingSpentSession builds a session whose closing ask is already spent, so an ending is not held for the
// ask: the run reports its end straight away and the test reads the cause the interface is handed.
func closingSpentSession(t *testing.T) (*Session, chan contract.Event) {
	t.Helper()
	_, s, out := askTestSession(t, newAskRecorder())
	s.closingAskUsed = closingAskChainLimit
	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
	return s, out
}

func TestTheRunEndCarriesTheUnexecutedCallKindToTheInterface(t *testing.T) {
	s, out := closingSpentSession(t)

	s.feedHarnessEvent(assistantEnd("stop", piMarkupFixture))

	ev := waitRunClosing(t, out, true, "the run_end that carries the measured ending")
	if want := contract.StopCause(contract.RunEndingCallNotExecuted); ev.Cause != want {
		t.Errorf("run_end carried cause %q, want %q: the interface re-measures an ending the adapter already named", ev.Cause, want)
	}
}

func TestTheRunEndCarriesTheNoWordsKindToTheInterface(t *testing.T) {
	s, out := closingSpentSession(t)

	s.feedHarnessEvent(assistantEnd("end_turn", ""))

	ev := waitRunClosing(t, out, true, "the run_end that carries the measured ending")
	if want := contract.StopCause(contract.RunEndingWithoutAnswerWords); ev.Cause != want {
		t.Errorf("run_end carried cause %q, want %q", ev.Cause, want)
	}
}

// TestAnEndingTheAdapterDidNotNameKeepsItsOwnCause is the half that keeps the row honest: the cause is the
// adapter's name only where the adapter measured an ending. A run the reader stopped, and a stream that
// died without reporting a stop reason at all, are not the adapter's two kinds, and the interface's rule
// for them - an unrecognised reason is an interruption, never a finished answer - still has to be reachable.
func TestAnEndingTheAdapterDidNotNameKeepsItsOwnCause(t *testing.T) {
	for _, c := range []struct {
		name       string
		stopReason string
		want       contract.StopCause
	}{
		{"a run the reader stopped", "user_stopped", "user_stopped"},
		{"a run pi aborted", "aborted", "aborted"},
		{"an ending that reported no stop reason", "", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, out := closingSpentSession(t)

			s.feedHarnessEvent(assistantEnd(c.stopReason, ""))

			ev := waitRunClosing(t, out, true, "the run_end of "+c.name)
			if ev.Cause != c.want {
				t.Errorf("run_end carried cause %q, want %q", ev.Cause, c.want)
			}
		})
	}
}
