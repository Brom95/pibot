package manager

import (
	"context"
	"log"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// The settings and registry asks the interface side makes through the seam (row 1.6 of
// the-bridge-asks-the-centre-where-it-asks-the-orchestration): how this conversation's run is delivered, what
// its session has spent, the notice that a daemon restart cut its run, and which projects the agent side knows.
// Every one of them reaches the answer the orchestration already keeps - the chat document behind the cadence,
// the session reader behind the figures, the restart-notice carrier behind the notice, the project registry
// behind the list - so the move took the bridge's door, not the capability.

// cadenceSettings, usageReader, restartNoticeCarrier and projectSource are the shapes of those answers as the
// orchestration spells them. They are doors of the centre, not ports of the bridge: a member of one is reached
// by the centre's own ask, never by a field the interface side is handed.
type cadenceSettings interface {
	CadenceMode(chatID int64) Cadence
	SetCadenceMode(chatID int64, mode string) error
}

type usageReader interface {
	SessionTokenStats(chatID int64) (input int, output int, total int)
	SessionContextUsage(chatID int64) (tokens int, window int, percent float64)
}

type restartNoticeCarrier interface {
	NoteCutRun(chatID int64, reason string)
}

type projectSource interface {
	Projects(ctx context.Context) ([]agent.ProjectMeta, error)
	MergedProjects(ctx context.Context) ([]agent.ProjectMeta, error)
}

var (
	_ cadenceSettings      = (*Manager)(nil)
	_ usageReader          = (*Manager)(nil)
	_ restartNoticeCarrier = (*Manager)(nil)
	_ projectSource        = (*Manager)(nil)
)

// DeliveryCadence answers how this conversation's run is delivered: each block as a message of its own, or the
// blocks gathered into windows. It carries no context because it is a read of state this centre keeps, asked at
// the moment a block or a menu is composed - the same moment the delivery path reads it, which is what keeps a
// menu from promising a cadence the stream is not keeping.
func (c *Centre) DeliveryCadence(conv contract.ConversationID) (Cadence, error) {
	if c.doors.Cadence == nil {
		return CadenceDefault, c.refuse("DeliveryCadence", "this centre was handed no door onto the cadence a conversation chooses", "the one that raises this centre hands Doors.Cadence (see NewCentreFor), which is the orchestration's own settings door")
	}
	chatID, ok := conv.Int64()
	if !ok {
		return CadenceDefault, c.refuse("DeliveryCadence", "the conversation identity handed to this centre does not carry a chat the cadence is keyed by", "whoever produced this conversation handed over an identity this centre cannot read")
	}
	return c.doors.Cadence.CadenceMode(chatID), nil
}

// SetDeliveryCadence stores the cadence the reader chose.
func (c *Centre) SetDeliveryCadence(ctx context.Context, conv contract.ConversationID, mode string) error {
	if c.doors.Cadence == nil {
		return c.refuse("SetDeliveryCadence", "this centre was handed no door onto the cadence a conversation chooses", "the one that raises this centre hands Doors.Cadence (see NewCentreFor), which is the orchestration's own settings door")
	}
	chatID, ok := conv.Int64()
	if !ok {
		return c.refuse("SetDeliveryCadence", "the conversation identity handed to this centre does not carry a chat the cadence is keyed by", "whoever produced this conversation handed over an identity this centre cannot read")
	}
	return c.doors.Cadence.SetCadenceMode(chatID, mode)
}

// SessionUsage answers how close the model's window the conversation's session has used, and SessionTokenUse
// how many tokens it has spent. The figures come from the same session reader the rest of this centre reads;
// the words a status line puts around them stay the interface's.
func (c *Centre) SessionUsage(conv contract.ConversationID) (tokens int, window int, percent float64, err error) {
	reader, chatID, err := c.usageFor(conv)
	if err != nil {
		return 0, 0, 0, err
	}
	tokens, window, percent = reader.SessionContextUsage(chatID)
	return tokens, window, percent, nil
}

func (c *Centre) SessionTokenUse(conv contract.ConversationID) (input int, output int, total int, err error) {
	reader, chatID, err := c.usageFor(conv)
	if err != nil {
		return 0, 0, 0, err
	}
	input, output, total = reader.SessionTokenStats(chatID)
	return input, output, total, nil
}

// NoteCutRun tells the centre that a daemon restart cut this conversation's run, so the agent of that session is
// told once, in the agent adapter's words, and never as a message to the chat.
func (c *Centre) NoteCutRun(ctx context.Context, conv contract.ConversationID, reason string) {
	if c.doors.Notices == nil {
		log.Printf("pibot: the centre cannot carry a restart notice for %s: %v", conv, c.refuse("NoteCutRun", "this centre was handed no door onto the restart notice", "the one that raises this centre hands Doors.Notices (see NewCentreFor), which is the orchestration's own notice carrier").Error())
		return
	}
	chatID, ok := conv.Int64()
	if !ok {
		log.Printf("pibot: the restart notice for %s cannot be carried: this centre keys the notice by a chat number the identity does not carry", conv)
		return
	}
	c.doors.Notices.NoteCutRun(chatID, reason)
}

// ProjectList and MergedProjectList answer which projects the agent side knows, for the screens and the session
// moves this bridge draws. They are the same read the agent's own door answers, not a second registry.
func (c *Centre) ProjectList(ctx context.Context) ([]agent.ProjectMeta, error) {
	if c.doors.ProjectSource == nil {
		return nil, c.refuse("ProjectList", "this centre was handed no door onto the projects the agent side knows", "the one that raises this centre hands Doors.ProjectSource (see NewCentreFor), which is the project read the abstraction names")
	}
	return c.doors.ProjectSource.Projects(ctx)
}

func (c *Centre) MergedProjectList(ctx context.Context) ([]agent.ProjectMeta, error) {
	if c.doors.ProjectSource == nil {
		return nil, c.refuse("MergedProjectList", "this centre was handed no door onto the projects the agent side knows", "the one that raises this centre hands Doors.ProjectSource (see NewCentreFor), which is the project read the abstraction names")
	}
	return c.doors.ProjectSource.MergedProjects(ctx)
}

func (c *Centre) usageFor(conv contract.ConversationID) (usageReader, int64, error) {
	if c.doors.Usage == nil {
		return nil, 0, c.refuse("SessionUsage", "this centre was handed no door onto what a session has spent", "the one that raises this centre hands Doors.Usage (see NewCentreFor), which is the orchestration's own session reader")
	}
	chatID, ok := conv.Int64()
	if !ok {
		return nil, 0, c.refuse("SessionUsage", "the conversation identity handed to this centre does not carry a chat the session figures are keyed by", "whoever produced this conversation handed over an identity this centre cannot read")
	}
	return c.doors.Usage, chatID, nil
}
