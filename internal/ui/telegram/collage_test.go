package telegram

// Row 1.4 of openspec/changes/telegram-rich-surfaces: carried images that stand together group into one
// collage block keeping their order; a single image keeps its own photo block, and text between two
// images keeps them apart. The collage is InputRichBlockCollage's shape: photo elements in their order.

import (
	"testing"
)

func TestACollageCarriesTheImagesInTheirOrder(t *testing.T) {
	blocks := RichBlocksFromMarkdown("![first](https://example.org/1.png)\n![second](https://example.org/2.png)", true, 4096)
	collages := blockOfType(blocks, "collage")
	if len(collages) != 1 {
		t.Fatalf("two standing-together images did not become one collage: %#v", blocks)
	}
	if n := len(blockOfType(blocks, "photo")); n != 0 {
		t.Errorf("the collage drew %d separate photo block(s), want none", n)
	}
	elements, _ := collages[0]["blocks"].([]map[string]any)
	if len(elements) != 2 {
		t.Fatalf("the collage holds %d element(s), want 2: %#v", len(elements), collages[0])
	}
	for i, want := range []string{"https://example.org/1.png", "https://example.org/2.png"} {
		photo, _ := elements[i]["photo"].(map[string]any)
		if addr, _ := photo["media"].(string); addr != want {
			t.Errorf("collage element %d carries %q, want %s", i, addr, want)
		}
	}
}

func TestImagesSplitByTextStayApart(t *testing.T) {
	blocks := RichBlocksFromMarkdown("![first](https://example.org/1.png) mid ![second](https://example.org/2.png)", true, 4096)
	if n := len(blockOfType(blocks, "collage")); n != 0 {
		t.Errorf("text between the images drew %d collage block(s), want none: %#v", n, blocks)
	}
	photos := blockOfType(blocks, "photo")
	if len(photos) != 2 {
		t.Fatalf("the split images did not become two photo blocks: %#v", blocks)
	}
}
