package manager

import (
	"github.com/brom/pibot/internal/contract"
	"testing"
)

// The Master's point on 2026-11-03: whether a run brought a report is an upstream fact, read from
// the ending the agent reported. What the draft streamed downstream is not evidence about it, and
// the two sides stay independent - so a run that streamed its answer prose, called a tool, and then
// ended with no report text is still a run that ended without a report, and its agent is told so.
// What the tree did instead was let AnswerWords(liveAnswer) veto the ask: prose that had already
// travelled downstream silenced the upstream word.

// streamOneAnswerParagraph drives the downstream half the way pi drives it: deltas, then the marker
// that ends the block.
func streamOneAnswerParagraph(s *Session) {
	for _, d := range []string{"ready: ", "the layers examined"} {
		s.feedHarnessEvent(map[string]any{"type": "message_update", "assistantMessageEvent": map[string]any{"type": "text_delta", "contentIndex": float64(0), "delta": d}})
	}
	s.feedHarnessEvent(map[string]any{"type": "message_update", "assistantMessageEvent": map[string]any{"type": "text_end", "contentIndex": float64(0)}})
}

// TestARunThatStreamedItsAnswerAndEndedWithNoReportIsStillToldItEndedWithoutOne is red against the
// current tree.
func TestARunThatStreamedItsAnswerAndEndedWithNoReportIsStillToldItEndedWithoutOne(t *testing.T) {
	asks := newAskRecorder()
	_, s, _ := askTestSession(t, asks)
	s.Status = "running"
	// The order is the real one: the run opens, its answer prose travels downstream while it is
	// written, and only then does the ending arrive. Priming the stream before agent_start would
	// measure nothing, because agent_start builds the run's stream - which an earlier version of
	// this test did, and it passed for the wrong reason.
	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
	streamOneAnswerParagraph(s)
	if s.runLiveAnswer == "" {
		t.Fatalf("the test itself failed to stream an answer downstream: this run accounted no answer words")
	}

	// The ending carries a tool action and no report text: the shape the Master read in the chat.
	s.feedHarnessEvent(map[string]any{"type": "agent_end", "messages": []any{map[string]any{"role": "assistant", "stopReason": "end_turn", "content": []any{map[string]any{"type": "toolCall", "name": "bash"}}}}})

	waitForAsks(t, asks, 1)
	if asks.count() != 1 || asks.all()[0].Reached != contract.RunEndingWithoutAnswerWords {
		t.Fatalf("the agent was asked %d time(s) %v: a run that streamed its answer downstream and ended carrying no report must be asked once about the ending it reached without a report", asks.count(), asks.all())
	}
}

// TestARunThatEndedWithAReportIsNotToldItEndedWithoutOne guards the other side: the word is not
// fired at a run that wrote its report.
func TestARunThatEndedWithAReportIsNotToldItEndedWithoutOne(t *testing.T) {
	asks := newAskRecorder()
	_, s, out := askTestSession(t, asks)
	s.Status = "running"
	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
	s.feedHarnessEvent(assistantEnd("end_turn", "the report: this run carried to its end"))
	waitRunClosing(t, out, true, "a run that brought its report must close itself")
	if asks.count() != 0 {
		t.Fatalf("an agent that wrote its report was told it ended without one: %v", asks.all())
	}
}
