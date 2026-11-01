package agent

import (
	"time"

	"github.com/brom/pibot/internal/contract"
)

// SessionRef is the identity one conversation of the agent's own session log answers
// to. It belongs to the agent layer because only an agent names its own sessions; the
// centre carries it and never opens it, and the interface layer never sees it at all -
// what the interface layer carries is an opaque key the centre hands it, which the
// centre maps back to a SessionRef when a choice comes back.
//
// Only the adapter that issued a SessionRef may interpret its text. A SessionRef that
// arrived from a different adapter is a bug to report, not a value to try.
type SessionRef string

// SessionMeta is what the adapter reports about one of the agent's own sessions. It
// is a description, not a handle: a centre may display it and match it, but the only
// way to act on a session is through SessionCatalog with the SessionRef it carries.
//
// The fields mirror what an agent can actually tell about a session today: where the
// record lives, which agent-side identity it has, whether it is the current one, the
// first thing said in it, when it last moved, how many turns it holds and how many
// are still waiting.
type SessionMeta struct {
	// Ref is the agent-side identity of this session.
	Ref SessionRef

	// Name is the agent's own title for the session, empty when it has none. An
	// empty Name means "no name", and clearing a name is a change the agent records,
	// not the absence of one.
	Name string

	// Dir is the working directory this session belongs to.
	Dir string

	// Current reports whether this is the session the conversation is on now.
	Current bool

	// FirstPrompt is the first thing a user said in this session, used to label a
	// session the reader has no name for.
	FirstPrompt string

	// LastActiveAt is when this session last moved.
	LastActiveAt time.Time

	// Turns counts the conversation turns the session holds.
	Turns int

	// Waiting counts the turns the agent has accepted but not yet worked on.
	Waiting int
}

// ProjectMeta is one directory the agent knows as a project. Only the directory is
// carried: how a project is labelled for a reader is the interface layer's wording, and
// how many sessions live there is something only a session listing answers, so neither
// belongs in what the centre asks for.
type ProjectMeta struct {
	Dir string
}

// QAExchange is one question the user asked and the answer the agent gave in a
// recorded session. The adapter supplies the pair as two values; how a past exchange
// is laid out for a reader is the interface layer's decision, which is why this is
// not a string built by the adapter.
type QAExchange struct {
	Question string
	Answer   string
}

// ResumeRequest is what the centre hands the adapter when a conversation has to be
// returned to a recorded session because the agent process is gone: the conversation,
// the session to reopen, the directory to run it in, and the identity of the last
// message the interface layer delivered.
//
// The last delivery is carried because the notice the agent is told has to name the
// boundary the interruption fell across, and only the interface layer knows it. The
// words of that notice belong to the adapter that speaks to the agent; the value that
// makes it accurate belongs to the interface layer, and the centre only moves it.
type ResumeRequest struct {
	Conversation contract.ConversationID
	Session      SessionRef
	Dir          string
	LastDelivery contract.DeliveryRef
}
