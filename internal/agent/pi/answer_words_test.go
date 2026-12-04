package pi

import (
	"strings"
	"testing"
)

// TestMarkupOnlyTextIsNotAnAnswerForTheClosingAsk is measured from the live journal of 2026-11-03: three
// runs closed with their text set to the tool-call markup itself (draft 4 at 16:08:22, draft 6 at 16:15:41,
// draft 7 at 16:17:45). The model on this daemon routes tool calls through text, so the harness puts the
// call markup into the assistant text, and a run that ended mid-call looked answered to the rule: no
// closing ask, and the reader was handed the markup as the answer. Machinery is not prose.
func TestMarkupOnlyTextIsNotAnAnswerForTheClosingAsk(t *testing.T) {
	for _, markup := range []string{
		"<tool_call>\n<function=tools__bash>\n<parameter=command>\nls\n</parameter>\n</function>\n</tool_call>",
		"<tool_call>\n<function=tools__codemode>\n<parameter=code>\n// @options: timeout",
		"<tool_call>\n<function=tools__bash>",
		"🏁 The run ended without writing an answer. What it thought and did is in the messages above; send your message again to get the answer.",
	} {
		if words := AnswerWords(markup); words != "" {
			t.Fatalf("AnswerWords(%q) left %q: a run whose only text is tool-call markup, or the own notice of this bridge that it wrote no answer, did not write an answer", markup, words)
		}
		if !EndedWithNoWords("stop", "", markup) {
			t.Fatalf("EndedWithNoWords took %q for an answer: the closing ask would never be asked, and the reader would be handed the markup as the reply of the run", markup)
		}
	}
}

// TestWordsBesideMarkupStillCountAsAnAnswer keeps the rule from swallowing a run that did write: markup
// is removed, and what survives of the text is what the reader was given.
func TestWordsBesideMarkupStillCountAsAnAnswer(t *testing.T) {
	text := "Everything is done.\n<tool_call>\n<function=tools__bash>\n<parameter=command>\nls\n</parameter>\n</function>\n</tool_call>"
	words := AnswerWords(text)
	if words == "" {
		t.Fatalf("AnswerWords dropped the real answer together with the markup: %q", text)
	}
	if !strings.Contains(words, "Everything") {
		t.Fatalf("AnswerWords kept %q instead of the words the reader was written for", words)
	}
	if EndedWithNoWords("stop", "", text) {
		t.Fatalf("a run that wrote %q was read as having written nothing", text)
	}
}
