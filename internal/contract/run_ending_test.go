package contract

import (
	"strings"
	"testing"
)

// The two ways a run can end without answer words are a shared concept, and this change
// (openspec/changes/carry-agent-questions-to-the-interface, task 1.2) puts the names here:
// the agent side measures which ending happened, the centre chooses what to send from the
// kind alone, and the interface owns the words it shows. No layer may invent a third name
// for the same ending, because a concept three layers spell three ways is a concept each
// layer decides on its own.
//
// The Master oriented this project on pi on 2026-11-05: the agent adapter meets the facade
// entity the kernel defines for extension UI, and the ending kinds are what the adapter
// reports about that facade — that it ended with no answer words, or that a call it wrote
// stayed text and was never executed. The facade's own method names stay in the adapter
// package, so a guard test refuses them here.

// facadeNames are the kernel's extension-UI method names and record type, measured from
// docs/rpc-extension-ui.md (the record type and its id/method pair at line 29, the four
// dialog methods at line 7, the five fire-and-forget methods at line 8).
var facadeNames = []string{
	"extension_ui_request", "extension_ui_response",
	"select", "confirm", "input", "editor",
	"notify", "setStatus", "setWidget", "setTitle", "set_editor_text",
}

func TestSharedVocabularyNamesTheEndingsTheAdapterMeasures(t *testing.T) {
	kinds := map[string]string{
		"RunEndingWithoutAnswerWords": RunEndingWithoutAnswerWords,
		"RunEndingCallNotExecuted":    RunEndingCallNotExecuted,
	}
	if RunEndingWithoutAnswerWords == "" || RunEndingCallNotExecuted == "" {
		t.Fatalf("a shared ending kind is empty: %#v", kinds)
	}
	if RunEndingWithoutAnswerWords == RunEndingCallNotExecuted {
		t.Fatalf("two different endings share one shared kind: %q", RunEndingWithoutAnswerWords)
	}
	for name, value := range kinds {
		if strings.Contains(value, " ") {
			t.Errorf("%s = %q: a shared kind carries a sentence; the words belong to the interface", name, value)
		}
		for _, facade := range facadeNames {
			if value == facade || name == facade {
				t.Errorf("%s = %q: a shared kind repeats a kernel facade name; only internal/agent/pi may name the facade", name, value)
			}
		}
	}
}

// TestSharedVocabularyRefusesAKernelFacadeName is the guard half of the rule the Master set
// on 2026-11-05. The kernel decides what joins the shared vocabulary, and it decides it in
// the shape of the facade entity the adapter can meet. The shape joins; the facade's own
// method names do not: they stay in internal/agent/pi, which is the only package allowed to
// know them (AGENTS.md "Deciding what is a core concept and what is private").
func TestSharedVocabularyRefusesAKernelFacadeName(t *testing.T) {
	for _, facade := range facadeNames {
		decls := []declaredName{{kind: "const", name: "QuestionShape", value: facade, site: "internal/contract/run_ending_test.go"}}
		leaks := checkVocabulary(decls)
		if len(leaks) == 0 {
			t.Errorf("the shared-vocabulary guard accepted the kernel facade name %q; the guard must refuse it here", facade)
		}
	}
}
