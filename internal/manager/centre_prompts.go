package manager

import (
	"context"
	"log"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// The run-control asks the interface side makes through the seam (row 1.4 of
// the-bridge-asks-the-centre-where-it-asks-the-orchestration): what a reader said, the stop he asked for, the
// compression he asked for, what the run is doing, what became of his last message, and the letting-go of every
// run when the process is asked to stop. Each of these reaches the one prompt path the orchestration runs
// (Doors.Prompts): the centre states the conversation's own project directory for the ask and hands the words on,
// so moving the asks here moved the door the bridge carried, not the machinery behind it.
//
// The directory a prompt runs in is decided once, here: the directory the conversation is bound to, or the
// default the deployment stated through WithDefaultDir. The interface side used to carry that decision in its
// own settings copy; it now asks the centre that holds the bindings, which is the same value the root handed
// both of them.
func (c *Centre) SendPrompt(ctx context.Context, conv contract.ConversationID, text string, images []agent.Image, attachments []string) error {
	path, chatID, err := c.promptPathFor("SendPrompt", conv)
	if err != nil {
		return err
	}
	return path.SendPrompt(ctx, chatID, c.projectFor(chatID), text, images, attachments)
}

// CutRun ends the run this conversation is in and answers which of the four things turned out to be, because a
// reader's stop is owed a sentence the bridge can prove.
func (c *Centre) CutRun(ctx context.Context, conv contract.ConversationID, why string) CutResult {
	path, chatID, err := c.promptPathFor("CutRun", conv)
	if err != nil {
		return CutResult{Outcome: CutNothingInFlight, Err: err, Reason: err.Error()}
	}
	return path.CutRun(ctx, chatID, why)
}

// CompactRun asks the agent to compress what this conversation holds, with the instruction the interface gave.
func (c *Centre) CompactRun(ctx context.Context, conv contract.ConversationID, instruction string) error {
	path, chatID, err := c.promptPathFor("CompactRun", conv)
	if err != nil {
		return err
	}
	return path.Compact(ctx, chatID, instruction)
}

// RunState answers what the run of this conversation is doing, in the words the centre keeps for it.
func (c *Centre) RunState(ctx context.Context, conv contract.ConversationID) (string, error) {
	path, chatID, err := c.promptPathFor("RunState", conv)
	if err != nil {
		return "", err
	}
	return path.State(ctx, chatID)
}

// LastPromptArrival answers what became of this conversation's last reader message: it joined the run that was
// already going, it waits for a run, or nothing of the sort is in flight. The answer is a fact; the word shown
// to the reader stays the interface's.
func (c *Centre) LastPromptArrival(ctx context.Context, conv contract.ConversationID) PromptArrival {
	path, chatID, err := c.promptPathFor("LastPromptArrival", conv)
	if err != nil {
		return ArrivalNone
	}
	return path.LastPromptArrival(chatID)
}

// AbortTurn ends the turn this conversation's run is working on, answering only with an error: it is the drain's
// shape of the same cut CutRun answers in the reader's shape.
func (c *Centre) AbortTurn(ctx context.Context, conv contract.ConversationID) error {
	path, chatID, err := c.promptPathFor("AbortTurn", conv)
	if err != nil {
		return err
	}
	return path.Abort(ctx, chatID)
}

// CloseRuns lets go of every run this centre is holding, which is what a process asked to stop owes its
// conversations. It is not an ask about one conversation: the shutdown reaches all of them at once.
func (c *Centre) CloseRuns(ctx context.Context) {
	if c.doors.Prompts == nil {
		log.Printf("pibot: the centre cannot close its runs: %v", c.refuse("CloseRuns", "this centre was handed no door onto the prompt path - it drives no agent of its own", "the one that raises this centre hands Doors.Prompts (see NewCentreFor), which is the orchestration's own prompt path").Error())
		return
	}
	c.doors.Prompts.CloseAll(ctx)
}

// projectFor is the one decision about which directory a conversation's prompt runs in: the directory its
// bindings say it is bound to, or the deployment default the root stated.
func (c *Centre) projectFor(chatID int64) string {
	if c.bindings != nil {
		if st := c.bindings.Get(chatID); st != nil {
			if dir := st.BoundDir(); dir != "" {
				return dir
			}
		}
	}
	return c.defaultDir
}

func (c *Centre) promptPathFor(ask string, conv contract.ConversationID) (promptPath, int64, error) {
	if c.doors.Prompts == nil {
		return nil, 0, c.refuse(ask, "this centre was handed no door onto the prompt path - it drives no agent of its own", "the one that raises this centre hands Doors.Prompts (see NewCentreFor), which is the orchestration's own prompt path")
	}
	chatID, ok := conv.Int64()
	if !ok {
		return nil, 0, c.refuse(ask, "the conversation identity handed to this centre does not carry a chat the prompt path is keyed by", "whoever produced this conversation handed over an identity this centre cannot read")
	}
	return c.doors.Prompts, chatID, nil
}
