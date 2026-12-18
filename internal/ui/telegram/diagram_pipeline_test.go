package telegram

import (
	"bytes"
	"context"
	"image/png"
	"strings"
	"testing"
)

// TestADiagramFenceYieldsAPreformattedBlockCarryingTheDiagramLanguage pins row 1.2 at
// render time: a fence tagged diagram is a diagram the reader wrote, and its block
// carries the language diagram so the delivery path can tell it from ordinary code.
func TestADiagramFenceYieldsAPreformattedBlockCarryingTheDiagramLanguage(t *testing.T) {
	markdown := "Before the diagram.\n\n```diagram\n+------+\n| box |\n+------+\n```\n"
	blocks := RichBlocksFromMarkdown(markdown, true, 4000)
	var sawDiagramPre bool
	for _, b := range blocks {
		kind, _ := b["type"].(string)
		if kind != "pre" {
			continue
		}
		lang, _ := b["language"].(string)
		text, _ := b["text"].(string)
		if strings.EqualFold(lang, "diagram") && strings.Contains(text, "| box |") {
			sawDiagramPre = true
		}
	}
	if !sawDiagramPre {
		t.Fatalf("no preformatted block carrying the language diagram was built from the fence; blocks = %d", len(blocks))
	}
}

// TestTheDiagramBlockRidesTheFileIDTheBridgeUploaded says row 1.3: the diagram block
// leaves the delivery path carrying a photo whose media is the file_id the bridge
// uploaded itself, the rendered picture uploaded and the upload message taken down.
func TestTheDiagramBlockRidesTheFileIDTheBridgeUploaded(t *testing.T) {
	tg := &fakeTransport{}
	blocks := []map[string]any{
		{"type": "paragraph", "text": "the diagram follows"},
		{"type": "pre", "language": "diagram", "text": "+------+\n| box |\n+------+\n"},
	}
	out := uploadPhotoBlocks(context.Background(), tg, 42, blocks)
	var sawPhoto bool
	for _, b := range out {
		kind, _ := b["type"].(string)
		if kind != "photo" {
			continue
		}
		photo, _ := b["photo"].(map[string]any)
		if media, _ := photo["media"].(string); media == "stub-file-id" {
			sawPhoto = true
		}
	}
	if !sawPhoto {
		t.Fatalf("no photo block rides the file_id the bridge uploaded; kept blocks = %d", len(out))
	}
	tg.mu.Lock()
	defer tg.mu.Unlock()
	var sawUpload, sawDelete bool
	for _, c := range tg.calls {
		if c == "uploadPhoto" {
			sawUpload = true
		}
		if c == "deleteMessage" {
			sawDelete = true
		}
	}
	if !sawUpload {
		t.Fatal("the rendered picture was not uploaded")
	}
	if !sawDelete {
		t.Fatal("the upload message was not taken down")
	}
}

// TestADiagramWhoseRendererCannotRunStaysAPreformattedBlock says row 1.4: when the
// renderer cannot run, the block stays the preformatted block carrying the diagram
// text - the diagram still arrives as text - and the rest of the message lands.
func TestADiagramWhoseRendererCannotRunStaysAPreformattedBlock(t *testing.T) {
	orig := diagramFontCandidates
	diagramFontCandidates = []string{"/nonexistent/font.ttf"}
	t.Cleanup(func() { diagramFontCandidates = orig })
	tg := &fakeTransport{}
	blocks := []map[string]any{
		{"type": "paragraph", "text": "the diagram follows"},
		{"type": "pre", "language": "diagram", "text": "+------+\n| box |\n+------+\n"},
	}
	out := uploadPhotoBlocks(context.Background(), tg, 42, blocks)
	if len(out) != 2 {
		t.Fatalf("kept blocks = %d, want the paragraph and the pre block the renderer gave way to", len(out))
	}
	kind, _ := out[1]["type"].(string)
	if kind != "pre" {
		t.Fatalf("kept kind = %q, want the preformatted block the diagram stayed as", kind)
	}
	text, _ := out[1]["text"].(string)
	if !strings.Contains(text, "| box |") {
		t.Fatalf("kept text = %q, want the diagram text standing in it", text)
	}
	tg.mu.Lock()
	defer tg.mu.Unlock()
	for _, c := range tg.calls {
		if c == "uploadPhoto" {
			t.Fatal("the renderer failed, yet the bridge still uploaded a picture")
		}
	}
}

// TestRenderDiagramToPNGAnswersAPictureWhoseWidthFollowsTheWidestLine measures the
// renderer of row 1.1 in Go: the bytes are a PNG, and the
// picture's width follows the widest line of the diagram.
func TestRenderDiagramToPNGAnswersAPictureWhoseWidthFollowsTheWidestLine(t *testing.T) {
	narrow := []byte("+--+\n|  |\n+--+\n")
	wide := []byte("+----------------------+\n|                    |\n+----------------------+\n")
	narrowPNG, err := renderDiagramToPNG(context.Background(), string(narrow))
	if err != nil {
		t.Fatalf("the renderer failed on the narrow diagram: %v", err)
	}
	if !bytes.HasPrefix(narrowPNG, []byte("\x89PNG")) {
		t.Fatal("the rendered bytes are not a PNG")
	}
	widePNG, err := renderDiagramToPNG(context.Background(), string(wide))
	if err != nil {
		t.Fatalf("the renderer failed on the wide diagram: %v", err)
	}
	nCfg, err := png.DecodeConfig(bytes.NewReader(narrowPNG))
	if err != nil {
		t.Fatalf("the narrow picture could not be read: %v", err)
	}
	wCfg, err := png.DecodeConfig(bytes.NewReader(widePNG))
	if err != nil {
		t.Fatalf("the wide picture could not be read: %v", err)
	}
	nw, ww := nCfg.Width, wCfg.Width
	if ww <= nw {
		t.Fatalf("wide picture width %d does not exceed narrow width %d - the width does not follow the widest line", ww, nw)
	}
}
