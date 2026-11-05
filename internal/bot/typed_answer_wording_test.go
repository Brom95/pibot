package bot

import (
	"testing"

	"github.com/brom/pibot/internal/agent"
	tui "github.com/brom/pibot/internal/ui/telegram"
)

// Row 6.1, the interface half: when the reader answers a question that offered options by typing words,
// the daemon says which act decided the answer, in its own sentence table, and says that a press for an
// option no longer counts. The old line (QuestionAnswered) is written for a question that had no options
// at all, and it does not tell the reader that a press was superseded.
func TestAnswerLineForATextAnswerNamesTheActAndTheSupersededPress(t *testing.T) {
	choiceLine := answerNoticeFor(agent.DialogChoice)
	textLine := answerNoticeFor(agent.DialogText)
	if choiceLine == "" {
		t.Fatalf("no sentence is written for a choice question answered by typed words")
	}
	if choiceLine == textLine {
		t.Fatalf("a choice question answered by typed words reuses the text-question line: %q", choiceLine)
	}
	if want := tui.Sentence(tui.QuestionAnsweredByTypedWords); choiceLine != want {
		t.Errorf("answerNoticeFor(DialogChoice) = %q, want the wording table sentence %q", choiceLine, want)
	}
	if want := tui.Sentence(tui.QuestionAnswered); textLine != want {
		t.Errorf("answerNoticeFor(DialogText) = %q, want the line already in use %q", textLine, want)
	}
}
