package manager

import (
	"context"
	"fmt"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// ThinkingChoice answers the seam's reasoning-level ask: the levels the conversation's model accepts and
// the level the conversation is on, in the agent's own words. The answer is read through the door the
// orchestration holds, so the choice the seam reports is the choice the live agent itself carries.
func (c *Centre) ThinkingChoice(ctx context.Context, conv contract.ConversationID) (ThinkingChoice, error) {
	door, chatID, err := c.thinkingPathFor("ThinkingChoice", conv)
	if err != nil {
		return ThinkingChoice{}, err
	}
	return door.ThinkingLevels(ctx, chatID)
}

// SetThinkingLevel puts the conversation on the named level, checked against the levels the model
// accepts before the agent is asked: a level the model does not report is refused here with the
// accepted levels named, and a refusal the agent gives itself reaches the caller as the agent gave it.
func (c *Centre) SetThinkingLevel(ctx context.Context, conv contract.ConversationID, level string) error {
	door, chatID, err := c.thinkingPathFor("SetThinkingLevel", conv)
	if err != nil {
		return err
	}
	choice, err := door.ThinkingLevels(ctx, chatID)
	if err != nil {
		return err
	}
	wanted := agent.ThinkingLevel(level)
	for _, held := range choice.Levels {
		if held == wanted {
			return door.SetThinkingLevel(ctx, chatID, wanted)
		}
	}
	return fmt.Errorf("the reasoning level %q is not among the levels this model accepts: %v", level, choice.Levels)
}

// thinkingPathFor is the same refusal shape the prompt path uses: a centre handed no door onto the
// reasoning-level choice names what stands in the way, and an identity the door cannot be keyed by is
// named as the fact it is.
func (c *Centre) thinkingPathFor(ask string, conv contract.ConversationID) (thinkingDoor, int64, error) {
	if c.doors.Thinking == nil {
		return nil, 0, c.refuse(ask, "this centre was handed no door onto the reasoning-level choice", "the one that raises this centre hands Doors.Thinking (see NewCentreFor), which is the orchestration's own answer to the agent side")
	}
	chatID, ok := conv.Int64()
	if !ok {
		return nil, 0, c.refuse(ask, "the conversation identity handed to this centre does not carry a chat the reasoning-level choice is keyed by", "whoever produced this conversation handed over an identity this centre cannot read")
	}
	return c.doors.Thinking, chatID, nil
}
