package telegram

// Row 2.3 of openspec/changes/telegram-rich-surfaces: the kinds the bridge now mints - photo, collage
// and pullquote - survive the bridge's own wire assembly: RichMessage carries the blocks as they are,
// and the draft-only filter takes out the thinking marker and nothing else. Measured on this checkout:
// two standing-together images mint a collage, a lone image keeps its photo block, and a closing short
// quote mint a pullquote - all three kinds arriving in the payload the transport sends.

import (
	"testing"
)

func TestRichKindsReachTheWire(t *testing.T) {
	blocks := RichBlocksFromMarkdown(
		"![first](https://example.org/1.png)\n![second](https://example.org/2.png)\n\n![lone](https://example.org/3.png)\n\n> the closing words",
		true, 4096)
	kept, _, _ := WithoutDraftOnlyBlocks(blocks, 4096)
	got := richBlocks(RichMessage(kept))
	if len(got) != 3 {
		t.Fatalf("the wire payload carries %d block(s), want collage, photo and pullquote: %#v", len(got), got)
	}
	if got[0]["type"] != "collage" {
		t.Fatalf("block 0 = %v, want the collage of the two standing-together images", got[0]["type"])
	}
	if got[1]["type"] != "photo" {
		t.Fatalf("block 1 = %v, want the lone image's photo block", got[1]["type"])
	}
	if got[2]["type"] != "pullquote" {
		t.Fatalf("block 2 = %v, want the closing quote's pullquote", got[2]["type"])
	}
	collage, _ := got[0]["blocks"].([]map[string]any)
	if len(collage) != 2 {
		t.Errorf("the collage carries %d element(s), want 2", len(collage))
	}
	pull, _ := got[2]["text"]
	if plain := RichTextPlain(pull); plain == "" {
		t.Errorf("the pullquote carries no text: %#v", got[2])
	}
}
