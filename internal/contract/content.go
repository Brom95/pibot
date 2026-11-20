package contract

import "time"

// BlockKind is a kind of content a run produces.
//
// These are the universal kinds the centre and every interface agree on. The agent's
// own names for what it emitted are interpreted at the agent boundary, and an
// interface's names for how content is displayed on its platform are decided at the
// interface boundary; the five kinds below are what survives both translations.
type BlockKind string

const (
	// BlockThinking is the agent's reasoning.
	BlockThinking BlockKind = "thinking"
	// BlockToolCall reports a tool action the agent performed.
	BlockToolCall BlockKind = "tool_call"
	// BlockAnswer is assistant text offered as part of the run's answer.
	BlockAnswer BlockKind = "answer"
	// BlockHeading is a section heading inside a run's stream.
	BlockHeading BlockKind = "heading"
	// BlockReport is a mid-run status report: compaction, a retry, something the user
	// should see while the run is still going.
	BlockReport BlockKind = "report"
)

// ReportKind names what a run reports about itself while it is still going, in terms any
// interface can act on: the agent narrowed its own context, it is retrying a step it failed,
// it is retrying the step that shortens its context.
//
// A kind is a concept, not a name from any one implementation. The agent adapter translates
// its own status event into a kind and the event name stops there; the interface words the
// kind in its own table, so the same report reaching two interfaces is worded twice rather
// than carrying one interface's wording into the other.
//
// A kind's value is a name and never a sentence: shared vocabulary that carries prose would
// force one interface's words onto every other one, which is what reportTestConceptCarriesNoSentence
// rejects.
type ReportKind string

const (
	// ReportContextCompacted is the agent narrowing the context it is answering from, and the
	// narrowing is over: this kind is the completion, and only the agent's own end-of-operation
	// signal may speak it. ReportInfo.Detail carries the agent's own reason for doing it, and
	// ReportInfo.Elapsed carries the interval the bridge measured between the two events - the
	// bridge measured it, so it travels as a value and the interface decides whether to say it.
	ReportContextCompacted ReportKind = "context_compacted"
	// ReportContextCompacting is the same operation in the stage of an operation in progress: the
	// agent said it was narrowing its context and has not said how it ended. A report of an
	// unfinished operation never arrives in wording that reads as completed. The same kind is
	// repeated while the operation runs, carrying the elapsed time, so a reader of a long wait is
	// never left wondering whether the wait is known.
	ReportContextCompacting ReportKind = "context_compacting"
	// ReportContextCompactionCancelled is the operation the agent stopped of its own accord - the
	// reader asked it to, or pi decided to. It is named apart from the completion because a reader
	// who was promised a narrowed context must not be told it happened.
	ReportContextCompactionCancelled ReportKind = "context_compaction_cancelled"
	// ReportContextCompactionFailed is the operation that ended with the agent's own error. The
	// error text the agent wrote travels in ReportInfo.Detail, unchanged: it is content the agent
	// produced, and an interface that shows it shows what the agent said.
	ReportContextCompactionFailed ReportKind = "context_compaction_failed"
	// ReportStepRetryStarted and ReportStepRetryFinished are the agent trying the step it
	// failed again. ReportInfo.Attempt says which try this is (zero when the agent said no
	// number), and Detail carries the error the agent gave, passed through rather than reworded.
	ReportStepRetryStarted  ReportKind = "step_retry_started"
	ReportStepRetryFinished ReportKind = "step_retry_finished"
	// The three summary-retry kinds are the agent retrying the step that shortens its own
	// context. That is a different thing from retrying the answer, so it is named apart and an
	// interface that shows one is not forced to show the other.
	ReportSummaryRetryScheduled ReportKind = "summary_retry_scheduled"
	ReportSummaryRetryStarted   ReportKind = "summary_retry_started"
	ReportSummaryRetryFinished  ReportKind = "summary_retry_finished"
	// ReportAgentNotice and ReportAgentStatus are what the agent side asks a host to show without
	// waiting for an answer: a line it wanted its reader to see, and a status line it set for itself.
	// The asking side own text is carried as ReportInfo.Detail, unchanged, because it is content the
	// agent produced and not wording this daemon chose - an interface decides whether either reaches
	// its reader at all, and how often.
	ReportAgentNotice ReportKind = "agent_notice"
	ReportAgentStatus ReportKind = "agent_status"
	// The two kinds of one act the reader asked for with a tap: the host of this conversation ended by its
	// own accepted ask, and the next process of that conversation was woken by the ask the marker carried.
	// Both are facts about the bridge's own process rather than about a run, and neither is a run ending -
	// the run had already settled when the host died, measured at 2026-11-14 20:42:05 - which is why they
	// are report kinds of their own and not a sentence glued onto a run ending.
	ReportSelfRestartHostEnded ReportKind = "self_restart_host_ended"
	ReportSelfRestartWakeUp    ReportKind = "self_restart_wake_up"
	// The two halves of what this centre did with the order one run placed for its own next session (row 5.1 of
	// bridge-doors-and-session-handoff): the session it opened for the order, and the order it refused because
	// another act of the same conversation still stands inside the window. Both are facts about the bridge own
	// act and neither is a run ending. The centre spells no sentence: the refusal carries the age it stands
	// inside as a measured interval, and the interface words it.
	ReportSessionHandoffOpened  ReportKind = "session_handoff_opened"
	ReportSessionHandoffRefused ReportKind = "session_handoff_refused"
	// ReportSelfRestartWakeOwed says the opposite of the wake-up line: a wake-up is still standing owed,
	// the ask that armed it is older by the reported interval, and no run of this conversation has been woken
	// from it to a delivered ending. Row 3.2 of restart-ends-the-host-and-stop-ends-the-bridge: the wait is a
	// fact the reader is entitled to see, not something he has to notice by the absence of an answer.
	ReportSelfRestartWakeOwed ReportKind = "self_restart_wake_owed"
	// ReportSelfRestartWakeBlocked says the harder fact: the wake-up never reached a session at all - the
	// raise gave up. It carries the reason the harness gave in Detail and the control the reader can pull
	// in Control, because a failure the chat never hears is a failure the reader discovers by noticing
	// that nothing answers him (row 2.2 of the-self-restart-wake-up-opens-its-session).
	ReportSelfRestartWakeBlocked ReportKind = "self_restart_wake_blocked"
	// ReportSessionHandoffContinued names which transcript the successor of an ordered hand-off reads:
	// the same record that carried the order. It exists because the machine was measured doing that while the
	// reader was told a new session had been opened (row 2.4 of the-self-restart-wake-up-opens-its-session,
	// measured 2026-11-20 at 14:34:50Z): which record a successor works in is a fact the centre measured, and
	// it is now said rather than assumed.
	ReportSessionHandoffContinued ReportKind = "session_handoff_continued"
)

// RunStopOutcome is what a reader's stop request turned out to be. The bridge asks its agent for a
// cut and gets one of these back; the interface words it. It lives here and not in the bridge because
// the two halves may not share a type — the rendering guard of internal/ui/telegram forbids that edge
// — and because a stop that «did not land» and a stop that «had nothing to stop» are different facts,
// and a reader shown one word for both is shown a sentence the bridge cannot prove.
//
// As with every other concept here, the value is a name and never a sentence.
type RunStopOutcome string

const (
	// RunStopAcknowledged is the agent answering the cut. It says the agent took the request, which
	// is all the bridge knows at that moment: the run's own end is a thing it sees later, as the
	// agent's settle, so a wording that reads as «the run has ended» is not this outcome's to say.
	RunStopAcknowledged RunStopOutcome = "acknowledged"
	// RunStopUnacknowledged is the cut that went out and brought no answer inside the bound the
	// sender stated. Whether the run ended anyway is unknown to the bridge, and saying so is the
	// whole content of this outcome — it is never reported as a stop that worked.
	RunStopUnacknowledged RunStopOutcome = "unacknowledged"
	// RunStopNothingInFlight is a stop this bridge could not aim: no session of ours for this chat,
	// or a process that was already gone before the cut. Nothing was stopped by this request.
	RunStopNothingInFlight RunStopOutcome = "nothing_in_flight"
	// RunStopRefused is the agent answering the cut by saying no. Its own reason travels with the
	// outcome, unchanged: an interface that shows it shows what the agent said.
	RunStopRefused RunStopOutcome = "refused"
)

// RunStopFact is the whole of what a stop request is allowed to report: which outcome it was, whether
// the chat had a draft mid-delivery that this stop turned into a message, how many questions of the
// agent's the stop released unanswered, and the agent's own reason on a refusal. Every field is a
// value; none of them is a sentence, and the interface that words them decides how many of them a
// reader is told.

// does.
type RunStopFact struct {
	Outcome RunStopOutcome
	// AnswerKept says the chat had a streamed draft when the stop arrived, and this stop turned what
	// the reader had already seen in it into a real message before asking the agent to end.
	AnswerKept bool
	// ParkedQuestions counts the agent's own questions this stop released with no answer given — the
	// reader's stop is also the answer he is not going to give.
	ParkedQuestions int
	// Reason is the agent's own words on a refusal, passed through and never reworded here.
	Reason string
}

// ReportInfo is what a status report carries besides which kind it is: the attempt number and
// the agent's own detail value (a compaction reason, an error text it gave). Both are values,
// not wording - an interface decides whether either reaches its reader, and how to say it if it
// does. The zero value means no report, which is why every non-report block leaves it empty.
type ReportInfo struct {
	Kind    ReportKind
	Attempt int
	Detail  string
	// Elapsed is an interval the bridge measured, not a value the agent gave: the report of an
	// operation that ran long carries how long it ran. It is a duration and never a sentence - the
	// interface renders it in its own words - and omitempty keeps every report that measured
	// nothing encoding exactly as it did before this field existed.
	Elapsed time.Duration `json:"elapsed,omitempty"`
	// Control names, as data read from the deployment, the control that can bring the service back when a
	// wake-up will not open a session. It is a value the centre read from the unit record, never a command
	// the centre composed, and the interface decides whether it reaches its reader.
	Control string `json:"control,omitempty"`
}

// Block is one unit of run content on its way from the centre to an interface.
type Block struct {
	// Kind is the universal content kind.
	Kind BlockKind
	// Text is the content. For a tool-call block it is the payload the owning side
	// chose to surface, not a rendering instruction: an interface decides whether to
	// show it verbatim, collapse it, or hide it.
	Text string
	// ToolName and Summary describe a tool-call block. Both are empty for every other
	// kind.
	ToolName string
	Summary  string
	// CallRef names which tool call a tool-call block reports. It is a correlation handle,
	// chosen by the side that observed the call and never read by another layer: two blocks
	// carrying the same value are one call seen twice - the call as it began, and the same call
	// as it finished - and an interface that already shows the call shows the finished block in
	// the place of the open one rather than a second block beside it. Two calls of one tool are
	// the ordinary shape of a run, so an interface must not identify a call by its tool name or
	// by its text; this value is the only handle it has.
	//
	// Empty for every block that does not report a tool call, and for a tool-call block whose
	// call the observing side could not name.
	CallRef string
	// ParentCallRef names which tool call made this call, when another call made it - the handle of
	// the call that was running when this one began. It is a second correlation handle on the same rule
	// as CallRef: chosen by the side that observed the call, never read by another layer, and the only
	// thing that says that two blocks belong to one call's work rather than standing beside each other.
	// An interface that shows the calling call shows the call it made inside that call's block; an
	// interface that shows the call it made on its own has nothing to place it in.
	//
	// Empty for a call the agent itself asked for, which is the ordinary case, and for a call whose
	// observing side was not told who made it.
	ParentCallRef string
	// The four fields below describe a finished tool call: that it finished, what it reported,
	// whether it reported that as an error, and how long the agent said it ran. All four are
	// empty for a block that is not a finished call, and for every kind but a tool call.
	//
	// ResultKnown is the fact a finished call reported nothing at all: a block that says the call
	// ended carries it even when its ResultText is empty, so an interface can tell the call that
	// finished silently from the call that is still going.
	// ResultText is the report the agent side handed over, unchanged. Whether it has structure
	// worth showing is decided by the interface that renders it - the centre never reads it, and
	// an interface that recognises nothing in it shows the call as it shows it today.
	// ResultDurationMS is milliseconds the agent side measured for the call itself, zero when it
	// measured none, which is what a tool that never ran reports.
	ResultKnown      bool
	ResultText       string
	ResultIsError    bool
	ResultDurationMS int64
	// Report describes a report block: what happened, which attempt, and the detail the agent
	// gave. It is empty for every other kind.
	//
	// A report block's Text is what the bridge that has not been rebuilt yet put in it. The
	// concept lives here since row 4.8, and rows 4.9-4.10 move what a chat reads onto it. Until
	// then a report block carries both, and the open half is recorded in that change's tasks: the
	// agent adapter still composes the sentence it should only have named.
	Report ReportInfo
}

// ToolAction is one thing the agent did with a tool.
//
// It is what the centre keeps about a tool call while it decides how much of it a
// given chat should see; an interface that shows the call shows either the summary or
// the raw payload, and that choice is the interface's.
type ToolAction struct {
	// Name is the tool's name.
	Name string
	// Summary is a short human-readable hint about what was acted on -- a path, a
	// command -- when one is available. It may be empty.
	Summary string
	// Raw is the full payload of the call as text, when it is known. It is surfaced so
	// a chat can see the whole call and not only the hint.
	Raw string
}

// BlockGroup is a set of blocks the centre delivers to an interface as one unit of one
// run.
//
// It exists because a run's output is not only a sequence of single blocks: the centre
// buffers a chat's tool actions and surfaces them together before the answer, so what
// an interface receives is one unit carrying several actions. Today that is the
// manager collapsing buffered tool actions into a single tool-call block; the group
// says openly what was collapsed, so the collapse is a decision with a record instead
// of a side effect.
type BlockGroup struct {
	// Run is the run this group belongs to.
	Run RunRef
	// Kind is the kind every block in the group carries; a group is one kind, because
	// an interface renders a unit, not a mixture.
	Kind BlockKind
	// Blocks are the units to deliver, in order.
	Blocks []Block
	// Actions are the tool actions the group collapses, for a tool-call group. Empty
	// for every other kind.
	Actions []ToolAction
}
