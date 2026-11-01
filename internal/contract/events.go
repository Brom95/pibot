package contract

// EventKind is what happened to a run, as the centre reports it to an interface.
//
// Only the four things an interface has to react to are here. The agent's own lifecycle
// names -- when its process started, when a tool began executing inside it, when it
// settled -- are the agent protocol's vocabulary and belong to the agent layer's own
// bus, not to the shared one: putting them here is precisely the leak this package is
// not allowed to have. The strings below are the values the system already uses on its
// output bus, so moving the vocabulary changes the package and not the behaviour.
type EventKind string

const (
	// RunStart announces that a run began, with the prompt text that started it.
	RunStart EventKind = "run_start"
	// RunBlock carries one interim unit of the run's output.
	RunBlock EventKind = "run_block"
	// RunEnd reports that the run finished and what it produced.
	RunEnd EventKind = "run_end"
	// RunError reports that the run failed. It is a first-class kind, not a RunEnd with
	// an error in it: an interface answers a failed run with a plain message rather
	// than a draft edit.
	RunError EventKind = "error"
)

// Event is one report about one run, carried from the centre to an interface.
//
// Which fields mean something depends on Kind: RunStart carries Text (the prompt that
// started the run), RunBlock carries Block or Group, RunEnd carries Text and Cause,
// RunError carries Text. Conversation and Run are set on every event, so a report can
// always be attributed.
type Event struct {
	// Kind is what happened.
	Kind EventKind
	// Conversation is the chat this report is about.
	Conversation ConversationID
	// Run is the run this report is about. An interface keeps its own handle for what
	// it streams this run into; that handle never appears here.
	Run RunRef
	// Block is the interim content, for RunBlock.
	Block *Block
	// Group is the collapsed unit of content, for a RunBlock that carries more than one
	// unit.
	Group *BlockGroup
	// Text is the prompt for RunStart, and the answer or the failure text for RunEnd and
	// RunError.
	Text string
	// Cause is why the run ended, for RunEnd. Opaque to the centre.
	Cause StopCause
	// Trace correlates the report with the input that caused the run.
	Trace TraceID
	// Provenance records where that input came from.
	Provenance Provenance
}
