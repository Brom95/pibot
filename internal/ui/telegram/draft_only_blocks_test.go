package telegram

// A block only a draft may carry, and the message that must not hold it.
//
// The Bot API names one such block: InputRichBlockThinking, "The block may be used only in
// sendRichMessageDraft, therefore it can't be received in messages" (read from the live page on
// 2026-11-10, and the only type carrying that sentence - details, footer, divider and paragraph
// carry none of it). The bridge puts that type in front of a message in two ways: the working
// marker it lays under a fresh draft, and a block of thinking content rendered outside the stream
// path. The tests below stand each of those in front of WithoutDraftOnlyBlocks and read what comes
// back, so neither of them reaches the transport again as the refusal of 2026-11-10.
//
// openspec/changes/a-draft-only-block-never-enters-a-message, rows 1.1 and 1.2.

import (
	"strings"
	"testing"
)

func kindsOf(blocks []map[string]any) []string {
	out := make([]string, 0, len(blocks))
	for _, blk := range blocks {
		kind, _ := blk["type"].(string)
		out = append(out, kind)
	}
	return out
}

func textOf(t *testing.T, blk map[string]any) string {
	t.Helper()
	switch text := blk["text"].(type) {
	case string:
		return text
	case map[string]any:
		if inner, ok := text["text"].(string); ok {
			return inner
		}
	}
	return ""
}

// detailBlocks reads the content of a details block, failing the test if the shape is not that.
func detailBlocks(t *testing.T, blk map[string]any) []map[string]any {
	t.Helper()
	if kind, _ := blk["type"].(string); kind != "details" {
		t.Fatalf("the block is a %v, want the details shape a message may carry", blk["type"])
	}
	raw, ok := blk["blocks"].([]map[string]any)
	if !ok {
		t.Fatalf("the details block carries no blocks of its own: %+v", blk)
	}
	return raw
}

// --- 1.1: the working marker is dropped, and nothing else moves ------------------------------

// probeOf reads the mark a test put on one of its blocks, since a map cannot be compared to a map:
// identity is read off the mark instead, so "the same block came back" is a fact and not a guess.
func probeOf(blk map[string]any) string {
	probe, _ := blk["probe"].(string)
	return probe
}

func TestTheWorkingMarkerIsTakenOutOfTheBlocksAMessageIsMadeOf(t *testing.T) {
	answer := map[string]any{"type": "paragraph", "text": "the answer of the run", "probe": "answer"}
	divider := map[string]any{"type": "divider", "probe": "divider"}
	footer := map[string]any{"type": "footer", "text": "the session", "probe": "footer"}

	kept, dropped, rewritten := WithoutDraftOnlyBlocks(
		[]map[string]any{ThinkingBlock(), answer, divider, footer}, 4000)

	if dropped != 1 || rewritten != 0 {
		t.Fatalf("the marker was counted as dropped=%d rewritten=%d, want one dropped and none rewritten", dropped, rewritten)
	}
	for _, kind := range kindsOf(kept) {
		if kind == DraftOnlyBlockType {
			t.Fatalf("the kept blocks still carry the draft-only type: %v", kindsOf(kept))
		}
	}
	// The marker is the only thing that moved: the rest arrives in the order it was given, as the
	// same blocks, so a message that loses its placeholder does not also lose its shape.
	wanted := []string{"answer", "divider", "footer"}
	if len(kept) != len(wanted) {
		t.Fatalf("the blocks a message is made of came back as %v, want %v", kindsOf(kept), wanted)
	}
	for i, want := range wanted {
		if probeOf(kept[i]) != want {
			t.Fatalf("block %d of what came back is %q, want the block marked %q: %+v", i, probeOf(kept[i]), want, kept)
		}
	}
}

func TestTheMarkerIsToldApartFromContentByItsOwnText(t *testing.T) {
	// The marker text is one constant, so a block of that type saying something else is content and
	// must not be dropped with the placeholder.
	other := map[string]any{"type": DraftOnlyBlockType, "text": "the prose the agent thought"}
	kept, dropped, rewritten := WithoutDraftOnlyBlocks([]map[string]any{ThinkingBlock(), other}, 4000)
	if dropped != 1 || rewritten != 1 {
		t.Fatalf("dropped=%d rewritten=%d, want the marker dropped and the content rewritten", dropped, rewritten)
	}
	if len(kept) != 1 {
		t.Fatalf("the kept blocks are %d, want the rewritten content alone in place of the marker: %+v", len(kept), kept)
	}
	if kinds := kindsOf(kept); len(kinds) != 1 || kinds[0] != "details" {
		t.Fatalf("what is left in the payload is %v, want the content alone as a details block", kinds)
	}
	if !strings.Contains(textOf(t, detailBlocks(t, kept[0])[0]), "the prose the agent thought") {
		t.Fatalf("the rewritten block lost what it said: %+v", kept[0])
	}
}

// --- 1.2: thinking content keeps its text, in a shape a message may carry --------------------

func TestThinkingContentTravelsAsADetailsBlock(t *testing.T) {
	content := map[string]any{"type": DraftOnlyBlockType, "text": "the prose the agent thought, said at some length"}

	kept, dropped, rewritten := WithoutDraftOnlyBlocks([]map[string]any{content}, 4000)
	if dropped != 0 || rewritten != 1 {
		t.Fatalf("dropped=%d rewritten=%d, want the content rewritten into a shape a message may carry", dropped, rewritten)
	}
	if len(kept) != 1 {
		t.Fatalf("the kept blocks are %d, want the one rewritten block: %+v", len(kept), kept)
	}
	replacement := kept[0]
	inner := detailBlocks(t, replacement)
	if summary, _ := replacement["summary"].(string); summary != ThinkingHeading {
		t.Fatalf("the details block is headed %q, want the heading thinking is read under (%q)", summary, ThinkingHeading)
	}
	if len(inner) == 0 {
		t.Fatalf("the details block carries no content of its own: %+v", replacement)
	}
	if !strings.Contains(textOf(t, inner[0]), "the prose the agent thought") {
		t.Fatalf("the content of the details block is not what the block said: %+v", inner)
	}
}

func TestARichThinkingBlockKeepsItsOwnRichText(t *testing.T) {
	// A block whose text is already rich travels as it is, in the paragraph the details block holds;
	// re-rendering it from a string would be this function inventing a form the interface already left.
	rich := map[string]any{"type": "text", "text": "the prose as rich text"}
	content := map[string]any{"type": DraftOnlyBlockType, "text": rich}

	kept, _, rewritten := WithoutDraftOnlyBlocks([]map[string]any{content}, 4000)
	if rewritten != 1 || len(kept) != 1 {
		t.Fatalf("rewritten=%d with %d block(s), want the one block rewritten: %+v", rewritten, len(kept), kept)
	}
	inner := detailBlocks(t, kept[0])
	got, ok := inner[0]["text"].(map[string]any)
	if !ok || got["text"] != "the prose as rich text" {
		t.Fatalf("the rich text did not travel unchanged: %+v", inner[0])
	}
}

func TestAnEmptyThinkingBlockLeavesNothingBehind(t *testing.T) {
	// An empty details block is an empty shell in front of the reader, so the block that has nothing
	// to say is taken out rather than folded.
	kept, dropped, rewritten := WithoutDraftOnlyBlocks([]map[string]any{{"type": DraftOnlyBlockType, "text": "   "}}, 4000)
	if dropped != 1 || rewritten != 0 {
		t.Fatalf("dropped=%d rewritten=%d, want an empty block dropped", dropped, rewritten)
	}
	if len(kept) != 0 {
		t.Fatalf("the empty block left something behind: %+v", kept)
	}
}

// --- the door that had nothing to change stays the door it was -------------------------------

func TestBlocksWithNothingDraftOnlyComeBackAsTheyWent(t *testing.T) {
	// The shapes a message of this bridge is really made of: decoration, prose, a details block, a
	// preformatted call. None of them is the draft-only type, so the counts stay at zero and a caller
	// that reads them can trust that its payload was not touched.
	blocks := []map[string]any{
		{"type": "paragraph", "text": "the run's working line", "probe": "1"},
		{"type": "divider", "probe": "2"},
		{"type": "details", "summary": ThinkingHeading, "blocks": []map[string]any{{"type": "paragraph", "text": "thought"}}, "is_open": true, "probe": "3"},
		{"type": "preformatted", "text": "bash journalctl -u pibot", "probe": "4"},
		{"type": "footer", "text": "the session", "probe": "5"},
	}
	kept, dropped, rewritten := WithoutDraftOnlyBlocks(blocks, 4000)
	if dropped != 0 || rewritten != 0 {
		t.Fatalf("dropped=%d rewritten=%d, want nothing taken out of a payload that holds none of it", dropped, rewritten)
	}
	if len(kept) != len(blocks) {
		t.Fatalf("the payload changed shape: %v -> %v", kindsOf(blocks), kindsOf(kept))
	}
	for i := range blocks {
		if probeOf(kept[i]) != probeOf(blocks[i]) {
			t.Fatalf("block %d is not the block that came in: %q vs %q", i, probeOf(kept[i]), probeOf(blocks[i]))
		}
	}
}

func TestWithoutDraftOnlyBlocksHoldsAnEmptyPayload(t *testing.T) {
	for name, blocks := range map[string][]map[string]any{"nil": nil, "empty": {}} {
		kept, dropped, rewritten := WithoutDraftOnlyBlocks(blocks, 4000)
		if dropped != 0 || rewritten != 0 || len(kept) != 0 {
			t.Fatalf("%s: dropped=%d rewritten=%d kept=%d, want nothing done", name, dropped, rewritten, len(kept))
		}
	}
}
