package telegram

// One list item stays one item when its line runs over.
//
// Measured in this checkout on 2026-11-16: "1. first item\n\n   a paragraph inside item one\n\n2. second item"
// came out as two list blocks with value 1 and value 1 - the paragraph at the head of the second item's line
// ended the run and the numbering started again, so the reader saw "1." twice for a list of two. An indented
// tail line did the same.
//
// openspec/changes/render-agent-markdown-whole-in-telegram, rows 2.1, 2.2, 2.3, 2.4.

import (
	"fmt"
	"strings"
	"testing"
)

// itemBlocks returns the blocks one list item carries, as "type:text" strings, in order.
func itemBlocks(t *testing.T, item map[string]any) []string {
	t.Helper()
	var out []string
	switch nested := item["blocks"].(type) {
	case []any:
		for _, b := range nested {
			m := b.(map[string]any)
			out = append(out, fmt.Sprintf("%v:%v", m["type"], m["text"]))
		}
	case []map[string]any:
		for _, m := range nested {
			out = append(out, fmt.Sprintf("%v:%v", m["type"], m["text"]))
		}
	default:
		t.Fatalf("a list item carries %T where the blocks it carries were expected", item["blocks"])
	}
	return out
}

func oneListOrFail(t *testing.T, answer string) ([]map[string]any, []string) {
	t.Helper()
	blocks := RichBlocksFromMarkdown(answer, true, 4096)
	var kinds []string
	n := 0
	for _, b := range blocks {
		kinds = append(kinds, fmt.Sprintf("%v:%v", b["type"], b["text"]))
		if b["type"] == "list" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("want one list block, got %d for %q, the whole answer came out as %v", n, answer, kinds)
	}
	items := listItemsOf(t, answer)
	return items, kinds
}

func TestAnIndentedTailBelongsToTheItemItContinues(t *testing.T) {
	for _, answer := range []string{
		"1. first item that is long\n   and a tail line indented\n2. second item",
		"1. first item that is long\nand a tail line at the margin\n2. second item",
	} {
		items, kinds := oneListOrFail(t, answer)
		if len(items) != 2 {
			t.Fatalf("the wrapped item made %d items, want 2: %v", len(items), kinds)
		}
		if got := itemValues(t, items); fmt.Sprint(got) != "[1 2]" {
			t.Fatalf("a wrapped item restarted the counting: %v", got)
		}
		blocks := itemBlocks(t, items[0])
		joined := strings.Join(blocks, " | ")
		for _, want := range []string{"first item that is long", "tail line"} {
			if !strings.Contains(joined, want) {
				t.Fatalf("the item lost %q; it carries %v", want, blocks)
			}
		}
	}
}

func TestAParagraphInsideAnItemKeepsTheListCounting(t *testing.T) {
	answer := "1. first item\n\n   a paragraph inside item one\n\n2. second item"
	items, kinds := oneListOrFail(t, answer)
	if len(items) != 2 {
		t.Fatalf("the paragraph inside the item split the list into %d items: %v", len(items), kinds)
	}
	if got := itemValues(t, items); fmt.Sprint(got) != "[1 2]" {
		t.Fatalf("the item after a paragraph inside an item carries %v, want [1 2]", got)
	}
	blocks := itemBlocks(t, items[0])
	if !strings.Contains(strings.Join(blocks, " | "), "a paragraph inside item one") {
		t.Fatalf("the paragraph is not carried inside the item: %v", blocks)
	}
	for _, k := range kinds {
		if strings.HasPrefix(k, "paragraph:") && strings.Contains(k, "a paragraph inside item one") {
			t.Fatalf("the paragraph reached the top level instead of the item: %v", kinds)
		}
	}
}

func TestALineAtTheMarginAfterABlankLineEndsTheRun(t *testing.T) {
	answer := "1. one\n\nprose at the margin carries on\n\n2. two"
	blocks := RichBlocksFromMarkdown(answer, true, 4096)
	var kinds []string
	for _, b := range blocks {
		kinds = append(kinds, fmt.Sprintf("%v:%v", b["type"], b["text"]))
	}
	if len(kinds) != 3 || !strings.HasPrefix(kinds[0], "list:") || !strings.HasPrefix(kinds[1], "paragraph:") || !strings.HasPrefix(kinds[2], "list:") {
		t.Fatalf("the run did not end at a margin paragraph and prose did not resume as prose: %v", kinds)
	}
	if !strings.Contains(kinds[1], "prose at the margin carries on") {
		t.Fatalf("the prose paragraph lost its text: %v", kinds)
	}
	// The second list starts where the agent wrote it, so the reader still reads 1 and 2.
	second := blocks[2]["items"].([]any)[0].(map[string]any)
	if v, _ := second["value"].(int); v != 2 {
		t.Fatalf("the list after the paragraph carries %v where the agent wrote 2: %v", v, kinds)
	}
}

func TestATaskItemThatRunsOverKeepsOneCheckbox(t *testing.T) {
	for _, answer := range []string{
		"- [x] buy the milk\n     and the bread",
		"- [x] buy the milk\nand the bread",
	} {
		items, kinds := oneListOrFail(t, answer)
		if len(items) != 1 {
			t.Fatalf("the wrapped task item made %d items: %v", len(items), kinds)
		}
		it := items[0]
		if has, _ := it["has_checkbox"].(bool); !has {
			t.Fatalf("the item lost its checkbox: %v", it)
		}
		if checked, _ := it["is_checked"].(bool); !checked {
			t.Fatalf("the continuation line changed the box to unchecked: %v", it)
		}
		joined := strings.Join(itemBlocks(t, it), " | ")
		if !strings.Contains(joined, "buy the milk") || !strings.Contains(joined, "and the bread") {
			t.Fatalf("the item carries %q, want both lines", joined)
		}
	}
}
