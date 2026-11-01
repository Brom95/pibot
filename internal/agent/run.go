package agent

import (
	"context"
	"time"

	"github.com/brom/pibot/internal/contract"
)

// Prompt is one request to work: what the user said, what came with it, and the trace
// the whole chain is identified by. Media are references, never bytes: the adapter is
// the only layer that turns a reference into something an agent can consume, and the
// centre never holds payload content.
type Prompt struct {
	Text  string
	Media []contract.MediaRef
	Trace contract.TraceID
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
