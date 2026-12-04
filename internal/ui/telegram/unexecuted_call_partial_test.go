package telegram

import (
	"strings"
	"testing"
)

// The ending text the service journal printed at 12:12 on 2026-11-18 for the run that reached for a bare
// read: the tool-call markup, and nothing but it. Two things are asked of the delivery here, and both belong
// to the reader: the markup never reaches the chat, and prose written around the request survives the strip.
// The strip is what sendAnswerBlocks calls before any answer leaves this package.
func TestAnswerStripHoldsTheMeasuredCallShape(t *testing.T) {
	prose := "I will do the analysis after the reboot."
	markup := "<tool_call>\n<function=read>\n<parameter=path>\n/home/brom/.pi/agent/skills/ask-the-master/SKILL.md\n</parameter>\n</function>\n</tool_call>"
	stripped, names := harnessCallStripFromAnswer(prose + "\n" + markup)
	if strings.ContainsAny(stripped, "<") || strings.Contains(stripped, "tool_call") || strings.Contains(stripped, "function=read") {
		t.Fatalf("markup reached the reader: %q", stripped)
	}
	if !strings.Contains(stripped, prose) {
		t.Fatalf("the prose did not survive the strip: %q", stripped)
	}
	if len(names) != 1 || names[0] != "read" {
		t.Fatalf("the strip named %v, want the one call named read", names)
	}
}
