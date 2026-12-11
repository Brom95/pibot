package telegram

// Every inline marker the agent writes mints its run; an identifier written with underscores does not.
//
// Measured in this checkout on 2026-11-16, before this row: the resolver knew bold, underline and italic, so
// "~~struck~~", "||spoiler||" and "==marked==" reached the reader with their double characters still in the
// sentence - the markers were not eaten here, they were simply never read, which is the other way a construct
// dies. Row 4.3 of openspec/changes/render-agent-markdown-whole-in-telegram asks for each marker to become its
// run with no marker character left, and for the CommonMark flank test to keep deciding which `_` runs delimit:
// snake_case_name inside a list item is an identifier the agent named, not emphasis it asked for.

import (
	"strings"
	"testing"
)

// emphasisRunTypes lists every run type one rich text value carries, whatever nesting it sits in.
func emphasisRunTypes(v any) []string {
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
			if t, ok := val["type"].(string); ok {
				out = append(out, t)
			}
			if text, ok := val["text"]; ok {
				walk(text)
			}
		}
	}
	walk(v)
	return out
}

// emphasisPlainText joins the plain text one rich text value carries.
func emphasisPlainText(v any) string {
	var b strings.Builder
	var walk func(any)
	walk = func(x any) {
		switch val := x.(type) {
		case string:
			b.WriteString(val)
		case []any:
			for _, run := range val {
				walk(run)
			}
		case []map[string]any:
			for _, run := range val {
				walk(run)
			}
		case map[string]any:
			if text, ok := val["text"]; ok {
				walk(text)
			}
		}
	}
	walk(v)
	return b.String()
}

func TestEmphasisRunsArriveFromEveryMarker(t *testing.T) {
	cases := []struct {
		markdown string
		runType  string
		content  string
	}{
		{"_italic_", "italic", "italic"},
		{"__underline__", "underline", "underline"},
		{"~~struck~~", "strikethrough", "struck"},
		{"||spoiler||", "spoiler", "spoiler"},
		{"==marked==", "marked", "marked"},
	}
	for _, tc := range cases {
		got := InlineRich(tc.markdown)
		run, ok := got.(map[string]any)
		if !ok {
			t.Errorf("%s did not mint one run, it came back as %#v", tc.markdown, got)
			continue
		}
		if run["type"] != tc.runType {
			t.Errorf("%s minted %v, wanted a %s run: %#v", tc.markdown, run["type"], tc.runType, run)
		}
		if text := emphasisPlainText(run); text != tc.content {
			t.Errorf("%s carried %q, wanted the content %q with no marker left", tc.markdown, text, tc.content)
		}
		for _, marker := range []string{"_", "~", "|", "="} {
			if strings.Contains(emphasisPlainText(run), marker) {
				t.Errorf("%s left a %s in the delivered text %q", tc.markdown, marker, emphasisPlainText(run))
			}
		}
	}
}

// TestAMarkedSentenceTravelsAsAMarkedRunInItsParagraph guards the answer's own path, not the resolver's:
// the paragraph a marked sentence sits in carries a marked run - the shape the transport styles as
// RichTextMarked - and no `=` stands anywhere in the delivered text. Row 1.1 of
// openspec/changes/telegram-rich-surfaces states this presence.
func TestAMarkedSentenceTravelsAsAMarkedRunInItsParagraph(t *testing.T) {
	blocks := RichBlocksFromMarkdown("before ==marked== after", true, 4096)
	if len(blocks) != 1 {
		t.Fatalf("the answer did not become one paragraph: %#v", blocks)
	}
	found := false
	for _, runType := range emphasisRunTypes(blocks[0]["text"]) {
		if runType == "marked" {
			found = true
		}
	}
	if !found {
		t.Errorf("the paragraph carries no marked run: %#v", blocks[0])
	}
	if plain := emphasisPlainText(blocks[0]["text"]); strings.Contains(plain, "=") {
		t.Errorf("the delivered text left an = in it: %q", plain)
	}
}

func TestAnUnderscoreIdentifierStaysLiteralInsideAList(t *testing.T) {
	blocks := RichBlocksFromMarkdown("1. call snake_case_name first\n2. second item", true, 4096)
	if len(blocks) != 1 {
		t.Fatalf("the answer did not become one list block: %#v", blocks)
	}
	var all []any
	if items, ok := blocks[0]["items"].([]any); ok {
		for _, item := range items {
			if m, ok := item.(map[string]any); ok {
				all = append(all, m["blocks"])
			}
		}
	}
	joined := ""
	for _, b := range all {
		joined += emphasisPlainText(b)
	}
	if !strings.Contains(joined, "snake_case_name") {
		t.Errorf("the identifier did not arrive whole: %q", joined)
	}
	for _, b := range all {
		for _, runType := range emphasisRunTypes(b) {
			if runType == "italic" || runType == "underline" {
				t.Errorf("an emphasis run was minted inside the list item (%s), delivered text: %q", runType, joined)
			}
		}
	}
}
