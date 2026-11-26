package translate

import "testing"

// Row 4.1 of the-translator-captures-questions-and-keeps-its-own-file (spec telegram-bridge, "The reader names
// the tools whose output the translator translates"). Which tool outputs are translated is the reader's word,
// written as names in the translator's own settings; the client is the place that answers whether a name is
// covered, so no caller has to read the list itself.
//
// Run: go test ./internal/translate/ -run NamedTool

func TestNamedToolOutputsTheClientCovers(t *testing.T) {
	c := New(Config{
		Endpoint:       "http://127.0.0.1:18083/v1/chat/completions",
		ReaderLanguage: "Russian",
		Tools:          []string{"service_journal", "vcc_recall"},
	})
	for _, named := range []string{"service_journal", "vcc_recall"} {
		if !c.WantsToolOutput(named) {
			t.Errorf("the reader named %q and the client says it does not cover it", named)
		}
	}
	for _, unnamed := range []string{"bash", "read", ""} {
		if c.WantsToolOutput(unnamed) {
			t.Errorf("the client covers %q, which the reader never named", unnamed)
		}
	}
}

// No list is the reader saying he wants no tool output translated - the state this machine was put in by his
// tap of 2026-11-26.
func TestNamedToolOutputsDefaultToNone(t *testing.T) {
	c := New(Config{Endpoint: "http://127.0.0.1:18083/v1/chat/completions", ReaderLanguage: "Russian"})
	if c.WantsToolOutput("service_journal") {
		t.Errorf("a client with no list named by the reader covers a tool anyway")
	}
}
