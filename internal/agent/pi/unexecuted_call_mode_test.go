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
