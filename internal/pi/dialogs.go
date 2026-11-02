package pi

import (
	"context"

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
		m.dialogs = manager.NewDialogLedger(m.outputBus)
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
}

// chatDialogHost is the ledger bound to one chat. The binding lives here rather than in the ledger
// because the question belongs to a conversation, and only the chat that was asked may answer it: an
// answer arriving in another chat resolves nothing, and the ledger enforces that by the conversation
// stored with the question.
type chatDialogHost struct {
	m      *Manager
	chatID int64
}

// AskDialog puts one agent question in front of this chat and waits for the answer the reader gives.
// The wait happens on the adapter own goroutine (internal/agent/pi), never on the read loop that
// carries the run stream above it.
func (h chatDialogHost) AskDialog(ctx context.Context, dialog agent.Dialog) agent.DialogAnswer {
	return h.m.dialogLedger().Ask(ctx, contract.ConversationIDFromInt64(h.chatID), dialog)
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
func (m *Manager) CloseChatDialogs(chatID int64) {
	m.dialogLedger().CloseConversation(contract.ConversationIDFromInt64(chatID))
}

// OpenDialogCount reports how many questions this chat is being asked and has not answered. A run
// paused on a question is a state the daemon tells the reader about, not one kept behind a status line.
func (m *Manager) OpenDialogCount(chatID int64) int {
	return m.dialogLedger().OpenCount(contract.ConversationIDFromInt64(chatID))
}
