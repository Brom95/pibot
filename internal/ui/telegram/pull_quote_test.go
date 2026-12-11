package telegram

// Row 1.5 of openspec/changes/telegram-rich-surfaces: a quotation that closes the answer and is short
// enough to read as a pull travels as a pull quotation carrying the agent's words; a quotation too long
// for the pull keeps the block shape it carries today, and a quotation with prose after it is not a
// closing quotation. No `>` stands in either shape's delivered text.

import (
	"strings"
	"testing"
)

func TestAClosingShortQuoteRendersAsAPull(t *testing.T) {
	blocks := RichBlocksFromMarkdown("the run settled\n\n> итог: работа завершена", true, 4096)
	last := blocks[len(blocks)-1]
	if last["type"] != "pullquote" {
		t.Fatalf("a closing short quote did not become a pull quotation: %#v", last)
	}
	plain := RichTextPlain(last["text"])
	if !strings.Contains(plain, "итог") || !strings.Contains(plain, "работа завершена") {
		t.Errorf("the pull quotation does not carry the quote's words: %q", plain)
	}
	if strings.Contains(plain, ">") {
		t.Errorf("the pull quotation left a > in its text: %q", plain)
	}
}

func TestALongClosingQuoteKeepsItsBlock(t *testing.T) {
	long := strings.Repeat("слово ", 80)
	blocks := RichBlocksFromMarkdown("> "+long, true, 4096)
	last := blocks[len(blocks)-1]
	if last["type"] != "blockquote" {
		t.Fatalf("a too-long closing quote became %v, want the blockquote it carries today", last["type"])
	}
}

func TestAQuoteFollowedByProseKeepsItsBlock(t *testing.T) {
	blocks := RichBlocksFromMarkdown("> short\n\nafter", true, 4096)
	last := blocks[len(blocks)-1]
	if last["type"] != "paragraph" {
		t.Fatalf("the answer did not end with its prose: %#v", last)
	}
	for _, blk := range blocks {
		if blk["type"] == "pullquote" {
			t.Fatalf("a quote with prose after it drew a pull quotation: %#v", blocks)
		}
	}
}
