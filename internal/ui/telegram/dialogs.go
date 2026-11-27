package telegram

import (
	"context"
	"fmt"
	"github.com/brom/pibot/internal/agent"
	"log"
	"strconv"
	"strings"
	"sync"

	"github.com/brom/pibot/internal/telegram"
	"github.com/brom/pibot/internal/translate"
)

// questionFlow is the lock one chat's question flow works under, made on first sight of that chat. It is the
// outermost lock of the three the question memory keeps: the message memory and the redraw memory are taken
// inside it, never the other way round.
func (b *Bot) questionFlow(chatID int64) *sync.Mutex {
	b.flowMu.Lock()
	defer b.flowMu.Unlock()
	if b.chatFlow == nil {
		b.chatFlow = map[int64]*sync.Mutex{}
	}
	flow, ok := b.chatFlow[chatID]
	if !ok {
		flow = &sync.Mutex{}
		b.chatFlow[chatID] = flow
	}
	return flow
}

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
	// One step of this chat's question flow at a time, so that the step drawn here is drawn over the message
	// of the step before it, and after the word that step left there.
	flow := b.questionFlow(chatID)
	flow.Lock()
	defer flow.Unlock()
	// Before anything is drawn, the chat is cleared of the questions whose dialogs the centre has closed: their
	// controls answer nothing, and the message they ride on goes on taking the reader's words for a question
	// nobody waits behind (row 2.7, measured live 2026-11-14 05:48:12).
	b.takeOffTheControlsOfQuestionsThatClosed(ctx, chatID)
	// The words the reader is about to be shown are asked for in his language before anything is drawn (spec
	// telegram-bridge, "A question the agent asks reaches the reader in his language"). The asking side's own
	// words stay in the centre and a control stays keyed by token and position, so a translated label cannot
	// move an answer - the choice the agent is told about is the choice the agent wrote.
	prompt, options, recommended = b.translateQuestionForReader(ctx, chatID, prompt, options, recommended)
	rows, err := QuestionRows(token, options, recommended, Sentence(Cancel))
	if err != nil {
		log.Printf("pibot: question chat=%d token=%q cannot be answered by tap: %v", chatID, token, err)
		return
	}
	text := prompt
	if text == "" {
		text = Sentence(Cancel)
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
	if header := Sentence(QuestionHeader); header != "" {
		text = header + "\n\n" + text
	}
	keyboard := BuildInlineKeyboard(rows)
	// A question that comes back in the shape of the one the reader closed with a tap belongs on the message it
	// was already on: the asking side is walking him through one question one tap at a time, and a message per
	// step reads to him as a pile of questions (change one-question-several-answers, rows 3.1-3.3). A rewrite
	// Telegram refuses - the message is gone, the chat moved - sends the question as a message of its own,
	// because a question the reader never sees is the worse failure (row 3.7). "The message already reads
	// exactly this" is the rewrite happening, not a failure to report.
	if id, ok := b.takeQuestionRedraw(chatID, token, options); ok {
		if err := b.tg.EditMessageTextWithMarkup(ctx, chatID, id, text, "", keyboard); err == nil || telegram.IsMessageNotModified(err) {
			b.recordQuestionMessageID(chatID, token, id, text, prompt, options)
			return
		} else {
			log.Printf("pibot: the question chat=%d token=%q could not be drawn again on message %d (%v), so it goes to the reader as a message of its own", chatID, token, id, err)
		}
	}
	resp, err := b.tg.SendMessageWithMarkup(ctx, chatID, text, "", true, keyboard)
	if err != nil {
		log.Printf("pibot: question chat=%d token=%q failed to reach the reader: %v", chatID, token, err)
		return
	}
	// The message the controls rode on is remembered, because a run that ends with this question still open
	// has to take them off without being told which message it was (row 3.4).
	b.recordQuestionMessage(chatID, token, resp, text, prompt, options)
}

// translateQuestionForReader asks the translator for the words a question is drawn with: the question first,
// then each choice in its own call - a joined list comes back merged or renumbered, and the numbered lines are
// the positions a tap is resolved by (design decision 2 of the-translator-captures-questions-and-keeps-its-own-file).
// The recommendation the asking side named is carried by position, because the translated choice is no longer the
// string the asking side wrote. A bridge with no translator hands back exactly what it was given.
func (b *Bot) translateQuestionForReader(ctx context.Context, chatID int64, prompt string, options []string, recommended string) (string, []string, string) {
	if b.translationClient() == nil {
		return prompt, options, recommended
	}
	translatedPrompt := b.translateDirection(ctx, chatID, "question->reader", prompt, translate.SourceQuestion)
	translatedOptions := make([]string, 0, len(options))
	for _, option := range options {
		translatedOptions = append(translatedOptions, b.translateDirection(ctx, chatID, "question->reader", option, translate.SourceQuestion))
	}
	recommendedOut := ""
	for i, option := range options {
		if option == recommended {
			recommendedOut = translatedOptions[i]
			break
		}
	}
	return translatedPrompt, translatedOptions, recommendedOut
}

// HandleDialogCallback answers a tap on one open question. The centre decides whether that tap answers
// anything at all: a handle it never issued, a handle belonging to another chat, or a question that
// already closed resolves to nothing, and the tap is acknowledged without moving a run. Refusing is
// carried as its own action because what a refusal means for the run belongs to whoever asked.
func (b *Bot) HandleDialogCallback(ctx context.Context, cb *telegram.TelegramCallbackQuery) error {
	chatID := cb.Message.Chat.ID
	// The press was already acknowledged by the reading side the moment it was fetched, so this side does not
	// answer the same press a second time. What this handler owes the reader is the word on the question message:
	// the mark of an accepted answer, or the reason the tap answered nothing.
	token, index, refused, ok := ParseQuestionCallback(cb.Data)
	if !ok {
		log.Printf("pibot: dialog callback data=%q is not an answer this interface issued, chat=%d", cb.Data, chatID)
		return nil
	}
	// This tap is one step of the chat's question flow: the word it writes and the memory it leaves behind
	// are settled before the next question of this chat is drawn.
	flow := b.questionFlow(chatID)
	flow.Lock()
	defer flow.Unlock()
	door := b.dialogs
	if door == nil {
		log.Printf("pibot: the centre this bot stands on cannot answer questions, chat=%d token=%q", chatID, token)
		return nil
	}
	var resolved bool
	// The answer is worked out first, and the word the reader is owed goes on the question message after it:
	// an answer must never queue behind the writing it follows, and a press the daemon has resolved is a fact
	// the journal carries before the edit that explains it (the two working sides of 2026-11-02). What the
	// chat lock above buys is the next step's turn: the asking side is released by this call and asks at once,
	// and its question finds this handler's memory of the step just closed - the mark on the message, and the
	// place the next step belongs - already settled. Measured live 2026-11-14 05:57-05:59 without that lock:
	// one question the reader was toggling put nine messages in front of him, because every next step arrived
	// while this handler still held the closed step's record, found its own shape claimed, and went off to a
	// message of its own. The row 3.1 redraw was green in the tests only because a test asks its next step
	// after this handler has finished, which is the one ordering the asking side never has to wait for.
	if refused {
		resolved = door.RefuseQuestionAnswer(chatRef(chatID), token)
	} else {
		resolved = door.AnswerQuestionChoice(chatRef(chatID), token, index)
	}
	log.Printf("pibot: dialog tap chat=%d token=%q index=%d refused=%v resolved=%v", chatID, token, index, refused, resolved)
	// Whichever way this tap went, the question it was aimed at is no longer open: an accepted answer leaves its
	// mark, a dead tap leaves the reason, and neither is a question to clean up again later.
	held, hadRecord := b.questionMessageRecord(chatID, token)
	b.forgetQuestionMessage(chatID, token)
	if resolved {
		b.markQuestionTaken(ctx, cb, token, index, refused)
		if !refused && hadRecord {
			// The asking side may come back with the same controls and one mark moved - that is how a question
			// the reader answers by keeping several choices is walked through. Its place is the message this tap
			// just closed, and the centre's next question is the only one that may be drawn there.
			b.rememberQuestionRedraw(chatID, held.messageID, held.options)
		}
		return nil
	}

	if !resolved {
		// The reader is told why the tap did nothing (row 2.3), and the controls that just proved
		// themselves dead come off that message with the same word: a button that can never resolve again
		// only invites the next dead tap, which is the shape the Master reported on 2026-11-02 - eight taps
		// on a question the centre had already closed. When the message cannot be edited, the word is sent
		// on its own rather than dropped.
		reason := Sentence(QuestionClosed)
		if reason == "" {
			return nil
		}
		if cb.Message != nil {
			text := cb.Message.Text
			if text == "" {
				text = Sentence(QuestionHeader)
			}
			text += "\n\n" + reason
			if err := b.tg.EditMessageTextWithMarkup(ctx, chatID, cb.Message.ID, text, "", ClearInlineKeyboard()); err == nil {
				return nil
			} else if telegram.IsMessageNotModified(err) {
				// Telegram answered that the message already reads exactly as this cleanup would leave it,
				// which is the cleanup being done rather than a failure to report. Measured live 2026-11-02
				// 21:26:28: three taps whose snapshots predated the first edit each produced this answer, and
				// the bridge sent the closing word once per tap - three copies of one sentence for three taps,
				// with nothing telling the reader which tap counted. Saying it again is the second defect; the
				// first one - controls left standing - was fixed by the edit that already happened.
				log.Printf("pibot: question token=%q in chat=%d already carries the closing word and has no controls, so a further tap added nothing", token, chatID)
				return nil
			} else {
				log.Printf("pibot: the dead controls of question token=%q could not be taken off the message in chat=%d: %v", token, chatID, err)
			}
		}
		if _, err := b.tg.SendMessage(ctx, chatID, reason, "", true, 0); err != nil {
			log.Printf("pibot: could not tell chat=%d why the tap answered nothing: %v", chatID, err)
		}
	}
	return nil
}

// questionRecord is the memory of the message a question was delivered on, kept so the controls can be taken off
// when the run that asked it ends with the question still open.
type questionRecord struct {
	messageID int64
	text      string
	// prompt is the question as the reader was shown it - translated when the bridge is configured with a
	// translator - so a confirmation about this question can name it in the words he read.
	prompt string
	// options are the controls the question carried, in the order the asking side gave them. They are kept so
	// the shape of the next question can be compared with the question this chat just closed.
	options []string
}

// redrawRecord is the memory that a question was closed by a tap the centre accepted, and may be asked again
// in the shape it had - the same controls, the marks moved. Its message is where the next one belongs, so a
// reader walking through one question one tap at a time stays on one message (change
// one-question-several-answers, rows 3.1-3.7).
type redrawRecord struct {
	messageID int64
	labels    []string
}

// recordQuestionMessage remembers the message a question rode on. A delivery whose identity this bridge cannot
// read is named in the log rather than stored quietly: such a question cannot be cleaned later, and the reader
// deserves to know that the cleanup is not coming.
func (b *Bot) recordQuestionMessage(chatID int64, token string, response any, text string, prompt string, options []string) {
	id, err := strconv.ParseInt(telegram.MessageIDOf(response), 10, 64)
	if err != nil || id == 0 {
		log.Printf("pibot: question chat=%d token=%q was delivered without a message identity this bridge can read, so its controls cannot be taken off later", chatID, token)
		return
	}
	b.recordQuestionMessageID(chatID, token, id, text, prompt, options)
}

// recordQuestionMessageID remembers the message a question rides on, given the identity outright - which is
// what a redraw has: the message it just rewrote, not a Telegram response to read apart.
func (b *Bot) recordQuestionMessageID(chatID int64, token string, id int64, text string, prompt string, options []string) {
	if id == 0 {
		log.Printf("pibot: question chat=%d token=%q was drawn without a message identity this bridge can read, so its controls cannot be taken off later", chatID, token)
		return
	}
	if b.dialogs != nil {
		b.dialogs.MarkQuestionShown(chatRef(chatID), token, strconv.FormatInt(id, 10))
	}
	b.questionMsgMu.Lock()
	defer b.questionMsgMu.Unlock()
	if b.questionMessages == nil {
		b.questionMessages = map[int64]map[string]questionRecord{}
	}
	if b.questionMessages[chatID] == nil {
		b.questionMessages[chatID] = map[string]questionRecord{}
	}
	b.questionMessages[chatID][token] = questionRecord{messageID: id, text: text, prompt: prompt, options: options}
	// The message id goes in the journal because it is the fact a question's whole life is measured by: one
	// question, one message, rewritten once per tap (row 4.1). The Telegram call log says which method moved
	// what; only this line says which message a question is standing on.
	log.Printf("pibot: question chat=%d token=%q is drawn on message %d", chatID, token, id)
}

// forgetQuestionMessage drops a question the reader already answered or refused: the mark of that answer is what
// the message should keep, and a later closing must not overwrite it.
func (b *Bot) forgetQuestionMessage(chatID int64, token string) {
	b.questionMsgMu.Lock()
	defer b.questionMsgMu.Unlock()
	if b.questionMessages[chatID] == nil {
		return
	}
	delete(b.questionMessages[chatID], token)
}

// questionMessageRecord reads back what renderQuestion remembered, before the caller drops it: a tap that
// closed a question needs the message it rode on and the controls it carried.
func (b *Bot) questionMessageRecord(chatID int64, token string) (questionRecord, bool) {
	b.questionMsgMu.Lock()
	defer b.questionMsgMu.Unlock()
	rec, ok := b.questionMessages[chatID][token]
	return rec, ok
}

// rememberQuestionRedraw marks the message of a question the reader answered by tap as the place the asking
// side's next question belongs, provided it comes back in the same shape. A refusal is not this: a refusal
// ends the question, and nothing follows it in the same shape.
func (b *Bot) rememberQuestionRedraw(chatID int64, messageID int64, options []string) {
	if messageID == 0 || len(options) == 0 {
		return
	}
	b.redrawMu.Lock()
	defer b.redrawMu.Unlock()
	if b.redrawAfter == nil {
		b.redrawAfter = map[int64]redrawRecord{}
	}
	b.redrawAfter[chatID] = redrawRecord{messageID: messageID, labels: questionShape(options)}
}

// takeQuestionRedraw answers the one question renderQuestion asks: is this the question this chat closed a
// moment ago, in the shape it had? The marks the asking side puts in front of the controls are not part of the
// shape, because they are the state of that question rather than a different question. The memory is used once:
// a question that does not match consumes it, so an unrelated question can never be drawn over an old answer.
func (b *Bot) takeQuestionRedraw(chatID int64, token string, options []string) (int64, bool) {
	if b.busyMessageIDs(chatID, options) {
		// The controls this question would redraw are still answering another open question of this chat, so
		// that message is not this question's to rewrite (row 3.5). Named in the log because this is the
		// refusal that laid nine questions in front of the reader on 2026-11-14 while every test stayed green.
		log.Printf("pibot: question chat=%d token=%q is not redrawn: another question of this shape is open in this chat", chatID, token)
		b.clearQuestionRedraw(chatID)
		return 0, false
	}
	b.redrawMu.Lock()
	defer b.redrawMu.Unlock()
	held, ok := b.redrawAfter[chatID]
	delete(b.redrawAfter, chatID)
	if !ok || !sameQuestionShape(questionShape(options), held.labels) {
		return 0, false
	}
	return held.messageID, true
}

// takeOffTheControlsOfQuestionsThatClosed takes the controls off every question this bridge drew into the
// chat whose dialog the centre has closed - the reader answered it, or the wait behind it ended. The words of
// the question stay, the closing word goes under them, and nothing is sent as a second message (spec
// telegram-bridge, "Controls of a question that can no longer be answered are taken away"). Removing a
// control answers nothing on the reader's behalf: the asking side is told nothing here.
//
// Whether a question is still open is the centre's own fact and never a rendering decision of this interface
// (row 7.3 of carry-agent-questions-to-the-interface), so the centre's account is taken as the fact it is: a
// question the centre holds keeps its controls, because the reader is still being asked and taking them away
// would answer for him.
//
// It runs from two moments: the end of a run, for the questions a run leaves standing, and the drawing of a
// question, for the questions that closed while their run went on. Measured live 2026-11-14: a question
// whose wait ran out kept its buttons for over four hours, and at 05:48:12 the reader's message went into it
// - "message taken as the answer to open question token=185" - with no run left behind it to move.
func (b *Bot) takeOffTheControlsOfQuestionsThatClosed(ctx context.Context, chatID int64) {
	held := b.questionsTheCentreStillHolds(chatID)
	b.questionMsgMu.Lock()
	left := map[string]questionRecord{}
	for token, rec := range b.questionMessages[chatID] {
		left[token] = rec
	}
	b.questionMsgMu.Unlock()
	reason := Sentence(QuestionClosed)
	for token, rec := range left {
		if held[token] {
			log.Printf("pibot: question token=%q of chat=%d keeps its controls: the centre still holds it open, so the reader is still being asked", token, chatID)
			continue
		}
		text := rec.text
		if reason != "" {
			text += "\n\n" + reason
		}
		if err := b.tg.EditMessageTextWithMarkup(ctx, chatID, rec.messageID, text, "", ClearInlineKeyboard()); err != nil {
			log.Printf("pibot: the controls of question token=%q, closed in chat=%d, could not be taken off message %d: %v", token, chatID, rec.messageID, err)
			continue
		}
		log.Printf("pibot: the controls of question token=%q were taken off message %d in chat=%d: the centre no longer holds it open", token, rec.messageID, chatID)
		b.forgetQuestionMessage(chatID, token)
	}
}

// busyMessageIDs answers whether a question of this same shape is open in this chat right now, which is the one
// case where a redraw would steal a live question's message. The caller's lock order is kept: this reads the
// question memory and lets go of it before the redraw memory is touched.
func (b *Bot) busyMessageIDs(chatID int64, options []string) bool {
	b.questionMsgMu.Lock()
	var open []questionRecord
	for _, rec := range b.questionMessages[chatID] {
		if sameQuestionShape(questionShape(rec.options), questionShape(options)) {
			open = append(open, rec)
		}
	}
	b.questionMsgMu.Unlock()
	if len(open) == 0 {
		return false
	}
	b.redrawMu.Lock()
	held, ok := b.redrawAfter[chatID]
	b.redrawMu.Unlock()
	if !ok {
		return false
	}
	for _, rec := range open {
		if rec.messageID == held.messageID {
			return true
		}
	}
	return false
}

// clearQuestionRedraw drops the memory when the asking side went away with the question still open: a message
// nobody waits behind any more is not a place for a future question.
func (b *Bot) clearQuestionRedraw(chatID int64) {
	b.redrawMu.Lock()
	defer b.redrawMu.Unlock()
	delete(b.redrawAfter, chatID)
}

// questionShape is what two questions are compared by: the labels of their controls with any leading mark
// taken off. The order is kept, because a control the reader taps is resolved by its position.
func questionShape(options []string) []string {
	shape := make([]string, 0, len(options))
	for _, option := range options {
		shape = append(shape, StripChoiceMark(option))
	}
	return shape
}

func sameQuestionShape(wanted []string, held []string) bool {
	if len(wanted) != len(held) {
		return false
	}
	for i := range wanted {
		if wanted[i] != held[i] {
			return false
		}
	}
	return true
}

// questionsTheCentreStillHolds names the questions of this chat the centre has not finished with: the reader
// can answer them right now, and the asking side still waits behind them. The bridge asks the centre, because
// whether a question is open is the centre's own fact and never a rendering decision of this interface - the
// door answers with a handle, a prompt and a kind, and no record of how the question was produced (row 7.3 of
// openspec/changes/carry-agent-questions-to-the-interface, requirement agent-questions: "An interface
// understands that a question can arrive from the agent"). The handles are the ones the ledger issued, which
// are the ones this bridge remembered, so the two accounts meet on a handle and on nothing else.
func (b *Bot) questionsTheCentreStillHolds(chatID int64) map[string]bool {
	door := b.dialogs
	if door == nil {
		return nil
	}
	open := door.OpenQuestionList(chatRef(chatID))
	if len(open) == 0 {
		return nil
	}
	held := make(map[string]bool, len(open))
	for _, one := range open {
		held[one.Token] = true
	}
	return held
}

// centreHoldsAQuestion answers the same centre fact for the callers that only need a yes or a no: this chat
// holds a question the reader can still answer. Row 7.3 of
// openspec/changes/carry-agent-questions-to-the-interface; the function above says why the interface defers to
// the centre's account of its own questions instead of to the fact that a run closed.
func (b *Bot) centreHoldsAQuestion(chatID int64) bool {
	return len(b.questionsTheCentreStillHolds(chatID)) > 0
}

// clearQuestionsLeftOpen takes the controls off every question this bridge rendered into the chat and never
// resolved - the shape of a run that ended while it waited for the reader. The words of the question stay, the
// reason is written under them, and nothing is sent as a second message: one message carries both facts.
//
// A question the centre still holds open is left standing (row 7.3 of
// openspec/changes/carry-agent-questions-to-the-interface, scenario "A question arrives while its run is
// closing"). The measured failure this function was written for is a question nobody waits behind any more -
// eight taps on controls of a question the centre had already refused as conversation_closed, 2026-11-02 - and
// the fact that decides it is the centre's own account, not that a run closed. While the asking side still
// waits and the reader can still answer, taking the controls away answers the question on the reader's behalf,
// which no layer may do. The centre refuses this ending the same way for the same reason: holdForClosingAsk
// holds a run's ending back while the chat's open count is above zero, so the interface and the centre refuse
// this shape at one granularity - per chat, per question the ledger still holds.
func (b *Bot) clearQuestionsLeftOpen(ctx context.Context, chatID int64) {
	// One step of the chat's question flow: the controls are taken off while no question of this chat is
	// being drawn, so a cleanup cannot pass a draw by a moment and edit the message it just delivered.
	flow := b.questionFlow(chatID)
	flow.Lock()
	defer flow.Unlock()
	// A run that ends with its question still open is not going to re-ask it in the same shape: the message a
	// closed tap left behind keeps the word that tap wrote there.
	b.clearQuestionRedraw(chatID)
	b.takeOffTheControlsOfQuestionsThatClosed(ctx, chatID)
}

// renderUncarriedQuestion says out loud that a question was asked which this interface cannot answer
// (row 3.4). No control is offered and no answer is ever sent for such a question: an answer here would be
// this daemon choosing what the reader meant. The asking side words are carried unchanged when the record
// brought any, and the shape of the notice - that this chat is not the place to answer - is wording the
// wording table owns.
func (b *Bot) renderUncarriedQuestion(ctx context.Context, chatID int64, prompt string) {
	text := Sentence(QuestionUncarried)
	if text == "" {
		return
	}
	if prompt != "" {
		text += "\n" + prompt
	}
	if _, err := b.tg.SendMessage(ctx, chatID, text, "", true, 0); err != nil {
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
	door := b.dialogs
	if door == nil {
		return false
	}
	// The words that answer a question are one step of the chat's question flow: the message of the question
	// being closed is settled - its controls taken off, its memory dropped - before the asking side is allowed
	// to draw its next question in this chat.
	flow := b.questionFlow(chatID)
	flow.Lock()
	defer flow.Unlock()
	open := door.OpenQuestionList(chatRef(chatID))
	if len(open) == 0 {
		return false
	}
	if len(open) > 1 {
		lines := Sentence(QuestionAmbiguous)
		for i, one := range open {
			lines += fmt.Sprintf("\n%d) %s", i+1, one.Prompt)
		}
		if _, err := b.tg.SendMessage(ctx, chatID, lines, "", true, 0); err != nil {
			log.Printf("pibot: could not tell chat=%d that its message was not taken as an answer: %v", chatID, err)
		}
		return false
	}
	if len(open) != 1 {
		lines := Sentence(QuestionAmbiguous)
		for i, one := range open {
			lines += fmt.Sprintf("\n%d) %s", i+1, one.Prompt)
		}
		if _, err := b.tg.SendMessage(ctx, chatID, lines, "", true, 0); err != nil {
			log.Printf("pibot: could not tell chat=%d that its message was not taken as an answer: %v", chatID, err)
		}
		return false
	}
	// The words the reader typed answering a question of the agent's are prose the agent side has to read in
	// English (spec telegram-bridge, "The reader's prose reaches the agent in English"), and they are translated
	// here because this is the one door a typed answer travels on. The chat keeps the words he wrote: what he
	// reads back is the question his message answered, in his own language (row 3.1).
	answer := b.translateDirection(ctx, chatID, "question-answer->agent", text, translate.SourceQuestionAnswer)
	opened, ok := door.AnswerOpenQuestion(chatRef(chatID), answer)
	if !ok {
		return false
	}
	log.Printf("pibot: chat=%d message taken as the answer to open question token=%q", chatID, opened.Token)
	// The memory of the question comes down and its controls come off the message it rode on, at the moment
	// the dialog behind them closes - and typed words are that moment. Measured live 2026-11-14 they stayed
	// on, and the reader went on tapping the controls of a question his own words had already answered.
	held, hadRecord := b.questionMessageRecord(chatID, opened.Token)
	b.forgetQuestionMessage(chatID, opened.Token)
	if hadRecord {
		if err := b.tg.EditMessageTextWithMarkup(ctx, chatID, held.messageID, held.text, "", ClearInlineKeyboard()); err != nil {
			log.Printf("pibot: the controls of question token=%q, answered by typed words in chat=%d, could not be taken off message %d: %v", opened.Token, chatID, held.messageID, err)
		}
	}
	// The line the chat gets depends on the act that closed its question: typed words that answered a
	// question which offered options supersede the press the reader could have made instead (row 6.1 of
	// carry-agent-questions-to-the-interface).
	// The question is named in the words the reader was shown, which is what he answered: the asking side wrote
	// it in its own language, and a confirmation quoting those words would name something the reader never read
	// (row 2.3 of the-translator-captures-questions-and-keeps-its-own-file).
	questionWords := opened.Prompt
	if hadRecord && held.prompt != "" {
		questionWords = held.prompt
	}
	if said := answerNoticeFor(opened.Kind); said != "" {
		if _, err := b.tg.SendMessage(ctx, chatID, said+" "+questionWords, "", true, 0); err != nil {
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
	mark := Sentence(QuestionRefusalTaken)
	if !refused {
		word, ok := OptionLineFromText(cb.Message.Text, index)
		if !ok {
			mark = Sentence(QuestionTakenUnnamed)
		} else {
			mark = Sentence(QuestionTaken) + " " + word
		}
	}
	text := cb.Message.Text
	if text == "" {
		text = Sentence(QuestionHeader)
	}
	text += "\n\n" + mark
	if err := b.tg.EditMessageTextWithMarkup(ctx, chatID, cb.Message.ID, text, "", ClearInlineKeyboard()); err != nil {
		log.Printf("pibot: the accepted answer could not be written on question token=%q chat=%d: %v", token, chatID, err)
	}
}

// answerNoticeFor picks the sentence that confirms an answer the reader gave by typing words. A question
// that offered options needs its own line: the reader has to be told that the words decided the answer
// and that a press for an option no longer counts. The words themselves live in the wording table
// (internal/ui/telegram/wording.go); this function names a Code and spells no sentence (row 6.1 of
// carry-agent-questions-to-the-interface).
func answerNoticeFor(kind agent.DialogKind) string {
	if kind == agent.DialogChoice {
		return Sentence(QuestionAnsweredByTypedWords)
	}
	return Sentence(QuestionAnswered)
}
