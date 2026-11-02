package telegram

import (
	"strings"
	"testing"
)

// TestQuestionKeysCarryNoOptionTextAndStayInsideTheCeiling. Two rules hold for every question this
// interface will ever render: the payload Telegram has to carry stays inside its own byte ceiling, and
// the words of an option never become a key.
func TestQuestionKeysCarryNoOptionTextAndStayInsideTheCeiling(t *testing.T) {
	longOption := strings.Repeat("выбранный вариант ответа ", 8)
	rows, err := QuestionRows("1234567890", []string{longOption, "recommended one", "third"}, "recommended one", "Откажусь ответить")
	if err != nil {
		t.Fatalf("a question with ordinary words was refused by the layout: %v", err)
	}
	if len(rows) != 4 {
		t.Fatalf("%d rows, want three choices and one refusal", len(rows))
	}
	for i, row := range rows {
		data := row[0].CallbackData
		if len(data) > 64 {
			t.Fatalf("row %d carries %d bytes of callback data, Telegram accepts 64", i, len(data))
		}
		if strings.Contains(data, "выбранный") || strings.Contains(data, "recommended") || strings.Contains(data, "Откажусь") {
			t.Fatalf("row %d carries the words of an option in its key: %q", i, data)
		}
	}
	if !strings.HasPrefix(rows[0][0].Text, strings.Join(strings.Fields(longOption), " ")) {
		t.Fatalf("the long option was not offered to the reader: %q", rows[0][0].Text)
	}
	if !strings.HasPrefix(rows[1][0].Text, "\u2713 ") {
		t.Fatalf("the recommended choice is not marked for the reader: %q", rows[1][0].Text)
	}
	if strings.HasPrefix(rows[2][0].Text, "\u2713 ") {
		t.Fatalf("a mark landed on a choice nobody recommended: %q", rows[2][0].Text)
	}
	if strings.Contains(rows[1][0].CallbackData, "\u2713") {
		t.Fatalf("the mark travelled into the key: %q", rows[1][0].CallbackData)
	}
}

// TestAQuestionKeyTooLongForTelegramIsNamedRatherThanSent. A question that cannot be answered is worse
// than a question that is refused out loud: a key Telegram drops would leave the reader staring at a
// question with no buttons and a run that never resumes.
func TestAQuestionKeyTooLongForTelegramIsNamedRatherThanSent(t *testing.T) {
	_, err := QuestionRows(strings.Repeat("9", 70), []string{"a"}, "", "Откажусь ответить")
	if err == nil {
		t.Fatalf("a callback payload longer than 64 bytes was accepted, and Telegram would drop the buttons")
	}
}

// TestAQuestionKeyIsReadBackOrRefused: a payload this interface issued resolves to its question and its
// position, a refusal resolves to a refusal, and a payload it never issued answers nothing.
func TestAQuestionKeyIsReadBackOrRefused(t *testing.T) {
	token, index, refused, ok := ParseQuestionCallback(QuestionCallback("42", 2))
	if !ok || token != "42" || index != 2 || refused {
		t.Fatalf("a choice key read back as token %q index %d refused %v", token, index, refused)
	}
	token, index, refused, ok = ParseQuestionCallback(RefuseQuestionCallback("42"))
	if !ok || token != "42" || !refused {
		t.Fatalf("a refusal key read back as token %q refused %v", token, refused)
	}
	for _, foreign := range []string{"nav:back", "dlg:", "dlg:42", "dlg::2", "dlg:42:zz", "dlg:42:-3", "dlg:42:2:3x", ""} {
		if _, _, _, ok := ParseQuestionCallback(foreign); ok {
			t.Fatalf("payload %q was read as an answer to a question, and it is not one this interface issued", foreign)
		}
	}
}
