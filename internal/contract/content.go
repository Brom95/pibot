package contract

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
