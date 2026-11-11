package pi

import (
	"errors"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/agent"
)

// TestTheHarnessErrorIdentitiesAreTheCoresOwn names the fact Decision 19 group 3 of
// layered-module-architecture asked for: the five things a wait on one harness can reach are one
// set of identities, declared in internal/agent, and this package binds them rather than minting a
// second dialect of them.
//
// Why it matters in a sentence: the centre decides whether a harness may be replaced from these
// facts (a process gone, a harness stopped, a wait given up at its bound). While it had to match
// this package's spellings to do that, the decision was made on an implementation's vocabulary read
// through a port built to keep that vocabulary out — which is the entanglement row 14.5 removes.
// This test is what stops the two sets reappearing after the move: an identity that drifts back to
// a private `errors.New` fails here by name, not by a centre that quietly stopped replacing.
//
// The journal half is pinned too, in the same test. The bindings wrap rather than replace, so the
// line a reader of the journal finds still says "pi" about a pi. A test that asked only for the
// identity would let the sentence go, and the sentence is what the Master reads at 3 a.m.
func TestTheHarnessErrorIdentitiesAreTheCoresOwn(t *testing.T) {
	cases := []struct {
		name    string
		raised  error
		core    error
		journal string
	}{
		{"a harness stopped from this side", ErrStopped, agent.ErrHarnessStopped, "pi client stopped"},
		{"a read of a live harness that answered nothing", ErrRPCTimeout, agent.ErrReadUnanswered, "pi rpc timeout"},
		{"a harness whose process exited", ErrProcessGone, agent.ErrHarnessGone, "pi process exited while the request was waiting"},
		{"a long wait given up at its bound", ErrAwaitingCeiling, agent.ErrGaveUpWaiting, "pi long wait gave up"},
		{"a cut the agent never acknowledged", ErrCutUnacknowledged, agent.ErrCutUnacknowledged, "the agent never acknowledged the cut"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !errors.Is(tc.raised, tc.core) {
				t.Errorf("%v is not the core identity %v: the centre would be matching an implementation's own error", tc.raised, tc.core)
			}
			if got := tc.raised.Error(); !strings.Contains(got, tc.journal) {
				t.Errorf("the journal sentence changed: %q does not carry %q", got, tc.journal)
			}
		})
	}
}

// TestTheCoresErrorIdentitiesCarryNoEngineWord keeps the other half of the same move: the names the
// centre matches on are declared in internal/agent and name a harness, not a product. Nothing here
// forbids the pi adapter from saying "pi" about its own process — that is what it is — but a core
// identity spelled in one implementation's words would be read by every centre that ever exists.
func TestTheCoresErrorIdentitiesCarryNoEngineWord(t *testing.T) {
	for _, err := range []error{
		agent.ErrHarnessStopped, agent.ErrHarnessGone, agent.ErrGaveUpWaiting,
		agent.ErrReadUnanswered, agent.ErrCutUnacknowledged,
	} {
		lower := strings.ToLower(err.Error())
		for _, word := range []string{"pi ", "pi_", "\"pi", "rpc", "telegram"} {
			if strings.Contains(lower, word) {
				t.Errorf("a core error identity names an implementation: %q carries %q", err, word)
			}
		}
	}
}
