package telegram

// The copy of the run's working text that enters the chat's history arrives folded.
//
// The reader ruled this shape on 2026-11-03: «Стриминг оставь как есть, но в истории должны оставаться все
// мысли и инструменты. Их можно присылать 30 секундными сообщениями со свернутыми блоками.» The live view stays
// open; the copy that stays in the scrollback is folded. What was missing is that the fold was written only on
// the 30-second window paths, and this chat does not run those: measured in the journal for the day to
// 2026-11-19 there are 2419 records of a boundary delivering what a draft carried («draft closed chat …
// outcome=taken blocks=N») and no window dump at all. The cadence a chat that chose nothing gets is each block
// (internal/manager/chatstate.go:73), and the door all those deliveries go through copies the blocks as they
// stand, is_open true — measured here before the fix: the boundary's own send carried both working blocks with
// is_open true. So the reader scrolled back through the same unfolded working text he had watched being written
// (openspec/changes/working-blocks-arrive-folded-in-the-chat, rows 1.1, 1.2, 2.1).

import (
	"encoding/json"
	"strings"
	"testing"
)

// foldedWorkingMarks is the marker vocabulary of agent-message-streaming: the marks that say a block is the
// run's working text rather than its answer.
const foldedWorkingMarks = "\U0001F9E0\U0001F527"

// foldedMarksSummary answers whether a block's own collapsed line carries one of those marks. A thinking block's
// summary is a string, a tool block's is a list of pieces, so both are read through their JSON form.
func foldedMarksSummary(blk map[string]any) bool {
	if blk["type"] != "details" {
		return false
	}
	sum, _ := json.Marshal(blk["summary"])
	for _, r := range string(sum) {
		if strings.ContainsRune(foldedWorkingMarks, r) {
			return true
		}
	}
	return false
}

// foldedBlocks walks a rich message's blocks and the blocks nested inside them — a call another tool made sits
// inside the block of its maker — and calls visit on each map it finds.
func foldedBlocks(blks []map[string]any, visit func(map[string]any)) {
	for _, blk := range blks {
		visit(blk)
		if inner, ok := blk["blocks"].([]map[string]any); ok {
			foldedBlocks(inner, visit)
		}
		if inner, ok := blk["blocks"].([]any); ok {
			nested := make([]map[string]any, 0, len(inner))
			for _, raw := range inner {
				if m, ok := raw.(map[string]any); ok {
					nested = append(nested, m)
				}
			}
			foldedBlocks(nested, visit)
		}
	}
}

// foldedCarriesWorkingText answers whether one recorded send carries a thinking or a tool expander.
func foldedCarriesWorkingText(cap richCapture) bool {
	found := false
	foldedBlocks(richBlocks(cap.rm), func(blk map[string]any) {
		if foldedMarksSummary(blk) {
			found = true
		}
	})
	return found
}

// foldedOpenExpanders names, by their collapsed line, the working expanders one recorded send carries open.
func foldedOpenExpanders(cap richCapture) []string {
	out := []string{}
	foldedBlocks(richBlocks(cap.rm), func(blk map[string]any) {
		if !foldedMarksSummary(blk) {
			return
		}
		if open, ok := blk["is_open"].(bool); ok && open {
			sum, _ := json.Marshal(blk["summary"])
			out = append(out, string(sum))
		}
	})
	return out
}

// foldedOpenDraftExpanders counts the working expanders open in the drafts the bridge pushed: the live view the
// reader watches, which the ruling of 2026-11-03 leaves as it is.
func foldedOpenDraftExpanders(ft *fakeTransport) int {
	n := 0
	for _, d := range ft.drafts {
		foldedBlocks(richBlocks(d.rm), func(blk map[string]any) {
			if foldedMarksSummary(blk) {
				if open, ok := blk["is_open"].(bool); ok && open {
					n++
				}
			}
		})
	}
	return n
}

// foldedFoldedExpanders counts the working expanders that arrive closed.
func foldedFoldedExpanders(cap richCapture) int {
	n := 0
	foldedBlocks(richBlocks(cap.rm), func(blk map[string]any) {
		if !foldedMarksSummary(blk) {
			return
		}
		if open, ok := blk["is_open"].(bool); ok && !open {
			n++
		}
	})
	return n
}

// TestABoundaryDeliveryArrivesFoldedIntoHistory is the cadence this chat runs: a new block closes the message of
// the block before it, and that message goes into the history. Its thinking and tool expanders must be closed on
// the way out, and open in the draft the reader is watching.
func TestABoundaryDeliveryArrivesFoldedIntoHistory(t *testing.T) {
	b, ft, ctx := newCadenceBot(t)
	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "looking at where delivery lives"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("preformatted", "bash: go test ./internal/ui/telegram"))
	boundaryIsOld(b, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "the second thought closes the first"))

	sent := 0
	for i := range ft.finalizes {
		if !foldedCarriesWorkingText(ft.finalizes[i]) {
			continue
		}
		sent++
		if open := foldedOpenExpanders(ft.finalizes[i]); len(open) > 0 {
			t.Fatalf("a boundary delivery carried %d open expander(s) into the chat's history: %v", len(open), open)
		}
		if foldedFoldedExpanders(ft.finalizes[i]) == 0 {
			t.Fatalf("the delivery that carried working text holds no folded expander at all")
		}
	}
	if sent == 0 {
		t.Fatalf("the boundary delivered no working text at all: %d rich sends, %d draft pushes", len(ft.finalizes), len(ft.drafts))
	}
	if n := foldedOpenDraftExpanders(ft); n == 0 {
		t.Fatal("no live draft carries the working text open any more: the ruling of 2026-11-03 leaves the stream as it is")
	}
}

// TestAStoppedRunLeavesItsWorkingTextFoldedIntoHistory: the reader's stop delivers what the draft carried before
// it acknowledges, and that content enters the history too.
func TestAStoppedRunLeavesItsWorkingTextFoldedIntoHistory(t *testing.T) {
	b, ft, ctx := newCadenceBot(t)
	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "thinking, before something stops it"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("preformatted", "bash: go test ./internal/ui/telegram"))
	if err := b.stopRun(ctx, 100); err != nil {
		t.Fatalf("the stop returned an error: %v", err)
	}
	sent := 0
	for i := range ft.finalizes {
		if !foldedCarriesWorkingText(ft.finalizes[i]) {
			continue
		}
		sent++
		if open := foldedOpenExpanders(ft.finalizes[i]); len(open) > 0 {
			t.Fatalf("a stop delivery carried %d open expander(s) into the chat's history: %v", len(open), open)
		}
	}
	if sent == 0 {
		t.Fatalf("the stop delivered no working text before acknowledging: %d rich sends", len(ft.finalizes))
	}
}

// TestARunClosingLeavesItsWorkingTextFoldedIntoHistory: a run that closes with its draft still open leaves its
// working text behind folded, while the answer it carries stays a paragraph.
func TestARunClosingLeavesItsWorkingTextFoldedIntoHistory(t *testing.T) {
	b, ft, ctx := newCadenceBot(t)
	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "the run's last thought"))
	boundaryIsOld(b, 100)
	b.StreamFinaliseHandler(ctx, 100, "the answer is ready", "end_turn")
	sent := 0
	for i := range ft.finalizes {
		if !foldedCarriesWorkingText(ft.finalizes[i]) {
			continue
		}
		sent++
		if open := foldedOpenExpanders(ft.finalizes[i]); len(open) > 0 {
			t.Fatalf("a closing delivery carried %d open expander(s) into the chat's history: %v", len(open), open)
		}
		if !strings.Contains(messageTextOf(ft.finalizes[i].rm), "the answer is ready") {
			continue
		}
		plain := 0
		foldedBlocks(richBlocks(ft.finalizes[i].rm), func(blk map[string]any) {
			if blk["type"] == "paragraph" && !foldedMarksSummary(blk) {
				plain++
			}
		})
		if plain == 0 {
			t.Fatal("the closing message that carried the answer holds no plain paragraph: the answer's prose was folded into an expander")
		}
	}
	if sent == 0 {
		t.Fatalf("the closing left no working text in the chat: %d rich sends", len(ft.finalizes))
	}
}
