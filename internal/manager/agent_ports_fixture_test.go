package manager

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/brom/pibot/internal/agent"
	agentpi "github.com/brom/pibot/internal/agent/pi"
	"github.com/brom/pibot/internal/contract"
	"sync"
	"time"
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
	raises      int
	releases    int
	revives     int
	raisedConvs []contract.ConversationID

	// released and revived name the conversations each of those asks was made for, so a test can say
	// which live agents the centre ended and which it replaced, not only how many times.
	released []contract.ConversationID
	revived  []contract.ConversationID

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
	answer3   *agent.RunResult
	answerErr error

	// refusal is what the port says about the harness when a send did not land — the name the centre acts
	// on, where the test that predates the port named the error the adapter measured.
	refusal agent.PromptRefusal

	// cuts records the centre's cuts: what it asked, with what patience and whether it let the process
	// be ended. cutErr is the cause the wait ended on; cutVerdict is what the port says the cut reached,
	// and its zero value says what an unacknowledged cut says: not acknowledged, no refusal.
	cuts       []cutAsk
	cutErr     error
	cutVerdict agent.CutVerdict

	// aborts and compactions count the other two asks of the run driver.
	aborts     int
	compacts   []string
	abortErr   error
	compactErr error

	// freshSessions records the centre's asks for a session of the fresh host's own: the record named as
	// parent, and how many prompts had already been sent when the ask was made - which is what "before the
	// ordered prompt" means as a fact a test can read. openFreshErr is what a harness answers when it refuses.
	freshSessions []freshSessionAsk
	openFreshErr  error

	// freshRecord is what this fake host starts working in when it is asked to open a session of its
	// own - the fact the new_session command of the pi adapter produces, modelled here so a test can ask
	// what the centre does with it.
	freshRecord string

	// goneAtAsk models the fact measured live on 2026-11-20 21:38:38-39 in chat 123456789: the process the
	// act replaced was reported gone, so at the moment of the ask the conversation stood in front of no
	// process at all - the fresh one was raised only when the ordered prompt arrived. With this set, the
	// fake answers the ask the way the launcher does when nothing stands: the harness is gone.
	goneAtAsk bool
	standing  bool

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
	// doors remembers the door each conversation's raise handed, and the reading each conversation's
	// protocol needs: a run's reconstruction is conversation-scoped, so a test that speaks two
	// conversations' words must not mix their pieces.
	doors   map[contract.ConversationID]agent.RunNotices
	readers map[contract.ConversationID]*agentpi.RunReader
	doorMu  sync.Mutex
	// raiseHook, when a test sets it, is called with every directory the centre asked an agent to be
	// raised in. A test that waits for an agent to appear does it here rather than by faking a process.
	raiseHook func(conv contract.ConversationID, dir string)
	// raiseCtx is the context the centre handed the raise. The child process of a real agent is bound to
	// exactly this context, so a test that asks whether a session outlives the call that opened it reads it here.
	raiseCtx context.Context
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
	a := &fakeAgent{conv: conv, doors: map[contract.ConversationID]agent.RunNotices{},
		readers: map[contract.ConversationID]*agentpi.RunReader{}}
	m.harness, m.runner, m.agentSession = a, a, a
	m.figures, m.commander, m.parked, m.answering = a, a, a, a
	return a
}

func (a *fakeAgent) Raise(ctx context.Context, conv contract.ConversationID, dir string, reports agent.RunNotices, asks agent.DialogHost) error {
	a.raises++
	a.standing = true
	a.raiseCtx = ctx
	if a.raiseHook != nil {
		a.raiseHook(conv, dir)
	}
	if a.raiseErr != nil {
		return a.raiseErr
	}
	a.notices, a.dialogHost = reports, asks
	a.raisedConvs = append(a.raisedConvs, conv)
	a.doorMu.Lock()
	a.doors[conv] = reports
	a.doorMu.Unlock()
	return nil
}

func (a *fakeAgent) Release(_ context.Context, conv contract.ConversationID) error {
	a.releases++
	a.released = append(a.released, conv)
	return a.releaseErr
}

func (a *fakeAgent) Revive(_ context.Context, conv contract.ConversationID) error {
	a.revives++
	a.revived = append(a.revived, conv)
	if a.goneAtAsk {
		a.standing = false
	}
	return a.reviveErr
}

// freshSessionAsk is one ask for a session of the fresh host's own, with the moment it was made.
type freshSessionAsk struct {
	parent        string
	promptsBefore int
}

func (a *fakeAgent) OpenFreshSession(_ context.Context, _ contract.ConversationID, parentSession string) error {
	if !a.standing {
		return agent.ErrHarnessGone
	}
	a.freshSessions = append(a.freshSessions, freshSessionAsk{parent: parentSession, promptsBefore: len(a.prompts)})
	if a.openFreshErr == nil && a.freshRecord != "" {
		a.session = agent.SessionMeta{Ref: agent.SessionRef(a.freshRecord)}
	}
	return a.openFreshErr
}

// promptMu guards the sends and their answers: the wake-up drive sends on a context of its own, so a
// test reads these fields while the centre is still sending.
var promptMu sync.Mutex

func (a *fakeAgent) PromptRun(_ context.Context, _ contract.ConversationID, prompt agent.Prompt) (agent.RunResult, error) {
	promptMu.Lock()
	a.prompts = append(a.prompts, prompt)
	sent := len(a.prompts)
	which := a.answer
	if sent == 2 && a.answer2 != nil {
		which = a.answer2
	}
	if sent >= 3 {
		which = a.answer3
		if which == nil {
			which = a.answer2
		}
	}
	err := a.answerErr
	refusal := a.refusal
	promptMu.Unlock()
	if err != nil {
		// A send that did not land still answers what the harness is doing: that is the half the centre
		// decides on, and the adapter is the side that names it.
		return agent.RunResult{Refusal: refusal, Reason: err.Error()}, err
	}
	if which != nil {
		return *which, nil
	}
	// An agent that takes a text and opens a run is the ordinary case a test of this centre writes
	// nothing about, so the fake answers that unless the test said otherwise.
	return agent.RunResult{Disposition: agent.DispositionStarted, Trace: contract.TraceIDFrom(context.Background())}, nil
}

// sent answers which texts the centre put in front of the agent, in the order it sent them.
func (a *fakeAgent) sent() []agent.Prompt {
	promptMu.Lock()
	defer promptMu.Unlock()
	out := make([]agent.Prompt, len(a.prompts))
	copy(out, a.prompts)
	return out
}

func (a *fakeAgent) Abort(_ context.Context, _ contract.ConversationID) error {
	a.aborts++
	return a.abortErr
}

func (a *fakeAgent) CutTurn(_ context.Context, conv contract.ConversationID, reason string, patience time.Duration, mayEndProcess bool) (agent.CutVerdict, error) {
	a.cuts = append(a.cuts, cutAsk{conv: conv, reason: reason, patience: patience, mayEndProcess: mayEndProcess})
	verdict := a.cutVerdict
	verdict.ParkedQuestions = a.parked
	return verdict, a.cutErr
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

// speakProtocol says what one conversation's live agent said, in that agent's own protocol lines, and
// delivers what the concrete side reads out of them through the door the raise of that conversation
// handed. It is the path production walks: the adapter reads its agent's events into the generalized
// notices, the centre receives them at the door of the session that raised that agent. A test that
// speaks two conversations does so through two doors and two readings, which is what a run's
// reconstruction needs to stay one run's.
func (a *fakeAgent) speakProtocol(t assertHelper, conv contract.ConversationID, lines ...string) {
	a.doorMu.Lock()
	reader := a.readers[conv]
	if reader == nil {
		reader = agentpi.NewRunReader()
		a.readers[conv] = reader
	}
	door := a.doors[conv]
	a.doorMu.Unlock()
	if door == nil {
		t.Fatalf("conversation %s was asked to speak with no agent raised for it", conv)
	}
	for _, line := range lines {
		var ev map[string]any
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			t.Fatalf("the protocol line this test wrote is not one the agent could have written: %v", err)
		}
		for _, notice := range reader.Read(ev) {
			door.Notice(context.Background(), conv, notice)
		}
	}
}

// assertHelper is the part of *testing.T these helpers need, so a helper here does not have to name a
// testing import in every file that uses one.
type assertHelper interface {
	Helper()
	Fatalf(format string, args ...any)
	Fatal(args ...any)
}
