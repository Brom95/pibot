package agent

import (
	"context"
	"time"

	"github.com/brom/pibot/internal/contract"
)

// Prompt is one request to work: what the reader said, what came with it, why it is being said now, and
// the trace the whole chain is identified by.
//
// The bytes of a reader's own image travel here as a value rather than as a reference, which narrows
// design.md D5's "media are references, never bytes" for the one case that cannot wait for a file: pi
// takes an image inline (docs/rpc-commands.md), and the interface already held these bytes today and
// handed them to the agent side as that agent's own type. What the rule keeps doing is what it was for:
// no layer other than the two ends reads the bytes, and the centre only carries them.
type Prompt struct {
	// Text is the words going in front of the agent. For the purposes whose words the agent side owns —
	// the ask for a missing answer, the notice about a cut turn — the centre may leave it empty and this
	// side composes them, because it is the agent being spoken to.
	Text string

	// Images are the reader's own pictures, as the bytes the interface read from him.
	Images []Image

	// Files are the local paths of the documents the reader attached, which the agent reads as text
	// beside his words. The interface saved them there; this side only says where.
	Files []string

	// Purpose is why this text is going in. It is the centre's reason, never a command name: pi says the
	// reason a text is sent is a different command each time (docs/rpc-commands.md), and which one is
	// this side's knowledge.
	Purpose PromptPurpose

	// Patience is how long this send may wait on the agent's own work before the answer becomes "the
	// harness has not answered". The number is the centre's decision; what waiting costs is this side's.
	Patience time.Duration

	// Ending is the ending the ask is about, for the purposes that ask about one: the words of the ask are
	// composed from what the turn reached, and the centre carries back the Ending it was given rather than
	// measuring the ending again from the text its draft happens to hold.
	Ending *Ending

	// Reason is why this text is going in, in the centre's own words: the sentence an agent is shown about
	// its cut turn or its new bridge names the reason beside the standing words, and the reason is a fact
	// about the bridge, not about an agent. Empty means the centre named none, and the standing sentence
	// is what the agent reads.
	Reason string

	// CarryCutRunNotice asks for the notice about a cut turn to travel in front of this text rather than
	// behind it, so the agent reads the cut before it reads the reader's words. The answer says whether it
	// travelled: RunResult.CutRunNoticeCarried.
	CarryCutRunNotice bool

	// Trace correlates the request with the input that caused it.
	Trace contract.TraceID
}

// Image is one picture a reader sent: the bytes the interface read, and what kind they are. The agent
// side decides what its agent wants them encoded as; no other layer encodes them.
type Image struct {
	Bytes    []byte
	MimeType string
}

// PromptDisposition is what the agent answered about the prompt itself. It is not a
// claim about the work: an accepted prompt can still fail later, and that failure
// arrives as a RunOutcome, not as a different disposition here.
//
// The adapter maps whatever its protocol calls this onto these three values; the
// centre never sees a protocol spelling.
type PromptDisposition string

const (
	// DispositionStarted means the prompt began a run.
	DispositionStarted PromptDisposition = "started"

	// DispositionQueued means the prompt was accepted while another run is in flight,
	// to be worked on after it.
	DispositionQueued PromptDisposition = "queued"

	// DispositionConsumed means something already handling input took the prompt and
	// no run of ours was started for it.
	DispositionConsumed PromptDisposition = "consumed"

	// DispositionUnknown means the adapter could not say. It is treated as accepted
	// but unconfirmed, never as refused.
	DispositionUnknown PromptDisposition = "unknown"
)

// RunResult is the adapter's immediate answer to a Prompt. It says how the prompt was
// taken, not what came of it.
type RunResult struct {
	Disposition PromptDisposition
	Trace       contract.TraceID

	// Refusal is why the text did not reach the agent, in the names the centre acts on, and RefusalNone
	// when it reached it. It is a value and not an error because the three facts that let a centre replace
	// a harness are ordinary answers about one, not failures of the call itself.
	Refusal PromptRefusal

	// Reason carries the agent's own words about a refusal it gave — content the agent produced, never
	// wording this daemon chose — so a reader can be told what the agent said rather than only that it
	// said something.
	Reason string

	// CutRunNoticeCarried reports, for a request that asked for the notice about a cut turn to travel in
	// front of its text, whether it did. Gluing a notice in front of words an agent must read as a command
	// would make them not a command, so such a text travels without the notice and the answer says so —
	// which is how the centre knows to put the notice back on what that conversation is owed, the one
	// notice per cut run rather than one per message.
	CutRunNoticeCarried bool
}

// RunOutcome is the settled end of one run: the agent's own account of why it stopped,
// whether that account is an interruption, what it finally said, what it cost, and when
// the run closed.
//
// The cause of an end that only the outer layers saw - a restart, a drain, a buffer
// limit - is not here. That is contract.StopCause, carried on the run record the centre
// keeps, because an agent cannot report a cause it did not experience.
type RunOutcome struct {
	Conversation contract.ConversationID
	Trace        contract.TraceID

	// Reason is the agent's own explanation, in the agent's own words. Only the
	// adapter knows what its agent is capable of saying, so the adapter supplies this.
	Reason StopReason

	// Aborted reports the one thing every layer needs regardless of wording: the run
	// ended because the work was cut short, not because it finished.
	Aborted bool

	// Text is the answer the agent produced, empty when it produced none.
	Text string

	// Usage is what the run cost.
	Usage Usage

	// SettledAt is when the agent said it would not continue on its own.
	SettledAt time.Time
}

// StopReason is the agent's own account of why a run stopped. The set of spellings
// belongs to the adapter, because only it knows what its agent can report; this
// package names the type and no value, so no protocol wording enters here.
//
// A reason is descriptive. Layers that must act on an end read RunOutcome.Aborted or
// the run record's contract.StopCause, never a reason string.
type StopReason string

// Reporter is the one door the centre gives an adapter to push what it learns while a
// run is in flight. The adapter never calls into the presentation layer and never
// registers a handler: it reports to the centre, and the centre decides what the
// interface layer is told.
//
// The events an adapter pushes are the shared ones from internal/contract. What an
// adapter observes in its own protocol stays inside the adapter: a protocol's event
// names are not a door's payload.
type Reporter interface {
	// Report delivers one event the adapter observed about one conversation. It does
	// not block the reporter: a centre that cannot keep up drops the event and
	// counts it rather than stalling the agent.
	Report(ctx context.Context, conv contract.ConversationID, ev contract.Event) error
}
