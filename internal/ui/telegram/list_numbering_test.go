package telegram

// An ordered list keeps the numbers the agent wrote.
//
// Measured in this checkout on 2026-11-16: a list running to twelve items came out as a two-item list plus a
// paragraph whose text was "ten\neleven", because ParseListItem read only a one-digit marker and the prose path
// then stripped the marker it had not read as a list marker. And a list the agent opened at "3." arrived starting
// at 1, because the number an item carried was its position and not the agent's.
//
// openspec/changes/render-agent-markdown-whole-in-telegram, rows 1.1 and 1.2.

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// listItemsOf renders one answer and returns the items of the single list block it produced.
func listItemsOf(t *testing.T, answer string) []map[string]any {
	t.Helper()
	blocks := RichBlocksFromMarkdown(answer, true, 4096)
	var lists []map[string]any
	var others []string
	for _, b := range blocks {
		if b["type"] == "list" {
			lists = append(lists, b)
			continue
		}
		others = append(others, fmt.Sprintf("%s:%v", b["type"], b["text"]))
	}
	if len(lists) != 1 {
		t.Fatalf("want one list block, got %d; the rest of the answer came out as %v", len(lists), others)
	}
	raw, ok := lists[0]["items"].([]any)
	if !ok {
		t.Fatalf("the list block carries no items: %v", lists[0]["items"])
	}
	items := make([]map[string]any, 0, len(raw))
	for _, it := range raw {
		m, ok := it.(map[string]any)
		if !ok {
			t.Fatalf("a list item is not a block: %T", it)
		}
		items = append(items, m)
	}
	return items
}

func itemValues(t *testing.T, items []map[string]any) []int {
	t.Helper()
	values := make([]int, 0, len(items))
	for i, it := range items {
		v, ok := it["value"]
		if !ok {
			t.Fatalf("item %d carries no number; the block is %v", i+1, it)
		}
		n, ok := v.(int)
		if !ok {
			t.Fatalf("item %d carries %T for its number, want int", i+1, v)
		}
		values = append(values, n)
	}
	return values
}

func TestAnOrderedMarkerOfAnyWidthIsAListMarker(t *testing.T) {
	var lines []string
	for i := 1; i <= 12; i++ {
		lines = append(lines, fmt.Sprintf("%d. step %d", i, i))
	}
	items := listItemsOf(t, strings.Join(lines, "\n"))
	if len(items) != 12 {
		t.Fatalf("a twelve-item list arrived with %d items, want 12: %v", len(items), items)
	}
	got := itemValues(t, items)
	for i, v := range got {
		if v != i+1 {
			t.Fatalf("item %d carries %d: %v", i+1, v, got)
		}
	}
}

func TestAListStartsWhereTheAgentStarted(t *testing.T) {
	items := listItemsOf(t, "3. third step\n4. fourth step\n5. fifth step")
	got := itemValues(t, items)
	want := []int{3, 4, 5}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("a list opened at 3. carries %v, want %v", got, want)
	}
	for i, it := range items {
		if ty, _ := it["type"].(string); ty != "1" {
			t.Fatalf("item %d carries the label type %q, want the decimal %q", i+1, ty, "1")
		}
	}
}

func TestALaterMarkerDoesNotRestartTheCounting(t *testing.T) {
	// An answer that writes "1." on every item is the common shape; the reader is owed 1, 2, 3.
	items := listItemsOf(t, "1. one\n1. two\n1. three")
	if got := itemValues(t, items); fmt.Sprint(got) != "[1 2 3]" {
		t.Fatalf("items all written 1. carry %v, want [1 2 3]", got)
	}
	// A list whose later markers jump about still counts one past the item before it.
	items = listItemsOf(t, "1. one\n5. five\n2. two")
	if got := itemValues(t, items); fmt.Sprint(got) != "[1 2 3]" {
		t.Fatalf("markers 1. 5. 2. carry %v, want [1 2 3]", got)
	}
}

func TestParseListItemReadsAMarkerOfAnyWidth(t *testing.T) {
	for _, tc := range []struct {
		line string
		want int
	}{{"10. ten", 10}, {"11. eleven", 11}, {"99. ninety-nine", 99}, {"3) third", 3}} {
		item, ok := ParseListItem(tc.line)
		if !ok || !item.Ordered {
			t.Fatalf("%q is an ordered list item and was refused: ok=%v item=%+v", tc.line, ok, item)
		}
		if item.Number != tc.want {
			t.Fatalf("%q reports the marker number %d, want %d", tc.line, item.Number, tc.want)
		}
		if item.Text == "" || strings.HasPrefix(item.Text, ".") {
			t.Fatalf("%q kept its marker in the item text %q", tc.line, item.Text)
		}
	}
	for _, line := range []string{"10 things were refused", "2026 is the year", "1.no space", "12."} {
		if item, ok := ParseListItem(line); ok {
			t.Fatalf("%q is prose, not a list item, and parsed as %+v", line, item)
		}
	}
}

func TestAProseLineKeepsTheNumberAtItsHead(t *testing.T) {
	// A line that is prose keeps its digits: the marker rule has one home, and the prose path does not
	// strip what the list path did not accept.
	answer := "10 things were refused by the transport\n\n2026 is the year the bridge started counting blocks"
	blocks := RichBlocksFromMarkdown(answer, true, 4096)
	if len(blocks) == 0 {
		t.Fatalf("the answer delivered nothing")
	}
	joined, err := json.Marshal(blocks)
	if err != nil {
		t.Fatalf("the rendered blocks do not read: %v", err)
	}
	for _, want := range []string{"10 things were refused", "2026 is the year"} {
		if !strings.Contains(string(joined), want) {
			t.Fatalf("the number at the head of a prose line was eaten: %q missing from %s", want, joined)
		}
	}
}

func TestThePlainPathKeepsTheNumberOfAnOrderedItem(t *testing.T) {
	// The plain message and the text-only fallback have no list block to carry a number, so the number has
	// to stay in the text. Today this path reads the marker with its own rule and strips it: an answer
	// pushed down to a plain message arrives with its items unnumbered.
	for _, pair := range []struct{ line, want string }{
		{"10. ten things were refused", `10\. ten things were refused`},
		{"1. the first option", `1\. the first option`},
		{"2) the second option", `2\) the second option`},
	} {
		got := ToTelegram(pair.line)
		if got != pair.want {
			t.Fatalf("ToTelegram(%q) = %q, want the number kept as %q", pair.line, got, pair.want)
		}
	}
	// A bullet is a bullet: the marker the transport draws as a box is taken out of plain text, as it is today.
	if got := ToTelegram("- the bullet"); got != `\- the bullet` && got != "the bullet" {
		t.Fatalf("ToTelegram of a bullet line came out as %q", got)
	}
}

func TestTheTextFallbackKeepsTheNumbersItStripsMarkersFrom(t *testing.T) {
	// The same rule in the second prose reader: StripMarkdown removes the marker of a bulleted item and
	// keeps the number of a numbered one, because only one of the two has a block to live in.
	got := StripMarkdown("- a bullet line\n10. ten of them")
	if !strings.Contains(got, "10. ten of them") {
		t.Fatalf("StripMarkdown ate the number: %q", got)
	}
	if strings.Contains(got, "- a bullet") {
		t.Fatalf("StripMarkdown kept a bullet marker: %q", got)
	}
}
