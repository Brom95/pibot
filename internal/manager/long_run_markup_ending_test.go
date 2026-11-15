package manager

import (
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// openspec/changes/the-call-as-text-ending-is-named-and-asked, row 1.1.
//
// The ending is measured on ExtractAssistantText, which concatenates the text of every assistant message
// the run wrote. Measured on this daemon: the run that opened at 18:46:09 wrote prose in its earlier turns
// and ended at 18:56:56 with nothing but a tool request written as text, and its run_end carried
// stop="stop" kind="" - the prose of the earlier turns is what hid the ending. A one-message run is
// measured right (18:17:38 carried kind="call_not_executed"), so the ending of every multi-turn run is
// invisible: no closing ask, no continuation, and the reader is told the sentence written for a run that
// left no words at all.

// liveMarkupEndingText is the whole text of the assistant message the run of 18:56:56 ended with, read out
// of the session file the daemon writes - not a fixture this package invented.
const liveMarkupEndingText = "<tool_call>\n<function=tools.read>\n<parameter=path>\n/media/brom/storage/Projects/personal/pibot/.pi/skills/ask-the-master/SKILL.md\n</parameter>\n</function>\n</tool_call>"

// multiTurnMarkupEnd is an agent_end as a long run reports it: the turns it wrote along the way carry words
// of their own, and the last message carries the request that never ran and nothing else.
func multiTurnMarkupEnd(stop, prose, markup string) map[string]any {
	earlier := map[string]any{"role": "assistant", "stopReason": "toolUse", "content": []any{
		map[string]any{"type": "text", "text": prose},
	}}
	last := map[string]any{"role": "assistant", "stopReason": stop, "content": []any{
		map[string]any{"type": "text", "text": markup},
	}}
	return map[string]any{"type": "agent_end", "messages": []any{earlier, last}}
}

// TestALongRunsUnexecutedCallIsStillMeasuredAsOne is the cause half: the interface writes the reader's line
// from the name the adapter measured, so the name has to survive a run that wrote words earlier.
func TestALongRunsUnexecutedCallIsStillMeasuredAsOne(t *testing.T) {
	s, out := closingSpentSession(t)

	s.feedHarnessEvent(multiTurnMarkupEnd("stop", "Now I know the shape of the surface: six calls, 4 746 ms.\n", liveMarkupEndingText))

	ev := waitRunClosing(t, out, true, "the run_end that carries the measured ending")
	if want := contract.StopCause(contract.RunEndingCallNotExecuted); ev.Cause != want {
		t.Errorf("run_end carried cause %q, want %q: the ending was measured on the words the run wrote in its earlier turns, not on the words it ended with", ev.Cause, want)
	}
}

// TestALongRunsUnexecutedCallIsAskedFor is the continuation half, and it is the half the Master felt: the
// run reached its end with a request nobody executed, and no ask was sent, so nothing continued.
func TestALongRunsUnexecutedCallIsAskedFor(t *testing.T) {
	logs := captureLog(t)
	asks := newAskRecorder()
	_, s, _ := askTestSession(t, asks)

	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
	s.feedHarnessEvent(multiTurnMarkupEnd("stop", "Reading the change's open rows now.\n", liveMarkupEndingText))
	waitForAsks(t, asks, 1)

	if countLines(logs, "run closed with no answer") != 1 {
		t.Fatalf("the ending was never asked about, so the run's work was left where it stopped: %s", logs.String())
	}
	if !strings.Contains(logs.String(), "kind="+contract.RunEndingCallNotExecuted+" tool=tools.read") {
		t.Errorf("the ask was made for some other ending than the one measured: %s", logs.String())
	}
}
