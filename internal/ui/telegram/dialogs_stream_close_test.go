package telegram

import (
	"context"
	"github.com/brom/pibot/internal/contract"
	"strings"
	"testing"
	"time"
)

// TestTheLiveStreamIsClosedBeforeTheChatIsAskedSomething holds the rule the Master gave on 2026-11-02
// and repeated on 2026-11-02 21:3x: what a run has already produced travels first, the question after it.
// Row 4.5 of the archived dialog-bridge change enforced it for a chat that had gone quiet - the 30-second
// buffer is drained before the question is asked. The case nobody held is the live stream: a chat whose
// draft is being edited right now. There flushBatch skips delivery on purpose (the stream is the delivery),
// the draft stays open, and the question lands on top of a stream that goes on being edited after it, which
// is the reader reading the run own words as though they followed the question. As the Master states the
// rule, the stream is closed first: the draft is finished, its content is delivered, and only then is the
// question asked.
func TestTheLiveStreamIsClosedBeforeTheChatIsAskedSomething(t *testing.T) {
	ft := &fakeTransport{calls: []string{}}
	agentStub := &tapHarness{}
	b := &Bot{tg: ft, drafts: map[int64]*Draft{}, batches: map[int64]*BatchRun{}}
	wireAllPorts(b, agentStub)

	// A run whose stream is live in this chat right now: an edited draft carrying interim content, and an
	// answer the stream is holding because nothing has proved it interim yet.
	b.drafts[42] = &Draft{
		DraftID:     "777",
		Blocks:      []map[string]any{{"type": "text", "text": "the draft of the stream before the question"}},
		HeldAnswer:  "half of the answer before the question",
		LastUpdated: time.Now(),
	}
	b.addBatchBlock(42, &contract.Block{Kind: contract.BlockAnswer, Text: "the buffer gathered before the question"})

	b.handleStreamEvent(context.Background(), contract.Event{
		Kind:         contract.QuestionAsked,
		Conversation: contract.ConversationID("42"),
		AnswerToken:  "7",
		Text:         "How should the choice be worded?",
		Options:      []string{"by controls", "as text"},
	})

	questionAt := -1
	contentAt := -1
	for i, call := range ft.calls {
		if questionAt < 0 && strings.Contains(call, "How should the choice be worded?") {
			questionAt = i
		}
		if strings.Contains(call, "the draft of the stream before the question") || strings.Contains(call, "half of the answer before the question") || strings.Contains(call, "the buffer gathered before the question") {
			contentAt = i
		}
	}
	if questionAt < 0 {
		t.Fatalf("the question never reached the chat in this test: %v", ft.calls)
	}
	if contentAt < 0 {
		t.Fatalf("content the run had already produced was never delivered around the question; the chat saw %v", ft.calls)
	}
	if contentAt > questionAt {
		t.Fatalf("the run own content arrived after the question it was asked before: %v", ft.calls)
	}
	ds := b.drafts[42]
	if ds == nil {
		t.Fatalf("the stream was dropped instead of closed: the run cannot go on producing content in this chat after the question")
	}
	if len(ds.Blocks) > 0 || ds.HeldAnswer != "" {
		t.Fatalf("the stream that was open before the question was not closed: the chat still holds %v blocks and %q (draft id %q)", len(ds.Blocks), ds.HeldAnswer, ds.DraftID)
	}
	if ds.DraftID == "777" {
		t.Fatalf("the run continues on the very draft the question was asked on top of (id %q), so the question sits on a message that goes on being edited", ds.DraftID)
	}
	for i, call := range ft.calls {
		if i > questionAt && strings.HasPrefix(call, "draft ") {
			t.Fatalf("a draft was edited after the question (%s), which is the ordering the Master named: close the stream, then ask: %v", call, ft.calls)
		}
	}
}
