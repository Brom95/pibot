package telegram

import "strings"

// The mark a menu control carries when pressing it keeps or drops a state the reader is holding: the filled
// box for the state held, the empty box for the state left. A menu screen is a column of these controls, and
// the mark is what tells the reader which row he already stands on without his having to open it first.
//
// The two glyphs are members of choiceMarks (question.go), which is the set a question's own marks are drawn
// from and stripped against. A menu and a question say "this one" with the same character on purpose: two
// glyphs that mean the same thing drift apart as soon as one of them is reworded.

// ControlMark answers the mark for one state: filled when the reader holds it, empty when he does not. It is
// the only place these two characters are written for a control, so a screen cannot mint its own vocabulary.
func ControlMark(kept bool) string {
	if kept {
		return "\u2611"
	}
	return "\u2610"
}

// MarkedControl puts that mark in front of the control's own words, with the words collapsed to single spaces
// the way a control label is always collapsed. The mark never travels into the callback payload: a control is
// identified by the key it carries, so the same key answers the same thing whether or not its label wears a
// mark, and a redraw that only moves a mark needs no new key.
func MarkedControl(label string, kept bool) string {
	return ControlMark(kept) + " " + strings.Join(strings.Fields(label), " ")
}
