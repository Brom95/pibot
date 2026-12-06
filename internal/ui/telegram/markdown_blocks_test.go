package telegram

// A quote becomes a block quotation, a rule divides or underlines, a table keeps the alignment the author
// marked, and a display formula becomes a formula block.
//
// Rows 5.1 to 5.4 of openspec/changes/render-agent-markdown-whole-in-telegram. Measured in this checkout on
// 2026-11-16 before these rows: a line opened with `>` reached the reader as a paragraph whose first character
// was `>`, a `---` on a line of its own was swallowed by the prose it followed or delivered as three dashes, a
// separator row's colons decided nothing about the cells under them, and `$$...$$` reached the reader with its
// dollars while a fence tagged `math` arrived as a code block whose language was the word `math`. The block names
// and fields here are the transport's own: blockquote with its blocks, heading with its size, divider, and
// mathematical_expression with its expression (reference/telegram/
// core_telegram_org_bots_api_rich_message_formatting_options.md, RichBlockBlockQuotation,
// RichBlockSectionHeading, RichBlockDivider, RichBlockMathematicalExpression, RichBlockTableCell.align).

import (
	"strings"
	"testing"
)

// listPlain reads what a list block says, walking its items: the transport's own RichTextPlain stops at a
// block's text and its nested blocks, and a list keeps its content under its items.
func listPlain(listBlock map[string]any) string {
	var b strings.Builder
	items, _ := listBlock["items"].([]any)
	for _, item := range items {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		b.WriteString(RichTextPlain(m["blocks"]))
	}
	return b.String()
}

func blockOfType(blocks []map[string]any, kind string) []map[string]any {
	var out []map[string]any
	for _, b := range blocks {
		if t, _ := b["type"].(string); t == kind {
			out = append(out, b)
		}
	}
	return out
}

func TestAQuotedLineBecomesAQuotationBlock(t *testing.T) {
	blocks := RichBlocksFromMarkdown("before\n\n> first line\n> second line\n\nafter", true, 4096)
	quotes := blockOfType(blocks, "blockquote")
	if len(quotes) != 1 {
		t.Fatalf("the two quoted lines did not become one block quotation: %#v", blocks)
	}
	text := RichTextPlain(quotes[0])
	if !strings.Contains(text, "first line") || !strings.Contains(text, "second line") {
		t.Errorf("the quotation does not carry both lines: %q", text)
	}
	if strings.Contains(text, ">") {
		t.Errorf("the quotation left a > in the delivered text: %q", text)
	}

	twoParagraphs := RichBlocksFromMarkdown("> one\n>\n> two", true, 4096)
	quotes = blockOfType(twoParagraphs, "blockquote")
	if len(quotes) != 1 {
		t.Fatalf("a quote of two paragraphs did not stay one block: %#v", twoParagraphs)
	}
	if inner, ok := quotes[0]["blocks"].([]map[string]any); ok && len(inner) != 2 {
		t.Errorf("the quotation holds %d blocks, wanted the two paragraphs it was written with", len(inner))
	}

	inside := RichBlocksFromMarkdown("- item one\n> quoted inside the item\n- item two", true, 4096)
	lists := blockOfType(inside, "list")
	if len(lists) == 0 {
		t.Fatalf("the list did not survive the quoted line: %#v", inside)
	}
	if len(blockOfType(inside, "blockquote")) != 0 {
		t.Errorf("a quoted line inside an item minted a top-level quotation: %#v", inside)
	}
	if text := listPlain(lists[0]); !strings.Contains(text, "quoted inside the item") || strings.Contains(text, ">") {
		t.Errorf("the quoted line did not stay inside the item: %q", text)
	}
}

func TestARuleDividesOrUnderlines(t *testing.T) {
	blocks := RichBlocksFromMarkdown("para one\n\n---\n\npara two", true, 4096)
	dividers := blockOfType(blocks, "divider")
	if len(dividers) != 1 {
		t.Fatalf("a rule on a line of its own minted no divider: %#v", blocks)
	}
	if len(blocks) != 3 {
		t.Errorf("the answer became %d blocks, wanted paragraph, divider, paragraph: %#v", len(blocks), blocks)
	}

	underlined := RichBlocksFromMarkdown("Sentence\n---\n", true, 4096)
	heads := blockOfType(underlined, "heading")
	if len(heads) != 1 {
		t.Fatalf("a rule under a paragraph made no heading: %#v", underlined)
	}
	if size, _ := heads[0]["size"].(int); size != 2 {
		t.Errorf("the underline --- made a heading of %v, wanted markdown's level 2", heads[0]["size"])
	}
	if text := RichTextPlain(heads[0]); text != "Sentence" || strings.Contains(RichTextPlain(underlined), "-") {
		t.Errorf("the underlined heading delivered %q or left dashes behind", text)
	}
	if len(blockOfType(underlined, "divider")) != 0 {
		t.Errorf("the underline also minted a divider: %#v", underlined)
	}

	double := RichBlocksFromMarkdown("Sentence\n===\n", true, 4096)
	heads = blockOfType(double, "heading")
	if len(heads) != 1 {
		t.Fatalf("a double rule under a paragraph made no heading: %#v", double)
	}
	if size, _ := heads[0]["size"].(int); size != 1 {
		t.Errorf("the underline === made a heading of %v, wanted markdown's level 1", heads[0]["size"])
	}
}

func TestATableKeepsTheMarkedAlignment(t *testing.T) {
	blocks := RichBlocksFromMarkdown("| left | centre | right |\n|:---|:---:|---:|\n| 1 | 2 | 3 |", true, 4096)
	tables := blockOfType(blocks, "table")
	if len(tables) != 1 {
		t.Fatalf("the answer became no table: %#v", blocks)
	}
	rows, ok := tables[0]["cells"].([][]any)
	if !ok || len(rows) != 2 {
		t.Fatalf("the table does not carry two rows: %#v", tables[0]["cells"])
	}
	want := []string{"left", "center", "right"}
	for r, row := range rows {
		for c, cell := range row {
			m, ok := cell.(map[string]any)
			if !ok {
				continue
			}
			if m["align"] != want[c] {
				t.Errorf("row %d cell %d carries align %#v, wanted %s", r, c, m["align"], want[c])
			}
			if r == 0 {
				if m["is_header"] != true {
					t.Errorf("the header cell %d lost is_header", c)
				}
			}
		}
	}
}

func TestADisplayFormulaBecomesAFormulaBlock(t *testing.T) {
	inline := RichBlocksFromMarkdown("note\n\n$$E=mc^2$$\n\nafter", true, 4096)
	math := blockOfType(inline, "mathematical_expression")
	if len(math) != 1 {
		t.Fatalf("$$...$$ on a line of its own minted no formula block: %#v", inline)
	}
	if math[0]["expression"] != "E=mc^2" {
		t.Errorf("the formula block carries %#v", math[0]["expression"])
	}

	fenced := RichBlocksFromMarkdown("```math\n\\int_0^1 x dx\n```", true, 4096)
	math = blockOfType(fenced, "mathematical_expression")
	if len(math) != 1 {
		t.Fatalf("a fence tagged math minted no formula block: %#v", fenced)
	}
	if !strings.Contains(StringOfField(math[0], "expression"), "\\int_0^1 x dx") {
		t.Errorf("the formula block does not carry the fenced expression: %#v", math[0])
	}
	for _, b := range fenced {
		if lang, _ := b["language"].(string); lang == "math" {
			t.Errorf("a block still carries the language math: %#v", b)
		}
	}
}

// StringOfField reads one string field of a block for a message.
func StringOfField(b map[string]any, field string) string {
	s, _ := b[field].(string)
	return s
}
