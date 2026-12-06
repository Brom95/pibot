package pi

// Row 1.2 of reader-text-joins-the-run-at-the-nearest-boundary needs the boundary where a queued reader
// text is read. docs/json.md of the installed release names two different events: agent_start ("A
// low-level agent run started") and turn_start ("One assistant turn started"). Only the second is the
// boundary the reader's text waits for, and the two notices must not be collapsed: over 7 days of
// pibot.service the adapter saw 340 run openings against 15 614 tool calls, so a turn opens many times
// inside one run.

import (
	"testing"

	"github.com/brom/pibot/internal/agent"
)

func TestATurnOpeningSaysOneTurnOfTheRunOpenedAndNothingElse(t *testing.T) {
	reader := NewRunReader()
	// The run opens first, as pi says it does, and that notice belongs to the run.
	if got := reader.Read(map[string]any{"type": "agent_start"}); len(got) != 1 || got[0].Kind != agent.NoticeBegins {
		t.Fatalf("agent_start arrived as %#v, want the one notice that a run opened", got)
	}
	for i := 0; i < 3; i++ {
		got := reader.Read(map[string]any{"type": "turn_start"})
		if len(got) != 1 {
			t.Fatalf("turn_start arrived as %#v, want exactly one notice", got)
		}
		if got[0].Kind != agent.NoticeTurnBegins {
			t.Fatalf("turn_start arrived as kind %q, want %q: the turn opening is where pi reads a queued reader text, and a centre that confused it with the start of a run would record the wait at the wrong moment", got[0].Kind, agent.NoticeTurnBegins)
		}
		if got[0].Block != nil || got[0].Ending != nil {
			t.Fatalf("the turn opening carried more than itself: block=%#v ending=%#v", got[0].Block, got[0].Ending)
		}
	}
}
