package contract

// EventKind is what happened to a run, as the centre reports it to an interface.
//
// Only what an interface has to react to is here. The agent's own lifecycle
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
	// RunBlockGrowth carries the accumulated raw text of a thinking block that is still being written.
	// It is not a RunBlock: the growth is the working text on its way to becoming a block, and an
	// interface shows it in the live draft without ever counting it as a delivery of the block it grows
	// into (the reader's request of 2026-12-08: the growth arrives fast, raw, while the decoration travels
	// in the blocks that go into history).
	RunBlockGrowth EventKind = "run_block_growth"
	// RunEnd reports that the run finished and what it produced.
	RunEnd EventKind = "run_end"
	// RunError reports that the run failed. It is a first-class kind, not a RunEnd with
	// an error in it: an interface answers a failed run with a plain message rather
	// than a draft edit.
	RunError EventKind = "error"
	// QuestionAsked is a question the centre holds open for the reader to answer: it carries the
	// prompt, the options the reader chooses from and the handle an answer comes back on. Whoever
	// asked waits over it; an interface decides how the question is shown.
	QuestionAsked EventKind = "question_asked"
	// QuestionUncarried is a notice that a question exists which this interface cannot answer: the reader
	// is told it happened, and no answer is ever sent for it.
	QuestionUncarried EventKind = "question_uncarried"
	// AgentReport is a one-way word the agent side said about what it did. No answer is waited
	// for and no run's draft carries it: whoever said it waits for nothing, and an interface
	// decides whether its reader is shown it and words it from its own table.
	AgentReport EventKind = "agent_report"
	// FileSend says the agent side asked, in its own session record, for one file to be delivered
	// to this conversation's reader. No answer is waited for and no draft carries it: the interface
	// delivers the file under the guards it holds for its own sends (spec: agent-file-delivery).
	FileSend EventKind = "file_send"
)

// Event is one report about one run, carried from the centre to an interface.
//
// Which fields mean something depends on Kind: RunStart carries Text (the prompt that
// started the run), RunBlock carries Block or Group, RunEnd carries Text and Cause,
// RunError carries Text, AgentReport carries Block. Conversation is set on every event,
// and Run on every event that is about a run, so a report can always be attributed.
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
	// Options is the list a reader chooses from, for QuestionAsked. The words belong to whoever
	// asked, and an interface renders them: option text never becomes a handle on its own.
	Options []string
	// Recommended is the option the asking side marked as its own preference, for QuestionAsked, so an
	// interface can show which choice was suggested without choosing for the reader.
	Recommended string
	// AnswerToken is the handle an answer to a QuestionAsked comes back on. The centre issues it, and
	// only an answer carried on it resolves the question it was issued for.
	AnswerToken string
	// File is the file the agent side asked to have delivered, for FileSend. It carries the path as
	// the asking side wrote it and the caption the ask named; whether the file still stands, fits the
	// transport and may leave the conversation's project are measured at the delivery, where those
	// facts live.
	File *FileSendAsk
}

// FileSendAsk is the file an agent asked to have delivered to a reader's chat, carried as values the
// interface re-checks at delivery. It is not a claim that a file exists or arrived: the path is what
// the asking side named, and the delivery stats it before anything is uploaded.
type FileSendAsk struct {
	// Path is the file the ask named, exactly as the asking side wrote it.
	Path string
	// Caption is the text the ask carries under the document, empty when it named none.
	Caption string
}
