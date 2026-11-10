package telegram

// A number at the head of a line is prose.
//
// The line a run carries about what its reader was not given opens with a count - "2 messages of this run
// were refused by the transport twice" - and the reading of the list-marker rule that stood before this
// change stripped that count off its front: a number followed by a space was taken for the marker of an
// ordered list, although markdown asks for a delimiter between the number and its item. The same rule ate the
// year a line opened with, and the number a bulleted item led with. A real marker is still a marker.
//
// openspec/changes/name-what-a-refused-delivery-lost, row 2.2.

import (
	"encoding/json"
	"strings"
	"testing"
)

func proseAfterRendering(t *testing.T, line string) string {
	t.Helper()
	out, err := json.Marshal(RichBlocksFromMarkdown(line, true, 4096))
	if err != nil {
		t.Fatalf("the rendered blocks do not read: %v", err)
	}
	return string(out)
}

func TestALineOpeningWithANumberKeepsItsNumber(t *testing.T) {
	for _, line := range []string{
		"2 messages of this run were refused by the transport twice and never reached this chat",
		"2026 is the year the bridge started counting blocks",
		"42 blocks were delivered before the answer",
	} {
		got := proseAfterRendering(t, line)
		if !strings.Contains(got, line) {
			t.Fatalf("the line did not arrive whole, and what it opened with is what goes missing:\nline: %q\ngot: %s", line, got)
		}
	}
	got := proseAfterRendering(t, "- 3 items were read while you waited")
	if !strings.Contains(got, "3 items were read while you waited") {
		t.Fatalf("the number a bulleted item led with was eaten: %s", got)
	}
}

func TestARealListMarkerIsStillStripped(t *testing.T) {
	for _, pair := range []struct{ line, kept string }{
		{"1. the first option", "the first option"},
		{"2) the second option", "the second option"},
		{"- the bullet", "the bullet"},
	} {
		got := proseAfterRendering(t, pair.line)
		if !strings.Contains(got, pair.kept) {
			t.Fatalf("the item did not arrive: %q -> %s", pair.line, got)
		}
		if strings.Contains(got, pair.line) {
			t.Fatalf("the marker survived where it should have been taken: %q -> %s", pair.line, got)
		}
	}
}
