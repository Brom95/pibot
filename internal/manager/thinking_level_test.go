package manager

import (
	"context"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// thinkingFake is a live agent that holds the thinking-level capability: the levels it reports, the
// level it says the conversation is on, and the level it was last put on, recorded here so a test can
// say what the centre asked it to do.
type thinkingFake struct {
	*fakeAgent
	levels []agent.ThinkingLevel
	held   agent.ThinkingLevel
	setTo  agent.ThinkingLevel
}

func (f *thinkingFake) AvailableLevels(_ context.Context, _ contract.ConversationID) ([]agent.ThinkingLevel, error) {
	return f.levels, nil
}
func (f *thinkingFake) CurrentThinkingLevel(_ context.Context, _ contract.ConversationID) (agent.ThinkingLevel, error) {
	return f.held, nil
}
func (f *thinkingFake) SetThinkingLevel(_ context.Context, _ contract.ConversationID, level agent.ThinkingLevel) error {
	f.setTo = level
	return nil
}

// TestThinkingLevelChoiceAnswersFromTheLiveAgent holds both halves the centre answers for a conversation
// whose harness holds the capability: the list with the held level, and the set carried to the agent.
func TestThinkingLevelChoiceAnswersFromTheLiveAgent(t *testing.T) {
	ctx := context.Background()
	m := NewManager("pi", nil, "/tmp", 1)
	fake := &thinkingFake{
		fakeAgent: &fakeAgent{},
		levels:    []agent.ThinkingLevel{"off", "low", "medium", "high"},
		held:      agent.ThinkingLevel("medium"),
	}
	m.SetLiveAgent(fake)
	m.sessions[convOf(71)] = &Session{ConvID: convOf(71), Dir: "/tmp", live: true}

	choice, err := m.ThinkingLevels(ctx, 71)
	if err != nil {
		t.Fatalf("the choice could not be read: %v", err)
	}
	if len(choice.Levels) != 4 || choice.Held != agent.ThinkingLevel("medium") {
		t.Fatalf("the choice arrived as %+v, want the agent's own list and held level", choice)
	}

	if err := m.SetThinkingLevel(ctx, 71, agent.ThinkingLevel("high")); err != nil {
		t.Fatalf("the set was refused: %v", err)
	}
	if fake.setTo != agent.ThinkingLevel("high") {
		t.Fatalf("the agent was put on %q, want the level the centre was given", fake.setTo)
	}
}

// TestThinkingLevelAskWithoutTheCapabilityNamesTheMissingCapability holds the refusal of a centre whose
// harness holds no thinking-level capability: the ask says what stands in the way, and no level is read
// or invented.
func TestThinkingLevelAskWithoutTheCapabilityNamesTheMissingCapability(t *testing.T) {
	ctx := context.Background()
	m := NewManager("pi", nil, "/tmp", 1)
	m.SetLiveAgent(&fakeAgent{})
	m.sessions[convOf(72)] = &Session{ConvID: convOf(72), Dir: "/tmp", live: true}

	if _, err := m.ThinkingLevels(ctx, 72); err == nil || !strings.Contains(err.Error(), "thinking-level capability") {
		t.Fatalf("the read without the capability errored %v, want the missing capability named", err)
	}
	if err := m.SetThinkingLevel(ctx, 72, agent.ThinkingLevel("high")); err == nil || !strings.Contains(err.Error(), "thinking-level capability") {
		t.Fatalf("the set without the capability errored %v, want the missing capability named", err)
	}
}

// TestThinkingLevelAskWithoutALiveAgentAnswersWithTheFact holds that a conversation with no live agent
// is answered with the fact the centre already acts on, rather than with a level nobody read.
func TestThinkingLevelAskWithoutALiveAgentAnswersWithTheFact(t *testing.T) {
	ctx := context.Background()
	m := NewManager("pi", nil, "/tmp", 1)
	m.SetLiveAgent(&thinkingFake{fakeAgent: &fakeAgent{}, levels: []agent.ThinkingLevel{"off"}, held: "off"})

	if _, err := m.ThinkingLevels(ctx, 73); err != agent.ErrHarnessGone {
		t.Fatalf("the read of a conversation with no live agent errored %v, want the harness-gone fact", err)
	}
	if err := m.SetThinkingLevel(ctx, 73, agent.ThinkingLevel("high")); err != agent.ErrHarnessGone {
		t.Fatalf("the set for a conversation with no live agent errored %v, want the harness-gone fact", err)
	}
}

// TestCentreThinkingChoiceRefusesWithoutTheDoor holds the centre's own refusal shape: a centre handed no
// door onto the reasoning-level choice names what stands in the way, and a centre raised over the
// orchestration answers the seam's ask out of the same state.
func TestCentreThinkingLevelChoiceRefusesWithoutTheDoor(t *testing.T) {
	ctx := context.Background()
	c := NewCentre(nil, nil, nil)
	if _, err := c.ThinkingChoice(ctx, contract.ConversationIDFromInt64(74)); err == nil || !strings.Contains(err.Error(), "ThinkingChoice") {
		t.Fatalf("the ask of a centre with no door errored %v, want the door named", err)
	}
}
