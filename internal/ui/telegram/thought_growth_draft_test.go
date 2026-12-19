package telegram

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// TestAGrowthOfAThoughtShowsInDraftAndOwesNothingToHistory is the bridge half of the reader's request of
// 2026-12-08 («let everything reach the growing block fast, raw form is fine, and the styling and all
// the rest will be in the blocks that go into the history»): the growth of an open thought shows in the live draft
// while the block is still being written, minted at the thinking tag's own point so the thought reads
// under its 🧠 marker and open, as the ruling of 2026-11-03 keeps working text in the stream; and the
// growth owes the history nothing - it enters no accumulator and mints no delivery ordinal, so the
// decorated block the window and the safety net carry once the block closes is never answered by a
// duplicate of what the draft already showed.
func TestAGrowthOfAThoughtShowsInDraftAndOwesNothingToHistory(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	inWindowsCadence(b)
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	draftsBefore := len(ft.drafts)

	b.handleStreamEvent(ctx, contract.Event{
		Kind:         contract.RunBlockGrowth,
		Conversation: contract.ConversationIDFromInt64(100),
		Block:        &contract.Block{Kind: contract.BlockThinking, Text: "the thought, still growing"},
	})

	if len(ft.drafts) == draftsBefore {
		t.Fatal("the growth of the open thought pushed no draft: the reader waiting minutes on one block would see nothing while it is written")
	}
	blocks := richBlocks(ft.drafts[len(ft.drafts)-1].rm)
	if len(blocks) == 0 {
		t.Fatalf("the draft after the growth carries no blocks: %+v", ft.drafts[len(ft.drafts)-1].rm)
	}
	tail := blocks[len(blocks)-1]
	if tail["type"] != "details" || !strings.Contains(collapsedLineOf(tail), "🧠") {
		t.Fatalf("the draft's last block is %q, want the thought's growth under the thinking marker", collapsedLineOf(tail))
	}
	if open, ok := tail["is_open"].(bool); !ok || !open {
		t.Errorf("the growth arrived collapsed: the working text belongs open in the live stream")
	}
	if blob, err := json.Marshal(tail); err != nil || !strings.Contains(string(blob), "the thought, still growing") {
		t.Fatalf("the growth block does not carry the raw text of the open thought (%v): %s", err, blob)
	}

	// The growth owes the history nothing: no window block, no batch block, no Carried count, no ordinal.
	b.bufferMu.Lock()
	bs := b.bufferStates[100]
	b.bufferMu.Unlock()
	if bs != nil && len(bs.Blocks) != 0 {
		t.Fatalf("the growth entered the window buffer with %d block(s): the tail is not a history block", len(bs.Blocks))
	}
	if batch := b.batches[100]; batch != nil && len(batch.Blocks) != 0 {
		t.Fatalf("the growth entered the safety-net batch with %d block(s)", len(batch.Blocks))
	}
	b.draftMu.Lock()
	ds := b.drafts[100]
	carried := -1
	tailInBlocks := false
	if ds != nil {
		carried = ds.Carried
		for _, blk := range ds.Blocks {
			if blob, err := json.Marshal(blk); err == nil && strings.Contains(string(blob), "the thought, still growing") {
				tailInBlocks = true
			}
		}
	}
	b.draftMu.Unlock()
	if tailInBlocks {
		t.Fatal("the growth entered Draft.Blocks: the tail lives in its own place and the finished block replaces it there")
	}
	if carried != 0 {
		t.Fatalf("the growth counted into Carried = %d: a draft holds the run's blocks, and the tail is not one of them", carried)
	}
	if bs != nil && bs.Deliveries != nil {
		if at := bs.Deliveries.next; at != 0 {
			t.Fatalf("the growth minted %d ordinal(s) in the delivery account: the finished block must still find its copy owed to the window", at)
		}
	}
}
