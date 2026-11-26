package translate

import "testing"

// Row 3.2 of the-translator-captures-questions-and-keeps-its-own-file (spec telegram-bridge, "The translator is
// applied to prose and questions only"). What the translator is asked about decides what it refuses: the length
// rule is a rule about a message the reader sent unprompted, and an answer to a question the agent asked is not
// such a message - «да» is an answer the agent has to read. The command rule and the code-only rule stand for
// every source.
//
// Run: go test ./internal/translate/ -run Source

func TestSourceRulesForWhatTheTranslatorIsAskedAbout(t *testing.T) {
	// A one-word answer to a question of the agent's is asked for.
	if reason := skipReason("Да", SourceQuestionAnswer); reason != "" {
		t.Errorf("a one-word answer was refused with %q, want it asked for", reason)
	}
	// A one-word choice of the agent's is asked for too: the reader has to read it whatever its length.
	if reason := skipReason("Да", SourceQuestion); reason != "" {
		t.Errorf("a one-word choice was refused with %q, want it asked for", reason)
	}
	// The rule that predates this change keeps standing for a message the reader sent unprompted.
	if reason := skipReason("готово", SourcePrompt); reason == "" {
		t.Errorf("a lone unprompted word was not refused - the reader's word of 2026-11-25 said the translator is not for it")
	}
	// A command and a code-only text are refused whatever the source says.
	if reason := skipReason("/files", SourcePrompt); reason == "" {
		t.Errorf("a slash command was not refused")
	}
	if reason := skipReason("```go\nfmt.Println()\n```", SourceQuestion); reason == "" {
		t.Errorf("a text whose only content is a fenced block was not refused")
	}
}
