package pi

import (
	"context"
	"log"
	"path/filepath"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
)

// dialogLedger returns the centre ledger of open questions, built on the output bus the manager already
// publishes runs onto. It is built on first use because the hub it stands on is the manager own, and a
// question reaches the reader-facing side the way a run does: on one report, with no second transport.
//
// The ledger is taken from the manager under its lock and released before anything waits on it: an ask
// can stay open for as long as a reader takes to answer, and no manager rule may be frozen behind that
// wait.
func (m *Manager) dialogLedger() *manager.DialogLedger {
	m.mu.Lock()
	if m.dialogs == nil {
		ledger := manager.NewDialogLedger(m.outputBus)
		// The questions this daemon is holding are remembered beside the state file it already keeps,
		// because this daemon restarts for every code change and a question must not die with the process
		// that asked it (row 4.4 of stale-question-controls-and-late-callback-answers). Where the document
		// sits is decided here, in the layer that knows where this deployment keeps its state.
		if m.stateFile != "" {
			ledger.SetPath(filepath.Join(filepath.Dir(m.stateFile), "pibot-dialogs.json"))
			if restored := ledger.Load(); restored > 0 {
				log.Printf("pibot: %d unanswered question(s) restored from the previous process", restored)
			}
		}
		m.dialogs = ledger
	}
	ledger := m.dialogs
	m.mu.Unlock()
	return ledger
}

// DialogDoor is the door the interface side uses to hand an answer over to the centre. It is a separate
// door rather than a method added to every harness a test fakes: answering a question is one narrow act,
// and a harness that does not implement it simply means the daemon answers nothing.
type DialogDoor interface {
	AnswerDialogIndex(chatID int64, token string, index int) bool
	RefuseDialog(chatID int64, token string) bool
	// AnswerSoleQuestion hands the words the chat typed to the one text question that chat has open,
	// and reports which question it was. It reports false when the chat has more than one open or none:
	// guessing which question a message was meant for would land an answer on the wrong run.
	AnswerSoleQuestion(chatID int64, value string) (OpenDialog, bool)
	// OpenAnswerableQuestionCount reports how many text questions this chat has open, so the interface can say
	// what it is not doing instead of doing it silently.
	OpenAnswerableQuestionCount(chatID int64) int
	// OpenAnswerableQuestions names the text questions this chat has open, so an interface can tell the reader
	// what is open instead of leaving them to guess.
	OpenAnswerableQuestions(chatID int64) []OpenDialog
}

// OpenDialog is one question this daemon is holding open, as the interface side is told about it.
type OpenDialog struct {
	Token  string
	Prompt string
	// Kind names what kind of question this is, so the interface can say which act closed it. The
	// kernel facade answers a select with a value, so which act produced that value is not something
	// the kernel reports to the asking side: the ledger knows it, the interface words it, and that is
	// a limit of the kernel named here rather than widened around (row 6.1 of
	// carry-agent-questions-to-the-interface).
	Kind agent.DialogKind
}

// chatDialogHost is the ledger bound to one chat. The binding lives here rather than in the ledger
// because the question belongs to a conversation, and only the chat that was asked may answer it: an
// answer arriving in another chat resolves nothing, and the ledger enforces that by the conversation
// stored with the question.
type chatDialogHost struct {
	m      *Manager
	convID contract.ConversationID
}

// AskDialog puts one agent question in front of this chat and waits for the answer the reader gives.
// The wait happens on the adapter own goroutine (internal/agent/pi), never on the read loop that
// carries the run stream above it.
func (h chatDialogHost) AskDialog(ctx context.Context, dialog agent.Dialog) agent.DialogAnswer {
	return h.m.dialogLedger().Ask(ctx, h.convID, dialog)
}

// DeclineUnsupported tells the chat that a question was asked which cannot be answered from it. The
// question is not answered here in any form: an answer would be invented, and silence would leave the
// reader with a run that stopped and no word about why it stopped.
func (h chatDialogHost) DeclineUnsupported(_ context.Context, dialog agent.Dialog) {
	h.m.declineChatDialog(h.convID, dialog)
}

// ReleaseDialog closes the question this chat's asking side let go of, on the identity the question
// arrived on. The bridge releases the asking side with no value; the centre's account has to follow the
// same fact, or the reader keeps being asked by a run that has already moved on - and his next message
// lands in a question nothing waits behind (measured 2026-11-14, where a question outlived the wait for
// it by four hours and took his words at 05:48:12).
func (h chatDialogHost) ReleaseDialog(dialogID string) {
	h.m.dialogLedger().ReleaseByID(h.convID, dialogID, manager.RefusalReleasedByBridge)
}

// declineChatDialog publishes the notice that one of this chat questions cannot be answered from the
// chat. It travels on the same bus a run travels on, and the interface side owns the words: this package
// states the fact and does not phrase it.
func (m *Manager) declineChatDialog(conv contract.ConversationID, dialog agent.Dialog) {
	ledger := m.dialogLedger()
	if ledger == nil {
		return
	}
	if dialog.Prompt == "" {
		// A question with no words in it tells a reader nothing, and the asking side method is already
		// named where the daemon own log can show it.
		return
	}
	if !m.takeUncarriedNoticeSlot(conv) {
		// Named in the log rather than in the chat: the reader was already told once in this run, and
		// a second copy of the same sentence is noise - while a log line is where a daemon keeps its own
		// count of what arrived.
		log.Printf("pibot: chat=%s was already told a question cannot be answered from it, so a later one was not announced", conv)
		return
	}
	log.Printf("pibot: chat=%s is being told that a question cannot be answered from it", conv)
	m.mu.Lock()
	hub := m.outputBus
	m.mu.Unlock()
	if hub == nil {
		return
	}
	hub.Publish(contract.Event{
		Kind:         contract.QuestionUncarried,
		Conversation: conv,
		Text:         dialog.Prompt,
	})
}

// MarkQuestionShown tells the centre that this chat was shown a question and which of the bridge's
// messages its controls rode on. The reference is carried as text the centre stores and never reads:
// it is the reader-facing layer's identity for its own message, the same way a delivery reference is
// carried on the run ledger. Without it a question that outlives the process has no older message to
// strip its controls from.
func (m *Manager) MarkQuestionShown(chatID int64, token string, onMessage string) {
	m.dialogLedger().MarkShown(contract.ConversationIDFromInt64(chatID), token, onMessage)
}

// TakeQuestionForReask asks this chat for the question it still has open and has not been re-asked
// yet, handing back the same words, the same options in the same order, the handle the centre issued,
// and the message the old controls rode on. It reports false when nothing is left to re-ask.
func (m *Manager) TakeQuestionForReask(chatID int64) (manager.ReaskedDialog, bool) {
	return m.dialogLedger().TakeForReask(contract.ConversationIDFromInt64(chatID))
}

// AnswerDialogIndex resolves one open question of one chat by the position the reader tapped. The value
// handed back to the asking side is the option stored with the question, never a string this interface
// carried, and a position outside the offered list answers nothing.
func (m *Manager) AnswerDialogIndex(chatID int64, token string, index int) bool {
	return m.dialogLedger().AnswerIndex(contract.ConversationIDFromInt64(chatID), token, index)
}

// RefuseDialog hands the asking side a refusal: what a refusal means for the run is theirs to define,
// and this daemon does not pick a value to stand in for it.
func (m *Manager) RefuseDialog(chatID int64, token string) bool {
	return m.dialogLedger().Refuse(contract.ConversationIDFromInt64(chatID), token)
}

// CloseChatDialogs closes every question still open in one chat. The asking side stopped meaning them,
// so a tap that arrives later answers nothing, and each open wait resolves as a refusal rather than
// leaving a run paused on a process that no longer exists.
func (m *Manager) CloseChatDialogs(conv contract.ConversationID) {
	m.dialogLedger().CloseConversation(conv)
	// A new run gets its own allowance to name a question this chat cannot answer, so the slot is given
	// back with the run it belonged to.
	m.clearUncarriedNoticeSlot(conv)
}

// takeUncarriedNoticeSlot reports whether this chat may still be told, in its current run, that a question
// cannot be answered from it. The first caller takes the slot and every later one is turned away: the
// reader has to hear it once, not once per record the asking side emits.
func (m *Manager) takeUncarriedNoticeSlot(conv contract.ConversationID) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.uncarriedNoticed == nil {
		m.uncarriedNoticed = map[contract.ConversationID]bool{}
	}
	if m.uncarriedNoticed[conv] {
		return false
	}
	m.uncarriedNoticed[conv] = true
	return true
}

// clearUncarriedNoticeSlot gives the allowance back when a run closes.
func (m *Manager) clearUncarriedNoticeSlot(conv contract.ConversationID) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.uncarriedNoticed, conv)
}

// AnswerSoleQuestion hands the words this chat typed to the one text question this chat has open,
// naming which question took it. It answers nothing when this chat has more than one text question open
// or none: choosing which question a message meant is the reader own act, not a guess this daemon makes
// on their behalf.
func (m *Manager) AnswerSoleQuestion(chatID int64, value string) (OpenDialog, bool) {
	opened, ok := m.dialogLedger().AnswerSoleQuestion(contract.ConversationIDFromInt64(chatID), value)
	if !ok {
		return OpenDialog{}, false
	}
	return OpenDialog{Token: opened.Token, Prompt: opened.Prompt, Kind: opened.Kind}, true
}

// OpenAnswerableQuestions names the questions this chat has open that a typed message can answer - a
// text question or a choice question - in the order they were opened.
func (m *Manager) OpenAnswerableQuestions(chatID int64) []OpenDialog {
	var out []OpenDialog
	for _, one := range m.dialogLedger().OpenQuestions(contract.ConversationIDFromInt64(chatID)) {
		if one.Kind == agent.DialogText || one.Kind == agent.DialogChoice {
			out = append(out, OpenDialog{Token: one.Token, Prompt: one.Prompt, Kind: one.Kind})
		}
	}
	return out
}

// OpenAnswerableQuestionCount reports how many text questions this chat has open.
func (m *Manager) OpenAnswerableQuestionCount(chatID int64) int {
	count := 0
	for _, one := range m.dialogLedger().OpenQuestions(contract.ConversationIDFromInt64(chatID)) {
		if one.Kind == agent.DialogText {
			count++
		}
	}
	return count
}

// OpenDialogCount reports how many questions this chat is being asked and has not answered. A run
// paused on a question is a state the daemon tells the reader about, not one kept behind a status line.
func (m *Manager) OpenDialogCount(chatID int64) int {
	return m.dialogLedger().OpenCount(contract.ConversationIDFromInt64(chatID))
}
