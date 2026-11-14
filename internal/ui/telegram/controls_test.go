package telegram

import (
	"strings"
	"testing"
)

// TestAControlMarkNamesTheStateTheReaderIsKeeping pins the two glyphs a menu control carries: kept or held as
// the filled box, left as the empty one. They are members of the same set a question's marks are drawn from
// (choiceMarks in question.go), so a menu and a question say "this one" with one character rather than with
// two that mean the same thing.
func TestAControlMarkNamesTheStateTheReaderIsKeeping(t *testing.T) {
	held, left := ControlMark(true), ControlMark(false)
	if held != "\u2611" {
		t.Fatalf("a held state is marked %q, want the filled box", held)
	}
	if left != "\u2610" {
		t.Fatalf("a state the reader does not hold is marked %q, want the empty box", left)
	}
	if held == left {
		t.Fatalf("a held state and a left state carry the same mark %q", held)
	}
	for _, mark := range []string{held, left} {
		for _, r := range mark {
			if !strings.ContainsRune(choiceMarks, r) {
				t.Fatalf("the control mark %q carries %q, which is not a member of the mark set %q the question shape is compared against", mark, r, choiceMarks)
			}
		}
	}
}

// TestAMarkedControlCarriesItsMarkInFrontOfItsOwnWords pins where the mark sits: in front of the control's own
// words, so the words a reader taps stay the option's words, and no mark is glued into the middle of a label.
func TestAMarkedControlCarriesItsMarkInFrontOfItsOwnWords(t *testing.T) {
	kept := MarkedControl("Строка состояния", true)
	skipped := MarkedControl("Строка состояния", false)
	if kept != "\u2611 Строка состояния" {
		t.Fatalf("a kept switch reads %q", kept)
	}
	if skipped != "\u2610 Строка состояния" {
		t.Fatalf("a switch the reader left reads %q", skipped)
	}
	if StripChoiceMark(kept) != StripChoiceMark(skipped) {
		t.Fatalf("the mark changed what the control names: %q against %q", StripChoiceMark(kept), StripChoiceMark(skipped))
	}
	if got := StripChoiceMark(kept); got != "Строка состояния" {
		t.Fatalf("stripped of its mark the control reads %q, want its own words back", got)
	}
}
