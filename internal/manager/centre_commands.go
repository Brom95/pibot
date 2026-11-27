package manager

import (
	"context"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// The command answer the interface side asks through the seam (row 1.3 of
// the-bridge-asks-the-centre-where-it-asks-the-orchestration): which commands the agent said it can do in the
// project this conversation works in, whether a real answer is held for it, and the two ways a held answer is
// changed - warmed once so a menu is not built on an empty cache, and dropped when the agent may have changed
// its tools and skills. Every ask here reaches the one command answer the daemon keeps (Doors.Commands, the
// orchestration's own cache and warming): the asks moved here, the answer did not.
//
// These asks carry the agent's own CommandSpec rather than ui.Menu, because the interface side curates the
// offer against the project root and the command's kind, and ui.MenuEntry carries only the name a reader types
// and the description the agent spells. The seam's ui-shaped answer for the same state stays Menu.
func (c *Centre) AgentCommands(ctx context.Context, conv contract.ConversationID) ([]agent.CommandSpec, error) {
	commands, chatID, err := c.commandAnswerFor("AgentCommands", conv)
	if err != nil {
		return nil, err
	}
	return commands.AgentCommands(ctx, chatID)
}

// WarmCommands resolves the agent's command answer for this conversation once and holds it, which is what a
// startup or a session switch does so that offering a menu does not re-ask the agent every time.
func (c *Centre) WarmCommands(ctx context.Context, conv contract.ConversationID) error {
	commands, chatID, err := c.commandAnswerFor("WarmCommands", conv)
	if err != nil {
		return err
	}
	return commands.WarmAgentCommands(ctx, chatID)
}

// RefreshCommands drops what is held for this conversation and asks the agent again.
func (c *Centre) RefreshCommands(ctx context.Context, conv contract.ConversationID) error {
	commands, chatID, err := c.commandAnswerFor("RefreshCommands", conv)
	if err != nil {
		return err
	}
	return commands.RefreshAgentCommands(ctx, chatID)
}

// HasCommands answers whether a real command answer is held for this conversation - the difference between an
// agent that has reported its tools and an empty cache the menu would otherwise reuse.
func (c *Centre) HasCommands(ctx context.Context, conv contract.ConversationID) (bool, error) {
	commands, chatID, err := c.commandAnswerFor("HasCommands", conv)
	if err != nil {
		return false, err
	}
	return commands.HasAgentCommands(chatID), nil
}

// commandAnswerFor is the one door these four asks go through, refused out loud when it was never handed.
func (c *Centre) commandAnswerFor(ask string, conv contract.ConversationID) (commandAnswer, int64, error) {
	if c.doors.Commands == nil {
		return nil, 0, c.refuse(ask, "this centre was handed no door onto the command answer - it warms none of its own", "the one that raises this centre hands Doors.Commands (see NewCentreFor), which is the orchestration's own command answer")
	}
	chatID, ok := conv.Int64()
	if !ok {
		return nil, 0, c.refuse(ask, "the conversation identity handed to this centre does not carry a chat the command answer is keyed by", "whoever produced this conversation handed over an identity this centre cannot read")
	}
	return c.doors.Commands, chatID, nil
}
