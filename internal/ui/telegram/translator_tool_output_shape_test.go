package telegram

// Row 4.2 of the-translator-captures-questions-and-keeps-its-own-file, the other half of the same rule:
// translating a report the agent side carries as an object would rewrite a field of it, which the language rule
// of this system refuses. Only a report that is plain text is asked about.
//
// Run: go test ./internal/ui/telegram/ -run ToolOutputTranslation

import (
	"context"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

func TestToolOutputTranslationLeavesACarriedReportAlone(t *testing.T) {
	service := newQuestionService(t)
	b, transport, _ := translatorBridgeOf(t, service.server.URL+"/v1/chat/completions", "hy-mt3", "Russian")
	b.cfg.Translator.Tools = []string{"bash"}

	ctx := context.Background()
	chat := int64(9022)
	envelope := `{"content":[{"type":"text","text":"4 line(s) matched, dropped 0"}],"structuredContent":{"exit_code":0}}`
	b.StreamStartHandler(ctx, chat)
	b.StreamUpdateHandler(ctx, chat, &contract.Block{
		Kind: contract.BlockToolCall, ToolName: "bash", Text: "bash",
		CallRef: "call-1", ResultKnown: true, ResultText: envelope,
	})

	if len(transport.drafts) == 0 {
		t.Fatalf("the run stream drew no message, so nothing was shown to the reader")
	}
	shown := messageTextOf(transport.drafts[len(transport.drafts)-1].rm)
	if !strings.Contains(shown, "4 line(s) matched, dropped 0") {
		t.Errorf("a report carried as an object was rewritten: %q", shown)
	}
	if len(service.sources) != 0 {
		t.Errorf("the service was asked about a report carried as an object: %q", service.sources)
	}
}
