package telegram

import (
	"context"
	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
	"strings"
	"testing"
)

// reaskHarness stands for the agent door this bridge asks when a question has to outlive the process that
// asked it. It hands the open question over once - which is the centre rule, and the second half of the
// test below checks it - and it records what the bridge told it about the message the controls rode on.
// The bridge reaches it through the dialog door it already holds, so no other agent capability is wired
// into this test family.
type reaskHarness struct {
	pending *manager.ReaskedDialog
	shown   []string
}

func (h *reaskHarness) AnswerDialogIndex(_ int64, _ string, _ int) bool { return false }
func (h *reaskHarness) RefuseDialog(_ int64, _ string) bool             { return false }

func (h *reaskHarness) AnswerSoleQuestion(_ int64, _ string) (manager.OpenDialog, bool) {
	return manager.OpenDialog{}, false
}

func (h *reaskHarness) OpenAnswerableQuestionCount(_ int64) int              { return 0 }
func (h *reaskHarness) OpenAnswerableQuestions(_ int64) []manager.OpenDialog { return nil }

func (h *reaskHarness) MarkQuestionShown(chatID int64, token string, onMessage string) {
	h.shown = append(h.shown, token+"@"+onMessage)
}

func (h *reaskHarness) TakeQuestionForReask(chatID int64) (manager.ReaskedDialog, bool) {
	if h.pending == nil {
		return manager.ReaskedDialog{}, false
	}
	one := *h.pending
	h.pending = nil
	return one, true
}

const reaskQuestionText = "What do we take next?"

// TestAnUnansweredQuestionIsAskedAgainAtTheStartOfTheNextRun is the reader-facing half of row 4.4:
// this daemon restarts for every code change, and the measured failure was a question left standing with
// dead controls after the run that asked it ended. At the start of the next run the same question is
// asked again - the same words, the same options in the same order, on the handle the centre issued for
// it - and the older message loses its controls at that moment instead of keeping a control nothing can
// ever answer.
func TestAnUnansweredQuestionIsAskedAgainAtTheStartOfTheNextRun(t *testing.T) {
	ft := &fakeTransport{}
	h := &reaskHarness{pending: &manager.ReaskedDialog{
		Token:       "9",
		Prompt:      reaskQuestionText,
		Options:     []string{"the layers", "a new change"},
		Recommended: "a new change",
		OnMessage:   "1234",
	}}
	b := &Bot{
		tg: ft,
		// The seam's dialog door carries the memory half the re-ask reads, and this stand-in answers that half
		// under the names the orchestration declares; the answering half is left unheld because this test never
		// answers a question (row 1.7 of the-bridge-asks-the-centre-where-it-asks-the-orchestration).
		dialogs:      seamDialogs{memory: h},
		drafts:       map[int64]*Draft{},
		batches:      map[int64]*BatchRun{},
		bufferStates: map[int64]*BufferWindow{},
	}

	b.handleStreamEvent(context.Background(), contract.Event{Kind: contract.RunStart, Conversation: contract.ConversationID("42")})

	if len(ft.editedTexts) != 1 {
		t.Fatalf("the older question message was edited %d times at the re-ask, want exactly one edit that takes its controls off: %v", len(ft.editedTexts), ft.editedTexts)
	}
	if !strings.Contains(ft.editedTexts[0], reaskQuestionText) {
		t.Fatalf("the words the reader was asked were erased instead of kept readable: %q", ft.editedTexts[0])
	}
	if rows, ok := ft.editedTextMarkup[0]["inline_keyboard"].([][]map[string]any); !ok || len(rows) != 0 {
		t.Fatalf("the controls of the older question were left standing while it was being re-asked: %#v", ft.editedTextMarkup[0])
	}
	if asked := countSends(ft, reaskQuestionText); asked != 1 {
		t.Fatalf("the unanswered question was sent %d times, want it asked once again on the run that starts", asked)
	}
	if !strings.Contains(optionLabel(t, ft, 0, 0), "the layers") {
		t.Fatalf("the re-asked question offers %q first, want the option the asking side listed first", optionLabel(t, ft, 0, 0))
	}
	if !strings.Contains(optionLabel(t, ft, 1, 0), "a new change") {
		t.Fatalf("the re-asked question offers %q second, want the options in the order the asking side wrote them", optionLabel(t, ft, 0, 1))
	}
	if !strings.Contains(ft.editedTexts[0], Sentence(QuestionClosed)) {
		t.Fatalf("the older message kept its words without the reason its controls are dead: %q", ft.editedTexts[0])
	}
	if len(h.shown) != 1 || !strings.HasPrefix(h.shown[0], "9@") {
		t.Fatalf("the centre was told nothing about the message the re-asked question now rides on: %v", h.shown)
	}

	// Once, not once per stale message: the centre hands an open question to a re-ask one time.
	b.handleStreamEvent(context.Background(), contract.Event{Kind: contract.RunStart, Conversation: contract.ConversationID("42")})
	if asked := countSends(ft, reaskQuestionText); asked != 1 {
		t.Fatalf("the question was re-asked %d times in one chat, want exactly one re-ask per open question", asked)
	}
}

// optionLabel reads the button text of one control the bridge offered, so the test can name the order the
// options arrived in rather than trusting that a keyboard was built at all.
func optionLabel(t *testing.T, ft *fakeTransport, row int, col int) string {
	t.Helper()
	ft.mu.Lock()
	defer ft.mu.Unlock()
	rows, ok := ft.lastMarkup["inline_keyboard"].([][]map[string]any)
	if !ok || row >= len(rows) || col >= len(rows[row]) {
		t.Fatalf("the bridge re-asked a question without offering the controls the reader answers it with: %#v", ft.lastMarkup)
	}
	label, _ := rows[row][col]["text"].(string)
	return label
}

// countSends counts the messages this bridge sent into the chat that carry the words of the question.
func countSends(ft *fakeTransport, words string) int {
	ft.mu.Lock()
	defer ft.mu.Unlock()
	n := 0
	for _, said := range ft.sentTexts {
		if strings.Contains(said, words) {
			n++
		}
	}
	return n
}
