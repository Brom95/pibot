package telegram

// Row 1.3 of openspec/changes/telegram-rich-surfaces: an image whose address is an HTTP address travels
// as a native photo block carrying the image at its address and the agent's description as the block's
// caption; an image whose address is not HTTP keeps the text path it travels today, description or
// address with no stray marker. Measured on this checkout before the row: every image arrived as text,
// because the resolver had no media path to lift a carried address into.

import (
	"strings"
	"testing"
)

func TestAPhotoBlockCarriesTheImageAtItsAddress(t *testing.T) {
	blocks := RichBlocksFromMarkdown("before\n\n![a chart](https://example.org/chart.png)\n\nafter", true, 4096)
	photos := blockOfType(blocks, "photo")
	if len(photos) != 1 {
		t.Fatalf("the image did not become one photo block: %#v", blocks)
	}
	photo, _ := photos[0]["photo"].(map[string]any)
	if addr, _ := photo["media"].(string); addr != "https://example.org/chart.png" {
		t.Errorf("the photo block carries %q, want the image's address", addr)
	}
	caption, _ := photos[0]["caption"].(map[string]any)
	if plain := RichTextPlain(caption["text"]); !strings.Contains(plain, "a chart") {
		t.Errorf("the photo block's caption does not carry the description: %#v", photos[0])
	}
	if len(blocks) != 3 || blocks[0]["type"] != "paragraph" || blocks[2]["type"] != "paragraph" {
		t.Fatalf("the answer around the photo block did not keep its paragraphs in order: %#v", blocks)
	}
	if plain := RichTextPlain(blocks[0]); strings.Contains(plain, "!") || strings.Contains(plain, "[") {
		t.Errorf("the paragraph before the image left a marker: %q", plain)
	}
}

func TestAPhotoBlockWithoutADescriptionCarriesNoCaption(t *testing.T) {
	blocks := RichBlocksFromMarkdown("![ ](https://example.org/chart.png)", true, 4096)
	photos := blockOfType(blocks, "photo")
	if len(photos) != 1 {
		t.Fatalf("the bare image did not become one photo block: %#v", blocks)
	}
	if _, held := photos[0]["caption"]; held {
		t.Errorf("an image with no description drew a caption: %#v", photos[0])
	}
}

func TestAnImageTheSendCannotCarryKeepsItsTextPath(t *testing.T) {
	blocks := RichBlocksFromMarkdown("look at ![a chart](file:///home/brom/chart.png) now", true, 4096)
	if n := len(blockOfType(blocks, "photo")); n != 0 {
		t.Errorf("a non-HTTP image drew %d photo block(s), want none: %#v", n, blocks)
	}
	plain := RichTextPlain(blocks[0])
	if !strings.Contains(plain, "a chart") {
		t.Errorf("the image description did not arrive: %q", plain)
	}
	for _, marker := range []string{"!", "[", "]", "("} {
		if strings.Contains(plain, marker) {
			t.Errorf("the image link left a %s in the delivered text %q", marker, plain)
		}
	}
}
