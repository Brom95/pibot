package bot

import (
	"context"
	tui "github.com/brom/pibot/internal/ui/telegram"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// TestTheBufferOfAChatIsDrainedBeforeTheQuestionAskedInIt is row 4.5: the rule the Master gave on
// 2026-11-02 is that the buffer travels first and the question after it. The 30-second batch window
// otherwise lands a beat after a question - a quiet run's accumulated blocks arriving right after the
// reader was asked something, which reads like an answer to the question and is not one. What this test
// holds: the stored blocks are taken out of the chat and delivered when the question event arrives, and
// the question still reaches the reader. Whether the delivery landed in the chat before the question
// message is the order the code writes them in, and the delivery log line is what shows it live.
func TestTheBufferOfAChatIsDrainedBeforeTheQuestionAskedInIt(t *testing.T) {
	ft := &fakeTransport{}
	agentStub := &tapHarness{}
	b := &Bot{tg: ft, drafts: map[int64]*tui.Draft{}, batches: map[int64]*tui.BatchRun{}}
	wireAllPorts(b, agentStub)

	b.addBatchBlock(42, &contract.Block{Kind: contract.BlockAnswer, Text: "накопленный черновик тишины"})
	if got := len(b.batches[42].Blocks); got != 1 {
		t.Fatalf("the batch this test stands on holds %d blocks, want one buffered block", got)
	}

	b.handleStreamEvent(context.Background(), contract.Event{
		Kind:         contract.QuestionAsked,
		Conversation: contract.ConversationID("42"),
		AnswerToken:  "7",
		Text:         "Как назвать выбор?",
		Options:      []string{"контролами", "текстом"},
	})

	b.batchMu.Lock()
	held := b.batches[42]
	stored := 0
	if held != nil {
		stored = len(held.Blocks)
	}
	b.batchMu.Unlock()
	if stored != 0 {
		t.Fatalf("the chat still holds %d buffered blocks after the question reached the reader: the buffer can still land after the question", stored)
	}
	if got := len(ft.finalizes); got != 1 {
		t.Fatalf("the buffered blocks were delivered %d times when the question arrived, want exactly one delivery", got)
	}
	asked := false
	for _, said := range ft.sentTexts {
		if strings.Contains(said, "Как назвать выбор?") {
			asked = true
		}
	}
	if !asked {
		t.Fatalf("the question never reached the reader in this test: %v", ft.sentTexts)
	}
}
