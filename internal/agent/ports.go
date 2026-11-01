package agent

import (
	"context"

	"github.com/brom/pibot/internal/contract"
)

// The ports below are the capabilities an adapter may implement. Each one is a
// capability in the spec's sense: an adapter that does not implement it is not broken,
// it is narrower, and the centre records which it found. The centre asserts for each
// port once, at wiring time, and never asks an adapter for something it did not offer.
//
// Every method takes a conversation, not a process, a directory or a client. That is
// the whole point of the split: the centre addresses a conversation and the adapter
// decides which of its machinery answers it.

// RunDriver is the ability to drive a run: put work in front of the agent, stop the
// work it is doing, and ask it to compress what it remembers.
type RunDriver interface {
	// PromptRun puts one prompt in front of the agent for this conversation and
	// answers immediately with how it was taken. What comes of it arrives later
	// through Reporter, never through this call's return value.
	PromptRun(ctx context.Context, conv contract.ConversationID, prompt Prompt) (RunResult, error)

	// Abort ends the turn the agent is working on and waits until the conversation is
	// idle. It is also how a shutdown asks an agent to finish its turn rather than be
	// killed mid-call: the difference between the two is decided by the caller's
	// patience, not by a different method.
	Abort(ctx context.Context, conv contract.ConversationID) error

	// Compact asks the agent to compress its own memory for this conversation, with
	// optional instructions about what to keep. Empty instructions mean no preference.
	Compact(ctx context.Context, conv contract.ConversationID, instructions string) error
}

// SessionCatalog is the ability to read and change the agent's own sessions: list
// them, name one, switch a conversation onto one, report what they contain, and clear
// the ones that are finished.
//
// A switch is the adapter's operation, not the centre's: reopening a session means
// replacing the machinery behind a conversation, and only the adapter can do that
// without losing the run that was in flight.
type SessionCatalog interface {
	// Sessions lists the sessions the agent holds for one directory.
	Sessions(ctx context.Context, dir string) ([]SessionMeta, error)

	// CurrentSession reports the session this conversation is on.
	CurrentSession(ctx context.Context, conv contract.ConversationID) (SessionMeta, error)

	// SessionByRef reports one session by its identity.
	SessionByRef(ctx context.Context, ref SessionRef) (SessionMeta, error)

	// SetSession switches this conversation onto the named session.
	SetSession(ctx context.Context, conv contract.ConversationID, ref SessionRef) error

	// NameSession gives a session a name, or clears one when name is empty.
	NameSession(ctx context.Context, ref SessionRef, name string) error

	// ClearSettled deletes the sessions for this conversation that are finished, and
	// reports how many went. A session a conversation is still on is never one of them.
	ClearSettled(ctx context.Context, conv contract.ConversationID) (int, error)

	// History returns the question-and-answer pairs a session holds, oldest first, at
	// most limit of them. A limit of zero means the adapter's own default.
	History(ctx context.Context, ref SessionRef, limit int) ([]QAExchange, error)
}

// ProjectSource is the ability to report the directories the agent knows as projects:
// what is currently known, and what is known once each source the agent has is merged.
//
// Adding or removing a project is not here. Which directories a conversation may use
// is the centre's own decision and its own storage; the adapter only reports what its
// agent knows and accepts a directory when asked to work in one.
type ProjectSource interface {
	// Projects reports the directories the agent currently knows.
	Projects(ctx context.Context) ([]ProjectMeta, error)

	// MergedProjects reports them once every source the agent reads has been combined.
	MergedProjects(ctx context.Context) ([]ProjectMeta, error)
}

// CommandSource is the ability to report the commands the agent offers, and to ask the
// agent for them again after its configuration changed.
type CommandSource interface {
	// Commands reports the commands available for this conversation, in the agent's own
	// spellings.
	Commands(ctx context.Context, conv contract.ConversationID) ([]CommandSpec, error)

	// RefreshCommands asks the agent to re-read its own commands.
	RefreshCommands(ctx context.Context, conv contract.ConversationID) error
}

// RuntimeFacts is the ability to report what is true right now about one conversation:
// whether a run is in flight, and the figures the agent reports about itself.
type RuntimeFacts interface {
	// Status reports whether this conversation's agent is working or waiting.
	Status(ctx context.Context, conv contract.ConversationID) (AgentStatus, error)

	// Stats reports the figures the agent gives for its context and its totals.
	Stats(ctx context.Context, conv contract.ConversationID) (TokenStats, error)
}

// ModelCatalog is the ability to report and change which model an agent runs and how
// much it may reason. It is declared before the model feature exists so the feature
// lands on an abstraction instead of becoming the reason one never appears.
//
// The identifiers are the agent's own. An interface layer may display them and may send
// back a value it was given, but it may never build one.
type ModelCatalog interface {
	// AvailableModels reports the models the agent can run.
	AvailableModels(ctx context.Context) ([]ModelRef, error)

	// AvailableLevels reports the reasoning levels the model this conversation is on
	// accepts. A model that cannot reason reports exactly one level.
	AvailableLevels(ctx context.Context, conv contract.ConversationID) ([]ThinkingLevel, error)

	// CurrentModel reports what this conversation is set to now.
	CurrentModel(ctx context.Context, conv contract.ConversationID) (ModelModeRef, error)

	// SetModel puts this conversation on the named model.
	SetModel(ctx context.Context, conv contract.ConversationID, model ModelRef) error

	// SetLevel sets how much the current model may reason.
	SetLevel(ctx context.Context, conv contract.ConversationID, level ThinkingLevel) error
}

// Resumer is the ability to return a conversation to a recorded session after the agent
// machinery behind it is gone, and to tell the agent, in the agent's own words, that its
// side of the conversation was interrupted.
//
// The notice is the adapter's wording because it is the agent being told. The value that
// makes the notice accurate - the last thing the reader was already shown - comes from the
// interface layer through ResumeRequest, and the centre only carries it.
type Resumer interface {
	// ResumeRun reopens the named session for this conversation and tells the agent the
	// boundary it is resuming across.
	ResumeRun(ctx context.Context, req ResumeRequest) error
}

// RestartDoor is not an adapter capability. It is the door the composition root hands
// the centre so the centre can ask for a fresh process without owning one: the centre
// decides when a restart is what the reader needs, drains and closes through this door,
// and never calls a service manager or spawns anything itself.
//
// The cause is carried so the record of why a restart happened says what the centre knew
// at the time, in the vocabulary the centre already keeps.
type RestartDoor interface {
	RequestRestart(ctx context.Context, cause contract.StopCause) error
}
