package pi

import (
	"strings"
	"testing"
)

// TestTheEndingThatCarriedACallInTextIsNamedAsThat is measured from the live journal of 2026-11-05: the
// turn at 08:08:20 and the turn at 08:14:39 each closed with the assistant text holding the tool-call
// markup and nothing else, pi reported stopReason "stop" and executed nothing, and the bridge read both
// endings as "no answer". The agent was then told it had finished the run (agentpi.ClosingAsk), which is
// the sentence the Master reported the disagreement about at 08:15:11 (Telegram message 18822). An ending
// that carried a call the harness never ran is not the same ending as one that wrote no words: the ask has
// to name the cause, or the agent answers a question about a finish it never claimed.
func TestTheEndingThatCarriedACallInTextIsNamedAsThat(t *testing.T) {
	for _, markup := range []string{
		"<tool_call>\n<function=read>\n<parameter=path>\n/path/to/SKILL.md\n</parameter>\n</function>\n</tool_call>",
		"<tool_call>\n<function=tools_search>\n<parameter=query>\nweb fetch\n</parameter>\n</function>",
		"<tool_call>\n<function=tools__bash>",
	} {
		kind := EndingKind("stop", "", markup)
		if kind != EndingCallAsText {
			t.Fatalf("EndingKind read %q as %q: the ending carried a tool call the harness never executed, and that is the one thing the bridge has to say about it", markup, kind)
		}
		ask := ClosingAskFor(kind)
		if ask == ClosingAsk {
			t.Fatalf("the ask sent for an unexecuted call is the sentence that tells the agent it finished the run: %q", ask)
		}
		if !strings.Contains(ask, "did not execute") {
			t.Fatalf("ClosingAskFor(%q) wrote %q: the ask has to name the call that never ran", kind, ask)
		}
	}
	// The boundary of the rule is the boundary row 12.9 already drew: markup fragments are removed, and
	// what survives of the text is what the run wrote. A call whose payload left plain words beside the
	// fragments is a run that wrote something, so it is not this ending.
	if kind := EndingKind("stop", "", "<function=bash>\n<parameter=command>\npwd\n</parameter>\n</function>"); kind != "" {
		t.Fatalf("EndingKind gave %q to an ending that left the plain word pwd beside its markup fragments: only a run that wrote nothing is a closing ending", kind)
	}
}

// TestTheEndingThatWroteNoWordsKeepsItsOwnKindAndItsOwnAsk keeps row 12.6 intact: a run that wrote nothing
// and carried no call is still asked for the answer it owes, in the sentence the Master approved.
func TestTheEndingThatWroteNoWordsKeepsItsOwnKindAndItsOwnAsk(t *testing.T) {
	kind := EndingKind("stop", "", "")
	if kind != EndingNoWords {
		t.Fatalf("EndingKind read an empty ending as %q: row 12.6 is about exactly this ending", kind)
	}
	if ask := ClosingAskFor(kind); ask != ClosingAsk {
		t.Fatalf("ClosingAskFor reworded the ask row 12.6 records as the Master own: %q", ask)
	}
}

// TestAnEndingThatWroteOrErroredCarriesNoClosingKind keeps the gate where rows 12.9 and 12.13 put it: an
// ending that wrote words, or ended on an error, is not a closing-ask case at all.
func TestAnEndingThatWroteOrErroredCarriesNoClosingKind(t *testing.T) {
	wrote := "Готово, мой властелин.\n<tool_call>\n<function=tools__bash>\n<parameter=command>\nls\n</parameter>\n</function>\n</tool_call>"
	if kind := EndingKind("stop", "", wrote); kind != "" {
		t.Fatalf("EndingKind gave %q to a run that wrote its answer: the ask would be sent to a run that finished", kind)
	}
	if kind := EndingKind("error", "the model failed", ""); kind != "" {
		t.Fatalf("EndingKind gave %q to an errored ending: an errored run has its own handling", kind)
	}
	if kind := EndingKind("toolUse", "", ""); kind != "" {
		t.Fatalf("EndingKind gave %q to a run that stopped on a tool action: that ending is not the agent having nothing to say", kind)
	}
}

// TestTheMarkupOnlyEndingRowTwelveNineRecordsStillHoldsItsOwnKind keeps the row 12.9 rule working: markup
// only, and the own notice of this bridge that it wrote no answer, are both endings with no answer words.
func TestTheMarkupOnlyEndingRowTwelveNineRecordsStillHoldsItsOwnKind(t *testing.T) {
	for _, markup := range []string{
		"<tool_call>\n<parameter=command>\nls\n</parameter>\n</tool_call>",
		"🏁 The run ended without writing an answer. What it thought and did is in the messages above; send your message again to get the answer.",
	} {
		kind := EndingKind("stop", "", markup)
		if kind != EndingNoWords && kind != EndingCallAsText {
			t.Fatalf("EndingKind read %q as %q: a markup-only ending is a closing ending and has to carry one of the two kinds", markup, kind)
		}
	}
}
