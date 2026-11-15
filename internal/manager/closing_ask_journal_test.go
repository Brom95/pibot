package manager

import (
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// openspec/changes/the-run-reached-for-a-tool-it-was-not-given, decision D4: the journal line that records
// this ending carries the tool name, so a reader diagnosing from the log sees which name the run reached for
// instead of being told that a request travelled as text.

func TestTheJournalNamesTheToolTheRunReachedFor(t *testing.T) {
	logs := captureLog(t)
	asks := newAskRecorder()
	_, s, _ := askTestSession(t, asks)

	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
	s.feedHarnessEvent(assistantEnd("stop", "<tool_call>\n<function=read>\n<parameter=path>\n/x/SKILL.md\n</parameter>\n</function>\n</tool_call>"))
	waitForAsks(t, asks, 1)

	if countLines(logs, "run closed with no answer") != 1 {
		t.Fatalf("the ending was not journalled once: %s", logs.String())
	}
	if !strings.Contains(logs.String(), "kind="+contract.RunEndingCallNotExecuted+" tool=read") {
		t.Errorf("the journal line lost the name the run reached for: %s", logs.String())
	}
}

// A request whose text carries no readable name is journalled without a tool clause: the log records the
// measurement that was made, and an empty name is not a tool.
func TestTheJournalSpeaksNoToolItDidNotRead(t *testing.T) {
	logs := captureLog(t)
	asks := newAskRecorder()
	_, s, _ := askTestSession(t, asks)

	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
	s.feedHarnessEvent(assistantEnd("stop", "<tool_call>\n<parameter=code>\nreturn 1;\n</parameter>\n</tool_call>"))
	waitForAsks(t, asks, 1)

	if countLines(logs, "run closed with no answer") != 1 {
		t.Fatalf("the ending was not journalled once: %s", logs.String())
	}
	if strings.Contains(logs.String(), " tool=") {
		t.Errorf("the journal line named a tool the text never carried: %s", logs.String())
	}
}

// The bound on how often runs in a row are asked is the bound the code stated before this change: naming the
// tool makes the ask useful, it does not make the bridge ask more often. closing_ask_settle_test.go drives
// the same bound through ordinary no-words endings; this drives it through the endings that name a tool.
func TestANamedToolDoesNotWidenTheChainOfAsks(t *testing.T) {
	asks := newAskRecorder()
	_, s, _ := askTestSession(t, asks)
	markup := "<tool_call>\n<function=read>\n<parameter=path>\n/x\n</parameter>\n</function>\n</tool_call>"

	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
	s.feedHarnessEvent(assistantEnd("stop", markup))
	waitForAsks(t, asks, 1)
	s.feedHarnessEvent(assistantEnd("stop", markup))

	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
	s.feedHarnessEvent(assistantEnd("stop", markup))
	waitForAsks(t, asks, closingAskChainLimit)

	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
	s.feedHarnessEvent(assistantEnd("stop", markup))
	waitForAsks(t, asks, closingAskChainLimit)

	if asks.count() != closingAskChainLimit {
		t.Fatalf("the agent was asked %d times (%v); the bound is %d", asks.count(), asks.all(), closingAskChainLimit)
	}
}
