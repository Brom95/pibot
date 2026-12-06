package pi

import (
	"strings"
	"testing"
)

// The ask for a name the harness itself carries has to say which mode the run works in, because on this
// machine a run takes those calls inside a codemode script. Measured on 2026-11-18 in the record
// 2026-11-18T06-47-07-682Z_01a1ed68: four endings of this kind in one session, two of them among the last
// 60 calls, and every one of them re-wrote the same bare name after the ask said only that no tool of that
// name is declared.
func TestUnexecutedCallAskNamesTheMode(t *testing.T) {
	ask := ClosingAskForUnexecutedCallNamed("read")
	if !strings.Contains(ask, "codemode") {
		t.Fatalf("the ask for a bare read claims no mode, so the agent has nothing to stop it writing the name again: %q", ask)
	}
	if !strings.Contains(ask, "tools.read") {
		t.Fatalf("the ask for a bare read gives no codemode script form: %q", ask)
	}
}

// The word for the mode may stand only where a name of the harness owns it. Requirement 101 of
// telegram-bridge forbids the bridge naming a tool it did not read out of the text, and the archived case
// of 2026-11-08 measured seventeen messages of a re-issued code in one session: a made-up name has to be
// answered by the name, not by a mode the bridge never measured.
func TestUnexecutedCallModeNotClaimedForAnInventedName(t *testing.T) {
	ask := ClosingAskForUnexecutedCallNamed("code")
	if !strings.Contains(ask, "'code'") {
		t.Fatalf("the ask lost the name it read out of the text: %q", ask)
	}
	if strings.Contains(ask, "codemode") {
		t.Fatalf("the ask claimed a mode for a name the harness does not own: %q", ask)
	}
	if bare := ClosingAskForUnexecutedCallNamed("read"); !strings.Contains(bare, "codemode only") || !strings.Contains(bare, "tools.read(") {
		t.Fatalf("the same ask for a name of the harness lost the mode or the script form: %q", bare)
	}
}
