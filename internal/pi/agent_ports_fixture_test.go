package pi

import (
	"context"
	"errors"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// fakeAgent is the concrete agent side as this package's tests need it: one value that answers every
// port a centre holds (HarnessLauncher, RunDriver, LiveSession, LiveFigures, CommandSource,
// ParkedQuestions, AnsweringModel) and records what the centre asked it to do.
//
// It exists because row 16.2 of layered-module-architecture moved the raising of a live agent to the
// adapter: a test that wants an agent that never answers, or one that answers on the second raise,
// writes that into the spawn the adapter was built with (agentpi.Launcher.SetSpawn) rather than into a
// Manager field. What this fake records instead is the centre's asks - how many times it raised,
// released and revived a conversation, and what it sent - because those are the decisions this centre
// owns and the ones a test of this package measures. The reconstruction of a run, the readiness probe
// and the protocol frame of a prompt are the adapter's own measurements and live in internal/agent/pi.
type fakeAgent struct {
	conv contract.ConversationID

	// raises, releases and revives count the centre's asks about a live agent. A steer that leaves the
	// agent alone, a prompt that replaces a wedged one and a detach that ends a process are all measured
	// here rather than by holding a process handle.
	raises   int
	releases int
	revives  int

	// raiseErr, releaseErr and reviveErr are what the adapter answers when it refuses.
	raiseErr   error
	releaseErr error
	reviveErr  error

	// prompts records every text the centre put in front of the agent, in the order it sent them, and
	// answer / answerErr are what the run driver hands back. A test that needs a different answer for
	// the second send sets answers2.
	prompts   []agent.Prompt
	answer    *agent.RunResult
	answer2   *agent.RunResult
	answerErr error

	// cuts records the centre's cuts: what it asked, with what patience and whether it let the process
	// be ended. cutErr is the adapter's refusal.
	cuts   []cutAsk
	cutErr error

	// aborts and compactions count the other two asks of the run driver.
	aborts     int
	compacts   []string
	abortErr   error
	compactErr error

	// session, named and switched belong to the live session port.
	session    agent.SessionMeta
	sessionErr error
	switched   []agent.SessionRef
	setErr     error
	currentErr error
	named      []nameAsk

	stats      agent.TokenStats
	statsErr   error
	commands   []agent.CommandSpec
	refreshed  int
	commandErr error
	parked     int
	model      agent.ModelRef
	modelErr   error

	// notices is the door the centre handed the last raise; a test uses it to say what the live agent
	// said, in the generalized kinds, without going through a real process.
	notices agent.RunNotices
	// raiseHook, when a test sets it, is called with every directory the centre asked an agent to be
	// raised in. A test that waits for an agent to appear does it here rather than by faking a process.
	raiseHook func(conv contract.ConversationID, dir string)
	// dialogHost is the host the centre handed the same raise, for a test that asks the reader a
	// question the way the agent would.
	dialogHost agent.DialogHost
}

type cutAsk struct {
	conv          contract.ConversationID
	reason        string
	patience      time.Duration
	mayEndProcess bool
}

type nameAsk struct {
	ref  agent.SessionRef
	name string
}

// newFakeAgent stands one fake agent in for the seven ports of one manager, and returns both so the
// test can read what the centre asked.
func newFakeAgent(m *Manager, conv contract.ConversationID) *fakeAgent {
	a := &fakeAgent{conv: conv}
	m.harness, m.runner, m.agentSession = a, a, a
	m.figures, m.commander, m.parked, m.answering = a, a, a, a
	return a
}

func (a *fakeAgent) Raise(_ context.Context, conv contract.ConversationID, dir string, reports agent.RunNotices, asks agent.DialogHost) error {
	a.raises++
	if a.raiseHook != nil {
		a.raiseHook(conv, dir)
	}
	if a.raiseErr != nil {
		return a.raiseErr
	}
	a.notices, a.dialogHost = reports, asks
	return nil
}

func (a *fakeAgent) Release(_ context.Context, _ contract.ConversationID) error {
	a.releases++
	return a.releaseErr
}

func (a *fakeAgent) Revive(_ context.Context, _ contract.ConversationID) error {
	a.revives++
	return a.reviveErr
}

func (a *fakeAgent) PromptRun(_ context.Context, _ contract.ConversationID, prompt agent.Prompt) (agent.RunResult, error) {
	a.prompts = append(a.prompts, prompt)
	if a.answerErr != nil {
		return agent.RunResult{}, a.answerErr
	}
	which := a.answer
	if len(a.prompts) > 1 && a.answer2 != nil {
		which = a.answer2
	}
	if which != nil {
		return *which, nil
	}
	// An agent that takes a text and opens a run is the ordinary case a test of this centre writes
	// nothing about, so the fake answers that unless the test said otherwise.
	return agent.RunResult{Disposition: agent.DispositionStarted, Trace: contract.TraceIDFrom(context.Background())}, nil
}

func (a *fakeAgent) Abort(_ context.Context, _ contract.ConversationID) error {
	a.aborts++
	return a.abortErr
}

func (a *fakeAgent) CutTurn(_ context.Context, conv contract.ConversationID, reason string, patience time.Duration, mayEndProcess bool) (agent.CutVerdict, error) {
	a.cuts = append(a.cuts, cutAsk{conv: conv, reason: reason, patience: patience, mayEndProcess: mayEndProcess})
	return agent.CutVerdict{}, a.cutErr
}

func (a *fakeAgent) Compact(_ context.Context, _ contract.ConversationID, instructions string) error {
	a.compacts = append(a.compacts, instructions)
	return a.compactErr
}

// CurrentSession answers the way the port says it must be answered: an agent that holds no session for
// this conversation answers with an error, never with a blank, because a blank reads as a session a
// centre could switch to.
func (a *fakeAgent) CurrentSession(_ context.Context, _ contract.ConversationID) (agent.SessionMeta, error) {
	if a.sessionErr != nil {
		return agent.SessionMeta{}, a.sessionErr
	}
	if a.session.Ref == "" {
		return agent.SessionMeta{}, errors.New("no session stands behind this conversation")
	}
	return a.session, nil
}

func (a *fakeAgent) SetSession(_ context.Context, _ contract.ConversationID, ref agent.SessionRef) error {
	a.switched = append(a.switched, ref)
	return a.setErr
}

func (a *fakeAgent) NameSession(_ context.Context, ref agent.SessionRef, name string) error {
	a.named = append(a.named, nameAsk{ref: ref, name: name})
	return nil
}

func (a *fakeAgent) Stats(_ context.Context, _ contract.ConversationID) (agent.TokenStats, error) {
	return a.stats, a.statsErr
}

func (a *fakeAgent) Commands(_ context.Context, _ contract.ConversationID) ([]agent.CommandSpec, error) {
	return a.commands, a.commandErr
}

// RefreshCommands asks the agent to re-read the commands it owns - the warm a reader's message can
// trigger when the cache holds nothing for this directory.
func (a *fakeAgent) RefreshCommands(_ context.Context, _ contract.ConversationID) error {
	a.refreshed++
	return a.commandErr
}

func (a *fakeAgent) ParkedQuestions(_ context.Context, _ contract.ConversationID) int {
	return a.parked
}

func (a *fakeAgent) AnsweringModel(_ context.Context, _ contract.ConversationID) (agent.ModelRef, error) {
	return a.model, a.modelErr
}

// started is the answer of an agent that took the text and opened a run.
func startedRun() *agent.RunResult {
	return &agent.RunResult{Disposition: agent.DispositionStarted}
}

// consumedRun is the answer of an agent that took the text and answered it itself, so no run opened -
// the reading a test writes when it wants the input-handler case (agentpi disposition.go:19).
func consumedRun() *agent.RunResult {
	return &agent.RunResult{Disposition: agent.DispositionConsumed}
}

// queuedRun is the answer of an agent that put a steer behind the turn already running.
func queuedRun() *agent.RunResult {
	return &agent.RunResult{Disposition: agent.DispositionQueued}
}

// refusedRun is the answer of an agent that would not take the text at all.
func refusedRun(reason string) *agent.RunResult {
	return &agent.RunResult{Refusal: agent.RefusalAgentRefused, Reason: reason}
}
