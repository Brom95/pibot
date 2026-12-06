package manager

import (
	agentpi "github.com/brom/pibot/internal/agent/pi"
	"strings"
	"testing"
	"time"
)

// openspec/changes/the-given-up-ask-still-owns-the-session.
//
// Measured 2026-11-08 in chat 123456789 (pid 1664116): 20:15:59 the closing ask went out, 20:16:29 its grace
// expired and the reader was told no answer came, and the session went on working on that ask until the
// reader's own /stop cut it at 20:20:52 - and that is when his message of 20:17:07 reached the agent.
// Giving up on an ask has to end the turn that ask opened: a bridge that only closes its own run leaves the
// reader's next message queued behind a request the bridge itself abandoned.

// abandonedAsk drives one run into the state this defect lives in: a closing ask sent, the agent settled,
// and the test's own milliseconds of grace armed around the held ending. The client answers nothing, which is
// the shape of a turn that will not end by itself.
func abandonedAsk(t *testing.T, chat int64, compacting bool) *lockedBuffer {
	t.Helper()
	buf := captureLog(t)

	rec := &askRecorder{}
	m, s, out := askTestSession(t, rec)
	s.ConvID = convOf(chat)
	s.closingAskGrace = 10 * time.Millisecond
	m.setCutWait(Milliseconds(20))
	// The cut of the abandoned turn is answered by the launcher. What these tests judge is the centre's
	// reading of that answer: an agent that never acknowledged the cut within the bound.
	a := newFakeAgent(m, convOf(chat))
	a.cutErr = agentpi.ErrCutUnacknowledged
	s.mu.Lock()
	s.live = true
	s.mu.Unlock()

	go func() {
		for range out {
		}
	}()
	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
	s.feedHarnessEvent(assistantEnd("stop", ""))
	waitForAsks(t, rec, 1)
	// The compaction clock is armed after the run's end event, because that end is what clears it:
	// the state the valve reads has to be the state the give-up finds, not one the run already erased.
	if compacting {
		s.armCompactionClock()
	}
	s.mu.Lock()
	held := s.heldEnd != nil
	s.mu.Unlock()
	if !held {
		t.Fatal("the closing ask did not hold the ending, so there is no abandoned turn to judge")
	}
	s.feedHarnessEvent(map[string]any{"type": "agent_settled"})
	return buf
}

// waitForLog returns the first line carrying the needle, or says none came within the bound.
func waitForLog(t *testing.T, buf *lockedBuffer, needle string, within time.Duration) string {
	t.Helper()
	deadline := time.Now().Add(within)
	for time.Now().Before(deadline) {
		line := buf.String()
		for _, l := range strings.Split(line, "\n") {
			if strings.Contains(l, needle) {
				return l
			}
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("nothing in the journal carried %q within %s; the journal said:\n%s", needle, within, buf.String())
	return ""
}

// The verdict of the cut is journalled, and the run still closes with its outcome line: this is the
// requirement "The abandoned ask ends the turn it opened" with its two halves asserted together.
func TestTheAskTheBridgeGaveUpOnEndsItsOwnTurn(t *testing.T) {
	buf := abandonedAsk(t, 31, false)
	line := waitForLog(t, buf, "the turn it opened is ended", 2*time.Second)
	if !strings.Contains(line, "verdict=unacknowledged") {
		t.Fatalf("the abandoned turn was not cut with a verdict the interface can put into a sentence: %s", line)
	}
	if !strings.Contains(line, "valve=true") {
		t.Fatalf("a session with no compaction running may have its process ended by the valve: %s", line)
	}
}

// A compaction is not this give-up's to throw away. /stop carries a reader's request behind its abort; this
// give-up carries only the bridge's own, and the bridge promised to wait the summary out - so while the
// compaction clock runs, nothing is sent, and the journal says the turn was left standing. The valve is read
// before the run's close on purpose: finalising a run clears the compaction clock, and a cut that asked the
// session afterwards would find the valve open because the give-up itself erased the clock.
func TestTheAbandonedAskOfACompactingSessionIsNotCut(t *testing.T) {
	buf := abandonedAsk(t, 32, true)
	line := waitForLog(t, buf, "the turn it opened is left standing", 2*time.Second)
	if !strings.Contains(line, "valve=false") {
		t.Fatalf("the give-up did not say the valve was closed: %s", line)
	}
	if strings.Contains(buf.String(), "the turn it opened is ended") {
		t.Fatalf("a compacting session had its turn cut by the bridge's own give-up:\n%s", buf.String())
	}
}
