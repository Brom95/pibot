package telegram

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

// TestTheFinishedThoughtReplacesItsGrowthAndTheHistoryKeepsItsCopy is the reader's request of 2026-12-08
// held whole: the thought grows in the live draft while it is written, the finished block then takes the
// tail's place so the draft never shows the thought twice, the history still receives the decorated copy
// when the block closes, and the growth itself never travels as a message of its own - neither notified
// nor delivered - and never survives the door that closes the draft.
func TestTheFinishedThoughtReplacesItsGrowthAndTheHistoryKeepsItsCopy(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	inWindowsCadence(b)
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	finalizesBefore := len(ft.finalizes)

	// The thought grows in the draft while its block is still open.
	b.handleStreamEvent(ctx, contract.Event{
		Kind:         contract.RunBlockGrowth,
		Conversation: contract.ConversationIDFromInt64(100),
		Block:        &contract.Block{Kind: contract.BlockThinking, Text: "planning the next step"},
	})
	if len(ft.finalizes) != finalizesBefore {
		t.Fatalf("the growth was delivered as %d message(s) of its own: the growth is a draft's live view, never a message and never a notification", len(ft.finalizes)-finalizesBefore)
	}

	// The block closes: the finished block replaces the tail in the draft's place.
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "planning the next step"))

	b.draftMu.Lock()
	ds := b.drafts[100]
	b.draftMu.Unlock()
	if ds == nil {
		t.Fatal("the chat lost its draft when the finished block arrived")
	}
	if ds.Growth != nil {
		t.Fatal("the tail survived the finished block: the draft would carry the thought twice, raw and decorated side by side")
	}
	blocks := richBlocks(ft.drafts[len(ft.drafts)-1].rm)
	shown := 0
	for _, blk := range blocks {
		if blob, err := json.Marshal(blk); err == nil && strings.Contains(string(blob), "planning the next step") {
			shown++
		}
	}
	if shown != 1 {
		t.Fatalf("the draft's last push carries the thought %d time(s), want once: the finished block replaces the tail in its place", shown)
	}

	// The history keeps its copy: once the block has closed, the window message carries the
	// decorated, collapsed block - the tail minted no ordinal and entered no accumulator, so the
	// window still owes the whole block.
	b.bufferMu.Lock()
	if bs := b.bufferStates[100]; bs != nil {
		bs.WindowStart = time.Now().Add(-31 * time.Second)
	}
	b.bufferMu.Unlock()
	b.emitBufferMessages(ctx)

	dumps := 0
	for _, f := range ft.finalizes[finalizesBefore:] {
		for _, blk := range richBlocks(f.rm) {
			if strings.Contains(collapsedLineOf(blk), "🧠") && strings.Contains(mustBlob(t, blk), "planning the next step") {
				dumps++
			}
		}
	}
	if dumps != 1 {
		t.Fatalf("the window delivered the thought %d time(s) in its history copy, want once: the finished block belongs in the history whole", dumps)
	}

	// The run's closing erases the tail: no draft of this chat carries the growth any further.
	b.StreamFinaliseHandler(ctx, 100, "the answer", "end_turn")
	b.draftMu.Lock()
	ds = b.drafts[100]
	survived := ds != nil && ds.Growth != nil
	b.draftMu.Unlock()
	if survived {
		t.Fatal("the tail survived the run's closing: the growth must not travel past the door that closed the draft")
	}
}

// mustBlob renders a block for a substring reading, failing the test when it cannot.
func mustBlob(t *testing.T, blk map[string]any) string {
	t.Helper()
	blob, err := json.Marshal(blk)
	if err != nil {
		t.Fatalf("the block cannot be read: %v", err)
	}
	return string(blob)
}
