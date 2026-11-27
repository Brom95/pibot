package manager

import (
	"context"
	"log"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// The dialog and resume asks the interface side makes through the seam (row 1.7 of
// the-bridge-asks-the-centre-where-it-asks-the-orchestration): what the reader answered a question with, which of
// his questions are still open, which question a previous process left unanswered, and how a run the drain ended
// is carried back onto its session. The orchestration keeps the dialog ledger and the session resuming; the bridge
// used to be handed both as doors of its own.

// dialogAnswer is the shape of the dialog ledger as the orchestration spells it, and the door the centre reaches
// it through. It carries both halves the interface side asks - answering, and remembering which of the bridge's
// messages a question's controls rode on - because a bridge that can answer but not remember re-asks a question it
// already asked.
type dialogAnswer interface {
	AnswerDialogIndex(chatID int64, token string, index int) bool
	RefuseDialog(chatID int64, token string) bool
	AnswerSoleQuestion(chatID int64, value string) (OpenDialog, bool)
	OpenAnswerableQuestionCount(chatID int64) int
	OpenAnswerableQuestions(chatID int64) []OpenDialog
	MarkQuestionShown(chatID int64, token string, onMessage string)
	TakeQuestionForReask(chatID int64) (ReaskedDialog, bool)
}

var (
	_ dialogAnswer  = (*Manager)(nil)
	_ agent.Resumer = (*Manager)(nil)
)

func (c *Centre) dialogDoor(ask string, conv contract.ConversationID) (dialogAnswer, int64, error) {
	if c.doors.Dialogs == nil {
		return nil, 0, c.refuse(ask, "this centre was handed no door onto the questions this daemon holds open", "the one that raises this centre hands Doors.Dialogs (see NewCentreFor), which is the orchestration's own dialog ledger")
	}
	chatID, err := chatOf(conv, ask)
	if err != nil {
		return nil, 0, err
	}
	return c.doors.Dialogs, chatID, nil
}

// AnswerQuestionChoice lands the reader's tap on one option of one question. It answers false when the token
// resolves to no question this conversation holds - a control left standing on an older message is the usual
// reason, and the interface words that fact.
func (c *Centre) AnswerQuestionChoice(conv contract.ConversationID, token string, index int) bool {
	door, chatID, err := c.dialogDoor("AnswerQuestionChoice", conv)
	if err != nil {
		log.Printf("pibot: %v", err)
		return false
	}
	return door.AnswerDialogIndex(chatID, token, index)
}

// RefuseQuestionAnswer records that the reader declined a question without picking.
func (c *Centre) RefuseQuestionAnswer(conv contract.ConversationID, token string) bool {
	door, chatID, err := c.dialogDoor("RefuseQuestionAnswer", conv)
	if err != nil {
		log.Printf("pibot: %v", err)
		return false
	}
	return door.RefuseDialog(chatID, token)
}

// AnswerOpenQuestion hands the words the reader typed to the one text question this conversation has open, and
// answers which question it was. More than one open, or none, is answered with the refusal: landing an answer on
// the wrong run is worse than not landing it.
func (c *Centre) AnswerOpenQuestion(conv contract.ConversationID, value string) (OpenDialog, bool) {
	door, chatID, err := c.dialogDoor("AnswerOpenQuestion", conv)
	if err != nil {
		log.Printf("pibot: %v", err)
		return OpenDialog{}, false
	}
	return door.AnswerSoleQuestion(chatID, value)
}

// OpenQuestionCount answers how many text questions this conversation has open, so the interface can say what it
// is not doing instead of doing it silently.
func (c *Centre) OpenQuestionCount(conv contract.ConversationID) int {
	door, chatID, err := c.dialogDoor("OpenQuestionCount", conv)
	if err != nil {
		log.Printf("pibot: %v", err)
		return 0
	}
	return door.OpenAnswerableQuestionCount(chatID)
}

// OpenQuestionList names the text questions this conversation has open.
func (c *Centre) OpenQuestionList(conv contract.ConversationID) []OpenDialog {
	door, chatID, err := c.dialogDoor("OpenQuestionList", conv)
	if err != nil {
		log.Printf("pibot: %v", err)
		return nil
	}
	return door.OpenAnswerableQuestions(chatID)
}

// MarkQuestionShown tells the centre which of this bridge's messages a question's controls rode on, which is what
// lets a later process take the controls off the right message.
func (c *Centre) MarkQuestionShown(conv contract.ConversationID, token string, onMessage string) {
	door, chatID, err := c.dialogDoor("MarkQuestionShown", conv)
	if err != nil {
		log.Printf("pibot: %v", err)
		return
	}
	door.MarkQuestionShown(chatID, token, onMessage)
}

// TakeQuestionForReask hands this conversation the question a previous process left unanswered, once. A
// conversation holding none is answered with the refusal, which is what keeps a re-ask from being invented.
func (c *Centre) TakeQuestionForReask(conv contract.ConversationID) (ReaskedDialog, bool) {
	door, chatID, err := c.dialogDoor("TakeQuestionForReask", conv)
	if err != nil {
		log.Printf("pibot: %v", err)
		return ReaskedDialog{}, false
	}
	return door.TakeQuestionForReask(chatID)
}

// ResumeRun carries a run the drain ended back onto its session: the centre decides when and how hard to try,
// the adapter reopens the session and tells the agent the boundary it is resuming across.
func (c *Centre) ResumeRun(ctx context.Context, req agent.ResumeRequest) error {
	if c.doors.Resumer == nil {
		return c.refuse("ResumeRun", "this centre was handed no door onto reopening a session", "the one that raises this centre hands Doors.Resumer (see NewCentreFor), which is the adapter's own resume capability")
	}
	return c.doors.Resumer.ResumeRun(ctx, req)
}
