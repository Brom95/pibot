package telegram

import (
	"strings"
	"testing"
)

// Row 2.2 of nested-call-names-are-answered-with-a-real-form: the reader's line stays the line it is today. The
// name carried into it is the doubled-underscore one read out of this project's own session file on 2026-11-18,
// where one run wrote three calls as text naming tools__read. The agent-side sentence got the new form; nothing
// about that form belongs in the reader's sentence.
func TestCallNotExecutedNoticeKeepsTheReaderLineForANestedName(t *testing.T) {
	const todayLine = "\U0001F6C1 The run asked for a tool named 'tools__read', and this session declares no tool of that name, so the bridge executed nothing and no answer came. What it thought and did is in the messages above; send your message again, or work where that tool is declared."
	line := CallNotExecutedNotice("tools__read")
	if line != todayLine {
		t.Errorf("the reader's line for a named call is no longer the sentence the table carries today.\nwant: %s\ngot:  %s", todayLine, line)
	}
	if strings.Contains(line, "tools.read(") {
		t.Errorf("the reader's line took the agent-side script form into his sentence: %s", line)
	}
}
