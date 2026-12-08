package manager

import (
	"context"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// Doors are the capabilities a centre must be handed before it can answer the asks that reach past
// the components it is built over. A door is not a knob: an ask whose door is missing refuses out
// loud, naming the door, rather than answering with an empty list the reader would read as "there is
// nothing here". That is the same rule the centre already states about its own stores, written here so
// the asks that need something outside the centre can be told apart from the asks whose store was
// never wired.
//
// The doors are handed by whoever raises the centre. NewCentreFor below is that hand for the case that
// matters: a centre raised over the orchestration this daemon is already running, so the answer and the
// port the interface side asks today read the same state rather than two copies of it.
type Doors struct {
	// Commands is the door onto what the agent said it can do for a conversation's project. The
	// warming of that answer is already this package's (Manager.agentCommands, row 16.8 put the
	// vocabulary in agent.CommandSpec); the door is what lets the seam answer with it.
	Commands commandAnswer

	// Runs is the durable run record. The composition root raises it (internal/app/app.go, the first
	// piece of row 5.2's run-ownership slice) and hands it here, so the run a reader's message opens
	// and the run the centre's resume rules read are one record, not two that happen to agree.
	Runs *RunLedgerStore

	// Catalog is the door onto the sessions the agent side holds: a listing for a directory, one record
	// by reference, and the sweep of settled records. The orchestration implements agent.SessionCatalog
	// (session_catalog.go:18 says so at compile time) and asks the agent adapter through it, so the
	// centre's session answers read the same catalogue the interface side reads today.
	Catalog agent.SessionCatalog

	// Projects is the door onto the set of project directories this daemon knows. It is what lets the
	// centre's screens answer say honestly whether the project views have anything in them, instead of
	// asserting availability it cannot prove.
	Projects *ProjectRegistry

	// Prompts is the door onto the path that hands what a reader said to the agent. The orchestration
	// implements it (ports.go:133 states that at compile time), so a centre raised over a running
	// orchestration sends the reader's words through the same path the interface side uses - not a
	// second way of starting a run.
	Prompts promptPath

	// Cadence, Usage, Notices and ProjectSource are the doors row 1.6 of
	// the-bridge-asks-the-centre-where-it-asks-the-orchestration moved onto the centre: how a conversation's run
	// is delivered, what its session has spent, the notice that a restart cut its run, and which projects the
	// agent side knows. Each is the orchestration's own answer, reached through the centre rather than handed
	// to the interface as a port of its own.
	Cadence       cadenceSettings
	Usage         usageReader
	Notices       restartNoticeCarrier
	ProjectSource projectSource

	// Bindings, SessionStore and Namer are the doors row 1.5 of
	// the-bridge-asks-the-centre-where-it-asks-the-orchestration moved onto the centre: the registry that binds a
	// conversation to a session, the session store's own reads, and the name a reader gives the live session.
	// Each is the orchestration's own answer, reached through the centre rather than handed to the interface as a
	// port of its own.
	Bindings     chatSessionBinding
	SessionStore sessionStoreReader
	Namer        sessionNamerDoor

	// Dialogs and Resumer are the doors row 1.7 of the-bridge-asks-the-centre-where-it-asks-the-orchestration
	// moved onto the centre: the questions this daemon holds open, and the reopening of a session a drained run
	// needs carried back onto it.
	Dialogs dialogAnswer
	Resumer agent.Resumer

	// Work is the door onto the planning state of a project directory: which changes are open in it, how
	// far their rows have come, and what their goals say. The orchestration implements WorkSource and the
	// value behind it is internal/openspec's reading of the checklist and the work record, handed at the
	// composition root - so the centre's answer about a chat's work and the agent's own door over the same
	// change read one set of files, not two that happen to agree.
	Work WorkSource

	// Published is the door onto what an extension published for a chat's status line. The orchestration holds the
	// values (published_status.go) because the record that publishes them arrives through the session that raised
	// the agent, and the seam asks them while a message is composed - one holding place, two moments.
	Published publishedAnswer

	// Thinking is the door onto the reasoning-level choice of a conversation's live agent: the levels its
	// model accepts, the level the conversation is on, and the set carried to the agent in its own words.
	// The orchestration answers it (thinking.go states the shape at compile time), so the centre's reasoning
	// level asks read the same capability the live agent holds rather than a second copy of the choice.
	Thinking thinkingDoor
}

// publishedAnswer is the shape of that door: the published parts of one chat, in the order their keys sort.
type publishedAnswer interface {
	PublishedStatus(ctx context.Context, conv contract.ConversationID) ([]PublishedStatus, error)
}

// PublishedStatus answers the seam through the door the composition root handed. A centre raised without the door
// answers nothing rather than guessing: a status line that draws no published part is a diagnosable absence.
func (c *Centre) PublishedStatus(ctx context.Context, conv contract.ConversationID) ([]PublishedStatus, error) {
	c.mu.Lock()
	door := c.doors.Published
	c.mu.Unlock()
	if door == nil {
		return nil, nil
	}
	return door.PublishedStatus(ctx, conv)
}

// thinkingDoor is the door's shape: the reasoning-level answer of one conversation's live agent. Manager
// satisfies it (thinking.go), which is what keeps the answer single-source: the centre adds only the
// refusal of a missing door and the check that a named level is among the ones the model accepts.
type thinkingDoor interface {
	ThinkingLevels(ctx context.Context, chatID int64) (ThinkingChoice, error)
	SetThinkingLevel(ctx context.Context, chatID int64, level agent.ThinkingLevel) error
}

// commandAnswer is the door's shape. Manager satisfies it, which is what keeps the answer single-source:
// the projection into ui.Menu is the only thing the centre adds.
type commandAnswer interface {
	AgentCommands(ctx context.Context, chatID int64) ([]agent.CommandSpec, error)
	WarmAgentCommands(ctx context.Context, chatID int64) error
	RefreshAgentCommands(ctx context.Context, chatID int64) error
	HasAgentCommands(chatID int64) bool
}

// promptPath is the door onto the road a reader's words take to an agent run, and onto the ways that run is
// stopped, compressed, described and let go. It is the orchestration's own machinery - Manager.SendPrompt,
// CutRun, Compact, State, LastPromptArrival, CloseAll - and the centre reaches it as a door instead of holding
// a second prompt path of its own, which is what lets row 1.2 of the-bridge-asks-the-centre-where-it-asks-the-orchestration
// move the bridge's asks onto the seam without moving a capability.
type promptPath interface {
	SendPrompt(ctx context.Context, chatID int64, dir string, text string, images []agent.Image, attachments []string) error
	Abort(ctx context.Context, chatID int64) error
	CutRun(ctx context.Context, chatID int64, why string) CutResult
	Compact(ctx context.Context, chatID int64, instruction string) error
	State(ctx context.Context, chatID int64) (string, error)
	LastPromptArrival(chatID int64) PromptArrival
	CloseAll(ctx context.Context)
}

var (
	_ commandAnswer        = (*Manager)(nil)
	_ publishedAnswer      = (*Manager)(nil)
	_ agent.SessionCatalog = (*Manager)(nil)
	_ promptPath           = (*Manager)(nil)
	_ thinkingDoor         = (*Manager)(nil)
)

// NewCentreFor raises the centre's side of the seam over the orchestration that is already running, so
// the seam's answers come out of the state the daemon keeps rather than out of a second copy of it. The
// verbosity store, the chat document and the conversation bindings are taken as they are; the command
// door is the orchestration itself, and the run record is the one the root raised.
//
// The report door (agent.Reporter) is deliberately not handed here: an adapter's events reach the
// centre today through the bus the interface layer subscribes to, and standing the centre into that
// path would move the reader's message flow - which this change's own rule forbids. Until that moves,
// a centre raised this way answers every ask except Report, and Report says so by name.
func NewCentreFor(m *Manager, runs *RunLedgerStore) *Centre {
	c := NewCentre(&m.bindings, m.detailStore, nil)
	c.state = m.stateStore
	c.doors = Doors{Commands: m, Runs: runs, Catalog: m, Prompts: m, Projects: m.projects, Work: m, Cadence: m, Usage: m, Notices: m, ProjectSource: m, Bindings: m, SessionStore: m, Namer: m, Dialogs: m, Resumer: m, Published: m, Thinking: m}
	return c
}
