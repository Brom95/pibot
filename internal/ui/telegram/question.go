package telegram

import (
	"fmt"
	"strconv"
	"strings"
)

// DialogCallbackPrefix is the callback namespace of a question the daemon is holding open. It is a
// separate namespace from navigation on purpose: a tap that answers a question must never be read as a
// request to move somewhere, and a tap that navigates must never be read as an answer.
const DialogCallbackPrefix = "dlg:"

// refuseIndex is the index no option can have, so a refusal travels on the same narrow handle as a
// choice and needs no second prefix to be told apart from one.
const refuseIndex = -1

// callbackDataCeiling is Telegram own limit for one inline keyboard callback payload, counted in bytes
// rather than characters: a mark in a label costs more bytes than it costs characters, and a button
// Telegram refuses to accept is a question the reader never gets to answer.
const callbackDataCeiling = 64

// QuestionCallback builds the callback payload for one choice of one open question. The payload carries
// the question handle and the position of the option, never the option text: the words of an option
// belong to whoever asked, and an untrusted string naming a button would let a question pick its own
// action.
func QuestionCallback(token string, index int) string {
	return fmt.Sprintf("%s%s:%d", DialogCallbackPrefix, token, index)
}

// RefuseQuestionCallback builds the payload for declining one open question. Refusing is carried as an
// action of its own because what a refusal means for the run is decided by whoever asked, and this
// interface does not pick a value to stand in for it.
func RefuseQuestionCallback(token string) string {
	return QuestionCallback(token, refuseIndex)
}

// ParseQuestionCallback reads a dialog callback payload back into the question it answers and the
// position the reader chose. Anything else reports false and answers nothing: a payload this interface
// did not issue is not an answer, and guessing one from it would be inventing what the reader chose.
func ParseQuestionCallback(data string) (token string, index int, refused bool, ok bool) {
	if !strings.HasPrefix(data, DialogCallbackPrefix) {
		return "", 0, false, false
	}
	rest := strings.TrimPrefix(data, DialogCallbackPrefix)
	cut := strings.LastIndex(rest, ":")
	if cut <= 0 {
		return "", 0, false, false
	}
	token, tail := rest[:cut], rest[cut+1:]
	picked, err := strconv.Atoi(tail)
	if err != nil || token == "" {
		return "", 0, false, false
	}
	if picked == refuseIndex {
		return token, 0, true, true
	}
	if picked < 0 {
		return "", 0, false, false
	}
	return token, picked, false, true
}

// The marks an asking side puts in front of a control when it asks the reader to keep a set of choices: the box
// he has filled and the box he left empty. They tell what state one question is in, not which question is being
// asked, so the shape of a question is compared without them (change one-question-several-answers, design
// decision 2). The check mark is here too because the interface itself puts it in front of a recommended choice.
const choiceMarks = "☐☑☒✓✔✗"

// StripChoiceMark returns a control label as the reader was given it, without a leading mark and without the
// spaces around it. Two questions are the same shape when every label of one, stripped this way, names the same
// control in the same order as the other.
func StripChoiceMark(label string) string {
	cleaned := strings.Join(strings.Fields(label), " ")
	runes := []rune(cleaned)
	if len(runes) > 0 && strings.ContainsRune(choiceMarks, runes[0]) {
		cleaned = strings.Join(strings.Fields(string(runes[1:])), " ")
	}
	return cleaned
}

// QuestionRows lays the choices out as one button per row: a choice a reader has to squeeze beside
// another choice invites a mis-tap. The recommended choice, when the asking side named one, is marked
// in the label only - the mark never travels into the callback payload, because a position is what
// identifies a choice while a label can be reworded without moving an answer.
//
// The refuse label is supplied by the caller: wording belongs to the wording table, not to a layout
// helper. A question whose payload would overflow Telegram own ceiling is refused here rather than sent
// and dropped by the API later, when the reader would only see a question with no buttons at all.
func QuestionRows(token string, options []string, recommended string, refuseLabel string) ([]Row, error) {
	rows := make([]Row, 0, len(options)+1)
	for i, option := range options {
		data := QuestionCallback(token, i)
		if len(data) > callbackDataCeiling {
			return nil, fmt.Errorf("question handle too long to answer: %d bytes of callback payload", len(data))
		}
		label := strings.Join(strings.Fields(option), " ")
		if label == "" {
			// A choice built only of whitespace has nothing a control can show, so its position stands in.
			// The message body still names the choice in full, and the position on that line is the position a
			// tap is resolved by.
			label = fmt.Sprintf("%d)", i+1)
		}
		if recommended != "" && option == recommended {
			label = "\u2713 " + label
		}
		rows = append(rows, Row{Button{Text: label, CallbackData: data}})
	}
	if refuseLabel != "" {
		rows = append(rows, Row{Button{Text: refuseLabel, CallbackData: RefuseQuestionCallback(token)}})
	}
	return rows, nil
}

// OptionLineFromText picks the choice a reader was shown at one position out of the question message this
// interface delivered. The numbered line is the order a tap is resolved by, so that line is the word the
// reader tapped rather than a word this daemon invents. The lines are looked for from the end, because the
// numbered choices are written after the question words and a question can carry its own numbering.
func OptionLineFromText(text string, index int) (string, bool) {
	if index < 0 {
		return "", false
	}
	want := strconv.Itoa(index + 1)
	lines := strings.Split(text, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		trimmed := strings.TrimSpace(lines[i])
		cut := strings.Index(trimmed, ")")
		if cut <= 0 {
			continue
		}
		if strings.TrimSpace(trimmed[:cut]) != want {
			continue
		}
		word := strings.TrimSpace(trimmed[cut+1:])
		if word == "" {
			return "", false
		}
		return word, true
	}
	return "", false
}
