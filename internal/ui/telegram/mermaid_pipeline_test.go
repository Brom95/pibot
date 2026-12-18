package telegram

import (
	"context"
	"strings"
	"testing"
)

// TestAMermaidFenceYieldsAPreformattedBlockCarryingTheMermaidLanguage pins the render
// time half: a fence tagged mermaid is a diagram the reader wrote, and its block carries
// the language mermaid so the delivery path can tell it from ordinary code and from a
// hand drawn diagram.
func TestAMermaidFenceYieldsAPreformattedBlockCarryingTheMermaidLanguage(t *testing.T) {
	markdown := "Before the diagram.\n\n```mermaid\nflowchart TD\n  A[Читатель] --> B{Мост}\n```\n"
	blocks := RichBlocksFromMarkdown(markdown, true, 4000)
	var sawMermaidPre bool
	for _, b := range blocks {
		kind, _ := b["type"].(string)
		if kind != "pre" {
			continue
		}
		lang, _ := b["language"].(string)
		text, _ := b["text"].(string)
		if strings.EqualFold(lang, "mermaid") && strings.Contains(text, "Читатель") {
			sawMermaidPre = true
		}
	}
	if !sawMermaidPre {
		t.Fatalf("no preformatted block carrying the language mermaid was built from the fence; blocks = %d", len(blocks))
	}
}

// TestTheMermaidBlockRidesTheFileIDTheBridgeUploaded says the delivery half: the mermaid
// block leaves the delivery path carrying a photo whose media is the file_id the bridge
// uploaded itself, the box drawing art laid over a font and the upload message taken down.
func TestTheMermaidBlockRidesTheFileIDTheBridgeUploaded(t *testing.T) {
	tg := &fakeTransport{}
	blocks := []map[string]any{
		{"type": "paragraph", "text": "the diagram follows"},
		{"type": "pre", "language": "mermaid", "text": "flowchart TD\n  A[Читатель] --> B{Мост}\n  B -->|да| C[Telegram]\n"},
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

// TestAMermaidWhoseRendererCannotRunStaysAPreformattedBlock says the fall back: when the
// renderer cannot draw, the block stands as the preformatted block carrying the mermaid
// source - the diagram still arrives as text - and the rest of the message lands.
func TestAMermaidWhoseRendererCannotRunStaysAPreformattedBlock(t *testing.T) {
	orig := diagramFontCandidates
	diagramFontCandidates = []string{"/nonexistent/font.ttf"}
	origM := mermaidFontCandidates
	mermaidFontCandidates = []string{"/nonexistent/font.ttf"}
	t.Cleanup(func() { diagramFontCandidates = orig; mermaidFontCandidates = origM })
	tg := &fakeTransport{}
	blocks := []map[string]any{
		{"type": "paragraph", "text": "the diagram follows"},
		{"type": "pre", "language": "mermaid", "text": "flowchart TD\n  A[Читатель] --> B{Мост}\n"},
	}
	out := uploadPhotoBlocks(context.Background(), tg, 42, blocks)
	if len(out) != 2 {
		t.Fatalf("kept blocks = %d, want the paragraph and the pre block the renderer gave way to", len(out))
	}
	kind, _ := out[1]["type"].(string)
	if kind != "pre" {
		t.Fatalf("kept kind = %q, want the preformatted block the mermaid stayed as", kind)
	}
	tg.mu.Lock()
	defer tg.mu.Unlock()
	for _, c := range tg.calls {
		if c == "uploadPhoto" {
			t.Fatal("the renderer failed, yet the bridge still uploaded a picture")
		}
	}
}

// TestAMermaidThatCannotBeParsedStaysAPreformattedBlock says the other fall back: a source
// the Go renderer refuses - one carrying no node - never reaches the renderer, and the
// block stands as its text with nothing uploaded.
func TestAMermaidThatCannotBeParsedStaysAPreformattedBlock(t *testing.T) {
	tg := &fakeTransport{}
	blocks := []map[string]any{
		{"type": "paragraph", "text": "the diagram follows"},
		{"type": "pre", "language": "mermaid", "text": "flowchart TD\n%% nothing to draw\n"},
	}
	out := uploadPhotoBlocks(context.Background(), tg, 42, blocks)
	if len(out) != 2 {
		t.Fatalf("kept blocks = %d, want the paragraph and the pre block the renderer refused", len(out))
	}
	kind, _ := out[1]["type"].(string)
	if kind != "pre" {
		t.Fatalf("kept kind = %q, want the preformatted block the mermaid stayed as", kind)
	}
	tg.mu.Lock()
	defer tg.mu.Unlock()
	for _, c := range tg.calls {
		if c == "uploadPhoto" {
			t.Fatal("an unparseable mermaid was uploaded instead of standing as text")
		}
	}
}
