package bot

import (
	"testing"

	"github.com/brom/pibot/internal/contract"
	tui "github.com/brom/pibot/internal/ui/telegram"
)

// Row 2.4 of openspec/changes/carry-agent-questions-to-the-interface.
//
// The 🏁 line was written for one ending: a run that finished and carried no answer words at
// all. The defect the Master reported on 2026-11-05 is a different ending, and the same line
// told the reader the wrong thing about it: at 08:14:39 the agent wrote its request to the
// reader as text, the bridge executed nothing, the closing ask was sent anyway at 08:14:39,
// the give-up came at 08:15:09, and the 🏁 line reached the chat at 08:15:11 (Telegram message
// 18822) while the question stayed open in the ledger. A line that says "the run ended without
// writing an answer" is read as "there was nothing to answer". There was something to answer,
// and it was never asked.
//
// So the two endings now take different outcomes and different sentences. The no-words ending
// keeps the line the Master chose, byte-identical (row 12.6 records it).

// closingMarkupFixture is the text shape the agent harness writes when it records a request as
// text instead of sending it. Row 8.1 of openspec/changes/carry-agent-questions-to-the-interface took that
// shape out of the ending decision: it stays here as the text a run-end can carry, and the outcome comes
// from the kind the centre passed. harnessCallIsWhole keeps its use for stripping markup off what is served.
const closingMarkupFixture = "<tool_call>\n<function=ask_user_question>\n{\"questions\":[]}\n</tool_call>"

func TestRunEndWhoseRequestStayedAsTextIsNotTheNoWordsEnding(t *testing.T) {
	if !harnessCallIsWhole(closingMarkupFixture) {
		t.Fatalf("the fixture is not the markup shape this test names: %q", closingMarkupFixture)
	}
	// The two endings arrive as the shared names row 1.2 put in internal/contract/run_ending.go, on the
	// cause the run-end event carries. Each keeps its own outcome, and this package infers neither.
	if got := classifyRunStop(contract.RunEndingCallNotExecuted, closingMarkupFixture); got != outcomeCallNotExecuted {
		t.Errorf("classifyRunStop(call_not_executed, markup) = %v, want %v: an ending whose request stayed as text",
			got, outcomeCallNotExecuted)
	}
	// The no-words ending keeps the ending the 🏁 line was written for.
	if got := classifyRunStop(contract.RunEndingWithoutAnswerWords, ""); got != outcomeNormal {
		t.Errorf("classifyRunStop(without_answer_words, \"\") = %v, want %v: the no-words ending must keep its own outcome",
			got, outcomeNormal)
	}
	// The name outranks the shape. The same markup text, named by the centre as the no-words ending, stays
	// the no-words ending: one place decides an ending, and a second reading of the text is what put the
	// agent and the manager at odds over one run on 2026-11-05 (the Master, Telegram message 18822).
	if got := classifyRunStop(contract.RunEndingWithoutAnswerWords, closingMarkupFixture); got != outcomeNormal {
		t.Errorf("classifyRunStop(without_answer_words, markup) = %v, want %v: the bridge read the markup again and answered for an ending the centre already named",
			got, outcomeNormal)
	}
}

func TestClosingLineForAnUnexecutedRequestNamesThatCause(t *testing.T) {
	callLine := closingNoticeFor(outcomeCallNotExecuted, "")
	noWordsLine := closingNoticeFor(outcomeNormal, "")
	if callLine == "" {
		t.Fatalf("no sentence is written for the ending whose request stayed as text")
	}
	if callLine == noWordsLine {
		t.Fatalf("the ending whose request stayed as text reuses the no-words line: %q", callLine)
	}
	if want := tui.Sentence(tui.RunClosedWithoutAnswer); noWordsLine != want {
		t.Errorf("the no-words line changed: got %q, want the sentence row 12.6 records as the Master's: %q",
			noWordsLine, want)
	}
	if got := tui.Sentence(tui.RunClosedCallNotExecuted); callLine != got {
		t.Errorf("closingNoticeFor of the unexecuted ending did not pick the line the wording table writes for it: got %q, want %q", callLine, got)
	}
}
