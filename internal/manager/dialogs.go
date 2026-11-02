package manager

import (
	"context"
	"log"
	"strconv"
	"sync"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// openDialog is one question the centre is holding open for a reader to answer.
type openDialog struct {
	conv   contract.ConversationID
	token  string
	dialog agent.Dialog
	done   chan agent.DialogAnswer
	// shown says this question has been put in front of the chat. A chat is shown one question at a time:
	// the centre keeps every question the asking side asked, but a second question waits its turn instead
	// of joining the first one in front of the reader.
	shown bool
}

// DialogLedger keeps the questions this daemon has been asked and not yet answered. It exists because
// a question is a fact about a run with the same weight as a drain: the run is paused until something
// answers it, and an answer has to reach the one question it belongs to. A token the centre never
// issued resolves nothing - answering a question nobody asked, or answering the wrong one, is what this
// ledger makes impossible.
type DialogLedger struct {
	mu     sync.Mutex
	hub    OutputHub
	next   int
	open   map[string]*openDialog
	byConv map[contract.ConversationID][]*openDialog
}

// NewDialogLedger builds the ledger over the output bus the centre already publishes runs onto: a
// question reaches the reader-facing side the same way a run does, on one report, and no second
// transport is introduced for it.
func NewDialogLedger(hub OutputHub) *DialogLedger {
	return &DialogLedger{hub: hub, open: map[string]*openDialog{}, byConv: map[contract.ConversationID][]*openDialog{}}
}

// Ask publishes the question and waits for the answer that belongs to it. The token it returns is the
// handle an answer arrives on: the reader-facing side is shown the prompt, the options and this handle,
// and nothing but an answer carried on it resolves the wait. When the asking side set its own deadline,
// the wait ends with it and resolves as a refusal, because this daemon does not answer a question the
// asking side has already resolved on its own, and a question nobody will ever answer again is closed
// rather than left open.
func (l *DialogLedger) Ask(ctx context.Context, conv contract.ConversationID, dialog agent.Dialog) agent.DialogAnswer {
	if l == nil || dialog.ID == "" {
		return agent.DialogAnswer{Refused: true}
	}
	l.mu.Lock()
	l.next++
	token := strconv.Itoa(l.next)
	opened := &openDialog{conv: conv, token: token, dialog: dialog, done: make(chan agent.DialogAnswer, 1)}
	l.open[token] = opened
	l.byConv[conv] = append(l.byConv[conv], opened)
	hub := l.hub
	show := l.nextToShowLocked(conv) == opened
	opened.shown = show
	l.mu.Unlock()

	if show && hub != nil {
		hub.Publish(contract.Event{
			Kind:         contract.QuestionAsked,
			Conversation: conv,
			Text:         dialog.Prompt,
			Options:      dialog.Options,
			Recommended:  dialog.Recommended,
			AnswerToken:  token,
		})
	}

	select {
	case answer := <-opened.done:
		return answer
	case <-ctx.Done():
		l.close(opened, RefusalWaitEnded)
		return agent.DialogAnswer{Refused: true, Reason: RefusalWaitEnded}
	}
}

// nextToShowLocked returns the question that should take the chat now, or nil when the chat already holds
// a question it was shown. Call it with l.mu held. Questions are taken in the order they arrived, so a
// question asked while another is open is not skipped and not answered on the reader behalf - it is simply
// next in line.
func (l *DialogLedger) nextToShowLocked(conv contract.ConversationID) *openDialog {
	var next *openDialog
	for _, one := range l.byConv[conv] {
		select {
		case <-one.done:
			continue
		default:
		}
		if one.shown {
			return nil
		}
		if next == nil {
			next = one
		}
	}
	return next
}

// askedEvent is the report a question makes when it reaches the chat.
func askedEvent(conv contract.ConversationID, opened *openDialog) contract.Event {
	return contract.Event{
		Kind:         contract.QuestionAsked,
		Conversation: conv,
		Text:         opened.dialog.Prompt,
		Options:      opened.dialog.Options,
		Recommended:  opened.dialog.Recommended,
		AnswerToken:  opened.token,
	}
}

// showNextLocked marks the question next in line as shown and hands back the report it owes the chat. Call
// it with l.mu held and publish the event once the lock is let go: a hub that hands a report to a
// subscriber must not be doing it while the centre own book is closed.
func (l *DialogLedger) showNextLocked(conv contract.ConversationID) *contract.Event {
	next := l.nextToShowLocked(conv)
	if next == nil || l.hub == nil {
		return nil
	}
	next.shown = true
	event := askedEvent(conv, next)
	return &event
}

// The refusal reasons the centre names. A refusal is one shape to the asking side - no value, and a
// refusal flag - and these words say which of the several different things that end a question without an
// answer actually happened, so a daemon that knows does not answer with a shrug.
const (
	RefusalReaderRefused      = "reader_refused"
	RefusalConversationClosed = "conversation_closed"
	RefusalWaitEnded          = "wait_ended"
)

// Answer resolves one open question with the value the reader gave, on the handle the centre issued for
// it. It reports false and changes nothing when that handle is not open: a stale tap, a duplicated tap,
// or a tap for a question another chat was asked must not answer anything, and inventing a value for a
// question nobody asked is the failure this ledger exists to prevent.
// OpenQuestions reports the questions still open in one conversation, in the order they were opened.
// The centre reports them because a reader with more than one question in front of them has to say
// which one an answer belongs to, and only the centre knows which ones are still open.
type OpenQuestion struct {
	Token  string
	Prompt string
	Kind   agent.DialogKind
}

func (l *DialogLedger) OpenQuestions(conv contract.ConversationID) []OpenQuestion {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	var out []OpenQuestion
	for _, one := range l.byConv[conv] {
		// Only a question the chat was shown is named: a question still waiting its turn is nothing the
		// reader can answer, and naming it would invite an answer aimed at a question the chat cannot see.
		if !one.shown {
			continue
		}
		select {
		case <-one.done:
			continue
		default:
		}
		out = append(out, OpenQuestion{Token: one.token, Prompt: one.dialog.Prompt, Kind: one.dialog.Kind})
	}
	return out
}

// AnswerSoleTextQuestion hands the words the reader typed to the one text question this conversation has
// open. It answers nothing when there is not exactly one: guessing which question a message was meant for
// is how an answer lands on the wrong run, and the reader is asked which question they mean instead.
func (l *DialogLedger) AnswerSoleTextQuestion(conv contract.ConversationID, value string) (OpenQuestion, bool) {
	open := l.OpenQuestions(conv)
	var sole OpenQuestion
	found := 0
	for _, one := range open {
		if one.Kind == agent.DialogText {
			sole = one
			found++
		}
	}
	if found != 1 {
		return OpenQuestion{}, false
	}
	if !l.Answer(conv, sole.Token, value) {
		return OpenQuestion{}, false
	}
	return sole, true
}

func (l *DialogLedger) Answer(conv contract.ConversationID, token string, value string) bool {
	return l.resolve(conv, token, agent.DialogAnswer{Value: value})
}

// AnswerIndex resolves one open question by the position the reader tapped. The value handed to the
// asking side is the option the centre stores with the question, never a string the interface carried:
// option words belong to whoever asked, and a tap is a position, not a text. A position outside the list
// that was offered answers nothing.
func (l *DialogLedger) AnswerIndex(conv contract.ConversationID, token string, index int) bool {
	l.mu.Lock()
	opened, ok := l.open[token]
	if !ok || opened.conv != conv || index < 0 || index >= len(opened.dialog.Options) {
		l.mu.Unlock()
		return false
	}
	value := opened.dialog.Options[index]
	l.mu.Unlock()
	return l.resolve(conv, token, agent.DialogAnswer{Value: value})
}

// Refuse resolves one open question as a refusal. What a refusal means for the run is decided by
// whoever asked - this daemon hands over the refusal itself and no value in its place.
func (l *DialogLedger) Refuse(conv contract.ConversationID, token string) bool {
	return l.resolve(conv, token, agent.DialogAnswer{Refused: true, Reason: RefusalReaderRefused})
}

// CloseConversation closes every question still open in one conversation: the asking side stopped
// meaning them, so a tap that arrives later answers nothing. Each open wait resolves as a refusal, the
// same shape a reader refusal takes, so the asking side is never left waiting on a run that is gone.
func (l *DialogLedger) CloseConversation(conv contract.ConversationID) {
	l.mu.Lock()
	opened := l.byConv[conv]
	l.byConv[conv] = nil
	l.mu.Unlock()
	for _, one := range opened {
		l.close(one, RefusalConversationClosed)
	}
}

// OpenCount reports how many questions are still open in one conversation. The daemon reports it the
// way it reports a drain it is waiting over: a run paused on a question is a state a reader is told
// about, not one kept hidden behind a status line.
func (l *DialogLedger) OpenCount(conv contract.ConversationID) int {
	if l == nil {
		return 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	count := 0
	for _, one := range l.byConv[conv] {
		select {
		case <-one.done:
		default:
			count++
		}
	}
	return count
}

func (l *DialogLedger) resolve(conv contract.ConversationID, token string, answer agent.DialogAnswer) bool {
	if l == nil || token == "" {
		return false
	}
	l.mu.Lock()
	opened, ok := l.open[token]
	if !ok || opened.conv != conv {
		l.mu.Unlock()
		// The answer belongs to a question this centre is no longer holding: it was already resolved,
		// it was closed with its conversation, or the handle was never issued at all. The case is named
		// where the daemon can see it, and nothing is applied in the reader place.
		log.Printf("pibot: an answer was turned away for a question the centre does not hold open (conversation=%v, handle=%q)", conv, token)
		return false
	}
	delete(l.open, token)
	list := l.byConv[conv]
	for i, one := range list {
		if one == opened {
			l.byConv[conv] = append(list[:i], list[i+1:]...)
			break
		}
	}
	next := l.showNextLocked(conv)
	hub := l.hub
	l.mu.Unlock()
	opened.done <- answer
	if next != nil {
		hub.Publish(*next)
	}
	return true
}

// close closes one open question once, so a question that was refused, closed with its conversation or
// left waiting past the asking side own deadline cannot be answered afterwards from a stale tap.
func (l *DialogLedger) close(opened *openDialog, reason string) {
	if opened == nil {
		return
	}
	l.mu.Lock()
	if _, ok := l.open[opened.token]; !ok {
		l.mu.Unlock()
		return
	}
	delete(l.open, opened.token)
	list := l.byConv[opened.conv]
	for i, one := range list {
		if one == opened {
			l.byConv[opened.conv] = append(list[:i], list[i+1:]...)
			break
		}
	}
	next := l.showNextLocked(opened.conv)
	hub := l.hub
	l.mu.Unlock()
	opened.done <- agent.DialogAnswer{Refused: true, Reason: reason}
	if next != nil {
		hub.Publish(*next)
	}
}
