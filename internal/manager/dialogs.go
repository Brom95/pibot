package manager

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"sort"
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
	// onMessage is the reader-facing layer's own reference to the message a question's controls rode on.
	// The centre stores it and never reads it: it is kept so a process that starts again can take those
	// controls off the older message.
	onMessage string
	// reasked says this open question has already been offered for a re-ask, so one question is re-asked
	// once and not once per stale message.
	reasked bool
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
	// path is where this ledger remembers the questions it is holding. Whoever wires the ledger decides
	// where it sits; without it the ledger stays in-process.
	path string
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
	l.save()

	switch {
	case !show:
		// The question is opened and held, but the chat already carries a question it was shown, so this one
		// waits its turn and no report goes out for it now. Guard against a question that is open but never
		// drawn: measured 2026-12-11, token 658 was opened and answered by the reader's message while its card
		// was never drawn, and the journal recorded nothing about why.
		log.Printf("pibot: question token=%q opened but not shown: the chat already holds a shown question, this one waits its turn", token)
	case hub == nil:
		log.Printf("pibot: question token=%q is next to show, but no hub is wired, its report cannot reach the reader", token)
	default:
		log.Printf("pibot: emit question_asked chat=%s token=%q", conv, token)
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
		l.save()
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
	// RefusalReleasedByBridge names the end of a question the bridge let go of because the asking side did:
	// a run the reader stopped, or a dialog this transport cannot carry. The asking side is released with no
	// value, and the reader must stop being asked too - a question kept open behind a run that no longer
	// waits for it only waits to swallow his next message.
	RefusalReleasedByBridge = "released_by_bridge"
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

// The questions this daemon was asked and left unanswered have to outlive the process that asked them
// (row 4.4 of stale-question-controls-and-late-callback-answers): this daemon restarts for every code
// change, and a question that dies with the run that asked it leaves controls standing on a message
// nothing can answer. The ledger keeps its own copy on disk for that reason. Where the document sits is
// decided by whoever wires the ledger - the ledger only says what it has to remember, and only what is
// still open is written, because a question the reader answered is never asked again.
type dialogRecord struct {
	Conversation contract.ConversationID `json:"conversation"`
	ID           string                  `json:"id,omitempty"`
	Token        string                  `json:"token"`
	Kind         agent.DialogKind        `json:"kind,omitempty"`
	Prompt       string                  `json:"prompt"`
	Options      []string                `json:"options,omitempty"`
	Recommended  string                  `json:"recommended,omitempty"`
	Shown        bool                    `json:"shown,omitempty"`
	OnMessage    string                  `json:"on_message,omitempty"`
}

type dialogDocument struct {
	LastToken int            `json:"last_token"`
	Questions []dialogRecord `json:"questions,omitempty"`
}

// SetPath gives the ledger a document to remember itself in. Without it the ledger stays in-process,
// which is what it was before this row.
func (l *DialogLedger) SetPath(path string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	l.path = path
	l.mu.Unlock()
}

// Load puts back the questions this daemon was holding when it last stopped, and returns how many it
// put back. A restored question keeps the handle the centre issued for it, so a tap already standing on
// the reader's screen still resolves it, and it keeps the message its controls rode on, so those
// controls can be taken off when the question is put in front of the reader again.
func (l *DialogLedger) Load() int {
	if l == nil || l.path == "" {
		return 0
	}
	raw, err := os.ReadFile(l.path)
	if err != nil {
		if !os.IsNotExist(err) {
			log.Printf("pibot: the open questions could not be read from %s: %v", l.path, err)
		}
		return 0
	}
	var doc dialogDocument
	if err := json.Unmarshal(raw, &doc); err != nil {
		log.Printf("pibot: the open questions in %s are not readable, so no question is restored: %v", l.path, err)
		return 0
	}
	l.mu.Lock()
	restored := 0
	for _, rec := range doc.Questions {
		if rec.Token == "" || l.open[rec.Token] != nil {
			continue
		}
		id := rec.ID
		if id == "" {
			id = rec.Token
		}
		opened := &openDialog{
			conv:      rec.Conversation,
			token:     rec.Token,
			dialog:    agent.Dialog{ID: id, Kind: rec.Kind, Prompt: rec.Prompt, Options: append([]string(nil), rec.Options...), Recommended: rec.Recommended},
			done:      make(chan agent.DialogAnswer, 1),
			shown:     rec.Shown,
			onMessage: rec.OnMessage,
		}
		l.open[rec.Token] = opened
		l.byConv[rec.Conversation] = append(l.byConv[rec.Conversation], opened)
		restored++
	}
	if doc.LastToken > l.next {
		l.next = doc.LastToken
	}
	l.mu.Unlock()
	return restored
}

// MarkShown records what the reader-facing layer did with a question: that it was put in front of the
// chat, and the message its controls rode on. The reference is carried as text the centre stores and
// never reads - it is the other layer's identity for its own message, the same way a delivery reference
// is carried on the run ledger.
func (l *DialogLedger) MarkShown(conv contract.ConversationID, token string, onMessage string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	opened, ok := l.open[token]
	if !ok || opened.conv != conv {
		l.mu.Unlock()
		return
	}
	opened.shown = true
	if onMessage != "" {
		opened.onMessage = onMessage
	}
	l.saveLocked()
	l.mu.Unlock()
}

// ReaskedDialog is one question a run is asked to put back in front of the reader: the same words, the
// same options in the same order, on the handle the centre issued for it.
type ReaskedDialog struct {
	Token       string
	Prompt      string
	Options     []string
	Recommended string
	Kind        agent.DialogKind
	OnMessage   string
}

// TakeForReask hands the oldest question this conversation still has open - once per question. A second
// call for the same open question answers nothing, because a re-ask is one question and not one per
// stale message. A question the reader answered is not offered at all: resolving one removes it from the
// ledger and from the document that remembers it.
func (l *DialogLedger) TakeForReask(conv contract.ConversationID) (ReaskedDialog, bool) {
	if l == nil {
		return ReaskedDialog{}, false
	}
	l.mu.Lock()
	var oldest *openDialog
	for _, one := range l.byConv[conv] {
		select {
		case <-one.done:
			continue
		default:
		}
		if one.reasked {
			continue
		}
		if oldest == nil {
			oldest = one
		}
	}
	if oldest == nil {
		l.mu.Unlock()
		return ReaskedDialog{}, false
	}
	oldest.reasked = true
	oldest.shown = true
	out := ReaskedDialog{
		Token:       oldest.token,
		Prompt:      oldest.dialog.Prompt,
		Options:     append([]string(nil), oldest.dialog.Options...),
		Recommended: oldest.dialog.Recommended,
		Kind:        oldest.dialog.Kind,
		OnMessage:   oldest.onMessage,
	}
	l.saveLocked()
	l.mu.Unlock()
	return out, true
}

// saveLocked writes the open questions out. Call it with l.mu held. The write is a temporary file and a
// rename, with the same privacy the run ledger keeps: a half-written question document must never be
// what a starting daemon reads.
func (l *DialogLedger) saveLocked() {
	if l.path == "" {
		return
	}
	doc := dialogDocument{LastToken: l.next}
	for _, one := range l.open {
		doc.Questions = append(doc.Questions, dialogRecord{
			Conversation: one.conv,
			ID:           one.dialog.ID,
			Token:        one.token,
			Kind:         one.dialog.Kind,
			Prompt:       one.dialog.Prompt,
			Options:      append([]string(nil), one.dialog.Options...),
			Recommended:  one.dialog.Recommended,
			Shown:        one.shown,
			OnMessage:    one.onMessage,
		})
	}
	sort.Slice(doc.Questions, func(i, j int) bool {
		a, aok := strconv.Atoi(doc.Questions[i].Token)
		b, bok := strconv.Atoi(doc.Questions[j].Token)
		if aok == nil && bok == nil {
			return a < b
		}
		return doc.Questions[i].Token < doc.Questions[j].Token
	})
	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		log.Printf("pibot: the open questions could not be written: %v", err)
		return
	}
	tmp := l.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		log.Printf("pibot: the open questions could not be written to %s: %v", tmp, err)
		return
	}
	if err := os.Rename(tmp, l.path); err != nil {
		log.Printf("pibot: the open questions at %s could not be replaced: %v", l.path, err)
		os.Remove(tmp)
	}
}

// save writes the open questions out under the ledger lock. Every path that opens, resolves or closes a
// question reaches it, so what is on disk is what the centre is actually holding.
func (l *DialogLedger) save() {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.saveLocked()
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

// AnswerSoleQuestion hands the words the reader typed to the one question this conversation has open
// that a typed message can answer: a text question, or - since row 6.1 of
// carry-agent-questions-to-the-interface (the Master decision of 2026-11-05) - a choice question. The
// question that took the answer comes back with its kind, because the interface has to say which act
// closed a question that offered options.
// open. It answers nothing when there is not exactly one: guessing which question a message was meant for
// is how an answer lands on the wrong run, and the reader is asked which question they mean instead.
func (l *DialogLedger) AnswerSoleQuestion(conv contract.ConversationID, value string) (OpenQuestion, bool) {
	open := l.OpenQuestions(conv)
	var sole OpenQuestion
	found := 0
	for _, one := range open {
		// A question the reader can close with the words they type: a text question, and - since row 6.1
		// of carry-agent-questions-to-the-interface (the Master decision of 2026-11-05) - a choice question
		// too. A yes-no question keeps its own controls: the daemon does not turn words into yes or no.
		if one.Kind == agent.DialogText || one.Kind == agent.DialogChoice {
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

// ReleaseByID closes the one open question of this conversation that the asking side named with its own
// dialog identity - the id the question arrived on, not the handle the centre issued for it. It is the
// narrow half of CloseConversation: a run cut releases the questions it was parked in, and nothing else
// the same chat may hold. It reports false when no open question of this conversation carries that id,
// which is the honest shape for a dialog this transport released without ever putting it in front of a
// reader.
func (l *DialogLedger) ReleaseByID(conv contract.ConversationID, dialogID string, reason string) bool {
	if l == nil || dialogID == "" {
		return false
	}
	l.mu.Lock()
	var found *openDialog
	for _, one := range l.byConv[conv] {
		if one.dialog.ID == dialogID {
			found = one
			break
		}
	}
	l.mu.Unlock()
	if found == nil {
		return false
	}
	l.close(found, reason)
	l.save()
	return true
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
	l.save()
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
	l.saveLocked()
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
