package agent

import (
	"context"
	"errors"

	"github.com/brom/pibot/internal/contract"
)

// What a live agent is, and what the centre may ask of one.
//
// Row 14.5 of layered-module-architecture, under Decision 16 (the Master, 2026-11-11): «the manager
// answers for control, and the adapter for raising one concrete harness». The manager controls; the
// adapter launches one specific harness. So the raising, holding and releasing of a live agent
// belongs to the concrete agent side, and the centre holds no harness of its own — it holds this
// package's ports and addresses a conversation through them.
//
// Before this file the centre did all of it itself: `Session.Client` was a value of the pi adapter's
// own type, raised by `startClient` (whose default is the adapter's spawn), subscribed to, probed,
// replaced when it stopped answering, and read as a `map[string]any` of pi's own field names. Measured
// 2026-11-11: 46 sites naming the adapter in four production files of `internal/pi`. The guard that
// says when this is done living is `TestTheCentreRaisesNoHarnessOfItsOwn` in internal/pi.
//
// What stays out of this file on purpose: every decision. Which conversation works in which project,
// which run is open, what is parked in a queue, what a reader is owed and what a restart left cut are
// the centre's, and no port here takes an opinion about them. A port here answers one question about
// one live agent, in the words this package owns.

// HarnessLauncher is the ability to raise one live agent for one conversation, to let go of it, and to
// replace the machinery behind it when the centre has decided the old one answers nothing more.
//
// It is conversation-keyed for the same reason every other port here is: the centre addresses a
// conversation, and which process serves it — a pipe to a child, a socket, a remote session — is this
// side's business and nobody else's. The centre's own registry of live sessions stays the one answer
// to "is this conversation live"; this side never asks that question back.
// LiveAgentPorts is the whole set of capabilities the live agent of one conversation answers, as a
// single value the wiring can hand over: raising it, running its turns, its own sessions, the figures of
// its context, its commands, its open questions and the model answering them. A centre holds the ports it
// answers and never the concrete side that implements them, so it is this bundle - and not an adapter -
// that travels from the composition root to the centre (rows 16.5, 16.10, 16.11).
type LiveAgentPorts interface {
	HarnessLauncher
	RunDriver
	LiveSession
	LiveFigures
	CommandSource
	ParkedQuestions
	AnsweringModel
}

type HarnessLauncher interface {
	// Raise brings up the live agent for this conversation in dir and starts reporting what that agent
	// says about its work to the door the centre stands behind. It returns only once the agent can be
	// asked something: a harness that came up and cannot answer is not reported as a live agent, and the
	// launcher is free to have raised and released more than one attempt getting to that answer — what a
	// specific agent needs in order to be sure of itself is that agent's own knowledge.
	Raise(ctx context.Context, conv contract.ConversationID, dir string, reports RunNotices, asks DialogHost) error

	// Release ends the live agent for this conversation and forgets it. A conversation with no live agent
	// is not an error: letting go of something already gone is what letting go means.
	Release(ctx context.Context, conv contract.ConversationID) error

	// Revive replaces the machinery behind a live agent with a fresh one, in the same project directory,
	// reporting to the same door. The centre asks for it when it has measured that the old one will
	// answer nothing more; whether that measurement licenses a replacement is the centre's decision and
	// is never made here.
	Revive(ctx context.Context, conv contract.ConversationID) error
}

// FreshSessionOpener is the capability of a harness that can be asked to open a session of its own for a
// conversation, naming the record the previous session left as its parent - the equivalent of the reader
// typing /new, asked on a session's behalf. It stands apart from HarnessLauncher on purpose: not every
// harness answers it, and a centre that cannot ask says so rather than guessing which record a successor
// will read.
type FreshSessionOpener interface {
	OpenFreshSession(ctx context.Context, conv contract.ConversationID, parentSession string) error
}

// RunNotices is the door the centre stands behind while a live agent works. The adapter reads its own
// agent's event shapes — no other layer in this tree reads them — and hands each thing the agent said
// about its work through this door, in the order the agent said it.
//
// One method, so the order the notices arrive in is the order this side read them. A second method per
// notice kind would let a centre subscribe to some of a run and miss the rest, and a callback handed to
// the adapter would be the inversion D3 of design.md refuses.
type RunNotices interface {
	// Notice carries one thing a live agent said about its work. It does not block the adapter: a centre
	// that cannot keep up says so by dropping and counting, which is the rule the bus underneath it
	// already runs by.
	Notice(ctx context.Context, conv contract.ConversationID, notice Notice)
}

// StatusPublisher is the door a one-way status record stands behind. An extension publishes a status for a chat;
// the centre holds it and the interface draws it in the status line, so the record is not a notice and does not
// ride the message stream. A door that answers this is asked; one that does not leaves the record unheld rather
// than turning it into a message the reader never asked for.
type StatusPublisher interface {
	PublishStatus(key, text string) error
}

// NoticeKind is one thing a live agent said about its work, named in this project's words. Which of the
// agent's own event names became a notice is the adapter's translation and is never asked about here;
// Decision 17 of design.md is the reason the concepts are designed from pi's facts and named in these
// words rather than copied from either side.
type NoticeKind string

const (
	// NoticeBegins says the agent started a turn. Whether a turn is a run the reader is watching is the
	// centre's decision, and it may hold the notice back from its reader while an ending is still owed
	// an ask.
	NoticeBegins NoticeKind = "begins"

	// NoticeTurnBegins says one assistant turn of a live run opened. It is where a queued reader text
	// is read: the boundary pi describes sits between one turn's finished tool calls and the next model
	// request (docs/rpc-commands.md of the installed release), and this is the event that marks it. It is
	// not the start of a run - NoticeBegins is that - and a run opens turns inside itself without end.
	NoticeTurnBegins NoticeKind = "turn_begins"

	// NoticeWords carries one closed piece of the agent's working text or answer, in the Block's own kind.
	// A piece closes when the agent finished writing it: a centre that showed fragments of a half-written
	// sentence would be showing the agent's drafts as its answers.
	NoticeWords NoticeKind = "words"

	// NoticeThoughtGrows carries the accumulated raw text of a thinking block that is still being written.
	// The growth is a fact this side can see and nowhere else: the block itself closes once, at its end
	// marker, and NoticeWords carries only what has closed. A centre that waited for the close would show a
	// reader nothing for the whole of a long thought (the reader's request of 2026-12-08), so the growth
	// travels as it arrives - raw, because the pace and the showing are the centre's and the interface's
	// decisions, not this side's.
	NoticeThoughtGrows NoticeKind = "thought_grows"

	// NoticeToolBegins carries one tool call the agent started.
	NoticeToolBegins NoticeKind = "tool_begins"

	// NoticeToolEnds carries one tool call the agent finished, its result paired onto it. The pairing is
	// this side's: a tool call's identity belongs to whichever agent spoke it, and a centre that paired
	// by tool name would attach one call's result to another call of the same tool.
	NoticeToolEnds NoticeKind = "tool_ends"

	// NoticeReport carries one thing the agent said about what it is doing, which is neither its working
	// text nor its answer: a context it is narrowing, a retry it scheduled, an attempt that failed.
	NoticeReport NoticeKind = "report"

	// NoticeShown carries content the agent's own side asked its reader to be shown without waiting for an
	// answer. Whether the reader is shown it, and on what, is the centre's and the interface's decision.
	NoticeShown NoticeKind = "shown"

	// NoticeUncarryable names something the agent's own side asked for that this interface cannot carry at
	// all — a window title, a widget, an editor buffer. The centre states the refusal rather than staying
	// silent about a thing it decided not to do; `asked_for` names what was asked, in the words of whoever
	// asked it, and nothing here pretends those words mean something to another agent.
	NoticeUncarryable NoticeKind = "uncarryable"

	// NoticeEnds carries how the turn reached its end, with the words the agent left behind.
	NoticeEnds NoticeKind = "ends"

	// NoticeSettled says the agent will continue this turn no further. It is not the end of the run the
	// centre reports: an ending owed an ask is still owed it when the agent settles, and closing the run
	// on a settle is what handed a reader their outcome line six seconds before the agent wrote the
	// answer the ask produced (measured 2026-11-03 22:31:55 and 22:32:01).
	NoticeSettled NoticeKind = "settled"

	// NoticeExited says the live agent is gone: the process this side was reading stopped. What a centre
	// owes a run that never reported its end is the centre's, and this notice says only that it never will.
	NoticeExited NoticeKind = "exited"

	// NoticeEndingStated says the agent side wrote into the record it keeps what its own run reached. It is
	// the one notice that carries a fact about how a run ended which is known on the agent's side of the
	// pipe and nowhere else: the words the run ended with, and whether the session had asked to be restarted,
	// are measurements made while the run is still standing, and a bridge that finds the process gone much
	// later cannot recover either of them. What the centre does with a stated ending - and what it does when
	// none was ever stated - is the centre's, and row 3.1 of run-ending-policy-belongs-to-the-extension
	// moves that decision.
	NoticeEndingStated NoticeKind = "ending_stated"

	// NoticeFileSend says the agent side asked, in its own session record, for one file to be delivered
	// to the reader's chat. The ask carries the file's path and the caption it named, and nothing else:
	// whether the file stands, whether it fits the transport and whether it may leave the chat's project
	// are measured at the delivery, where those facts live (spec: agent-file-delivery).
	NoticeFileSend NoticeKind = "file_send"
)

// Notice is one thing a live agent said about its work, translated out of the agent's own event shapes.
//
// Which fields mean something depends on Kind: the content kinds carry Block (working text, a report,
// a tool call, a show request), NoticeEnds carries Ending, NoticeUncarryable carries AskedFor, and the
// rest carry nothing. A notice never carries the agent's own event name: a centre that switched on it
// would be reading an implementation's vocabulary through a port built to keep it out.
type Notice struct {
	Kind NoticeKind
	// Block is the content, for the kinds that carry content. The adapter has already read the agent's
	// shapes into this package's block vocabulary: which tool, what it was asked with, what came back.
	Block *contract.Block
	// Ending is how the turn ended, for NoticeEnds.
	Ending *Ending
	// AskedFor names what the agent's side asked for, for NoticeUncarryable, in that side's words. It is
	// carried so the refusal can be stated about a real request rather than about nothing at all.
	AskedFor string
	// Statement is what the agent side wrote about its own run, for NoticeEndingStated. It carries values
	// and no sentence, the way a report notice does: an interface that had to read prose out of it would be
	// inheriting the agent side's wording, which the port exists to keep out.
	Statement *RunEndingStatement
	// FileAsk is the ask the agent side wrote for NoticeFileSend: which file, under which caption. The
	// concept is declared once, in the shared vocabulary (contract.FileSendAsk): it is carried as values
	// the delivery re-checks, never as a claim that the file arrived.
	FileAsk *contract.FileSendAsk
}

// RunEndingStatement is the agent side's own record of how one of its runs ended, carried across the port
// as values. The extension in the agent's session writes it (the entry named by pi.RunEndingEntryType) on
// the boundary that closes a run, and it is the only account of an ending that exists when the process that
// made the ending is already gone.
//
// It is not the twin of Ending: Ending is what this side reads off the stream while the turn is still in
// flight, and this is what the agent side chose to persist about the same run. Where the two disagree, the
// centre decides which one it is answering with (spec: live-run-boundary), and a disagreement is a fact
// worth the journal.
type RunEndingStatement struct {
	// Stated says a statement was actually read - from the live event or from a record. It is what tells "a
	// record is held here and it says nothing about how the run ended" apart from "a record holds this
	// statement", and the difference is what the honest name for an undeclared ending rests on.
	Stated bool

	// Kind is the ending the agent side named, spelled with the names internal/contract owns and empty for
	// a run that wrote its answer. It is empty in one other case as well: the agent side named an ending
	// this binary has never heard of, which is a version skew and is carried in StatedKind instead.
	Kind string

	// StatedKind keeps the words the agent side used, exactly as it wrote them, so a skew can be read for
	// what it is rather than guessed at from an empty Kind.
	StatedKind string

	// WroteAnswer says the run left words behind - the measurement made on what it ended with, not on what
	// it wrote along the way.
	WroteAnswer bool

	// StopReason is the agent's own word for why its run stopped, carried for the journal.
	StopReason string

	// AnswerRunes counts the answer words the run ended with, after the call markup and the harness's own
	// stop marker were taken out. It is a number and not the words themselves: what crosses the port here is
	// a fact about the ending, not the answer, which has its own way to the reader.
	AnswerRunes int

	// RestartAsked says the agent's session had asked to be restarted and had not been acted on when the run
	// closed. It is carried because that ask outlives the host it was made in (git 7b28cb6), so an ending
	// that follows it is a different fact from an unexplained death.
	RestartAsked bool

	// AtMs is the agent side's own stamp on the statement, in Unix milliseconds, and is what a stale
	// statement is recognised by (row 3.4 of run-ending-policy-belongs-to-the-extension).
	AtMs int64
}

// Ending is what one live turn of an agent reached: the words it wrote as its answer, the failure it
// reported if it reported one, and the words it stopped on.
//
// It is the live twin of TurnEnding, which is the same question asked of a record the agent keeps. They
// are two types because the answers come from two places and one of them cannot be recovered after the
// process is gone: a live turn still holds the text it streamed, and a record holds only what the agent
// chose to persist (docs/message-types.md: a pending assistant message is not written at all).
type Ending struct {
	// Reached names what the turn reached, in the ending names internal/contract owns — the two a reader
	// is left without a report for are contract.RunEndingWithoutAnswerWords and
	// contract.RunEndingCallNotExecuted. Empty says the turn did not reach an ending this side can name,
	// which is what a process that died mid-turn leaves behind.
	Reached string

	// Stop is the agent's own word for why the turn stopped. It is carried for the journal and for a
	// reader's question about the ending; a layer that must act on an end reads Reached, never this.
	Stop string

	// Answer is the words the agent wrote as its answer, empty when it wrote none.
	Answer string

	// Failure is the failure the agent reported, empty when it reported none. A failure ends a run as an
	// error rather than as an answer, which is why it travels apart from Answer rather than inside it.
	Failure string

	// StoppedOn is the words the turn ended with, which is not the same as the words it wrote along the
	// way: a long run's earlier prose is what hid two live endings from both the ask and the cause an
	// interface reads (openspec/changes/the-call-as-text-ending-is-named-and-asked, D1).
	StoppedOn string

	// Thinking is the reasoning the turn left, for the runs whose working text never arrived piece by
	// piece. A centre that recovers it for a run which already streamed it would show the same reasoning
	// twice.
	Thinking string

	// WroteAnswerWords says whether any of what the turn wrote is words a reader can read as its answer.
	// It is carried apart from Answer because the two are asked about for different decisions, and a
	// centre cannot ask the second one on its own: the words it may deliver are Answer as it stands, and
	// what counts as an answer rather than as the shape of a request no harness ran is a fact about the
	// agent that wrote it (row 12.13 measures the two apart — a run whose text was only such a request
	// must not spend the budget for being asked, and must not be reported as having answered).
	WroteAnswerWords bool
}

// PromptPurpose is why a text is being put in front of the agent.
//
// It is a purpose and not a command name because pi itself says the reason a text is sent is a
// different command each time (docs/rpc-commands.md: prompt, steer, follow_up, clear_queue) — so the
// reason belongs to the centre, which knows why it is sending, and the command belongs to the adapter,
// which knows what its agent calls it. A centre that named the command would be naming pi.
type PromptPurpose string

const (
	// PurposeReader is the reader's own words: they start a turn of their own.
	PurposeReader PromptPurpose = "reader"

	// PurposeJoinsRun is the reader's own words again, this time joining the turn already going rather
	// than waiting behind it. The distinction is the centre's — it is the one holding the run — and the
	// agent's own word for the door is not spoken here.
	PurposeJoinsRun PromptPurpose = "joins_the_run"

	// PurposeAskToEnding asks the agent for the answer its turn finished without writing. The words of
	// the ask are the adapter's, because it is the agent being spoken to, and they are composed from the
	// Ending the adapter itself reported.
	PurposeAskToEnding PromptPurpose = "ask_for_the_missing_answer"

	// PurposeTellCutRun tells the agent that the turn its reader was watching was ended on the far side:
	// restarted, cut, given up on. It is told because this agent does not keep the cut turn where a
	// reopened session could read it (docs/message-types.md), so nothing inside the session can say it.
	PurposeTellCutRun PromptPurpose = "tell_about_the_cut_turn"

	// PurposeStartNextSession hands a freshly raised process the command the session that just ended wrote for
	// it. The words are the ordered run own, carried whole from its record; the frame this agent side puts them
	// in names the session that ordered the act, and the tag at its start is what tells the extension on the
	// other side whose hand opened the run (rows 4.2 and 4.3 of bridge-doors-and-session-handoff).
	PurposeStartNextSession PromptPurpose = "start_the_next_session"

	// PurposeTellReboot tells a process woken for a conversation whose run this bridge's restart cut that
	// it woke in a new bridge. It is the same fact as the cut-run notice, told at the moment the process
	// comes up rather than at the reader's next message, and it carries the ask for a missing answer when
	// this centre's reading of the agent's own record says the cut turn left its reader without a report.
	PurposeTellReboot PromptPurpose = "tell_about_the_reboot"

	// PurposeSelfWake wakes a process this bridge ended itself, at the reader's accepted tap, and tells it
	// what moved and what did not. The ask in the marker is the reader's own wording, so it travels as the
	// reason and the sentence the agent reads is the one this agent's side says a self-ending calls for.
	PurposeSelfWake PromptPurpose = "wake_after_the_bridge_ended_itself"
)

// PromptRefusal is why a text did not reach the agent, in the names the centre acts on. The set is
// closed and each value is a fact about the harness, never a sentence: the interface words a refusal,
// and only after the centre has decided what its reader is owed.
type PromptRefusal string

const (
	// RefusalNone says the text reached the agent. It is the zero value on purpose: a refusal nobody named
	// is not a refusal.
	RefusalNone PromptRefusal = ""

	// RefusalHarnessGone is the harness's process gone while the request waited: it will answer nothing
	// more, which is what makes it one of the three facts that let the centre replace it.
	RefusalHarnessGone PromptRefusal = "harness_gone"

	// RefusalHarnessStopped is the harness stopped from this side, which likewise answers nothing more.
	RefusalHarnessStopped PromptRefusal = "harness_stopped"

	// RefusalGaveUpWaiting is the long wait reaching the backstop the adapter wrote down — again nothing
	// more to be got from this harness, and the reason the number that bound the wait is the adapter's
	// rather than a pause anyone can fall into.
	RefusalGaveUpWaiting PromptRefusal = "gave_up_waiting"

	// RefusalHarnessSilent is a read that gave up at its own short bound: the harness is there and said
	// nothing. It is kept apart from the three above because a quick read that timed out says nothing
	// about a long send still inside the agent's work.
	RefusalHarnessSilent PromptRefusal = "harness_silent"

	// RefusalAgentRefused is the agent taking the request and answering that it would not. Its own words
	// travel in RunResult.Reason, because "the agent refused" alone is a fact a reader cannot act on.
	RefusalAgentRefused PromptRefusal = "agent_refused"

	// RefusalInsideWork is the agent still inside something it cannot be pulled out of — a context it is
	// narrowing, a retry it is working through — so this text is not going in right now, and replacing the
	// harness over it would throw away work the centre already promised to wait out.
	RefusalInsideWork PromptRefusal = "inside_the_work"
)

// CutRefusal and the error identities below.

// ErrCutUnacknowledged is the cut that went out and answered nothing inside the bound the centre stated.
// The healthy case of a cut is measured in milliseconds — 6 ms for a run parked on the agent's own
// question, 10 ms inside a tool call, 4 ms inside the code sandbox, measured on the pi this machine
// carries — so a bound that passes is not slowness: it is the agent standing in a state where its own
// kernel will not end the run, and the reader is owed that fact rather than another wait on top of it.
var ErrCutUnacknowledged = errors.New("the agent never acknowledged the cut")

// ErrHarnessStopped is a harness this side stopped.
var ErrHarnessStopped = errors.New("the harness was stopped")

// ErrHarnessGone is a harness whose process exited while a request was waiting on it.
var ErrHarnessGone = errors.New("the harness process exited while the request was waiting")

// ErrGaveUpWaiting is the long wait reaching the bound the adapter wrote down for it.
var ErrGaveUpWaiting = errors.New("the wait for the harness gave up at its bound")

// ErrReadUnanswered is a quick read that gave up at its own short bound: the harness is there and did
// not answer, which is the fact that lets a centre ask a fresh one about the same conversation.
var ErrReadUnanswered = errors.New("the harness did not answer the read")

// CutVerdict is what ending a turn reached, with the two facts that make it readable.
//
// The verdict is the centre's to interpret and this side's to report: which of the four things a stop
// turned out to be is decided by the centre from this verdict together with what it holds about the run,
// and never here.
type CutVerdict struct {
	// Acknowledged says the agent said the session is idle.
	Acknowledged bool

	// ParkedQuestions is how many questions of the agent's stood open in front of the reader when the cut
	// went out. A stopped question is a fact the reader has a right to hear: he was being asked something,
	// and the answer he never gave is not an answer he owes.
	ParkedQuestions int

	// Refusal is the agent's own answer when it answered the cut by saying no, and RefusalNone when it
	// did not refuse.
	Refusal PromptRefusal

	// Reason carries the agent's words about a refusal — content the agent produced, never wording this
	// daemon chose — so the notice can say what the agent said instead of only that it said something.
	Reason string
}

// The asks a centre makes of a live agent's work — a text put in front of it, a turn ended, a memory
// narrowed — are `RunDriver`, declared beside the other ports in ports.go, and `ParkedQuestions` below.
// They are named here because this is the file that says what a live harness is, and a reader who wants
// the method-by-method contract of a run should read the port, not a second copy of it.

// ParkedQuestions is the ability to say how many questions a live agent has parked in front of its
// reader. It is asked before a turn is ended, so that a stop can tell its reader he was being asked
// something and that his silence is not an answer.
type ParkedQuestions interface {
	// ParkedQuestions reports how many of the agent's own questions stand open for this conversation.
	ParkedQuestions(ctx context.Context, conv contract.ConversationID) int
}

// LiveSession is what a live agent says about the session it is working in, and the two changes a centre
// can ask it to make to that session: move onto another one of its own sessions, and put a name on the
// one it is in.
//
// It is the live half of SessionCatalog, and SessionCatalog embeds it rather than repeating it, because
// "which session is this conversation on" has one answer and a centre holding a record store must not be
// required to also hold a live process. The four members left outside are reads of the records the agent
// keeps, which a centre answers from the store it was handed; these three are asks of the process, which
// a centre can answer only while one is standing.
type LiveSession interface {
	// CurrentSession reports the session this conversation's live agent is working in. An agent that
	// answers no session for this conversation is reported as an error, not as a blank: a blank would read
	// as a session the centre could switch to.
	CurrentSession(ctx context.Context, conv contract.ConversationID) (SessionMeta, error)

	// SetSession moves this conversation's live agent onto the named session of its own.
	SetSession(ctx context.Context, conv contract.ConversationID, ref SessionRef) error

	// NameSession puts a name on the named session, or clears it when the name is empty. It is refused
	// when no live agent is working in that session: naming a session nothing can show a name for is worse
	// than a refusal that says why, and this centre names only the session a reader can be looking at.
	NameSession(ctx context.Context, ref SessionRef, name string) error
}
