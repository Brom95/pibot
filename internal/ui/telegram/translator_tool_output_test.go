package telegram

// Row 4.2 of the-translator-captures-questions-and-keeps-its-own-file (spec telegram-bridge, "The reader names
// the tools whose output the translator translates").
//
// The reader named no tool output when he asked for questions to be translated (his tap of 2026-11-26), so a run
// stream keeps showing tool results as the agent side said them; where he does name a tool, only that tool's
// result is translated, on a copy that leaves the run stream's own block alone.
//
// Run: go test ./internal/ui/telegram/ -run ToolOutputTranslation

import (
	"context"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

const namedToolOutputEnglish = "4 line(s) matched, dropped 0"
const namedToolOutputRussian = "четыре строки совпало, ноль отброшено"
const unnamedToolOutputEnglish = "hello from bash"

func TestToolOutputTranslationCoversOnlyNamedTools(t *testing.T) {
	service := newQuestionService(t)
	questionFixture[namedToolOutputEnglish] = namedToolOutputRussian
	b, transport, _ := translatorBridgeOf(t, service.server.URL+"/v1/chat/completions", "hy-mt3", "Russian")
	b.cfg.Translator.Tools = []string{"service_journal"}

	ctx := context.Background()
	chat := int64(9021)
	b.StreamStartHandler(ctx, chat)
	b.StreamUpdateHandler(ctx, chat, &contract.Block{
		Kind: contract.BlockToolCall, ToolName: "service_journal", Text: "service_journal",
		CallRef: "call-1", ResultKnown: true, ResultText: namedToolOutputEnglish,
	})
	b.StreamUpdateHandler(ctx, chat, &contract.Block{
		Kind: contract.BlockToolCall, ToolName: "bash", Text: "bash",
		CallRef: "call-2", ResultKnown: true, ResultText: unnamedToolOutputEnglish,
	})

	if len(transport.drafts) == 0 {
		t.Fatalf("the run stream drew no message, so nothing was shown to the reader")
	}
	shown := messageTextOf(transport.drafts[len(transport.drafts)-1].rm)
	if strings.Contains(shown, namedToolOutputEnglish) {
		t.Errorf("the named tool's output reached the reader in the language the agent side spoke it: %q", shown)
	}
	if !strings.Contains(shown, namedToolOutputRussian) {
		t.Errorf("the named tool's translated output is absent from the draft: %q", shown)
	}
	if !strings.Contains(shown, unnamedToolOutputEnglish) {
		t.Errorf("the reader named no bash, yet its output is not the one the agent side said: %q", shown)
	}
	for _, name := range []string{"service_journal", "bash"} {
		if !strings.Contains(shown, name) {
			t.Errorf("translating a result lost the tool name %q from the block: %q", name, shown)
		}
	}
	if len(service.sources) != 1 {
		t.Errorf("the service was asked %d time(s); the reader named one tool, so it is asked once", len(service.sources))
	}
	for _, asked := range service.sources {
		if strings.Contains(asked, unnamedToolOutputEnglish) {
			t.Errorf("the service was asked about output of a tool the reader never named: %q", asked)
		}
	}
}
