package telegram

import "testing"

// TestTableRowAndTableCellsCoverBothCopies pins the behavior of the two copies this consolidates: the
// renderer's, which trimmed the line before stripping the wrapping pipes, and the stripper's, which
// did not. The one utility behaves like the stricter one, so an indented row is a row.
func TestTableRowAndTableCellsCoverBothCopies(t *testing.T) {
	for _, line := range []string{"| a | b |", "  | a | b |  ", "|", "|---|:-:|"} {
		if !IsTableRow(line) {
			t.Errorf("IsTableRow(%q) = false, want a row", line)
		}
	}
	for _, line := range []string{"a | b", "pipe | here", ""} {
		if IsTableRow(line) {
			t.Errorf("IsTableRow(%q) = true, want no row", line)
		}
	}
	if got := TableCells("  | a | b |  "); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Errorf("TableCells on an indented row = %q, want [a b]", got)
	}
	if got := TableCells("| --- | :-- |"); len(got) != 2 || got[0] != "---" || got[1] != ":--" {
		t.Errorf("TableCells on a separator row = %q, want [--- :--]", got)
	}
	if got := TableCells("|"); len(got) != 0 {
		t.Errorf("TableCells on a lone pipe = %q, want no cells", got)
	}
}

// TestIsFenceStartPinsTheFenceRule covers the rule the renderer and the stripper each wrote inline:
// three or more markers open a fence, one backtick is inline code.
func TestIsFenceStartPinsTheFenceRule(t *testing.T) {
	for _, line := range []string{"```", "```go", "~~~", "~~~ text", "```   ", "``````"} {
		if !IsFenceStart(line) {
			t.Errorf("IsFenceStart(%q) = false, want a fence start", line)
		}
	}
	for _, line := range []string{"", "`x`", "~~", "a ``` b"} {
		if IsFenceStart(line) {
			t.Errorf("IsFenceStart(%q) = true, want no fence start", line)
		}
	}
}
