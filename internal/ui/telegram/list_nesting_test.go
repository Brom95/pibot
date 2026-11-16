package telegram

// A list inside a list stays a list of its own.
//
// Measured in this checkout on 2026-11-16: "- top\n  - child one\n  - child two" came out as one item whose
// paragraph text was "top\nchild one\nchild two" - the children lost their bullets, and a nested task item lost
// its box into its parent's. Telegram carries a list inside a list item's blocks, and the budget it states for
// nesting is what the renderer stays inside of.
//
// openspec/changes/render-agent-markdown-whole-in-telegram, rows 3.1, 3.2, 3.3.

import (
	"fmt"
	"strings"
	"testing"
)

func TestANestedListStaysAListOfItsOwn(t *testing.T) {
	answer := "- top\n  - child one\n  - child two\n- next top"
	items, kinds := oneListOrFail(t, answer)
	if len(items) != 2 {
		t.Fatalf("the children made %d items at the top level, want 2: %v", len(items), kinds)
	}
	if !strings.Contains(strings.Join(itemBlocks(t, items[0]), " | "), "top") {
		t.Fatalf("the parent item lost its own text: %v", itemBlocks(t, items[0]))
	}
	if strings.Contains(strings.Join(itemBlocks(t, items[0]), " | "), "child one") {
		t.Fatalf("the children were folded into the parent's paragraph: %v", itemBlocks(t, items[0]))
	}
	child := nestedListInItem(t, items[0])
	if len(child) != 1 {
		t.Fatalf("the parent item carries %d nested lists, want one", len(child))
	}
	var texts []string
	for _, raw := range child[0]["items"].([]any) {
		it := raw.(map[string]any)
		for _, b := range blocksOf(it) {
			texts = append(texts, fmt.Sprintf("%v", b["text"]))
		}
	}
	if len(texts) != 2 || texts[0] != "child one" || texts[1] != "child two" {
		t.Fatalf("the nested list carries %v, want [child one child two]", texts)
	}
	// The nested list of a nested item is still a list: three levels deep.
	deepAnswer := "- one\n  - two\n    - three"
	deep := RichBlocksFromMarkdown(deepAnswer, true, 4096)
	level2 := nestedListInItem(t, listItemsOf(t, deepAnswer)[0])
	if len(level2) != 1 {
		t.Fatalf("the second level did not arrive as a list: %v", level2)
	}
	threeLevel := nestedListInItem(t, firstItemOfList(t, level2[0]))
	if len(threeLevel) != 1 {
		t.Fatalf("the third level did not arrive as a list: %v", threeLevel)
	}
	joined := fmt.Sprint(deep)
	if !strings.Contains(joined, "three") {
		t.Fatalf("the deepest item is missing: %s", joined)
	}
}

func TestANestedOrderedNumberingIsItsOwn(t *testing.T) {
	answer := "1. top\n   1. first child\n   2. second child\n2. next top"
	items, kinds := oneListOrFail(t, answer)
	if len(items) != 2 {
		t.Fatalf("the nested items made %d items at the top: %v", len(items), kinds)
	}
	if got := itemValues(t, items); fmt.Sprint(got) != "[1 2]" {
		t.Fatalf("the top level carries %v, want [1 2]", got)
	}
	child := nestedListInItem(t, items[0])
	if len(child) != 1 {
		t.Fatalf("the parent carries %d nested lists, want one", len(child))
	}
	var values []int
	for _, raw := range child[0]["items"].([]any) {
		it := raw.(map[string]any)
		v, ok := it["value"].(int)
		if !ok {
			t.Fatalf("a nested ordered item carries no number: %v", it)
		}
		values = append(values, v)
	}
	if fmt.Sprint(values) != "[1 2]" {
		t.Fatalf("the nested list carries %v, want its own [1 2]", values)
	}
}

func TestANestedTaskItemCarriesItsOwnCheckbox(t *testing.T) {
	answer := "- [x] parent task\n  - [ ] child task"
	items, kinds := oneListOrFail(t, answer)
	if len(items) != 1 {
		t.Fatalf("the child made a second top-level item: %v", kinds)
	}
	if checked, _ := items[0]["is_checked"].(bool); !checked {
		t.Fatalf("the parent's box changed: %v", items[0])
	}
	child := nestedListInItem(t, items[0])
	if len(child) != 1 {
		t.Fatalf("the child task is not an item of a nested list: %v", child)
	}
	it := child[0]["items"].([]any)[0].(map[string]any)
	if has, _ := it["has_checkbox"].(bool); !has {
		t.Fatalf("the child task carries no checkbox: %v", it)
	}
	if checked, _ := it["is_checked"].(bool); checked {
		t.Fatalf("the child's open box reads checked: %v", it)
	}
}

func TestANestedListDeeperThanTheRendererAllowsLosesNoItem(t *testing.T) {
	// Ten levels of bullets, each naming the level it is at.
	var lines []string
	for i := 1; i <= 10; i++ {
		lines = append(lines, strings.Repeat("  ", i-1)+"- level "+fmt.Sprint(i))
	}
	answer := strings.Join(lines, "\n")
	blocks := RichBlocksFromMarkdown(answer, true, 4096)
	if len(blocks) == 0 {
		t.Fatalf("a deeply nested list delivered nothing")
	}
	whole := fmt.Sprint(blocks)
	for i := 1; i <= 10; i++ {
		if !strings.Contains(whole, "level "+fmt.Sprint(i)) {
			t.Fatalf("level %d is missing from the payload: %s", i, whole)
		}
	}
	if deep := deepestListDepth(blocks, 0); deep > listNestingMax {
		t.Fatalf("the payload nests %d list levels, past the %d the renderer allows", deep, listNestingMax)
	}
	// The levels past the ceiling reach the reader with the marker they were written with.
	if !strings.Contains(whole, "- level") {
		t.Fatalf("the items past the ceiling carry neither their nesting nor their marker: %s", whole)
	}
}

// deepestListDepth counts the deepest chain of nested list blocks in a payload.
func deepestListDepth(blocks []map[string]any, depth int) int {
	best := depth
	for _, b := range blocks {
		if b["type"] != "list" {
			continue
		}
		childDepth := depth + 1
		for _, raw := range b["items"].([]any) {
			it := raw.(map[string]any)
			inner := deepestListDepth(blocksOfMap(it), childDepth)
			if inner > best {
				best = inner
			}
		}
	}
	return best
}

// blocksOf returns the blocks a list item carries as maps.
func blocksOf(item map[string]any) []map[string]any {
	switch nested := item["blocks"].(type) {
	case []map[string]any:
		return nested
	case []any:
		var out []map[string]any
		for _, b := range nested {
			if m, ok := b.(map[string]any); ok {
				out = append(out, m)
			}
		}
		return out
	}
	return nil
}

func blocksOfMap(item map[string]any) []map[string]any { return blocksOf(item) }

// nestedListInItem returns the list blocks one item carries.
func nestedListInItem(t *testing.T, item map[string]any) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, b := range blocksOf(item) {
		if b["type"] == "list" {
			out = append(out, b)
		}
	}
	return out
}

// firstItemOfList returns the first item of a list block.
func firstItemOfList(t *testing.T, listBlock map[string]any) map[string]any {
	t.Helper()
	raw, _ := listBlock["items"].([]any)
	if len(raw) == 0 {
		t.Fatalf("a list block carries no items: %v", listBlock)
	}
	return raw[0].(map[string]any)
}
