package pi

import (
	"strings"
	"testing"
)

// Row 1.1 and 2.1 of nested-call-names-are-answered-with-a-real-form. Measured 2026-11-18 in this project's own
// session file: one run wrote three calls as text naming tools__read (text blocks of 161, 240 and 233 characters,
// each carrying nothing but the call), and the ask the bridge sent back named the form tools._read - a call the
// harness does not have - because the nested-name reading strips exactly one underscore and keeps the second.
// The agent then wrote the same call again, and each repetition cost the reader an answer.

func TestNestedCallNameBothUnderscoreShapes(t *testing.T) {
	for _, tc := range []struct{ name, want, forbidden string }{
		{"tools__read", "tools.read(", "tools._read"},
		{"tools_write", "tools.write(", ""},
	} {
		ask := ClosingAskForUnexecutedCallNamed(tc.name)
		if !strings.Contains(ask, tc.want) {
			t.Errorf("the ask for %q does not offer the form %q. It reads: %s", tc.name, tc.want, ask)
		}
		if tc.forbidden != "" && strings.Contains(ask, tc.forbidden) {
			t.Errorf("the ask for %q names a form the harness cannot take, %q. It reads: %s", tc.name, tc.forbidden, ask)
		}
	}
}

func TestClosingAskForUndeclaredNestedNameOffersNoForm(t *testing.T) {
	ask := ClosingAskForUnexecutedCallNamed("tools_doctor")
	if strings.Contains(ask, "tools.doctor(") {
		t.Errorf("the ask offers a call form for a name nothing declares: %s", ask)
	}
	// Row 1.1 of the-bridge-names-nothing-about-finding-a-tool, on the reader's word of 2026-12-02 that pibot
	// must know nothing about what is not part of pibot and the extension belonging to it. The ask used to name the
	// readings that answer what a script can call - searchTools, describeTool, ALL_TOOLS - none of which this
	// repository ships or owns. It states the fact the bridge does know and stops there.
	for _, foreign := range []string{"searchTools", "describeTool", "ALL_TOOLS", "find_tool"} {
		if strings.Contains(ask, foreign) {
			t.Errorf("the ask names %q, a reading or finding call of another program this bridge does not own. It reads: %s", foreign, ask)
		}
	}
	if !strings.Contains(ask, "this bridge knows no script that declares one of that inner name") {
		t.Errorf("the ask stops stating the one fact the bridge knows about the name: %s", ask)
	}
}
