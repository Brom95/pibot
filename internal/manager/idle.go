package manager

import "time"

// DefaultIdleWindow is how long a session the reader is not using stays attached
// to its agent before the centre lets go of it. It is the number that was
// spelled DefaultIdleTimeout in the transitional harness, and it is the centre's
// number now: the adapter applies it, and the adapter no longer decides it.
const DefaultIdleWindow = 10 * time.Minute

// IdlePolicy is the centre's rule about an unused session: how long the wait is,
// and when the wait has ended.
//
// It is a rule and not a clock. The transitional harness still starts the timer,
// still holds the session, and still stops the agent client when the window
// closes — what moved here is the two decisions those steps were making on their
// own: what the window is, and whether a given span of disuse has passed it. A
// policy that only stored a duration would be a constant with a method on it, so
// the decision is in the type: Expired is the question the centre answers, and it
// is answerable without a session, a client or a timer.
type IdlePolicy struct {
	window time.Duration
}

// NewIdlePolicy builds the rule. A window that is zero or negative selects the
// default, which is the same rule the transitional harness applied before this
// policy existed: an unset wait is not an immediate one.
func NewIdlePolicy(window time.Duration) IdlePolicy {
	if window <= 0 {
		window = DefaultIdleWindow
	}
	return IdlePolicy{window: window}
}

// Window is the span of disuse the centre tolerates before it lets go of a session.
func (p IdlePolicy) Window() time.Duration { return p.window }

// Expired reports whether a session that has been unused for this long has passed
// the window. Exactly the window counts as passed: the wait is a limit, not a
// suggestion, and a rule that fires only strictly after its own number is a rule
// that never fires on the number a reader can see.
func (p IdlePolicy) Expired(disused time.Duration) bool { return disused >= p.window }
