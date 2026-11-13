package bot

import (
	"context"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/telegram"
	tui "github.com/brom/pibot/internal/ui/telegram"
)

// A question the asking side re-asks in the shape it just had - the same controls, one mark moved - is the same
// question, and the reader should see it as the same message. This is what lets one multi-answer question be
// toggled through several taps without laying one message per tap in front of him (change
// one-question-several-answers, rows 3.1-3.7).

// redrawTransport counts the two ways a question reaches a chat: a message of its own, and a rewrite of the
// message that is already there. It hands out a fresh id per send, which is the whole fact these tests count.
type redrawShot struct {
	id     int64
	text   string
	markup map[string]any
}

type redrawTransport struct {
	*fakeTransport
	sent     []redrawShot
	edited   []redrawShot
	failEdit map[int64]error
	next     int64
}

func (r *redrawTransport) SendMessageWithMarkup(ctx context.Context, chatID int64, text string, parseMode string, disableNotification bool, replyMarkup map[string]any) (any, error) {
	r.next++
	id := r.next
	r.sent = append(r.sent, redrawShot{id: id, text: text, markup: replyMarkup})
	return map[string]any{"message_id": id}, nil
}

func (r *redrawTransport) EditMessageTextWithMarkup(ctx context.Context, chatID int64, messageID int64, text string, parseMode string, replyMarkup map[string]any) error {
	if err, bad := r.failEdit[messageID]; bad {
		return err
	}
	r.edited = append(r.edited, redrawShot{id: messageID, text: text, markup: replyMarkup})
	return nil
}

func (r *redrawTransport) ids() []int64 {
	seen := []int64{}
	for _, s := range r.sent {
		seen = append(seen, s.id)
	}
	return seen
}

// redrawTap is a press on a control of a question that rode on one of this transport's own messages. The
// message text is the one the interface delivered, because the mark of an accepted answer is read out of it.
func redrawTap(token string, index int, messageID int64, text string) *telegram.TelegramCallbackQuery {
	data := tui.QuestionCallback(token, index)
	if index < 0 {
		data = tui.RefuseQuestionCallback(token)
	}
	return &telegram.TelegramCallbackQuery{
		ID:      "callback-" + token,
		Data:    data,
		Chat:    telegram.TelegramChat{ID: 42},
		Message: &telegram.TelegramMessage{ID: messageID, Chat: telegram.TelegramChat{ID: 42}, Text: text},
	}
}

func redrawBot(t *testing.T) (*Bot, *redrawTransport, *tapHarness) {
	t.Helper()
	h := &tapHarness{}
	ft := &redrawTransport{fakeTransport: &fakeTransport{}, failEdit: map[int64]error{}}
	b := &Bot{tg: ft}
	wireAllPorts(b, h)
	return b, ft, h
}

// The three steps of one toggled question: asked, tapped, asked again with a mark moved.
func toggleOnce(t *testing.T, b *Bot, ft *redrawTransport, token string, prompt string, options []string) int64 {
	t.Helper()
	before := len(ft.sent)
	b.renderQuestion(context.Background(), 42, token, prompt, options, "")
	if len(ft.sent) != before+1 {
		t.Fatalf("the question %q did not reach the chat as a message of its own (sends %d)", token, len(ft.sent))
	}
	id := ft.sent[len(ft.sent)-1].id
	text := ft.sent[len(ft.sent)-1].text
	if err := b.HandleDialogCallback(context.Background(), redrawTap(token, 0, id, text)); err != nil {
		t.Fatalf("the tap on question %q failed: %v", token, err)
	}
	return id
}

// Row 3.1: three steps of one question, one message id in the chat, and the second and third drawn over the id
// of the first.
func TestAQuestionReAskedInTheShapeJustAnsweredIsDrawnOnItsOwnMessage(t *testing.T) {
	b, ft, _ := redrawBot(t)
	ctx := context.Background()
	first := []string{"\u2610 in the change", "\u2610 in the rules", "\u2713 Done - send these"}
	b.renderQuestion(ctx, 42, "q-1", "Where should this live?", first, "")
	id := ft.sent[0].id
	text := ft.sent[0].text
	if err := b.HandleDialogCallback(ctx, redrawTap("q-1", 0, id, text)); err != nil {
		t.Fatalf("the tap failed: %v", err)
	}
	second := []string{"\u2611 in the change", "\u2610 in the rules", "\u2713 Done - send these"}
	b.renderQuestion(ctx, 42, "q-2", "Where should this live?", second, "")
	secondText := ft.sent[len(ft.sent)-1].text
	if len(ft.ids()) != 1 {
		t.Fatalf("the whole exchange put %d messages in the chat (%v), want one", len(ft.ids()), ft.ids())
	}
	if len(ft.edited) < 2 {
		t.Fatalf("the redraw wrote %d edits, want the mark of the tap and then the redraw over the same message", len(ft.edited))
	}
	last := ft.edited[len(ft.edited)-1]
	if last.id != id {
		t.Fatalf("the redraw rewrote message %d, want the message the question is already on (%d)", last.id, id)
	}
	if !strings.Contains(last.text, "Where should this live?") {
		t.Fatalf("the redraw dropped the words of the question: %q", last.text)
	}
	if !strings.Contains(last.text, "\u2611 in the change") {
		t.Fatalf("the redraw kept the old mark instead of the moved one: %q", last.text)
	}
	if last.markup == nil || last.markup["inline_keyboard"] == nil {
		t.Fatalf("the redraw left the reader a question with no controls: %v", last.markup)
	}
	_ = secondText
}

// Row 3.2: the mark the asking side puts in front of a label is not part of the question's shape; a label that
// says something else is.
func TestTheMarkIsNotPartOfAQuestionShapeButAWordIs(t *testing.T) {
	b, ft, _ := redrawBot(t)
	ctx := context.Background()
	id := toggleOnce(t, b, ft, "q-3", "Which files?", []string{"\u2610 a.ts", "\u2610 b.ts", "\u2713 Done - send these"})
	beforeEdits := len(ft.edited)
	// Same controls, one mark moved: the same message is rewritten.
	b.renderQuestion(ctx, 42, "q-4", "Which files?", []string{"\u2611 a.ts", "\u2610 b.ts", "\u2713 Done - send these"}, "")
	if len(ft.ids()) != 1 {
		t.Fatalf("a moved mark put a second message in the chat (%v)", ft.ids())
	}
	if len(ft.edited) != beforeEdits+1 || ft.edited[len(ft.edited)-1].id != id {
		t.Fatalf("the redraw did not land on message %d: %v", id, ft.edited[beforeEdits:])
	}
	// A control that names something else is another question: it gets its own message.
	beforeSends := len(ft.ids())
	b.renderQuestion(ctx, 42, "q-5", "Which files?", []string{"\u2611 a.ts", "\u2610 c.ts", "\u2713 Done - send these"}, "")
	if len(ft.ids()) != beforeSends+1 {
		t.Fatalf("a different shape did not get its own message: %v", ft.ids())
	}
}

// Row 3.3: the rewrite carries the new question, so the chat is not left holding the notice of the step it
// replaced.
func TestANoticeOfTheStepReplacedDoesNotStayInTheChat(t *testing.T) {
	b, ft, _ := redrawBot(t)
	ctx := context.Background()
	id := toggleOnce(t, b, ft, "q-6", "Which files?", []string{"\u2610 a.ts", "\u2610 b.ts", "\u2713 Done - send these"})
	if len(ft.edited) == 0 {
		t.Fatalf("the accepted tap left no word on the message")
	}
	notice := ft.edited[len(ft.edited)-1].text
	if !strings.Contains(notice, tui.Sentence(tui.QuestionTaken)) {
		t.Fatalf("the tap left no mark of an accepted answer: %q", notice)
	}
	b.renderQuestion(ctx, 42, "q-7", "Which files?", []string{"\u2611 a.ts", "\u2610 b.ts", "\u2713 Done - send these"}, "")
	after := ft.edited[len(ft.edited)-1]
	if after.id != id {
		t.Fatalf("the redraw went to message %d instead of %d", after.id, id)
	}
	if strings.Contains(after.text, tui.Sentence(tui.QuestionTaken)) {
		t.Fatalf("the redraw left the previous step's notice on the message: %q", after.text)
	}
	if !strings.Contains(after.text, "Which files?") {
		t.Fatalf("the redraw did not carry the question again: %q", after.text)
	}
}

// Row 3.4: a question of a different shape is its own message, and the message of the question it follows keeps
// the notice the accepted tap wrote there.
func TestADifferentShapeKeepsItsOwnMessageAndTheOldNoticeStands(t *testing.T) {
	b, ft, _ := redrawBot(t)
	ctx := context.Background()
	id := toggleOnce(t, b, ft, "q-8", "Which files?", []string{"\u2610 a.ts", "\u2610 b.ts", "\u2713 Done - send these"})
	b.renderQuestion(ctx, 42, "q-9", "And the tests?", []string{"\u2610 the unit ones", "\u2610 the live ones", "\u2713 Done - send these"}, "")
	if len(ft.ids()) != 2 {
		t.Fatalf("a different question shared a message with the first: %v", ft.ids())
	}
	notice := ft.edited[len(ft.edited)-1]
	if notice.id != id || !strings.Contains(notice.text, tui.Sentence(tui.QuestionTaken)) {
		t.Fatalf("the first question's notice is not where it was written: %v", notice)
	}
}

// Row 3.5: two questions open in one chat - redrawing the one that was answered leaves the other standing.
func TestOnlyTheReAskedOneOfTwoOpenQuestionsIsDrawnAgain(t *testing.T) {
	b, ft, h := redrawBot(t)
	ctx := context.Background()
	b.renderQuestion(ctx, 42, "q-a", "Which files?", []string{"\u2610 a.ts", "\u2610 b.ts", "\u2713 Done - send these"}, "")
	first := ft.sent[0].id
	b.renderQuestion(ctx, 42, "q-b", "And the tests?", []string{"\u2610 unit", "\u2610 live"}, "")
	other := ft.sent[1].id
	if first == other {
		t.Fatalf("the harness gave two questions the same message id")
	}
	text := ft.sent[0].text
	if err := b.HandleDialogCallback(ctx, redrawTap("q-a", 0, first, text)); err != nil {
		t.Fatalf("the tap failed: %v", err)
	}
	b.renderQuestion(ctx, 42, "q-c", "Which files?", []string{"\u2611 a.ts", "\u2610 b.ts", "\u2713 Done - send these"}, "")
	for _, s := range ft.edited {
		if s.id == other {
			t.Fatalf("the redraw touched the other open question's message %d", other)
		}
	}
	if len(ft.ids()) != 2 {
		t.Fatalf("the re-asked question put its own message in the chat: %v", ft.ids())
	}
	if !h.answered {
		t.Fatalf("the centre never saw the tap")
	}
}

// Row 3.6: a refusal after one or more redraws closes that message once, with its controls taken away.
func TestARefusalAfterRedrawsClosesTheSameMessageOnce(t *testing.T) {
	b, ft, h := redrawBot(t)
	ctx := context.Background()
	id := toggleOnce(t, b, ft, "q-d", "Which files?", []string{"\u2610 a.ts", "\u2610 b.ts", "\u2713 Done - send these"})
	b.renderQuestion(ctx, 42, "q-e", "Which files?", []string{"\u2611 a.ts", "\u2610 b.ts", "\u2713 Done - send these"}, "")
	beforeEdits, beforeSends := len(ft.edited), len(ft.ids())
	current := ft.edited[len(ft.edited)-1].text
	if err := b.HandleDialogCallback(ctx, redrawTap("q-e", -1, id, current)); err != nil {
		t.Fatalf("the refusal failed: %v", err)
	}
	if !h.refused {
		t.Fatalf("the centre was not told the reader refused")
	}
	if len(ft.ids()) != beforeSends {
		t.Fatalf("the refusal sent a message instead of closing the one there: %v", ft.ids())
	}
	if len(ft.edited) != beforeEdits+1 {
		t.Fatalf("the refusal edited %d times, want one rewrite of the question message", len(ft.edited)-beforeEdits)
	}
	closed := ft.edited[len(ft.edited)-1]
	if closed.id != id {
		t.Fatalf("the refusal closed message %d, want %d", closed.id, id)
	}
	if rows, ok := closed.markup["inline_keyboard"].([][]map[string]any); ok && len(rows) > 0 {
		t.Fatalf("the refused question kept its controls: %d rows", len(rows))
	}
}

// Row 3.7: a question is never lost to a redraw that cannot happen. When the message cannot be rewritten, the
// question is sent as a message of its own.
func TestAQuestionIsNotLostWhenItsMessageCannotBeRewritten(t *testing.T) {
	b, ft, _ := redrawBot(t)
	ctx := context.Background()
	id := toggleOnce(t, b, ft, "q-f", "Which files?", []string{"\u2610 a.ts", "\u2610 b.ts", "\u2713 Done - send these"})
	ft.failEdit[id] = &telegram.APIError{Method: "editMessageText", Code: 400, Description: "Bad Request: message to edit not found"}
	b.renderQuestion(ctx, 42, "q-g", "Which files?", []string{"\u2611 a.ts", "\u2610 b.ts", "\u2713 Done - send these"}, "")
	if len(ft.ids()) != 2 {
		t.Fatalf("the question reached nobody: the chat holds %v", ft.ids())
	}
	if ft.ids()[1] == id {
		t.Fatalf("the fallback reused the message that could not be rewritten")
	}
	last := ft.sent[len(ft.sent)-1]
	if !strings.Contains(last.text, "Which files?") || last.markup == nil || last.markup["inline_keyboard"] == nil {
		t.Fatalf("the fallback message carries no question and no controls: %q", last.text)
	}
}
