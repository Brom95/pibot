package manager

import (
	"context"
	"fmt"

	"github.com/brom/pibot/internal/agent"
)

// ThinkingChoice is the reasoning-level answer for one conversation: the levels the agent reports for
// its model, and the level the conversation is on. Both are the agent's own words, and no layer orders
// or compares them - the levels set belongs to the agent, and this side carries it unchanged.
type ThinkingChoice struct {
	Levels []agent.ThinkingLevel
	Held   agent.ThinkingLevel
}

// ThinkingLevels reads the reasoning-level choice of this conversation's live agent: the levels its
// model accepts and the level the conversation is on. The read needs the capability the harness holds
// and a live agent behind the conversation; each of the two missing things is named in its own words
// rather than answered with a level nobody read.
func (m *Manager) ThinkingLevels(ctx context.Context, chatID int64) (ThinkingChoice, error) {
	levels := m.levels
	if levels == nil {
		return ThinkingChoice{}, fmt.Errorf("the harness behind this conversation holds no thinking-level capability, so the reasoning level cannot be read")
	}
	s, err := m.Get(chatID)
	if err != nil || s == nil {
		return ThinkingChoice{}, agent.ErrHarnessGone
	}
	list, err := levels.AvailableLevels(ctx, s.ConvID)
	if err != nil {
		return ThinkingChoice{}, err
	}
	held, err := levels.CurrentThinkingLevel(ctx, s.ConvID)
	if err != nil {
		return ThinkingChoice{}, err
	}
	return ThinkingChoice{Levels: list, Held: held}, nil
}

// SetThinkingLevel puts this conversation on the named level, carried to the agent in its own words.
// A refusal is the agent's answer and reaches the caller as the agent gave it.
func (m *Manager) SetThinkingLevel(ctx context.Context, chatID int64, level agent.ThinkingLevel) error {
	levels := m.levels
	if levels == nil {
		return fmt.Errorf("the harness behind this conversation holds no thinking-level capability, so the reasoning level cannot be set")
	}
	s, err := m.Get(chatID)
	if err != nil || s == nil {
		return agent.ErrHarnessGone
	}
	return levels.SetThinkingLevel(ctx, s.ConvID, level)
}
