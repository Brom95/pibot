package bot

import (
	"context"
	"log"

	"github.com/brom/pibot/internal/pi"
	"github.com/brom/pibot/internal/telegram"
	tui "github.com/brom/pibot/internal/ui/telegram"
)

// renderQuestion puts one open question in front of the reader as its own message: the prompt is the
// asking side own words, one control per choice, the suggested one marked, and one control for refusing.
//
// The controls are keyed by the handle the centre issued and the position of the option, never by the
// option text, so a question cannot pick its own action through the words it was given. A question whose
// keys would not fit Telegram own ceiling is named in the log rather than sent half-made: a message with
// no working buttons would look like a question the daemon refuses to answer.
func (b *Bot) renderQuestion(ctx context.Context, chatID int64, token string, prompt string, options []string, recommended string) {
	if token == "" {
		log.Printf("pibot: a question arrived with no answer handle, chat=%d, so nothing was offered to the reader", chatID)
		return
	}
	rows, err := tui.QuestionRows(token, options, recommended, tui.Sentence(tui.Cancel))
	if err != nil {
		log.Printf("pibot: question chat=%d token=%q cannot be answered by tap: %v", chatID, token, err)
		return
	}
	text := prompt
	if text == "" {
		text = tui.Sentence(tui.Cancel)
	}
	// The question is delivered under this daemon own heading (row 3.1): the asking side words are
	// carried unchanged, and the shape around them - what a reader is being asked to do - is wording the
	// wording table owns.
	if header := tui.Sentence(tui.QuestionHeader); header != "" {
		text = header + "\n\n" + text
	}
	if _, err := b.tg.SendMessageWithMarkup(ctx, chatID, text, "", true, tui.BuildInlineKeyboard(rows)); err != nil {
		log.Printf("pibot: question chat=%d token=%q failed to reach the reader: %v", chatID, token, err)
	}
}

// HandleDialogCallback answers a tap on one open question. The centre decides whether that tap answers
// anything at all: a handle it never issued, a handle belonging to another chat, or a question that
// already closed resolves to nothing, and the tap is acknowledged without moving a run. Refusing is
// carried as its own action because what a refusal means for the run belongs to whoever asked.
func (b *Bot) HandleDialogCallback(ctx context.Context, cb *telegram.TelegramCallbackQuery) error {
	chatID := cb.Message.Chat.ID
	if err := b.tg.AnswerCallbackQuery(ctx, cb.ID); err != nil {
		log.Printf("pibot: failed to answer dialog callback id=%q: %v", cb.ID, err)
	}
	token, index, refused, ok := tui.ParseQuestionCallback(cb.Data)
	if !ok {
		log.Printf("pibot: dialog callback data=%q is not an answer this interface issued, chat=%d", cb.Data, chatID)
		return nil
	}
	door, ok := b.pi.(pi.DialogDoor)
	if !ok {
		log.Printf("pibot: the centre this bot stands on cannot answer questions, chat=%d token=%q", chatID, token)
		return nil
	}
	var resolved bool
	if refused {
		resolved = door.RefuseDialog(chatID, token)
	} else {
		resolved = door.AnswerDialogIndex(chatID, token, index)
	}
	log.Printf("pibot: dialog tap chat=%d token=%q index=%d refused=%v resolved=%v", chatID, token, index, refused, resolved)
	if !resolved {
		// The reader is told why the tap did nothing (row 2.3): a button that dies without a word teaches
		// nothing, and a reader who is not told has no way to know the run they were asked about is gone.
		if reason := tui.Sentence(tui.QuestionClosed); reason != "" {
			if _, err := b.tg.SendMessage(ctx, chatID, reason, "", true); err != nil {
				log.Printf("pibot: could not tell chat=%d why the tap answered nothing: %v", chatID, err)
			}
		}
	}
	return nil
}
