package manager

import (
	"context"
	"github.com/brom/pibot/internal/agent"
	agentpi "github.com/brom/pibot/internal/agent/pi"
	"github.com/brom/pibot/internal/contract"
	"strings"
	"testing"
	"time"
)

// What this file proves is that one compaction is a thing with two ends, and that the bridge knows
// which end it is at. The incident it is written against is measured in chat 123456789 on 2026-11-07:
// the reader was told «⏳ Context compacted: threshold» three times over, no answer followed any of the
// three, and the reason was that the bridge reported the past tense of an operation still running and
// replaced the process that was running it. Every test here is stated in the two events pi really
// sends — `compaction_start` with a reason, `compaction_end` with `aborted`, `errorMessage` or
// `result` — because that is the whole evidence the bridge has, and a clock built on anything else
// would be a clock about nothing.
//
// None of them waits on a production interval (AGENTS.md, «No real time in tests»): the follow-up
// interval and the wait bound are both stated by the test in milliseconds.

// nextReport reads the next report block off the output bus, or fails the wait it was given. The bus is
// what a reader's message is made of, so this is as close as a test in this package comes to reading
// over the reader's shoulder.
func nextReport(t *testing.T, out <-chan contract.Event, within time.Duration) (contract.ReportInfo, bool) {
	t.Helper()
	deadline := time.After(within)
	for {
		select {
		case ev := <-out:
			if ev.Block != nil && ev.Block.Kind == contract.BlockReport {
				return ev.Block.Report, true
			}
		case <-deadline:
			return contract.ReportInfo{}, false
		}
	}
}

// compactionRunningSession builds a session with a run in flight, so a report has a draft to travel on
// and the test reads it in the same shape the reader gets it in.
func compactionRunningSession(t *testing.T, chat int64) (*Manager, chan contract.Event, *Session) {
	t.Helper()
	m := NewManager("", nil, "", 2)
	out := make(chan contract.Event, 32)
	m.OutputBus().Subscribe(out)
	t.Cleanup(func() { m.OutputBus().Unsubscribe(out) })

	s := &Session{ConvID: convOf(chat), Dir: "/tmp", Status: "running", Manager: m, ctx: context.Background()}
	m.sessions[convOf(chat)] = s
	s.draftID = "1"
	return m, out, s
}

// TestACompactionIsReportedAtBothEndsAndTheEndCarriesWhatTheBridgeMeasured is the change in one test:
// the announcement is in the tense of an operation running, the completion is in the past, and between
// them sits an interval this bridge measured. The announcement carries no interval because at the moment
// it is spoken nothing has been measured yet; inventing one there would be the same class of lie as
// announcing the completion.
func TestACompactionIsReportedAtBothEndsAndTheEndCarriesWhatTheBridgeMeasured(t *testing.T) {
	_, out, s := compactionRunningSession(t, 81)

	s.feedHarnessEvent(map[string]any{"type": "compaction_start", "reason": "threshold"})
	started, ok := nextReport(t, out, 2*time.Second)
	if !ok {
		t.Fatal("the agent said it was narrowing its context and no report reached the reader at all")
	}
	if started.Kind != contract.ReportContextCompacting {
		t.Fatalf("a compaction that has only begun is reported as %q, which reads as an operation that ended", started.Kind)
	}
	if started.Elapsed != 0 {
		t.Fatalf("the announcement carries an interval of %v, measured before anything was measured", started.Elapsed)
	}

	s.feedHarnessEvent(map[string]any{
		"type": "compaction_end", "reason": "threshold", "aborted": false, "willRetry": false,
		"result": map[string]any{"summary": "the summary pi wrote", "tokensBefore": float64(172512)},
	})
	end, ok := nextReport(t, out, 2*time.Second)
	if !ok {
		t.Fatal("the compaction ended and the reader was never told how")
	}
	if end.Kind != contract.ReportContextCompacted {
		t.Fatalf("a compaction whose result pi delivered is reported as %q", end.Kind)
	}
	if end.Elapsed <= 0 {
		t.Fatalf("the completion carries no interval, though this bridge armed the clock at the announcement: %v", end.Elapsed)
	}
}

// TestOneCompactionIsAnnouncedOnceEvenWhenTheAgentAnnouncesItTwice is the reader's protection against the
// duplicate they were already complaining about. pi announces one compaction twice — measured in the run
// that opened at 08:33:14 on 2026-11-07, where the two `compaction_start` events arrived 1.4 s apart — and
// the reader who counts these messages must not be handed the same announcement twice for one operation.
// Only the clock's own repeat is allowed to speak again after the first announcement, and it says something
// the first one could not: how long the wait has already cost.
func TestOneCompactionIsAnnouncedOnceEvenWhenTheAgentAnnouncesItTwice(t *testing.T) {
	m, out, s := compactionRunningSession(t, 89)
	m.setCompactionFollowUp(time.Hour)

	s.feedHarnessEvent(map[string]any{"type": "compaction_start", "reason": "threshold"})
	if first, ok := nextReport(t, out, 2*time.Second); !ok || first.Kind != contract.ReportContextCompacting {
		t.Fatalf("the announcement did not reach the reader: %+v ok=%v", first, ok)
	}

	s.feedHarnessEvent(map[string]any{"type": "compaction_start", "reason": "threshold"})
	if again, ok := nextReport(t, out, 50*time.Millisecond); ok {
		t.Fatalf("the reader was told about one compaction twice, and the second announcement of the same operation is the duplicate this change exists to stop: %+v", again)
	}

	// The operation still has to end in the reader's eyes, and the end is a different sentence.
	s.feedHarnessEvent(map[string]any{"type": "compaction_end", "reason": "threshold", "aborted": false, "willRetry": false,
		"result": map[string]any{"summary": "s"}})
	end, ok := nextReport(t, out, 2*time.Second)
	if !ok || end.Kind != contract.ReportContextCompacted {
		t.Fatalf("suppressing the duplicate announcement also suppressed the end of the compaction: %+v ok=%v", end, ok)
	}
}

// TestACompactionThatOutlastsItsIntervalSaysAgainThatItIsStillWaiting is the reader of a long wait: one
// announcement is not enough when the wait is minutes, and the repeat is what tells them the wait is
// known. It arrives with the elapsed time, and it stops the moment the agent says how it ended — a
// repeat that outlived its own operation would be a new way to lie to the same reader.
func TestACompactionThatOutlastsItsIntervalSaysAgainThatItIsStillWaiting(t *testing.T) {
	m, out, s := compactionRunningSession(t, 82)
	interval := 20 * time.Millisecond
	m.setCompactionFollowUp(interval)

	s.feedHarnessEvent(map[string]any{"type": "compaction_start", "reason": "threshold"})
	if first, ok := nextReport(t, out, 2*time.Second); !ok || first.Elapsed != 0 {
		t.Fatalf("the announcement of the compaction did not arrive as the first report: %+v ok=%v", first, ok)
	}

	repeat, ok := nextReport(t, out, 2*time.Second)
	if !ok {
		t.Fatal("a compaction still running past the interval said nothing more, so the reader waited blind")
	}
	if repeat.Kind != contract.ReportContextCompacting {
		t.Fatalf("the repeat of a running compaction is the concept %q, which announces something else entirely", repeat.Kind)
	}
	if repeat.Elapsed < interval {
		t.Fatalf("the repeat claims an interval of %v, shorter than the %v that had to pass before it was honest", repeat.Elapsed, interval)
	}

	s.feedHarnessEvent(map[string]any{"type": "compaction_end", "reason": "threshold", "aborted": false, "result": map[string]any{"summary": "s"}})
	if _, ok := nextReport(t, out, 2*time.Second); !ok {
		t.Fatal("the end of the compaction was never reported, so nothing ended the clock either")
	}
	if extra, ok := nextReport(t, out, 10*interval); ok {
		t.Fatalf("a follow-up arrived after the compaction ended (%+v): the clock outlived the operation it described", extra)
	}
}

// TestACancelledCompactionIsReportedAsCancelledAndNeverAsCompleted covers the ending pi reaches when
// the reader stops a run, or when an extension refuses the narrowing: `aborted` is true, there is no
// result, and the reader was promised nothing about the context being smaller.
func TestACancelledCompactionIsReportedAsCancelledAndNeverAsCompleted(t *testing.T) {
	m, out, s := compactionRunningSession(t, 83)
	m.setCompactionFollowUp(time.Hour)

	s.feedHarnessEvent(map[string]any{"type": "compaction_start", "reason": "manual"})
	if first, ok := nextReport(t, out, 2*time.Second); !ok || first.Kind != contract.ReportContextCompacting {
		t.Fatalf("the announcement did not arrive: %+v ok=%v", first, ok)
	}

	s.feedHarnessEvent(map[string]any{"type": "compaction_end", "reason": "manual", "aborted": true, "willRetry": false})
	end, ok := nextReport(t, out, 2*time.Second)
	if !ok {
		t.Fatal("a cancelled compaction reached the reader as silence")
	}
	if end.Kind == contract.ReportContextCompacted {
		t.Fatal("a compaction pi aborted is reported to the reader as a completed one")
	}
	if end.Kind != contract.ReportContextCompactionCancelled {
		t.Fatalf("a cancelled compaction is reported as %q", end.Kind)
	}
	if s.compacting() {
		t.Fatal("the clock is still armed after the agent said how it ended, so the follow-ups would keep coming")
	}
}

// TestAFailedCompactionCarriesTheAgentsOwnReason is the third ending, and the one the reader cannot do
// anything about without the text: pi composed «Auto-compaction failed: ...» with the cause in it, and
// this bridge's job is to hand that text over, not to summarise a failure it did not hit.
func TestAFailedCompactionCarriesTheAgentsOwnReason(t *testing.T) {
	_, out, s := compactionRunningSession(t, 84)

	s.feedHarnessEvent(map[string]any{"type": "compaction_end", "reason": "auto", "aborted": false, "willRetry": false,
		"errorMessage": "Auto-compaction failed: upstream said no"})
	end, ok := nextReport(t, out, 2*time.Second)
	if !ok {
		t.Fatal("a compaction that failed reached the reader as silence")
	}
	if end.Kind != contract.ReportContextCompactionFailed {
		t.Fatalf("a failed compaction is reported as %q", end.Kind)
	}
	if !strings.Contains(end.Detail, "upstream said no") {
		t.Fatalf("the agent's own reason did not survive the trip to the reader: %q", end.Detail)
	}
}

// TestAPromptWaitReleasedByItsBoundWhileTheAgentCompactsReplacesNoClient is the sentence that keeps the
// incident from coming back through the released causes. The wait was ended by the backstop, which is one
// of the three identities sendPrompt acts on, and the recycle still must not happen: the process is alive
// and told the bridge so in its own stream. The second half is the other half of the rule — once the agent
// has said how its compaction ended and the run it opened has closed, the same cause recycles exactly
// once, and the journal names the cause it acted on, so an operator is not left guessing which of the
// three it was.
func TestAPromptWaitReleasedByItsBoundWhileTheAgentCompactsReplacesNoClient(t *testing.T) {
	m := NewManager("", nil, "", 2)
	m.setAgentWait(Milliseconds(40))
	// The agent answers nothing more within the bound this centre wrote down - the backstop the adapter
	// names - which is one of the three causes a prompt send acts on.
	a := newFakeAgent(m, convOf(85))
	a.answerErr = agentpi.ErrAwaitingCeiling
	a.refusal = agent.RefusalGaveUpWaiting
	ctx := context.Background()
	s := &Session{ConvID: convOf(85), Dir: "/tmp", Status: "idle", Manager: m, ctx: ctx, draftID: "1", live: true}
	m.sessions[convOf(85)] = s

	s.feedHarnessEvent(map[string]any{"type": "compaction_start", "reason": "threshold"})
	if !s.compacting() {
		t.Fatal("the compaction the agent announced did not arm the session's clock, so nothing stands between a working process and the recycle")
	}
	if err := m.SendPrompt(ctx, 85, "/tmp", "hello", nil, nil); err != nil {
		t.Fatalf("the bridge reported the prompt as a failure it knew nothing about: %v", err)
	}
	if a.revives != 0 {
		t.Fatalf("an agent inside a compaction was revived %d times; the revival throws the summarization away and the fresh process starts it again", a.revives)
	}
	if !s.live {
		t.Fatal("the agent this bridge is compacting inside stopped being live")
	}
	if !s.compacting() {
		t.Fatal("a send that gave up un-armed the clock the agent armed")
	}
	if s.queue.Len() != 0 {
		t.Fatal("the prompt was re-queued although it is already inside the pi process that is compacting; the reader would be answered twice")
	}
	if s.Status != "running" {
		t.Fatalf("a prompt pi accepted left the chat marked %q while its run is open", s.Status)
	}

	// The agent says its compaction failed; the clock comes down; the run pi had opened closes the way a
	// terminal event would close it. Only now is a released wait evidence about a client again.
	s.feedHarnessEvent(map[string]any{"type": "compaction_end", "reason": "threshold", "aborted": false, "willRetry": false,
		"errorMessage": "Auto-compaction failed: the summarization stopped making progress"})
	if s.compacting() {
		t.Fatal("the end report left the clock armed")
	}
	s.feedHarnessEvent(agentEndWith(assistantMessage("An answer.", "stop")))

	logged := captureLog(t)
	if err := m.SendPrompt(ctx, 85, "/tmp", "hello again", nil, nil); err != nil {
		t.Fatalf("the second prompt send was expected to be handled by the queue, not by an error: %v", err)
	}
	if a.revives != 1 {
		t.Fatalf("a released wait with no clock running revived the agent %d times, want exactly once", a.revives)
	}
	out := logged.String()
	if !strings.Contains(out, "released by an agent that answers no more") {
		t.Fatalf("the recycle did not say what it acted on, so the journal cannot answer which client it replaced and why.\nlogged: %s", out)
	}
	if !strings.Contains(out, "pi long wait gave up") {
		t.Fatalf("the recycle did not name the cause it saw, so the journal leaves the three identities indistinguishable.\nlogged: %s", out)
	}
}

// TestARunEndAndAGoneProcessBothClearTheClock keeps the clock from outliving what it describes. A run
// that ended is not inside its agent's compaction, and a process that died cannot still be compacting:
// either clock would repeat an announcement that stopped being true and would hold back the recycle the
// next wedged client genuinely needs.
func TestARunEndAndAGoneProcessBothClearTheClock(t *testing.T) {
	_, _, running := compactionRunningSession(t, 86)
	running.feedHarnessEvent(map[string]any{"type": "compaction_start", "reason": "threshold"})
	if !running.compacting() {
		t.Fatal("the clock did not arm")
	}
	running.feedHarnessEvent(agentEndWith(assistantMessage("An answer.", "stop")))
	if running.compacting() {
		t.Fatal("a run that ended left a compaction clock running")
	}

	m := NewManager("", nil, "", 2)
	dead := &Session{ConvID: convOf(87), Dir: "/tmp", Status: "running", Manager: m, ctx: context.Background()}
	m.sessions[convOf(87)] = dead
	dead.feedHarnessEvent(map[string]any{"type": "compaction_start", "reason": "threshold"})
	if !dead.compacting() {
		t.Fatal("the clock did not arm for the session whose process is about to go")
	}
	m.onProcessExit(dead)
	if dead.compacting() {
		t.Fatal("a dead process left a clock promising a compaction it can no longer finish")
	}
}

// TestTheFollowUpOfOneCompactionDoesNotStumbleOntoTheNext guards the clock against pi's own retry
// pattern, where a compaction can be announced again while the first is still on the record, and against
// the ordering where a timer fired just as its clock was being cleared. An armed clock is left running —
// a reader told «already 4 min» is not reset by the retry that follows — and a stale timer never touches the
// clock of a compaction armed after it, because that clock belongs to the newer operation.
func TestTheFollowUpOfOneCompactionDoesNotStumbleOntoTheNext(t *testing.T) {
	m, _, s := compactionRunningSession(t, 88)
	m.setCompactionFollowUp(time.Hour)

	s.feedHarnessEvent(map[string]any{"type": "compaction_start", "reason": "auto"})
	s.mu.Lock()
	firstArmed, firstRound, firstStarted := s.compactionTimer, s.compactionRound, s.compactionStarted
	s.mu.Unlock()
	if firstArmed == nil || firstRound == nil {
		t.Fatal("no timer and round were armed")
	}

	// A second announcement of a compaction while the first runs must not reset the elapsed time the
	// reader is being measured against.
	s.feedHarnessEvent(map[string]any{"type": "compaction_start", "reason": "auto"})
	s.mu.Lock()
	sameTimer, sameRound, sameStarted := s.compactionTimer, s.compactionRound, s.compactionStarted
	s.mu.Unlock()
	if sameTimer != firstArmed || sameRound != firstRound || !sameStarted.Equal(firstStarted) {
		t.Fatal("a repeated announcement re-armed the clock and reset the elapsed time the reader was promised")
	}

	// The first clock ends; a second compaction begins; and only then does a timer of the first clock
	// reach the lock. It has to leave the second clock standing.
	s.feedHarnessEvent(map[string]any{"type": "compaction_end", "reason": "auto", "aborted": true, "willRetry": false})
	if s.compacting() {
		t.Fatal("the cancelled end left the clock armed")
	}
	firstArmed.Stop()

	s.feedHarnessEvent(map[string]any{"type": "compaction_start", "reason": "threshold"})
	s.mu.Lock()
	secondTimer, secondRound, secondStarted := s.compactionTimer, s.compactionRound, s.compactionStarted
	s.mu.Unlock()
	if secondTimer == nil || secondRound == firstRound || secondStarted.Equal(firstStarted) {
		t.Fatalf("the second compaction did not arm its own clock (round %d vs %d)", roundNumber(firstRound), roundNumber(secondRound))
	}
	if secondRound.n <= firstRound.n {
		t.Fatalf("rounds do not count up (%d then %d), so two arming sites could carry the same identity and a stale timer would act on a newer clock", firstRound.n, secondRound.n)
	}
	firstArmed.Reset(time.Millisecond)
	time.Sleep(30 * time.Millisecond)
	s.mu.Lock()
	afterStale, afterStaleRound := s.compactionTimer, s.compactionRound
	s.mu.Unlock()
	if afterStale != secondTimer || afterStaleRound != secondRound {
		t.Fatal("the stale timer of the first compaction cleared the clock the second one armed")
	}
	s.clearCompactionClock()
}

// roundNumber reads a round's number tolerating a nil round, so a failure message names what was
// missing instead of panicking on the way to saying so.
func roundNumber(r *compactionRound) int {
	if r == nil {
		return -1
	}
	return r.n
}
