package manager

import (
	"context"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// centreHoldsNoAgent is the answer a centre gives on its live-agent ports until the wiring hands it the
// bundle that can raise a harness. Every answer is the same fact, in the name the centre already acts on
// when it decides what its reader is owed: no live agent stands behind this conversation.
//
// It lives here, in the centre, and not in the vocabulary module: the abstraction module carries
// interfaces and value shapes and no behaviour of its own (TestAbstractionModuleCarriesNoMachinery), and
// what a centre does when it holds nothing is the centre's own rule. The names it answers with are the
// core's, so this file says nothing about which agent side the wiring will one hand it.
type centreHoldsNoAgent struct{}

// Raise states that nothing was raised, which is the one fact that lets a centre tell its reader the
// conversation is not being worked on.
func (centreHoldsNoAgent) Raise(_ context.Context, _ contract.ConversationID, _ string,
	_ agent.RunNotices, _ agent.DialogHost) error {
	return agent.ErrHarnessGone
}

// Letting go of a conversation with no live agent is not an error: it is what letting go means, and the
// port spells out that an already-gone agent answers with nothing to report.
func (centreHoldsNoAgent) Release(_ context.Context, _ contract.ConversationID) error { return nil }

// Revive is asked when a centre has measured that the machinery behind an agent will answer nothing more.
// There was no machinery to replace, and the answer says so in the same name.
func (centreHoldsNoAgent) Revive(_ context.Context, _ contract.ConversationID) error {
	return agent.ErrHarnessGone
}

// A text put in front of no agent did not reach an agent. The refusal is what a centre reads, never a
// sentence: it decides from the name whether to replace the agent, and what its reader is told.
func (centreHoldsNoAgent) PromptRun(_ context.Context, _ contract.ConversationID, _ agent.Prompt) (agent.RunResult, error) {
	return agent.RunResult{
		Disposition: agent.DispositionUnknown,
		Refusal:     agent.RefusalHarnessGone,
		Reason:      agent.ErrHarnessGone.Error(),
	}, agent.ErrHarnessGone
}

func (centreHoldsNoAgent) Abort(_ context.Context, _ contract.ConversationID) error {
	return agent.ErrHarnessGone
}

// A cut asked of no agent is neither acknowledged nor refused: there was no turn to end, and the refusal
// names the harness that was not there.
func (centreHoldsNoAgent) CutTurn(_ context.Context, _ contract.ConversationID, _ string,
	_ time.Duration, _ bool) (agent.CutVerdict, error) {
	return agent.CutVerdict{Refusal: agent.RefusalHarnessGone, Reason: agent.ErrHarnessGone.Error()},
		agent.ErrHarnessGone
}

func (centreHoldsNoAgent) Compact(_ context.Context, _ contract.ConversationID, _ string) error {
	return agent.ErrHarnessGone
}

func (centreHoldsNoAgent) CurrentSession(_ context.Context, _ contract.ConversationID) (agent.SessionMeta, error) {
	return agent.SessionMeta{}, agent.ErrHarnessGone
}

func (centreHoldsNoAgent) SetSession(_ context.Context, _ contract.ConversationID, _ agent.SessionRef) error {
	return agent.ErrHarnessGone
}

func (centreHoldsNoAgent) NameSession(_ context.Context, _ agent.SessionRef, _ string) error {
	return agent.ErrHarnessGone
}

func (centreHoldsNoAgent) Commands(_ context.Context, _ contract.ConversationID) ([]agent.CommandSpec, error) {
	return nil, agent.ErrHarnessGone
}

func (centreHoldsNoAgent) RefreshCommands(_ context.Context, _ contract.ConversationID) error {
	return agent.ErrHarnessGone
}

func (centreHoldsNoAgent) Stats(_ context.Context, _ contract.ConversationID) (agent.TokenStats, error) {
	return agent.TokenStats{}, agent.ErrHarnessGone
}

// Nothing stands open in front of a reader when no agent is asking.
func (centreHoldsNoAgent) ParkedQuestions(_ context.Context, _ contract.ConversationID) int { return 0 }

func (centreHoldsNoAgent) AnsweringModel(_ context.Context, _ contract.ConversationID) (agent.ModelRef, error) {
	return agent.ModelRef{}, agent.ErrHarnessGone
}

// The reasoning-level capability a centre holds nothing behind it answers with the same fact every
// other live-agent ask gives: no live agent stands behind this conversation.
func (centreHoldsNoAgent) AvailableLevels(_ context.Context, _ contract.ConversationID) ([]agent.ThinkingLevel, error) {
	return nil, agent.ErrHarnessGone
}
func (centreHoldsNoAgent) CurrentThinkingLevel(_ context.Context, _ contract.ConversationID) (agent.ThinkingLevel, error) {
	return "", agent.ErrHarnessGone
}
func (centreHoldsNoAgent) SetThinkingLevel(_ context.Context, _ contract.ConversationID, _ agent.ThinkingLevel) error {
	return agent.ErrHarnessGone
}

var _ agent.ThinkingLevels = centreHoldsNoAgent{}
