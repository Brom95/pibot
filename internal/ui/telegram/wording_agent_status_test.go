package telegram

import (
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// The Master ruled on 2026-11-03 that the agent's own status line is not to be relayed to him as
// a report: what the agent side hands over as its status arrives through the adapter already
// mangled, and a sentence prefixed to mangled text only makes the message look intentional. This
// is not the same as silencing the agent's other one-way notice, and the test below says so by
// keeping that one worded: what is declined is the status line, not the reader's right to be told
// what the agent did. Row 12.2 is where agent status is meant to reach a reader at all - as one
// live line rather than as messages arriving in the middle of a stream - so the concept is not
// dropped, it is delivered somewhere else.

func TestTheInterfaceDoesNotRelayTheAgentsOwnStatusLineAsAReport(t *testing.T) {
	line := ReportLine(contract.ReportInfo{Kind: contract.ReportAgentStatus, Detail: "🤖 model=opus ctx=14% ⏱ 3m"})
	if line != "" {
		t.Fatalf("this interface words the agent's own status line into a report %q, which the Master asked not to relay - a prefix sentence glued onto text the adapter already mangled reads as a deliberate message", line)
	}
}

func TestDecliningTheAgentStatusLineDoesNotSilenceWhatElseTheAgentTold(t *testing.T) {
	kinds := []contract.ReportKind{
		contract.ReportContextCompacted, contract.ReportContextCompacting,
		contract.ReportContextCompactionCancelled, contract.ReportContextCompactionFailed,
		contract.ReportStepRetryStarted, contract.ReportStepRetryFinished,
		contract.ReportSummaryRetryScheduled, contract.ReportSummaryRetryStarted, contract.ReportSummaryRetryFinished,
		contract.ReportAgentNotice,
	}
	for _, kind := range kinds {
		line := ReportLine(contract.ReportInfo{Kind: kind})
		if line == "" {
			t.Fatalf("concept %q reached the reader with no word for it after the agent status line was declined: %v", kind, kinds)
		}
	}
}
