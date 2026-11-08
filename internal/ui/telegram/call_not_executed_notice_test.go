package telegram

import (
	"strings"
	"testing"
)

// openspec/changes/the-run-reached-for-a-tool-it-was-not-given, decision D2: the reader's closing line names
// the tool the run reached for, because "send your message again" is exactly what reproduces the ending -
// the run reaches for the same tool again and the bridge executes nothing again.

func TestCallNotExecutedNoticeNamesTheToolTheRunReachedFor(t *testing.T) {
	line := CallNotExecutedNotice("read")
	if !strings.Contains(line, "'read'") {
		t.Errorf("the reader's line does not name the tool: %q", line)
	}
	if !strings.Contains(line, "declares no tool of that name") {
		t.Errorf("the reader's line does not say what is wrong with the name: %q", line)
	}
	if strings.Contains(line, "<function=") || strings.Contains(line, "<tool_call>") {
		t.Errorf("the reader's line carries the markup itself: %q", line)
	}
}

// No name read, nothing named: the table sentence stays, and the bridge invents no tool.
func TestCallNotExecutedNoticeInventsNoTool(t *testing.T) {
	for _, name := range []string{"", "   "} {
		if got := CallNotExecutedNotice(name); got != Sentence(RunClosedCallNotExecuted) {
			t.Errorf("CallNotExecutedNotice(%q) reworded the table sentence: %q", name, got)
		}
	}
}

// The other closing line is not this one: a run that wrote no words is told about no tool it never reached
// for.
func TestTheNoWordsLineCarriesNoToolName(t *testing.T) {
	if CallNotExecutedNotice("read") == Sentence(RunClosedWithoutAnswer) {
		t.Fatal("the two endings share one line again")
	}
}
