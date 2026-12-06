package contract

import "testing"

// TestTheKnownEndingNamesAreExactlyTheNamesThisMachineOwns is the contract half of row 3.3 of
// run-ending-policy-belongs-to-the-extension, landed a few rows early because row 2.1 already needs the
// answer: the adapter that reads the agent side's statement must be able to tell a name this machine owns
// from a name it has never heard, and it must not decide that by keeping its own private list. It is red
// first because the answer does not exist yet - `RunEndingIsKnown` is not a name in this package - which is
// the shape a missing contract helper takes in a compiled language. Measured 2026-11-18.
func TestTheKnownEndingNamesAreExactlyTheNamesThisMachineOwns(t *testing.T) {
	for _, name := range []string{
		RunEndingWithoutAnswerWords,
		RunEndingCallNotExecuted,
		RunEndingAborted,
		RunEndingUndeclaredDeath,
	} {
		if !RunEndingIsKnown(name) {
			t.Errorf("%q is one of this machine's ending names and the known set says it is not", name)
		}
	}

	// An empty name is not a name at all: a run that wrote its answer states no ending, and the empty Kind is
	// how that travels. The undeclared-death name is a name this machine owns and says so, which is the point
	// of the fourth constant.
	for _, notKnown := range []string{"", "without answer words", "run ended", "stop", "UNDECLARED", "Run_Aborted"} {
		if RunEndingIsKnown(notKnown) {
			t.Errorf("%q is not one of this machine's ending names and the known set says it is", notKnown)
		}
	}
}
