package bot

import (
	"context"
	"strings"
	"testing"

	tui "github.com/brom/pibot/internal/ui/telegram"
)

import "github.com/brom/pibot/internal/manager"

// dialogHarness is the centre this test stands on: it carries only the question half of what the daemon
// does with a chat, and the rest of the harness door stays unimplemented because a text answer never
// reaches it.
type dialogHarness struct {
	allPorts
	open       []manager.OpenDialog
	answerSent string
}

func (h *dialogHarness) OpenAnswerableQuestions(int64) []manager.OpenDialog { return h.open }

func (h *dialogHarness) OpenAnswerableQuestionCount(int64) int { return len(h.open) }

// The tap half is not what these tests are about: an answer that arrives on a control is recorded here so
// the door is really implemented, and a test that expected a tap to answer something would see it.
func (h *dialogHarness) AnswerDialogIndex(int64, string, int) bool { return false }

func (h *dialogHarness) RefuseDialog(int64, string) bool { return false }

func (h *dialogHarness) AnswerSoleQuestion(_ int64, value string) (manager.OpenDialog, bool) {
	if len(h.open) != 1 {
		return manager.OpenDialog{}, false
	}
	h.answerSent = value
	return h.open[0], true
}

// TestTheNextMessageOfAChatAnswersTheOneOpenTextQuestion is row 3.3: the chat is told its own message
// was taken as the answer and for which question it was taken. An answer that vanishes into a run
// without a word looks like a message the daemon threw away.
func TestTheNextMessageOfAChatAnswersTheOneOpenTextQuestion(t *testing.T) {
	ft := &fakeTransport{}
	harness := &dialogHarness{open: []manager.OpenDialog{{Token: "7", Prompt: "Which name?"}}}
	agentStub := harness
	b := &Bot{tg: ft}
	wireAllPorts(b, agentStub)

	if !b.takeTextQuestionAnswer(context.Background(), 42, "Lilith", false) {
		t.Fatalf("the message was not taken as the answer to the one open text question")
	}
	if harness.answerSent != "Lilith" {
		t.Fatalf("the centre was given %q, want the words the reader typed", harness.answerSent)
	}
	told := false
	for _, sent := range ft.sentTexts {
		if strings.Contains(sent, tui.Sentence(tui.QuestionAnswered)) && strings.Contains(sent, "Which name?") {
			told = true
		}
	}
	if !told {
		t.Fatalf("the chat was sent %v and was never told its message answered the question", ft.sentTexts)
	}
}

// A message carrying media is not an answer: the words of a text question are text, and a photo would be
// dropped on the way into an answer.
func TestAMessageCarryingMediaIsNeverTakenAsAnAnswer(t *testing.T) {
	ft := &fakeTransport{}
	harness := &dialogHarness{open: []manager.OpenDialog{{Token: "7", Prompt: "Which name?"}}}
	agentStub2 := harness
	b := &Bot{tg: ft}
	wireAllPorts(b, agentStub2)
	if b.takeTextQuestionAnswer(context.Background(), 42, "read the caption", true) {
		t.Fatalf("a message carrying media was taken as an answer")
	}
	if harness.answerSent != "" {
		t.Fatalf("a message carrying media reached the centre as an answer: %q", harness.answerSent)
	}
	if len(ft.sentTexts) != 0 {
		t.Fatalf("the chat was sent %v for a message the daemon never took as an answer", ft.sentTexts)
	}
}

// TestSeveralOpenAnswerableQuestionsAreNamedRatherThanGuessed: the daemon says what is open, says it did not
// take the message, and lets the message go on as an ordinary prompt. Choosing which question a message
// meant is the reader own act, and a guess lands an answer on the wrong run.
func TestSeveralOpenAnswerableQuestionsAreNamedRatherThanGuessed(t *testing.T) {
	ft := &fakeTransport{}
	harness := &dialogHarness{open: []manager.OpenDialog{{Token: "7", Prompt: "First?"}, {Token: "8", Prompt: "Second?"}}}
	agentStub3 := harness
	b := &Bot{tg: ft}
	wireAllPorts(b, agentStub3)
	if b.takeTextQuestionAnswer(context.Background(), 42, "both?", false) {
		t.Fatalf("a message was taken as an answer while two questions were open")
	}
	if harness.answerSent != "" {
		t.Fatalf("a guess was handed to the centre as an answer: %q", harness.answerSent)
	}
	said := false
	for _, sent := range ft.sentTexts {
		if strings.Contains(sent, tui.Sentence(tui.QuestionAmbiguous)) && strings.Contains(sent, "First?") && strings.Contains(sent, "Second?") {
			said = true
		}
	}
	if !said {
		t.Fatalf("the chat was sent %v, and the open questions were never named", ft.sentTexts)
	}
}
