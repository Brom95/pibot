package bot

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
	tui "github.com/brom/pibot/internal/ui/telegram"
)

// TestTheControlsOfAQuestionTheRunLeftOpenComeOffWhenTheRunEnds is row 3.4: the measured shape is a run that
// ended at 19:23:54 with its own question still open (question ... was refused: conversation_closed) while the
// controls stayed live in the chat and were tapped eight times. The rule this test holds: when a run ends with a
// question it rendered still unanswered, that question stops looking answerable at that moment - the controls come
// off the message it was sent on, the words of the question stay readable, and the reason the chat already owns is
// not repeated as a second message.
func TestTheControlsOfAQuestionTheRunLeftOpenComeOffWhenTheRunEnds(t *testing.T) {
	ft := &fakeTransport{}
	agentStub := &tapHarness{}
	b := &Bot{tg: ft, drafts: map[int64]*tui.Draft{}, batches: map[int64]*tui.BatchRun{}}
	wireAllPorts(b, agentStub)

	b.handleStreamEvent(context.Background(), contract.Event{
		Kind:         contract.QuestionAsked,
		Conversation: contract.ConversationID("42"),
		AnswerToken:  "9",
		Text:         "Что берём дальше?",
		Options:      []string{"слои", "новый change"},
	})
	asked := false
	for _, said := range ft.sentTexts {
		if strings.Contains(said, "Что берём дальше?") {
			asked = true
		}
	}
	if !asked {
		t.Fatalf("the question never reached the chat in this test: %v", ft.sentTexts)
	}

	// The centre's own account, stated where the test states it: the ledger had already closed this question
	// as its run ended - "refused: conversation_closed", the measured shape above - and that is the fact which
	// lets the controls come off. A question the centre still holds is left standing by this same cleanup, and
	// the other test of this file holds that case.
	agentStub.open = nil

	b.handleStreamEvent(context.Background(), contract.Event{
		Kind:         contract.RunEnd,
		Conversation: contract.ConversationID("42"),
		Text:         "готово",
	})

	if len(ft.editedTexts) != 1 {
		t.Fatalf("the run ended with a question still open and its message was edited %d times, want exactly one edit that takes the dead controls away: %v", len(ft.editedTexts), ft.editedTexts)
	}
	if !strings.Contains(ft.editedTexts[0], tui.Sentence(tui.QuestionClosed)) {
		t.Fatalf("the closed question was left without the reason it is closed: %q", ft.editedTexts[0])
	}
	if !strings.Contains(ft.editedTexts[0], "Что берём дальше?") {
		t.Fatalf("the words the reader was asked were erased instead of kept: %q", ft.editedTexts[0])
	}
	rows, ok := ft.editedTextMarkup[0]["inline_keyboard"].([][]map[string]any)
	if !ok || len(rows) != 0 {
		t.Fatalf("the controls of a question nobody is waiting for were left standing: %#v", ft.editedTextMarkup[0])
	}
	for _, said := range ft.sentTexts {
		if strings.Contains(said, tui.Sentence(tui.QuestionClosed)) {
			t.Fatalf("the closing was said twice - on the message and as a separate message: %q", said)
		}
	}
}

// TestAQuestionAnsweredBeforeTheRunEndsIsNotTouchedAgain keeps the cleanup honest: a question the reader already
// answered carries the mark of that answer, and a run ending later must not overwrite it with a closing notice.
func TestAQuestionAnsweredBeforeTheRunEndsIsNotTouchedAgain(t *testing.T) {
	ft := &fakeTransport{}
	h := &tapHarness{}
	agentStub2 := h
	b := &Bot{tg: ft, drafts: map[int64]*tui.Draft{}, batches: map[int64]*tui.BatchRun{}}
	wireAllPorts(b, agentStub2)

	// The question is rendered into the same chat and under the same handle the tap below carries, because
	// the memory the bridge keeps is keyed by that chat and that handle - and the point of this test is that
	// the answered question drops out of it.
	cb := tappedCallback(t, 1)
	chat := strconv.FormatInt(cb.Message.Chat.ID, 10)

	b.handleStreamEvent(context.Background(), contract.Event{
		Kind:         contract.QuestionAsked,
		Conversation: contract.ConversationID(chat),
		AnswerToken:  "7",
		Text:         "Что берём дальше?",
		Options:      []string{"контролами", "текстом"},
	})
	if err := b.HandleDialogCallback(context.Background(), cb); err != nil {
		t.Fatalf("the tap path failed: %v", err)
	}
	editsAfterTap := len(ft.editedTexts)
	if editsAfterTap != 1 {
		t.Fatalf("the accepted tap left %d edits, want the one mark edit before the run ends: %v", editsAfterTap, ft.editedTexts)
	}

	b.handleStreamEvent(context.Background(), contract.Event{
		Kind:         contract.RunEnd,
		Conversation: contract.ConversationID(chat),
		Text:         "готово",
	})

	if len(ft.editedTexts) != editsAfterTap {
		t.Fatalf("a question that was already answered was edited again when the run ended: %v", ft.editedTexts)
	}
	if !strings.Contains(ft.editedTexts[0], tui.Sentence(tui.QuestionTaken)) {
		t.Fatalf("the mark of the accepted answer was replaced: %q", ft.editedTexts[0])
	}
}
