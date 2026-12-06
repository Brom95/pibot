package telegram

// A link keeps its address, an image keeps no marker, a formula is only a formula when it reads as one, and a
// footnote is a pair.
//
// Row 4.4 to 4.7 of openspec/changes/render-agent-markdown-whole-in-telegram. Measured in this checkout on
// 2026-11-16 before these rows: the resolver knew bold, italic, underline, strikethrough, spoiler, marked and
// code, so a markdown link reached the reader as its label with the address gone, an image arrived with its
// brackets and exclamation still in the sentence, a pair of dollars minted nothing, and a footnote marker was
// literal text with its definition line delivered as a paragraph of its own. The shapes minted here are the ones
// the transport's own reference states for RichTextUrl, RichTextMathematicalExpression, RichTextReference and
// RichTextReferenceLink (reference/telegram/core_telegram_org_bots_api_rich_message_formatting_options.md).

import (
	"strings"
	"testing"
)

// runFieldsOf lists every run of one type a rich text value carries, with its fields, whatever nesting it sits
// in. emphasisRunTypes and emphasisPlainText in emphasis_inline_test.go do the shallow halves.
func runFieldsOf(v any, runType string) []map[string]any {
	var out []map[string]any
	var walk func(any)
	walk = func(x any) {
		switch val := x.(type) {
		case []any:
			for _, run := range val {
				walk(run)
			}
		case []map[string]any:
			for _, run := range val {
				walk(run)
			}
		case map[string]any:
			if t, ok := val["type"].(string); ok && t == runType {
				out = append(out, val)
			}
			if text, ok := val["text"]; ok {
				walk(text)
			}
			if blocks, ok := val["blocks"]; ok {
				walk(blocks)
			}
			if items, ok := val["items"].([]any); ok {
				walk(items)
			}
		}
	}
	walk(v)
	return out
}

func TestALinkKeepsTheAddressItCarries(t *testing.T) {
	got := InlineRich("read [the design](https://example.org/design) first")
	links := runFieldsOf(got, "url")
	if len(links) != 1 {
		t.Fatalf("no url run was minted from a markdown link: %#v", got)
	}
	if links[0]["url"] != "https://example.org/design" {
		t.Errorf("the url run carries %#v as its address, wanted the address beside the label", links[0]["url"])
	}
	if text := emphasisPlainText(links[0]["text"]); text != "the design" {
		t.Errorf("the link's label arrived as %q, wanted the design", text)
	}
	for _, marker := range []string{"[", "]", "("} {
		if strings.Contains(emphasisPlainText(got), marker) {
			t.Errorf("the link left a %s in the delivered text %q", marker, emphasisPlainText(got))
		}
	}
	bare := InlineRich("read https://example.org/plain first")
	if len(runFieldsOf(bare, "url")) != 0 {
		t.Errorf("a bare address minted a link run: %#v", bare)
	}
	if text := emphasisPlainText(bare); !strings.Contains(text, "https://example.org/plain") {
		t.Errorf("a bare address did not arrive unchanged in the text: %q", text)
	}
}

func TestAnImageLinkLeavesNoStrayMarker(t *testing.T) {
	withLabel := InlineRich("look at ![a chart](https://example.org/c.png) now")
	if text := emphasisPlainText(withLabel); !strings.Contains(text, "a chart") {
		t.Errorf("the image description did not arrive: %q", text)
	}
	for _, marker := range []string{"!", "[", "]", "("} {
		if strings.Contains(emphasisPlainText(withLabel), marker) {
			t.Errorf("the image link left a %s in the delivered text %q", marker, emphasisPlainText(withLabel))
		}
	}
	bareLabel := InlineRich("look at ![](https://example.org/c.png) now")
	if text := emphasisPlainText(bareLabel); !strings.Contains(text, "https://example.org/c.png") {
		t.Errorf("an image with no description did not deliver its address: %q", text)
	}
	for _, marker := range []string{"!", "[", "]", "(", ")"} {
		if strings.Contains(emphasisPlainText(bareLabel), marker) {
			t.Errorf("the image link left a %s in the delivered text %q", marker, emphasisPlainText(bareLabel))
		}
	}
}

func TestAFormulaIsOnlyAFormulaWhenItReadsAsOne(t *testing.T) {
	got := InlineRich("note that $E=mc^2$ holds")
	math := runFieldsOf(got, "mathematical_expression")
	if len(math) != 1 {
		t.Fatalf("no formula run was minted from $E=mc^2$: %#v", got)
	}
	if math[0]["expression"] != "E=mc^2" {
		t.Errorf("the formula carries %#v, wanted the expression with no dollars", math[0]["expression"])
	}
	money := emphasisPlainText(InlineRich("It costs $5 and $6 today."))
	if !strings.Contains(money, "$5") || !strings.Contains(money, "$6") {
		t.Errorf("money lost a dollar sign: %q", money)
	}
	if len(runFieldsOf(InlineRich("It costs $5 and $6 today."), "mathematical_expression")) != 0 {
		t.Errorf("a formula was minted from money: %q", money)
	}
	unclosed := emphasisPlainText(InlineRich("an unclosed $x formula here"))
	if !strings.Contains(unclosed, "$x") {
		t.Errorf("an unclosed dollar did not stay in the text: %q", unclosed)
	}
}

func TestAFootnoteLinksToItsNoteAndBack(t *testing.T) {
	blocks := RichBlocksFromMarkdown("Body text[^1] sits here.\n\n[^1]: The note body.\n", true, 4096)
	links := runFieldsOf(blocks, "reference_link")
	if len(links) != 1 {
		t.Fatalf("the marker [^1] minted no reference_link: %#v", blocks)
	}
	if name, _ := links[0]["reference_name"].(string); name != "1" {
		t.Errorf("the link points at reference %#v, wanted the id the marker carried", links[0]["reference_name"])
	}
	if text := emphasisPlainText(links[0]["text"]); !strings.Contains(text, "1") {
		t.Errorf("the link is not numbered: %q", text)
	}
	refs := runFieldsOf(blocks, "reference")
	if len(refs) != 1 {
		t.Fatalf("the definition line minted no reference: %#v", blocks)
	}
	if text := emphasisPlainText(refs[0]["text"]); !strings.Contains(text, "The note body") {
		t.Errorf("the reference does not carry its note: %q", text)
	}
	all := ""
	for _, b := range blocks {
		all += emphasisPlainText(b)
	}
	if strings.Contains(all, "[^1]") {
		t.Errorf("a marker or a definition line was delivered as written: %q", all)
	}
}

func TestAFootnoteWithNoNoteStaysText(t *testing.T) {
	blocks := RichBlocksFromMarkdown("Body text[^7] sits here.", true, 4096)
	if len(runFieldsOf(blocks, "reference_link")) != 0 {
		t.Errorf("a marker with no definition minted a link: %#v", blocks)
	}
	all := ""
	for _, b := range blocks {
		all += emphasisPlainText(b)
	}
	if !strings.Contains(all, "[^7]") {
		t.Errorf("a marker with no definition was not delivered as written: %q", all)
	}
}
