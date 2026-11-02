package bot

import (
	"context"
	"fmt"
	"log"
	"strings"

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
	// Every choice is named twice: as a control to tap and as a numbered line a reader can read whole.
	// A control label can be clipped by the client when a choice is long, while the line is not clipped,
	// and the number on the line is the position a tap is resolved by - the same order the controls are
	// laid out in. The words of the choice are carried unchanged.
	for i, option := range options {
		text += fmt.Sprintf("\n%d) %s", i+1, option)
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
	if resolved {
		b.markQuestionTaken(ctx, cb, token, index, refused)
		return nil
	}

	if !resolved {
		// The reader is told why the tap did nothing (row 2.3), and the controls that just proved
		// themselves dead come off that message with the same word: a button that can never resolve again
		// only invites the next dead tap, which is the shape the Master reported on 2026-11-02 - eight taps
		// on a question the centre had already closed. When the message cannot be edited, the word is sent
		// on its own rather than dropped.
		reason := tui.Sentence(tui.QuestionClosed)
		if reason == "" {
			return nil
		}
		if cb.Message != nil {
			text := cb.Message.Text
			if text == "" {
				text = tui.Sentence(tui.QuestionHeader)
			}
			text += "\n\n" + reason
			if err := b.tg.EditMessageTextWithMarkup(ctx, chatID, cb.Message.ID, text, "", tui.ClearInlineKeyboard()); err == nil {
				return nil
			} else {
				log.Printf("pibot: the dead controls of question token=%q could not be taken off the message in chat=%d: %v", token, chatID, err)
			}
		}
		if _, err := b.tg.SendMessage(ctx, chatID, reason, "", true); err != nil {
			log.Printf("pibot: could not tell chat=%d why the tap answered nothing: %v", chatID, err)
		}
	}
	return nil
}

// renderUncarriedQuestion says out loud that a question was asked which this interface cannot answer
// (row 3.4). No control is offered and no answer is ever sent for such a question: an answer here would be
// this daemon choosing what the reader meant. The asking side words are carried unchanged when the record
// brought any, and the shape of the notice - that this chat is not the place to answer - is wording the
// wording table owns.
func (b *Bot) renderUncarriedQuestion(ctx context.Context, chatID int64, prompt string) {
	text := tui.Sentence(tui.QuestionUncarried)
	if text == "" {
		return
	}
	if prompt != "" {
		text += "\n" + prompt
	}
	if _, err := b.tg.SendMessage(ctx, chatID, text, "", true); err != nil {
		log.Printf("pibot: could not tell chat=%d that a question cannot be answered from the chat: %v", chatID, err)
	}
}

// takeTextQuestionAnswer routes a chat message to the question it answers (row 3.3). While exactly one
// text question is open in this chat, the next message the chat sends is its answer, and the chat is told
// that its message was taken and for which question - an answer that vanishes into a run without a word
// looks like a message the daemon threw away.
//
// With more than one text question open the daemon says so and names what is open, and lets the message
// go on as an ordinary prompt: picking which question a message meant is the reader own act, and a guess
// here lands an answer on the wrong run. A message carrying media is not an answer either: the words of a
// question are text, and a photo would be dropped on the way.
func (b *Bot) takeTextQuestionAnswer(ctx context.Context, chatID int64, text string, hasMedia bool) bool {
	if hasMedia || strings.TrimSpace(text) == "" {
		return false
	}
	door, ok := b.pi.(pi.DialogDoor)
	if !ok {
		return false
	}
	open := door.OpenTextQuestions(chatID)
	if len(open) == 0 {
		return false
	}
	if len(open) > 1 {
		lines := tui.Sentence(tui.QuestionAmbiguous)
		for i, one := range open {
			lines += fmt.Sprintf("\n%d) %s", i+1, one.Prompt)
		}
		if _, err := b.tg.SendMessage(ctx, chatID, lines, "", true); err != nil {
			log.Printf("pibot: could not tell chat=%d that its message was not taken as an answer: %v", chatID, err)
		}
		return false
	}
	opened, ok := door.AnswerSoleTextQuestion(chatID, text)
	if !ok {
		return false
	}
	log.Printf("pibot: chat=%d message taken as the answer to open question token=%q", chatID, opened.Token)
	if said := tui.Sentence(tui.QuestionAnswered); said != "" {
		if _, err := b.tg.SendMessage(ctx, chatID, said+" "+opened.Prompt, "", true); err != nil {
			log.Printf("pibot: could not tell chat=%d that its message answered a question: %v", chatID, err)
		}
	}
	return true
}

// markQuestionTaken rewrites the question message once the centre has accepted the tap: the controls are
// taken away and the word the reader chose - or the refusal the reader gave - is said on the message
// itself. A tap that leaves no mark makes the reader wonder whether the answer was counted at all, and a
// message that keeps its controls goes on inviting a tap that can answer nothing. The words of the
// question are carried unchanged; what is added around them is wording this interface owns.
func (b *Bot) markQuestionTaken(ctx context.Context, cb *telegram.TelegramCallbackQuery, token string, index int, refused bool) {
	chatID := cb.Chat.ID
	if cb.Message == nil {
		log.Printf("pibot: a tap answered question token=%q in chat=%d, but the message it rode on is gone, so no word was left on it", token, chatID)
		return
	}
	if chatID == 0 {
		chatID = cb.Message.Chat.ID
	}
	mark := tui.Sentence(tui.QuestionRefusalTaken)
	if !refused {
		word, ok := tui.OptionLineFromText(cb.Message.Text, index)
		if !ok {
			mark = tui.Sentence(tui.QuestionTakenUnnamed)
		} else {
			mark = tui.Sentence(tui.QuestionTaken) + " " + word
		}
	}
	text := cb.Message.Text
	if text == "" {
		text = tui.Sentence(tui.QuestionHeader)
	}
	text += "\n\n" + mark
	if err := b.tg.EditMessageTextWithMarkup(ctx, chatID, cb.Message.ID, text, "", tui.ClearInlineKeyboard()); err != nil {
		log.Printf("pibot: the accepted answer could not be written on question token=%q chat=%d: %v", token, chatID, err)
	}
}
