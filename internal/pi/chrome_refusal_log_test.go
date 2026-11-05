package pi

import (
	"bytes"
	"log"
	"strings"
	"testing"
)

// TestATerminalChromeRefusalIsNamedOnceAndNotOncePerRequest is the regression test for the journal flood
// measured on this daemon on 2026-11-04. Row 4.11 decided that a widget, a window title and an editor
// buffer stay unshown over RPC and that the daemon says so in its own log instead of quietly dropping the
// decision. That decision was right; the way it is stated is not: it was stated once per request, and a
// loaded pi package asks for a widget about three times a second whether or not a run is in flight
// (measured: 27 784 refusal lines since midnight on 2026-11-04, 68 149 on 2026-11-03, 303 in the last
// minute before this test existed, with the user journal sitting at 3.8G). A refusal that is stated once
// per request stops being a decision the daemon named and becomes the noise that hides everything else in
// the journal - which is what the Master reads these lines for.
//
// The rule this test pins: the refusal is named the first time this session meets a method, and after
// that it is counted and named on a bounded cadence with the count it accumulated. Silence is not the fix
// - 4.11 forbids it - and a per-request line is not a statement about a flood either.
func TestATerminalChromeRefusalIsNamedOnceAndNotOncePerRequest(t *testing.T) {
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(prev)

	s := &Session{ConvID: convOf(4242)}
	for i := 0; i < 250; i++ {
		s.handleShowOnlyEvent(map[string]any{"method": "setWidget", "id": "goal-x", "lines": []string{"a"}})
	}
	for i := 0; i < 150; i++ {
		s.handleShowOnlyEvent(map[string]any{"method": "setTitle", "title": "pibot"})
	}

	written := buf.String()
	lines := 0
	for _, line := range strings.Split(written, "\n") {
		if strings.Contains(line, "terminal chrome") {
			lines++
		}
	}
	if lines > 8 {
		t.Fatalf("400 chrome requests produced %d refusal lines: once per request is a flood, not a decision named once\n%s", lines, written[:min(len(written), 400)])
	}
	if lines == 0 {
		t.Fatalf("no refusal was named at all: row 4.11 forbids a silent refusal of terminal chrome")
	}
	if !strings.Contains(written, "setWidget") || !strings.Contains(written, "setTitle") {
		t.Fatalf("a refused method went unnamed in %q", written)
	}
	// The counts named are the ones the cadence reaches: 1, 100, 200 for the first method and 1, 100 for
	// the second. The rule is a bounded cadence with the total reached, not a claim about the exact last
	// request.
	if !strings.Contains(written, "refusals=100") || !strings.Contains(written, "refusals=200") {
		t.Fatalf("the refusal does not carry the count it accumulated, so a reader cannot see the flood it is refusing:\n%s", written)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
