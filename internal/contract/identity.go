package contract

import (
	"context"
	"strconv"
)

// ConversationID is the identity of a chat the system serves.
//
// It is a decimal string, and the decimal-ness is the point: today every chat is
// named by a number that Telegram chose, but a conversation identity must not be a
// number one transport invented. A layer that needs a number -- the Telegram adapter
// calling the Bot API, the storage layer writing the keys of pibot-state.json and
// pibot-runs.json -- converts at its own boundary with ConversationIDFromInt64 and
// Int64. Those conversions preserve the decimal text, so the documents that already
// exist on disk stay byte-identical (research.md §1b pins them).
type ConversationID string

// ConversationIDFromInt64 writes the decimal form of a numeric identity. It exists for
// the boundary between a layer that counts in numbers and the shared vocabulary, not
// as a way to smuggle a transport number inward: call it in the adapter that owns the
// number.
func ConversationIDFromInt64(id int64) ConversationID {
	return ConversationID(strconv.FormatInt(id, 10))
}

// Int64 reads the identity back as a number, reporting whether the text is a decimal
// number at all. An identity that is not decimal is not "0", it is a caller's bug, so
// the second value is mandatory at the call site.
func (id ConversationID) Int64() (int64, bool) {
	n, err := strconv.ParseInt(string(id), 10, 64)
	if err != nil {
		return 0, false
	}
	return n, true
}

// String lets a ConversationID be used wherever text is needed, without hiding the
// fact that it is a name.
func (id ConversationID) String() string { return string(id) }

// RunRef is the centre's identity for one run of one conversation: the thing an
// interface keeps a draft for, the thing a ledger records as unfinished, and the thing
// an error report is about.
//
// It is issued by the centre. The interface's own handle for the message it streams a
// run into is its business (internal/ui's DraftRef), and the agent process's handle
// for the same work is its business. Neither crosses the centre.
type RunRef string

// TraceID correlates one piece of work with the input that caused it, so a delivery
// can be traced back to the update that asked for it. It is carried as text because
// the value today is an update identity rendered as decimal text, and the layer that
// produced the number keeps that knowledge to itself.
type TraceID string

type traceIDKey struct{}

// WithTraceID attaches a trace identity to a context. It replaces the per-package
// trace helpers each layer had, so a trace survives a call across layers instead of
// being re-invented on each side.
func WithTraceID(ctx context.Context, id TraceID) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, traceIDKey{}, id)
}

// TraceIDFrom reads the trace identity from a context, reporting the empty TraceID
// when nothing was attached. An untraced call is normal (a restart-driven resume, a
// menu action); it is only a gap when the caller expected to be able to trace a
// delivery back to an update.
func TraceIDFrom(ctx context.Context) TraceID {
	if ctx == nil {
		return ""
	}
	if id, ok := ctx.Value(traceIDKey{}).(TraceID); ok {
		return id
	}
	return ""
}

// Provenance records where the input to a run came from. The distinction it carries is
// behavioural, not transport-specific: an input an operator typed as a command is
// treated differently from an input that merely arrived through an interface.
//
// How provenance is shown to a user -- the "[telegram]" tag on a streamed prompt, or no
// tag at all for a command -- is decided by the interface that received the input. The
// values here name the roles, not the channels, so no transport word enters the shared
// vocabulary.
type Provenance string

const (
	// ProvenanceUnknown is input whose origin was not recorded.
	ProvenanceUnknown Provenance = ""
	// ProvenanceCommand is input given as a command by an operator.
	ProvenanceCommand Provenance = "command"
	// ProvenanceInterface is input that arrived through an interface rather than as a
	// command. Which interface is that interface's own knowledge.
	ProvenanceInterface Provenance = "interface"
)

// MediaRef is an opaque reference to media attached to an input or an output. The
// centre carries it without opening it: uploading, downloading and re-attaching a
// media item are the owning layer's work, and the reference is only meaningful to the
// layer that issued it.
type MediaRef string

// DeliveryRef is an opaque reference to one delivered message.
//
// It exists for the guarantee that a run cut short is not re-sent and a partial answer
// is not delivered twice: the centre has to be able to say "this delivery already
// happened" without knowing what a transport message id looks like, and the interface
// has to be able to say it without explaining the number to the centre. Today the
// ledger stores a transport message id directly (research.md §3 names the leak); a
// DeliveryRef is what replaces it.
type DeliveryRef string

// StopCause is an opaque reason why a run ended.
//
// The words that fill it belong to whoever observed the ending: an agent's own words
// for "it finished" or "the user stopped it", an interface's word for "I asked it to
// stop". The centre relays the cause and never interprets it -- today the bridge reads
// agent stop words (research.md §3, classifyRunStop) to decide whether a run finished
// or was interrupted, which is the leak this type exists to close. The values are not
// enumerated here on purpose: the set each side uses is that side's vocabulary, and a
// later leg names them in the layer that owns them (internal/agent's StopReason and
// RunResult).
type StopCause string
