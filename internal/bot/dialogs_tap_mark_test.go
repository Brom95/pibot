package bot

import (
	"context"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/manager"
	"github.com/brom/pibot/internal/telegram"
	tui "github.com/brom/pibot/internal/ui/telegram"
)

// tapHarness is the centre these tests stand on: it only says whether a tap answered anything at all,
// which is the half of the callback path the interface has to act on.
type tapHarness struct {
	allPorts
	answered bool
	refused  bool
	token    string
	index    int
	// open is the centre's own account of what this chat can still answer: a question the bridge was shown
	// counts as open until an answer or a refusal closes it, which is how the real ledger behaves. A harness
	// that says "nothing is open" while a question sits unanswered lets the bridge take the controls off a
	// question its own centre is still asking (row 3.5 of one-question-several-answers).
	open []manager.OpenDialog
}

func (h *tapHarness) MarkQuestionShown(_ int64, token string, _ string) {
	h.open = append(h.open, manager.OpenDialog{Token: token})
}

// TakeQuestionForReask keeps tapHarness on the question-memory port the bridge asks its centre through: a
// harness that answers only half of that port is not seen as a centre that remembers questions at all, and
// the bridge then reads "nothing is open" from a harness that was simply never asked.
func (h *tapHarness) TakeQuestionForReask(int64) (manager.ReaskedDialog, bool) {
	return manager.ReaskedDialog{}, false
}

func (h *tapHarness) dropOpen(token string) {
	kept := h.open[:0]
	for _, one := range h.open {
		if one.Token != token {
			kept = append(kept, one)
		}
	}
	h.open = kept
}

func (h *tapHarness) OpenAnswerableQuestions(int64) []manager.OpenDialog { return h.open }
func (h *tapHarness) OpenAnswerableQuestionCount(int64) int              { return 0 }
func (h *tapHarness) AnswerSoleQuestion(int64, string) (manager.OpenDialog, bool) {
	return manager.OpenDialog{}, false
}

func (h *tapHarness) StatusLineEnabled(int64) bool { return false }

func (h *tapHarness) SetStatusLineEnabled(int64, bool) error { return nil }

func (h *tapHarness) AnswerDialogIndex(_ int64, token string, index int) bool {
	h.answered, h.token, h.index = true, token, index
	h.dropOpen(token)
	return true
}

func (h *tapHarness) RefuseDialog(_ int64, token string) bool {
	h.refused, h.token = true, token
	h.dropOpen(token)
	return true
}

// The question message as this interface delivers it: its own heading, the asking side words carried
// unchanged, and every choice repeated as a numbered line a reader can read whole.
const tappedQuestionText = "❓ Вопрос:\n\nКак назвать выбор?\n1) контролами\n2) текстом"

func tappedCallback(t *testing.T, index int) *telegram.TelegramCallbackQuery {
	t.Helper()
	rows, err := tui.QuestionRows("7", []string{"контролами", "текстом"}, "", tui.Sentence(tui.Cancel))
	if err != nil || len(rows) == 0 {
		t.Fatalf("the interface could not build the controls these tests tap on: %v", err)
	}
	data := ""
	if index < 0 {
		for _, row := range rows {
			for _, cell := range row {
				if cell.Text == tui.Sentence(tui.Cancel) {
					data = cell.CallbackData
				}
			}
		}
		if data == "" {
			t.Fatalf("the refusal control was not among the controls the interface built")
		}
	} else {
		data = "dlg:7:" + strconvItoa(index)
	}
	return &telegram.TelegramCallbackQuery{
		ID:   "callback-1",
		Data: data,
		Message: &telegram.TelegramMessage{
			ID:   555,
			Chat: telegram.TelegramChat{ID: 42},
			Text: tappedQuestionText,
		},
	}
}

// TestATappedAnswerLeavesAWordOnTheQuestionMessage is row 4.4: a tap the centre accepted has to leave a
// visible mark on the question itself. A control that vanishes into a run without a word leaves the
// reader wondering whether the answer was counted at all, and a question message that keeps its buttons
// goes on inviting a tap that can answer nothing.
func TestATappedAnswerLeavesAWordOnTheQuestionMessage(t *testing.T) {
	ft := &fakeTransport{}
	h := &tapHarness{}
	agentStub := h
	b := &Bot{tg: ft}
	wireAllPorts(b, agentStub)

	if err := b.HandleDialogCallback(context.Background(), tappedCallback(t, 1)); err != nil {
		t.Fatalf("the callback path failed: %v", err)
	}
	if !h.answered || h.token != "7" || h.index != 1 {
		t.Fatalf("the centre was given token=%q index=%d answered=%v", h.token, h.index, h.answered)
	}
	if len(ft.editedTexts) != 1 {
		t.Fatalf("the question message was edited %d times, want one edit that carries the accepted answer: %v", len(ft.editedTexts), ft.editedTexts)
	}
	mark := ft.editedTexts[0]
	if !strings.Contains(mark, "Как назвать выбор?") {
		t.Fatalf("the edit dropped the words of the question: %q", mark)
	}
	if !strings.Contains(mark, tui.Sentence(tui.QuestionTaken)) {
		t.Fatalf("the edit never said the answer was taken: %q", mark)
	}
	// The word the mark adds is what names the choice; the question body still carries every choice the
	// reader was offered, and that is not the daemon claiming a different option was taken.
	line := mark[strings.LastIndex(mark, "\n")+1:]
	if !strings.Contains(line, tui.Sentence(tui.QuestionTaken)) {
		t.Fatalf("the added line never said the answer was taken: %q", line)
	}
	if !strings.Contains(line, "текстом") {
		t.Fatalf("the added line does not name the option the reader tapped: %q", line)
	}
	if strings.Contains(line, "контролами") {
		t.Fatalf("the added line names an option the reader did not tap: %q", line)
	}
	if !strings.Contains(mark, "1) контролами") {
		t.Fatalf("the edit dropped the question the reader was asked: %q", mark)
	}
}

// TestARefusalTapLeavesAWordOnTheQuestionMessage: a refusal is an answer the reader gave, and it deserves
// the same visible end as a chosen option - the run continues along the path the asking side wrote for it.
func TestARefusalTapLeavesAWordOnTheQuestionMessage(t *testing.T) {
	ft := &fakeTransport{}
	h := &tapHarness{}
	agentStub2 := h
	b := &Bot{tg: ft}
	wireAllPorts(b, agentStub2)

	if err := b.HandleDialogCallback(context.Background(), tappedCallback(t, -1)); err != nil {
		t.Fatalf("the callback path failed: %v", err)
	}
	if !h.refused {
		t.Fatalf("the refusal never reached the centre")
	}
	if len(ft.editedTexts) != 1 {
		t.Fatalf("the question message was edited %d times, want one edit naming the refusal: %v", len(ft.editedTexts), ft.editedTexts)
	}
	if !strings.Contains(ft.editedTexts[0], tui.Sentence(tui.QuestionRefusalTaken)) {
		t.Fatalf("the refusal was not said out loud on the question: %q", ft.editedTexts[0])
	}
}

// TestATapThatAnsweredNothingTakesTheControlsOffTheQuestion guards the half the Master reported on
// 2026-11-02: a tap that resolved to nothing is proof the controls are dead, and leaving them standing
// invites the next dead tap. The reason still has to be said, the mark of an accepted answer must not be
// put on a question that answered nothing, and the keyboard has to come off the message it rode on.
func TestATapThatAnsweredNothingTakesTheControlsOffTheQuestion(t *testing.T) {
	ft := &fakeTransport{}
	h := &silentTapHarness{}
	agentStub3 := h
	b := &Bot{tg: ft}
	wireAllPorts(b, agentStub3)

	if err := b.HandleDialogCallback(context.Background(), tappedCallback(t, 0)); err != nil {
		t.Fatalf("the callback path failed: %v", err)
	}
	if len(ft.editedTexts) != 1 {
		t.Fatalf("a tap that answered nothing left the question message standing after %d edits, want exactly one edit that takes its dead controls away: %v", len(ft.editedTexts), ft.editedTexts)
	}
	if !strings.Contains(ft.editedTexts[0], tui.Sentence(tui.QuestionClosed)) {
		t.Fatalf("the edit did not say why the tap answered nothing: %q", ft.editedTexts[0])
	}
	if strings.Contains(ft.editedTexts[0], tui.Sentence(tui.QuestionTaken)) {
		t.Fatalf("a tap that answered nothing was dressed as an accepted answer: %q", ft.editedTexts[0])
	}
	rows, ok := ft.editedTextMarkup[0]["inline_keyboard"].([][]map[string]any)
	if !ok || len(rows) != 0 {
		t.Fatalf("the dead controls were left standing on the question message: %#v", ft.editedTextMarkup[0])
	}
}

type silentTapHarness struct {
	allPorts
}

func (silentTapHarness) OpenAnswerableQuestions(int64) []manager.OpenDialog { return nil }

func (silentTapHarness) OpenAnswerableQuestionCount(int64) int { return 0 }

func (silentTapHarness) AnswerSoleQuestion(int64, string) (manager.OpenDialog, bool) {
	return manager.OpenDialog{}, false
}

func (silentTapHarness) AnswerDialogIndex(int64, string, int) bool { return false }

func (silentTapHarness) RefuseDialog(int64, string) bool { return false }

func strconvItoa(v int) string {
	if v == 0 {
		return "0"
	}
	digits := ""
	for v > 0 {
		digits = string(rune('0'+v%10)) + digits
		v /= 10
	}
	return digits
}
