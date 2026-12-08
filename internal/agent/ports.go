package agent

import (
	"context"
	"time"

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
	// PromptRun puts one text in front of the agent for this conversation and answers immediately with how
	// it was taken. What comes of it arrives later through RunNotices, never through this call's return
	// value. Why the text is going in is carried inside the Prompt, and the agent's own word for that door
	// is this side's to know.
	PromptRun(ctx context.Context, conv contract.ConversationID, prompt Prompt) (RunResult, error)

	// Abort ends the turn the agent is working on and waits until the conversation is
	// idle. It is also how a shutdown asks an agent to finish its turn rather than be
	// killed mid-call: the difference between the two is decided by the caller's
	// patience, not by a different method.
	Abort(ctx context.Context, conv contract.ConversationID) error

	// CutTurn is the stop as the centre understands it: it ends the turn this conversation is in and
	// answers with the facts a reader's stop is owed — whether the agent acknowledged it, how many of its
	// own questions it had to release, and what it said if it refused. `Abort` is the same mechanism
	// wearing the drain's face: it answers only with an error, which is all a drain can act on.
	//
	// `mayEndProcess` is the centre's answer to the one question about a cut this side cannot ask: if the
	// agent never acknowledges the end of its turn, may the process be ended anyway? A centre holding work
	// that cannot be resumed — an agent narrowing its own context, measured at 11 min 10 s of local
	// summarising on this machine — answers no, and the cut stays unacknowledged instead of buying a
	// restart with the work.
	CutTurn(ctx context.Context, conv contract.ConversationID, reason string, patience time.Duration, mayEndProcess bool) (CutVerdict, error)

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
	// The three asks of a live process sit in LiveSession, which this port embeds rather than repeats:
	// "which session is this conversation on" has one answer, and a centre holding the agent's records
	// must not be required to hold a live process as well to answer the rest.
	LiveSession

	// Sessions lists the sessions the agent holds for one directory.
	Sessions(ctx context.Context, dir string) ([]SessionMeta, error)

	// SessionByRef reports one session by its identity.
	SessionByRef(ctx context.Context, ref SessionRef) (SessionMeta, error)

	// ClearSettled deletes the sessions for this conversation that are finished, and
	// reports how many went. A session a conversation is still on is never one of them.
	ClearSettled(ctx context.Context, conv contract.ConversationID) (int, error)

	// History returns the question-and-answer pairs a session holds, oldest first, at
	// most limit of them. A limit of zero means the adapter's own default.
	History(ctx context.Context, ref SessionRef, limit int) ([]QAExchange, error)
}

// SessionRecords is the concrete agent side's reading of the records its own agent keeps about its
// sessions: which of its projects hold records, what one record says about itself, what a record holds
// inside it, and how many of them may be removed while the centre holds none of them.
//
// It exists because a centre must not open an agent's files. The centre holds conversations, the agent
// holds records, and every question the centre asks about a record travels through this port: the
// centre never names a directory an agent walks, a record format, or a record type it cannot read.
// Row 14.5 of layered-module-architecture is the row that measured the centre doing all three inside
// the same package that also translated for that agent.
//
// What a record has to do with a running conversation is not here: only the centre knows which
// conversations are live, so the centre marks "current" itself and this side answers with no opinion
// about it.
// SessionHandoffOrder is one run's order for the session that comes after it, read out of the record the
// agent keeps about its own conversation. It carries no decision: ending one conversation's host and raising
// a fresh one is the centre's act, and this is the fact that act is made from.
type SessionHandoffOrder struct {
	// Ordered says the record holds an order placed after that turn's last message entry.
	Ordered bool
	// Command is what the ordered session is to begin with, carried whole.
	Command string
	// Reason is why the work belongs to a session that did not exist when the order was written. Nothing
	// branches on it; it is there for whoever reads the order after the run is gone.
	Reason string
	// AtMs is the moment the order was written, in milliseconds, read from whichever stamp shape the writer
	// used. Zero means the order names no moment, and a centre treats an order of unknown age as one it is not
	// looking at - the rule the ending statement's age already follows.
	AtMs int64
	// EntryID is the record entry's own identity. One order ends one host, and the bridge keeps that promise by
	// remembering the entry it acted on rather than by judging which order looked the same (row 4.4 of
	// bridge-doors-and-session-handoff). An entry naming no id is answered with none, and the centre says so.
	EntryID string
}

type SessionRecords interface {
	// ProjectsWithRecords reports the project directories this agent holds session records in.
	ProjectsWithRecords(ctx context.Context) ([]ProjectMeta, error)

	// RecordsIn lists the records of one project directory, most recent first.
	RecordsIn(ctx context.Context, dir string) ([]SessionMeta, error)

	// RecordByRef reports one record. The second answer says whether this agent holds the record at
	// all, so a record that does not exist is never answered as a record with empty fields.
	RecordByRef(ctx context.Context, ref SessionRef) (SessionMeta, bool, error)

	// RecordExchanges returns the question-and-answer pairs one record holds, oldest first, at most
	// limit of them. A limit of zero means this side's own default.
	RecordExchanges(ctx context.Context, ref SessionRef, limit int) ([]QAExchange, error)

	// ClearUnheld removes the records of one project directory that the centre says it does not hold
	// and reports how many went. A record named in held is never removed, and another project's
	// records are never touched.
	ClearUnheld(ctx context.Context, dir string, held []SessionRef) (int, error)

	// EndingStatement reports what the agent side itself wrote about how one of its runs ended, read out of
	// the record it keeps. The second answer says whether this agent holds the record at all; a record that
	// holds no such entry is answered as a held record whose statement was never written, and that
	// difference is what the name for an undeclared ending rests on. This is the second question a process
	// cannot answer out of its own memory - the first is TurnEnding - and it is asked because the answer
	// outlives the process that wrote it (row 2.2 of run-ending-policy-belongs-to-the-extension).
	EndingStatement(ctx context.Context, ref SessionRef) (RunEndingStatement, bool, error)

	// HandoffOrder reports the order one record's run placed for its own next session: the command that session
	// is to begin with, the reason it belongs to a session that did not exist when the order was written, and
	// the moment it was written. The second answer says whether this agent holds the record at all; a held
	// record whose run placed no order is answered as a held record with no order - the difference a centre
	// needs before it ends one host and raises another (row 4.1 of bridge-doors-and-session-handoff). Only an
	// order standing after the record's last message entry is that turn's order.
	HandoffOrder(ctx context.Context, ref SessionRef) (SessionHandoffOrder, bool, error)

	// TurnEnding reports what one record's final turn reached. The second answer says whether this
	// agent holds the record at all, so a record that is not there is never answered as a turn that
	// reached nothing; an error is only a read that could not happen. This is the one question a
	// process cannot answer out of its own memory — see TurnEnding.
	//
	// Where the agent side stated how its run ended, in a statement written after that turn's last
	// message entry, Reached carries the kind the agent named; where the record holds no such statement,
	// it carries the kind this side measures from the words the run left. A statement naming no ending is
	// answered as no ending, not as a missing statement (decision 6 of run-ending-policy-belongs-to-the-extension,
	// row 2.3).
	TurnEnding(ctx context.Context, ref SessionRef) (TurnEnding, bool, error)
}

// TurnEnding is what the final turn of one record reached, as the agent's own record spells it.
//
// It exists for the question a bridge cannot answer out of its own memory: "is this session owed the
// report its last turn never wrote?" A bridge that starts after an ending does not remember an ending it
// was not alive for, and a second copy of the ending in the bridge's own storage would be one fact held by
// two places at once — design.md D9 of carry-agent-questions-to-the-interface refused that and pointed at
// what is durable already instead: the record the agent keeps about its session. So the question about a
// record is asked of the record, and this is the shape of the answer.
//
// It carries no answer words. A report owed is a fact about how a turn ended, not text to be replayed:
// the ask goes to the agent, and whatever the agent writes in answer travels the ordinary delivery path.
type TurnEnding struct {
	// Reached names what the turn reached, in the ending-kind names the contract owns — the two a
	// reader is left without a report for are contract.RunEndingWithoutAnswerWords and
	// contract.RunEndingCallNotExecuted. It is empty when the tail of the record is not a turn that
	// reached its end: a record that stops mid-action, or that ends with a question nobody answered,
	// says that nothing is owed. It is empty in one more case, and that one is the agent's own word: a
	// statement covering the turn that names no ending, which is the agent side saying its run wrote the
	// answer instead of reaching an ending at all.
	Reached string

	// Kind is the agent's own spelling of the ending as its record writes it. It is kept so that the
	// line a bridge drives from this can say what it read, not only what it concluded.
	Kind string

	// Tool names the tool the turn asked for inside the text it wrote as text, when it asked for one and
	// the name was readable. It is empty for every turn that did not write a request as text, and for one
	// whose name the bridge could not read: an empty Tool is a measurement that was not made, never a tool
	// with no name.
	Tool string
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

// LiveFigures is what a live agent says about itself while it stands: how much of its context it has
// filled and what it has spent. It is the half of RuntimeFacts a centre can ask without deciding
// anything about runs — the figures arrive as the agent reported them, and a centre that got no answer
// shows "nothing to say" rather than a zero.
//
// It is declared apart from RuntimeFacts for the same reason LiveSession is declared apart from
// SessionCatalog: a centre holding one of these capabilities should not be required to hold the other.
// Asking a live process for its figures is a read of a process that is standing; a centre which only
// displays figures has no business being handed a claim about whether a run is in flight, which is the
// centre's own fact and not the agent's.
type LiveFigures interface {
	// Stats reports the figures the agent gives for its context and its totals.
	Stats(ctx context.Context, conv contract.ConversationID) (TokenStats, error)
}

// RuntimeFacts is the ability to report what is true right now about one conversation:
// whether a run is in flight, and the figures the agent reports about itself.
type RuntimeFacts interface {
	LiveFigures

	// Status reports whether this conversation's agent is working or waiting.
	Status(ctx context.Context, conv contract.ConversationID) (AgentStatus, error)
}

// AnsweringModel is the ability to say which model this conversation's live agent is answering with.
//
// It is a capability of its own rather than a use of ModelCatalog because the catalogue is the ability to
// *offer* a choice — list models, list the levels a model accepts, put a conversation on one — and row
// 14.7 records that no interface offers that choice yet, so an adapter implementing the catalogue would
// implement four methods nobody asks. This is the one model question a reader is answered today.
type AnsweringModel interface {
	// AnsweringModel reports the model this conversation's live agent is answering with, as the agent
	// named it. An agent that names no model is reported nameless, not given one.
	AnsweringModel(ctx context.Context, conv contract.ConversationID) (ModelRef, error)
}

// ThinkingLevels is the ability to report and change how much the agent reasons before answering.
//
// It is a narrow capability beside AnsweringModel for the same reason, and it is not a use of
// ModelCatalog: the catalogue bundles the model question too, and the reader scoped the reasoning-level
// choice to the level alone (change pibot-selects-its-reasoning-level, 2026-12-08). An adapter
// implementing methods nobody asks is the dead-code shape row 5.5 refused; a launcher holding both
// ports satisfies both.
type ThinkingLevels interface {
	// AvailableLevels reports the reasoning levels the conversation's model accepts. A model that
	// cannot reason reports exactly one level.
	AvailableLevels(ctx context.Context, conv contract.ConversationID) ([]ThinkingLevel, error)

	// CurrentThinkingLevel reports the level this conversation's model is on, in the agent's own words.
	CurrentThinkingLevel(ctx context.Context, conv contract.ConversationID) (ThinkingLevel, error)

	// SetThinkingLevel puts this conversation on the named level.
	SetThinkingLevel(ctx context.Context, conv contract.ConversationID, level ThinkingLevel) error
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
