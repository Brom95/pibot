package bot

import (
	"context"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/manager"
	"github.com/brom/pibot/internal/telegram"
	tui "github.com/brom/pibot/internal/ui/telegram"
)

// staleTapHarness is the centre that has already closed the question these taps aim at: every tap comes
// back answering nothing. That is the shape the journal recorded at 2026-11-02 21:26:27 - question
// 018d3972-1218-4d63-afa3-a8abe18f44d4 refused with conversation_closed, then three taps of the reader
// each logged refused=false resolved=false.
type staleTapHarness struct {
	allPorts
}

func (h *staleTapHarness) OpenAnswerableQuestions(int64) []manager.OpenDialog { return nil }
func (h *staleTapHarness) OpenAnswerableQuestionCount(int64) int              { return 0 }
func (h *staleTapHarness) AnswerSoleQuestion(int64, string) (manager.OpenDialog, bool) {
	return manager.OpenDialog{}, false
}
func (h *staleTapHarness) StatusLineEnabled(int64) bool              { return false }
func (h *staleTapHarness) SetStatusLineEnabled(int64, bool) error    { return nil }
func (h *staleTapHarness) AnswerDialogIndex(int64, string, int) bool { return false }
func (h *staleTapHarness) RefuseDialog(int64, string) bool           { return false }

// TestATapOnAMessageAlreadyCleanedDoesNotSayTheReasonAgain holds what the journal showed at 21:26:28.
// The first dead tap took the controls off the question message and added the closing word. The taps
// behind it carried the message as it looked before that edit - Telegram sends the snapshot from press
// time - so composing the same append produced exactly what the message already held, and Telegram
// answered 400 "message is not modified". The bridge read that answer as a failure and sent the closing
// word again, twice, so three taps produced three copies of one sentence and no way to tell which tap
// counted. An edit Telegram says changed nothing is the cleanup already being done, not news.
func TestATapOnAMessageAlreadyCleanedDoesNotSayTheReasonAgain(t *testing.T) {
	// The failure is built the way the transport builds it, not as a look-alike string: a
	// bridge that reacts to the shape of a Telegram answer has to be handed that shape.
	ft := &fakeTransport{editTextErr: &telegram.APIError{
		Method:      "editMessageText",
		Code:        400,
		Description: "Bad Request: message is not modified: specified new message content and reply markup are exactly the same as a current content and reply markup of the message",
	}}
	agentStub := &staleTapHarness{}
	b := &Bot{tg: ft}
	wireAllPorts(b, agentStub)

	if err := b.HandleDialogCallback(context.Background(), tappedCallback(t, 1)); err != nil {
		t.Fatalf("the callback path failed: %v", err)
	}
	if len(ft.editedTexts) != 1 {
		t.Fatalf("the bridge tried to clean the question message %d times, want the one attempt it had: %v", len(ft.editedTexts), ft.editedTexts)
	}
	reason := tui.Sentence(tui.QuestionClosed)
	var copies []string
	for _, said := range ft.sentTexts {
		if strings.Contains(said, reason) {
			copies = append(copies, said)
		}
	}
	if len(copies) != 0 {
		t.Fatalf("the closing word was sent %d time(s) as a separate message for a tap whose message already carries it: %q", len(copies), copies)
	}
}
