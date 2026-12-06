package telegram

import (
	"strconv"
	"testing"
)

// Row 7.3 of openspec/changes/carry-agent-questions-to-the-interface: the interface own tests prove that this
// package understands a question that arrives from the agent. The requirement is
// `agent-questions`/"An interface understands that a question can arrive from the agent": a question is
// something the interface is asked to put in front of the reader, on the controls it already owns, and it must
// never become answer text or the outcome line of a run; the reader keeps answering it until they answer or
// refuse it, and a refusal travels as the reader's own act.
//
// What this package owns of that rule is the shape of the asking: the controls, the numbered lines the reader
// reads whole beside them, and the reading back of a tap into the word the reader chose. The other half - which
// message a question rides on, whether its controls stay up when its run closes - belongs to the bridge, and it
// is pinned there (TestAQuestionTheCentreStillHoldsOpenKeepsItsControlsWhileItsRunCloses in this package).
//
// These three tests came in with the row. They arrived green: the question card, the numbering and the reading
// back were already built this way, so what they add is the pin, not the fix. The red this row measured first
// is in the bridge, and it is written up in the row's note.

// TestTheControlsOfAQuestionAndTheLinesBesideThemOfferTheSameChoiceInOrder: a question is rendered on the
// controls the interface already owns, and the reader also reads every choice as a numbered line, because a
// client clips a long button label and a line is not clipped. The position in the payload and the number on the
// line are one order - the tap a reader makes is resolved against the line they read, so the two must never
// drift apart.
func TestTheControlsOfAQuestionAndTheLinesBesideThemOfferTheSameChoiceInOrder(t *testing.T) {
	options := []string{"keep the layers", "a new change", "drop this"}
	rows, err := QuestionRows("7", options, "a new change", Sentence(Cancel))
	if err != nil {
		t.Fatalf("a question with ordinary words was refused by the layout: %v", err)
	}
	// The card the reader is shown names every choice on its own line, in the same order the controls were
	// laid out in. This is the shape the bridge composes around what this package lays out; the assertions
	// below only hold it against the controls.
	card := Sentence(QuestionHeader) + "\n\nWhat do we take next?"
	for i, option := range options {
		card += "\n" + strconv.Itoa(i+1) + ") " + option
	}
	if len(rows) != len(options)+1 {
		t.Fatalf("%d controls for %d choices, want one per choice and the refusal of its own", len(rows), len(options))
	}
	for i, row := range rows {
		token, index, refused, ok := ParseQuestionCallback(row[0].CallbackData)
		if !ok || token != "7" {
			t.Fatalf("control %d does not carry a handle this interface issued: %q", i, row[0].CallbackData)
		}
		if i == len(options) {
			if !refused {
				t.Fatalf("the control that closes the question without an answer is not a refusal: %q", row[0].CallbackData)
			}
			continue
		}
		if refused || index != i {
			t.Fatalf("control %d resolves to choice %d (refused %v): a reader who pressed this control would answer a different choice than the one on the button", i, index, refused)
		}
		word, ok := OptionLineFromText(card, index)
		if !ok || word != options[i] {
			t.Fatalf("control %d reads back as %q (found %v), want the words of the line the reader read: %q", i, word, ok, options[i])
		}
	}
}

// TestARefusalReadsBackAsARefusalAndNeverAsAWordOfAnOption: the reader's refusal is an act of its own, and what
// stands in for it must stay empty. The requirement says a refusal is reported to the asking side with the
// reason the reader gave, and that no answer is invented for a question the reader would not answer. This is
// where that rule becomes checkable at the rendering layer: the refusal control resolves to no position, and no
// position of the card is looked up for it, so the word an invented answer would need is never picked.
func TestARefusalReadsBackAsARefusalAndNeverAsAWordOfAnOption(t *testing.T) {
	options := []string{"by controls", "as text"}
	rows, err := QuestionRows("7", options, "", Sentence(Cancel))
	if err != nil {
		t.Fatalf("a question with ordinary words was refused by the layout: %v", err)
	}
	card := Sentence(QuestionHeader) + "\n\nHow should the choice be worded?"
	for i, option := range options {
		card += "\n" + strconv.Itoa(i+1) + ") " + option
	}
	last := rows[len(rows)-1][0].CallbackData
	token, _, refused, ok := ParseQuestionCallback(last)
	if !ok || token != "7" || !refused {
		t.Fatalf("the refusal control read back as token %q refused %v", token, refused)
	}
	// The one fact that keeps a refusal out of the choices is the sentinel it travels on: it sits below every
	// position a control can carry, so no option is ever numbered like a refusal and no refusal resolves to a
	// position a reader could be answering with.
	if refuseIndex >= 0 {
		t.Fatalf("the refusal index %d is a position an option could occupy, so a refusal could be read as a choice", refuseIndex)
	}
	for _, position := range []int{refuseIndex, -1, -2} {
		if word, ok := OptionLineFromText(card, position); ok {
			t.Fatalf("a refusal was turned into the word %q read off the card, and the reader refused to choose anything", word)
		}
	}
	// The flag, not the number, is what tells a refusal from a choice: a caller that read the position of a
	// refusal payload would be pointing at the first choice, which is the trap the flag closes.
	if _, index, _, _ := ParseQuestionCallback(last); index != 0 {
		t.Fatalf("a refusal payload came back carrying position %d, and the flag is what a caller must read instead", index)
	}
}

// TestAChoiceLineIsFoundAfterTheQuestionOwnWordsEvenWhenTheQuestionNumbersItsOwnLines: a reader is given the
// choice as the last lines of the message, because the question itself can carry a numbered list in its own
// words - a plan the agent wrote out, a list of files it found. Reading the choice back from the top would land
// the tap on a line of that list and answer the question with a word the reader never pressed.
func TestAChoiceLineIsFoundAfterTheQuestionOwnWordsEvenWhenTheQuestionNumbersItsOwnLines(t *testing.T) {
	card := Sentence(QuestionHeader) + "\n\nI found three changes, which one do we take?\n1) the old layer\n2) the old journal\n3) the old menu\n\n1) the layers\n2) a new change"
	word, ok := OptionLineFromText(card, 0)
	if !ok || word != "the layers" {
		t.Fatalf("the first control answered with %q (found %v), want the first choice the reader was shown, not a line of the question own list", word, ok)
	}
	word, ok = OptionLineFromText(card, 1)
	if !ok || word != "a new change" {
		t.Fatalf("the second control answered with %q (found %v)", word, ok)
	}
	// The limit of this rule, named rather than probed: a position above the choices this card rendered is not
	// answered with nothing, it is answered with a line of the question's own list, read from the end like any
	// other. Nothing can carry such a position here - the interface mints a control only for a choice it
	// rendered, the tap arrives on that handle, and the mark is written from the snapshot of that same message -
	// so this stays a limit of the reader, not a path to a wrong answer.
}

// The rendering package must not read a kernel facade name to decide what a question is. That half of the seam
// is guarded by TestARenderingDecisionReadsNoAgentProtocolShape in rendering_boundary_test.go, whose banned
// list this row widened with the four dialogs of the extension-UI sub-protocol and the name of the question
// package a reader installs today.
