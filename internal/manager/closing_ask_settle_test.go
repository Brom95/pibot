package manager

import (
	"github.com/brom/pibot/internal/contract"
	"strings"
	"testing"
	"time"
)

// Row 12.13 of layered-module-architecture, reported by the Master on 2026-11-03 («the manager should not have let the run end with
// this message but sent a message into the session; for some reason that did not happen»).
// Measured live on the daemon the same evening: at 22:31:55 agent_end and agent_settled arrived in the
// same second, the closing ask was issued on its own goroutine, and agent_settled closed the held ending
// before the ask had reached the session — the reader had «🏁 The run ended without writing an answer» at
// 22:32:01, and the continuation the ask produced only opened at 22:32:08. At 22:43:09 the continuation
// run itself ended with no answer words and no ask was issued at all: the journal carries no "run closed
// with no answer" line for it, because closingAskUsed was spent by the earlier run and is reset only by
// a prompt the reader sent.

// noRunClosingWithin says no run-closing report arrived within the window it is given. It is the short
// version of the negative assertion waitRunClosing offers, for a deadline measured in milliseconds.
func noRunClosingWithin(t *testing.T, out chan contract.Event, within time.Duration) {
	t.Helper()
	deadline := time.Now().Add(within)
	for time.Now().Before(deadline) {
		select {
		case ev := <-out:
			if ev.Kind == contract.RunEnd || ev.Kind == contract.RunError {
				t.Fatalf("the run closed itself (%+v) before its closing-ask deadline; the settle is not what closes a held ending any more", ev)
			}
		case <-time.After(5 * time.Millisecond):
		}
	}
}

// TestAnAgentThatSettlesInTheSameSecondDoesNotHoldTheReadersAnswerHostage is the first half of the row:
// a settle is not a verdict on an ask that has not been delivered yet. The run keeps its held ending, and
// the answer the agent writes when the ask lands is still the answer of the run the reader watched.
func TestAnAgentThatSettlesInTheSameSecondDoesNotHoldTheReadersAnswerHostage(t *testing.T) {
	asks := newAskRecorder()
	_, s, out := askTestSession(t, asks)

	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
	s.feedHarnessEvent(assistantEnd("stop", ""))
	waitForAsks(t, asks, 1)

	s.feedHarnessEvent(map[string]any{"type": "agent_settled"})
	// The settle said nothing further is coming, and yet the held ending must stand: on the live daemon
	// the continuation the same ask produced opened thirteen seconds later.
	waitRunClosing(t, out, false, "")

	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
	s.feedHarnessEvent(assistantEnd("stop", "Here is the answer the run did not write."))
	ev := waitRunClosing(t, out, true, "the run_end carrying the answer the ask produced")
	if !strings.Contains(ev.Text, "Here is the answer the run did not write") {
		t.Fatalf("the run closed as %+v; the answer the ask produced never reached the run the reader watched", ev)
	}
}

// TestAWaitedAskThatBringsNoContinuationStillClosesTheRunOnItsDeadline is the bound that keeps this from
// holding a run open forever: when nothing the agent produced closes the run, the deadline closes it and
// the interface outcome line stays the fallback.
func TestAWaitedAskThatBringsNoContinuationStillClosesTheRunOnItsDeadline(t *testing.T) {
	asks := newAskRecorder()
	_, s, out := askTestSession(t, asks)
	s.closingAskGrace = 300 * time.Millisecond

	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
	s.feedHarnessEvent(assistantEnd("stop", ""))
	waitForAsks(t, asks, 1)
	s.feedHarnessEvent(map[string]any{"type": "agent_settled"})

	// Not closed by the settle...
	noRunClosingWithin(t, out, 100*time.Millisecond)
	// ...closed by its own deadline, with no invented text.
	ev := waitRunClosing(t, out, true, "the run_end the closing-ask deadline owes")
	if strings.TrimSpace(ev.Text) != "" {
		t.Fatalf("the deadline invented text %q", ev.Text)
	}
}

// TestASecondRunWithNoAnswerIsAskedTooUpToTheNamedBound is the second half of the row: the ask is one per
// run, not one per reader prompt, so a run the closing ask itself opened is still asked once when it too
// leaves the reader without an answer — and the bound says when the interface closes with its own line
// instead of asking again.
func TestASecondRunWithNoAnswerIsAskedTooUpToTheNamedBound(t *testing.T) {
	asks := newAskRecorder()
	_, s, out := askTestSession(t, asks)

	// Run one: no answer, asked once; its continuation closes it with no words either.
	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
	s.feedHarnessEvent(assistantEnd("stop", ""))
	waitForAsks(t, asks, 1)
	s.feedHarnessEvent(assistantEnd("stop", ""))
	waitRunClosing(t, out, true, "the run_end of the first run whose ask brought nothing")

	// Run two: no answer either. It is a different run, so it gets its own ask.
	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
	s.feedHarnessEvent(assistantEnd("stop", ""))
	waitForAsks(t, asks, 2)

	// Run three: the bound is reached, and the interface line closes it instead of a third ask.
	s.feedHarnessEvent(assistantEnd("stop", ""))
	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
	s.feedHarnessEvent(assistantEnd("stop", ""))
	time.Sleep(50 * time.Millisecond)
	if asks.count() != closingAskChainLimit {
		t.Fatalf("the agent was asked %d times (%v); the bound this change names is %d", asks.count(), asks.all(), closingAskChainLimit)
	}
}
