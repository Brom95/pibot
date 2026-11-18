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
	if !strings.Contains(ask, "searchTools") {
		t.Errorf("the ask for an inner name outside what a script declares does not name the readings that answer what a script can call. It reads: %s", ask)
	}
}
