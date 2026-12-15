package telegram

import (
	"context"
	"testing"
)

// TestWithoutMediaBlocksTakesOutThePhotoAndCollageBlocksTheDraftCannotCarry says the
// rule of the change: a draft carries text, and the photo and collage blocks - the
// media the draft method refuses as new files - are taken out, while the text and the
// other blocks stand.
func TestWithoutMediaBlocksTakesOutThePhotoAndCollageBlocksTheDraftCannotCarry(t *testing.T) {
	blocks := []map[string]any{
		{"type": "paragraph", "text": "the text around the picture"},
		{"type": "photo", "photo": map[string]any{"type": "photo", "media": "https://example.com/x.png"}},
		{"type": "collage", "blocks": []map[string]any{{"type": "photo", "photo": map[string]any{"type": "photo", "media": "https://example.com/y.png"}}}},
		{"type": "pre", "language": "go", "text": "func main() {}"},
	}
	kept := WithoutMediaBlocks(blocks)
	var kinds []string
	for _, b := range kept {
		kind, _ := b["type"].(string)
		kinds = append(kinds, kind)
	}
	if len(kept) != 2 {
		t.Fatalf("kept blocks = %d (%v), want the two the draft can carry", len(kept), kinds)
	}
	if kinds[0] != "paragraph" || kinds[1] != "pre" {
		t.Fatalf("kept kinds = %v, want [paragraph pre] - the photo and the collage taken out", kinds)
	}
}

// TestTheDraftCarriesTextOnlySoTheDraftIsNotRefused measures the fix end to end: a
// draft whose blocks carry a photo is pushed to the transport without that photo, so
// the draft method is not refused the new files it answers 400 to today. The picture
// rides the delivered message through the upload pipeline, not the draft.
func TestTheDraftCarriesTextOnlySoTheDraftIsNotRefused(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{WorkingDir: "/home/user/project"}, tg: ft, drafts: map[int64]*Draft{}}
	ds := &Draft{DraftID: "7"}
	ds.Blocks = []map[string]any{
		{"type": "paragraph", "text": "the text around the picture"},
		{"type": "photo", "photo": map[string]any{"type": "photo", "media": "https://example.com/x.png"}},
	}
	if err := b.saveDraft(context.Background(), 42, ds, true); err != nil {
		t.Fatalf("saveDraft failed: %v", err)
	}
	if len(ft.drafts) != 1 {
		t.Fatalf("drafts pushed = %d, want one", len(ft.drafts))
	}
	blocks, _ := ft.drafts[0].rm["blocks"].([]map[string]any)
	for _, blk := range blocks {
		if kind, _ := blk["type"].(string); kind == "photo" || kind == "collage" {
			t.Fatalf("the draft carried a %s block - the draft method refuses new files", kind)
		}
	}
	var sawText bool
	for _, blk := range blocks {
		if kind, _ := blk["type"].(string); kind == "paragraph" {
			if text, _ := blk["text"].(string); text != "" {
				sawText = true
			}
		}
	}
	if !sawText {
		t.Fatal("the draft lost its text along with the photo")
	}
}
