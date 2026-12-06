package pi

import (
	"testing"

	"github.com/brom/pibot/internal/agent"
)

// TestThePiAdapterNamesTheEndingStatementEntryAndCarriesItUpward is row 2.1 of
// run-ending-policy-belongs-to-the-extension: when the agent side appends its custom entry saying what its
// run reached, the adapter names that event and hands it upward as a concept with values, the way it
// already carries a one-way show request (NoticeShown) and a question (NoticeQuestion). Today the adapter's
// switch has no case for `entry_appended` at all, so the fact the run stated its own ending is dropped at
// the pipe with no trace, and this test is red because the concept the row names does not exist yet -
// `agent.NoticeEndingStated` is not a name, which is the shape a missing concept takes in a compiled
// language. Dated 2026-11-18.
func TestThePiAdapterNamesTheEndingStatementEntryAndCarriesItUpward(t *testing.T) {
	// The event exactly as pi writes it for extensionAppended entries, with the statement row 1.1 of this
	// change writes in tools/agent-extensions/workbench.ts sitting in its `data`.
	ev := map[string]any{
		"type": "entry_appended",
		"entry": map[string]any{
			"type":       "custom",
			"customType": RunEndingEntryType,
			"data": map[string]any{
				"kind":         "without_answer_words",
				"wroteAnswer":  false,
				"stopReason":   "end_turn",
				"answerRunes":  float64(0),
				"restartAsked": true,
				"at":           "2026-11-18T09:00:00.000Z",
			},
			"id":        "e1",
			"timestamp": "2026-11-18T09:00:00.000Z",
		},
	}

	r := NewRunReader()
	got := r.Read(ev)
	if len(got) != 1 {
		t.Fatalf("the ending statement produced %d notices, want exactly one: %+v", len(got), got)
	}
	n := got[0]
	if n.Kind != agent.NoticeEndingStated {
		t.Fatalf("the notice carries kind %q, want %q: a fact the agent side stated about its own run must reach the centre as a concept and not be dropped at the pipe", n.Kind, agent.NoticeEndingStated)
	}
	if n.Statement == nil {
		t.Fatalf("the notice carries no statement at all: %+v", n)
	}
	st := n.Statement
	if st.Kind != "without_answer_words" {
		t.Fatalf("the statement names the kind %q, want without_answer_words: the name the extension wrote is the name this machine owns", st.Kind)
	}
	if st.StatedKind != "without_answer_words" {
		t.Fatalf("the statement keeps the words the agent side used as %q, want them kept whole", st.StatedKind)
	}
	if st.WroteAnswer || st.AnswerRunes != 0 || st.StopReason != "end_turn" || !st.RestartAsked {
		t.Fatalf("the statement lost a value the agent side gave: %+v", st)
	}
	if st.AtMs == 0 {
		t.Fatalf("the statement lost the agent side's own stamp: %+v", st)
	}
	// What travels is a concept and its values, never a sentence: a second interface would otherwise
	// inherit this one's words (the rule report_concept_test.go holds for report blocks).
	for _, s := range []string{st.Kind, st.StatedKind, st.StopReason} {
		for _, sep := range []string{" ", "\n"} {
			if contains(s, sep) {
				t.Fatalf("the statement carries a phrase %q in %q - values cross the pipe, wording does not", sep, s)
			}
		}
	}

	// An entry of another custom type is not this fact and owes no notice: the extension also appends
	// pibot:openspec-question and pibot:openspec-question-offer entries, and reading one as the other would
	// state an ending that never happened.
	other := map[string]any{
		"type": "entry_appended",
		"entry": map[string]any{
			"type":       "custom",
			"customType": "pibot:openspec-question-offer",
			"data":       map[string]any{"change": "some-change"},
		},
	}
	if got := NewRunReader().Read(other); len(got) != 0 {
		t.Fatalf("an entry of another custom type produced %d notices, want none: %+v", len(got), got)
	}

	// A built-in entry of the same event is not this fact either. pi writes entry_appended for any entry
	// appended that is not a message - a thinking_level_change entry among them.
	builtin := map[string]any{
		"type":  "entry_appended",
		"entry": map[string]any{"type": "thinking_level_change", "thinkingLevel": "high"},
	}
	if got := NewRunReader().Read(builtin); len(got) != 0 {
		t.Fatalf("a built-in entry appended produced %d notices, want none: %+v", len(got), got)
	}

	// A kind name this machine does not own is a version skew between the extension in the agent's session
	// and this binary, and it is read as what it is: the words the agent side used are kept, the name this
	// machine acts on is left empty, so the centre never invents a cause for a name it has never heard.
	skew := map[string]any{
		"type": "entry_appended",
		"entry": map[string]any{
			"type":       "custom",
			"customType": RunEndingEntryType,
			"data":       map[string]any{"kind": "went_somewhere_else", "wroteAnswer": false, "stopReason": "stop"},
		},
	}
	got = NewRunReader().Read(skew)
	if len(got) != 1 {
		t.Fatalf("an unrecognised kind name produced %d notices, want one carrying the skew: %+v", len(got), got)
	}
	if got[0].Statement == nil || got[0].Statement.Kind != "" || got[0].Statement.StatedKind != "went_somewhere_else" {
		t.Fatalf("an unrecognised kind name was not carried as a skew: %+v", got[0].Statement)
	}
}

func contains(haystack, needle string) bool {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}
