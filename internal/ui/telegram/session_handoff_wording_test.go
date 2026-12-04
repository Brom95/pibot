package telegram

import (
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

// Row 5.2 of bridge-doors-and-session-handoff: the chat reads one line for each of the two facts the centre reports
// about an order - the session it opened, and the order it refused - and the words are this interface own. Red first
// the report reaches the chat with no words of its own: ReportLine answers the empty string for a kind the wording
// table does not know, which is how an unworded fact is refused here rather than arriving as a bare marker.
func TestTheChatReadsOneLineForEachHandOffFact(t *testing.T) {
	opened := ReportLine(contract.ReportInfo{Kind: contract.ReportSessionHandoffOpened})
	if opened == "" {
		t.Fatalf("a session opened by an ordered hand-off reaches the chat with no words of its own")
	}
	if !strings.Contains(opened, "ordered") {
		t.Fatalf("the line does not say what opened the session: %q", opened)
	}

	age := 40 * time.Second
	worded := humanInterval(age)
	if worded == "" {
		t.Fatalf("the age of an order has to travel as a measured interval, and humanInterval answers nothing for %v", age)
	}
	refused := ReportLine(contract.ReportInfo{Kind: contract.ReportSessionHandoffRefused, Elapsed: age})
	if refused == "" {
		t.Fatalf("an order refused for standing inside the window reaches the chat with no words of its own")
	}
	if !strings.Contains(refused, worded) {
		t.Fatalf("the refusal does not name the bound it stands inside: %q, want the interval %q", refused, worded)
	}
	// The bound and the reader control are named; no mechanism the centre invented reaches the reader as a word
	// of its own, and no name of a centre type or field belongs in a sentence.
	for _, invented := range []string{"session_handoff_refused", "ChatState", "handOffOrder", "HandoffSpentAt"} {
		if strings.Contains(refused, invented) || strings.Contains(opened, invented) {
			t.Fatalf("a sentence names the machinery %q instead of the fact and the control: %q / %q", invented, opened, refused)
		}
	}
}

// The other half of the guard: a kind this interface has not worded is not filled with a sentence invented at the
// moment it arrives. The empty answer is the deliberate shape - the agent status line is absent from the table for
// the same reason - and a test has to keep it deliberate.
func TestAReportKindWithoutWordsIsRefusedRatherThanInvented(t *testing.T) {
	if line := ReportLine(contract.ReportInfo{Kind: contract.ReportAgentStatus}); line != "" {
		t.Fatalf("an unworded report kind invented a sentence: %q", line)
	}
}
