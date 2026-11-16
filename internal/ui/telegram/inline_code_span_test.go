package telegram

// A backtick span reaches the reader as code.
//
// Measured in this checkout on 2026-11-16: prose lost inline code to the stripping pass, so "run `go test`"
// arrived as the sentence "run go test" with nothing monowidth about it - the markers went and no run came. Row
// 4.2 of openspec/changes/render-agent-markdown-whole-in-telegram asks for the span to become a code run in a
// paragraph, a heading and a list item, carrying its content verbatim: markup characters inside a code span are
// content, never markup.

import (
	"reflect"
	"strings"
	"testing"
)

// codeRunsWithText returns the code runs one rich text value carries, in order, whatever nesting they sit in.
func codeRunsWithText(t *testing.T, v any) []string {
	t.Helper()
	var out []string
	var walk func(any)
	walk = func(x any) {
		switch val := x.(type) {
		case string:
		case []any:
			for _, run := range val {
				walk(run)
			}
		case []map[string]any:
			for _, run := range val {
				walk(run)
			}
		case map[string]any:
			if kind, _ := val["type"].(string); kind == "code" {
				if text, ok := val["text"].(string); ok {
					out = append(out, text)
				} else {
					t.Fatalf("a code run carries its text as %T, want a string: %v", val["text"], val)
				}
			}
			for _, key := range []string{"text", "blocks"} {
				if inner, ok := val[key]; ok {
					walk(inner)
				}
			}
		}
	}
	walk(v)
	return out
}

// textOfRichValue is the words a rich text value says, with every marker gone.
func textOfRichValue(v any) string {
	switch val := v.(type) {
	case string:
		return val
	case []any:
		var b strings.Builder
		for _, run := range val {
			b.WriteString(textOfRichValue(run))
		}
		return b.String()
	case []map[string]any:
		var b strings.Builder
		for _, run := range val {
			b.WriteString(textOfRichValue(run))
		}
		return b.String()
	case map[string]any:
		if inner, ok := val["text"]; ok {
			return textOfRichValue(inner)
		}
		if inner, ok := val["blocks"]; ok {
			return textOfRichValue(inner)
		}
	}
	return ""
}

func TestACodeSpanReachesTheReaderAsCode(t *testing.T) {
	// A paragraph: two spans, one of them full of characters that would be markup outside the span.
	blocks := RichBlocksFromMarkdown("run `git status --short` before `a*b_c` ships", true, 4096)
	if len(blocks) != 1 || blocks[0]["type"] != "paragraph" {
		t.Fatalf("the sentence arrived as %v, want one paragraph block", blocks)
	}
	if got := codeRunsWithText(t, blocks[0]["text"]); !reflect.DeepEqual(got, []string{"git status --short", "a*b_c"}) {
		t.Fatalf("the paragraph carries code runs %v, want [git status --short a*b_c]", got)
	}
	if strings.Contains(textOfRichValue(blocks[0]["text"]), "`") {
		t.Fatalf("a backtick survived into the text the reader is shown: %q", textOfRichValue(blocks[0]["text"]))
	}

	// A heading carries the same kind of run.
	head := RichBlocksFromMarkdown("## Section with `make test` inside", true, 4096)
	if len(head) != 1 || head[0]["type"] != "heading" {
		t.Fatalf("the heading arrived as %v", head)
	}
	if got := codeRunsWithText(t, head[0]["text"]); !reflect.DeepEqual(got, []string{"make test"}) {
		t.Fatalf("the heading carries code runs %v, want [make test]", got)
	}

	// And a list item: the run sits inside the item's own paragraph, beside the words around it.
	list := RichBlocksFromMarkdown("- run `go test ./...` first\n- second item", true, 4096)
	if len(list) != 1 || list[0]["type"] != "list" {
		t.Fatalf("the items arrived as %v, want one list block", list)
	}
	items, _ := list[0]["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("the list carries %d items, want two", len(items))
	}
	item, _ := items[0].(map[string]any)
	if item == nil {
		t.Fatalf("the first item is %v, want a block", items[0])
	}
	itemBlocks, _ := item["blocks"].([]map[string]any)
	if len(itemBlocks) != 1 {
		t.Fatalf("the item's paragraphs are %v, want one", itemBlocks)
	}
	if got := codeRunsWithText(t, itemBlocks[0]["text"]); !reflect.DeepEqual(got, []string{"go test ./..."}) {
		t.Fatalf("the item carries code runs %v, want [go test ./...]", got)
	}
	// The words the agent wrote around the span are not eaten by it.
	if got := textOfRichValue(itemBlocks[0]["text"]); got != "run go test ./... first" {
		t.Fatalf("the item reads %q, want its words around the span kept", got)
	}
}
