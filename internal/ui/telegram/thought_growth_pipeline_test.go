package telegram

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
)

// TestAGrowthEmittedByTheCentreRidesTheOutputBusIntoTheDraft is the full path's pin: the growth the
// centre emits - the door the session's pace-guard crosses - reaches the bridge from the output bus and
// lands in the chat's live draft as the thought's growth. It is the same journey a live run's growth
// takes, from the centre's emit to the reader's draft, with no door in between hand-fed; the pieces on
// either side of the bus are pinned where they live (the agent side by
// TestAGrowingThoughtReachesTheCentreBeforeItsBlockCloses, the centre's pace and level by
// TestAGrowingThoughtIsCarriedToTheBusAtTheTransportSPace), and this test holds the wire between them.
func TestAGrowthEmittedByTheCentreRidesTheOutputBusIntoTheDraft(t *testing.T) {
	m := manager.NewManager("", nil, "", 2)
	out := make(chan contract.Event, 16)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	inWindowsCadence(b)
	ctx := context.Background()
	b.StreamStartHandler(ctx, 100)
	draftsBefore := len(ft.drafts)

	m.EmitRunBlockGrowth(contract.ConversationIDFromInt64(100), "1", "the thought, still growing", contract.TraceID(""))

	var ev contract.Event
	select {
	case ev = <-out:
	case <-time.After(2 * time.Second):
		t.Fatal("the growth the centre emitted never reached the output bus: the bridge would wait on a silence the run is not keeping")
	}
	if ev.Kind != contract.RunBlockGrowth {
		t.Fatalf("the bus carried %q, want the growth's own kind", ev.Kind)
	}

	b.handleStreamEvent(ctx, ev)

	if len(ft.drafts) == draftsBefore {
		t.Fatal("the growth that crossed the bus pushed no draft: the reader waiting minutes on one block would see nothing while it is written")
	}
	blocks := richBlocks(ft.drafts[len(ft.drafts)-1].rm)
	if len(blocks) == 0 {
		t.Fatalf("the draft after the growth carries no blocks: %+v", ft.drafts[len(ft.drafts)-1].rm)
	}
	tail := blocks[len(blocks)-1]
	if tail["type"] != "details" || !strings.Contains(collapsedLineOf(tail), "🧠") {
		t.Fatalf("the draft's last block is %q, want the thought's growth under the thinking marker", collapsedLineOf(tail))
	}
	if blob := mustBlob(t, tail); !strings.Contains(blob, "the thought, still growing") {
		t.Fatalf("the growth block does not carry the raw text of the open thought: %s", blob)
	}
}
