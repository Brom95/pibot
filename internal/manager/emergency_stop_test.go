package manager

import (
	"context"
	agentpi "github.com/brom/pibot/internal/agent/pi"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

// TestTheStatusLabelDoesNotDecideWhetherARunIsCut reproduces the shape of the live wedge of
// 2026-11-06 07:08-07:13: a chat whose run stood still for 4 min 18.7 s while the session was labelled
// "idle" (research.md of `emergency-stop-for-runs`, section "The live wedge"). The old bridge asked the
// label before it asked the agent, so a stop in exactly that chat did nothing at all. Here the same
// label, standing idle, must not stop the cut from going out.
//
// The client answers nothing, on purpose: a silent agent is what a run that will not end looks like
// from the bridge. Reaching the named unacknowledged fact is the whole point of the test — it proves
// the cut was sent, where the old path proved only that the bridge had no intention of sending it.
func TestTheStatusLabelDoesNotDecideWhetherARunIsCut(t *testing.T) {
	m := NewManager("", nil, "", 2)
	m.setCutWait(Milliseconds(30))
	s := &Session{
		ConvID:  convOf(7),
		Dir:     "/tmp",
		Status:  "idle",
		Manager: m,
		ctx:     context.Background(),
	}
	m.sessions[convOf(7)] = s
	s.live = true

	// The cut is the launcher's now. What is measured here is what the centre makes of the adapter's
	// answer: an agent that never acknowledged the cut within the bound, which is the cause the
	// interface has to name.
	a := newFakeAgent(m, convOf(7))
	a.cutErr = agentpi.ErrCutUnacknowledged

	res := m.CutRun(context.Background(), 7, "the reader stopped the run")
	if res.Outcome != CutUnacknowledged {
		t.Fatalf("outcome = %v, want CutUnacknowledged: a session labelled idle still had its agent asked to end the run", res.Outcome)
	}
	if res.Err == nil {
		t.Fatal("an unacknowledged cut came back without the reason the interface has to name")
	}
}

// TestADetachedChatIsStillCuttable closes the same hole from the other side: a session the bridge
// stopped routing to is still alive until the agent settles, so a run in flight there is still this
// chat's run.
func TestADetachedChatIsStillCuttable(t *testing.T) {
	m := NewManager("", nil, "", 2)
	m.setCutWait(Milliseconds(30))
	s := &Session{
		ConvID:  convOf(9),
		Dir:     "/tmp",
		Status:  "running",
		Manager: m,
		ctx:     context.Background(),
	}
	m.mu.Lock()
	m.detached[convOf(9)] = s
	m.mu.Unlock()
	s.live = true

	// The cut is the launcher's now. What is measured here is what the centre makes of the adapter's
	// answer: an agent that never acknowledged the cut within the bound, which is the cause the
	// interface has to name.
	a := newFakeAgent(m, convOf(9))
	a.cutErr = agentpi.ErrCutUnacknowledged

	if res := m.CutRun(context.Background(), 9, "the reader stopped the run"); res.Outcome != CutUnacknowledged {
		t.Fatalf("outcome = %v, want CutUnacknowledged: a detached session still holds this chat's run", res.Outcome)
	}
}

// TestAStopWithNoSessionOfOursSaysSo keeps the honest negative: with nothing of ours running, the stop
// did not cut anything, and the interface is handed that fact rather than a success it cannot state.
func TestAStopWithNoSessionOfOursSaysSo(t *testing.T) {
	m := NewManager("/bin/false", nil, "/tmp", 2)
	if res := m.CutRun(context.Background(), 4242, "the reader stopped the run"); res.Outcome != CutNothingInFlight {
		t.Fatalf("outcome = %v, want CutNothingInFlight", res.Outcome)
	}
	if err := m.Abort(context.Background(), 4242); err != nil {
		t.Fatalf("Abort without a session of ours returned %v, want no error", err)
	}
}

// TestACutNeverSitsOnTheSessionLockWhileItWaits is the shape that keeps the event loop alive. The old
// Abort held the session lock for the whole round trip to pi, so anything the agent said while the
// stop was outstanding — a compaction boundary, the end of the run itself — waited behind the very cut
// meant to end it. The cut must therefore hold no lock while it waits, and this reads the lock the way
// the event loop would: by taking it.
func TestACutNeverSitsOnTheSessionLockWhileItWaits(t *testing.T) {
	m := NewManager("", nil, "", 2)
	m.setCutWait(Milliseconds(400))
	s := &Session{
		ConvID:  convOf(11),
		Dir:     "/tmp",
		Status:  "running",
		Manager: m,
		ctx:     context.Background(),
	}
	m.sessions[convOf(11)] = s
	s.live = true

	done := make(chan CutResult, 1)
	// The cut is the launcher's now. What is measured here is what the centre makes of the adapter's
	// answer: an agent that never acknowledged the cut within the bound, which is the cause the
	// interface has to name.
	a := newFakeAgent(m, convOf(11))
	a.cutErr = agentpi.ErrCutUnacknowledged

	go func() { done <- m.CutRun(context.Background(), 11, "the reader stopped the run") }()

	// The cut is waiting for an agent that answers nothing. Give it a moment to be in its wait, then
	// act as the event loop: the session lock has to be free while the cut stands.
	time.Sleep(30 * time.Millisecond)
	freed := false
	deadline := time.Now().Add(200 * time.Millisecond)
	for !freed && time.Now().Before(deadline) {
		if s.mu.TryLock() {
			s.mu.Unlock()
			freed = true
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !freed {
		t.Fatal("the cut held the session lock while it waited: an event arriving now would queue behind the stop meant to end the run")
	}
	select {
	case res := <-done:
		if res.Outcome != CutUnacknowledged {
			t.Fatalf("outcome = %v, want CutUnacknowledged", res.Outcome)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the cut never came back inside its own bound")
	}
}

// TestACutLeavesTheRunningLabelToTheRunsOwnEnd replaces the promise the old Abort made — "I set the
// session idle" — with the one this change keeps. That promise is what let a session be called idle
// while its run was still streaming: a prompt arriving then queued behind a run the bridge had already
// declared over, and the reader watched an answer that never came. The label belongs to the run's own
// ending, which the bridge sees as the agent's settle, and a cut whose agent never answered must not
// invent that ending.
func TestACutLeavesTheRunningLabelToTheRunsOwnEnd(t *testing.T) {
	m := NewManager("", nil, "", 2)
	// The cut is answered by the ports, not by a process: an agent that never says the session went idle
	// is a verdict the fake states (not acknowledged, no refusal), and the suite that reads this test must
	// not raise a harness to check what a verdict does.
	ports := newFakeAgent(m, convOf(12))
	ports.cutErr = agentpi.ErrCutUnacknowledged
	m.setCutWait(Milliseconds(30))
	out := make(chan contract.Event, 16)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	s := &Session{
		ConvID:  convOf(12),
		Dir:     "/tmp",
		Status:  "running",
		Manager: m,
		ctx:     context.Background(),
		draftID: "7",
	}
	m.sessions[convOf(12)] = s
	s.live = true

	if err := m.Abort(context.Background(), 12); err == nil {
		t.Fatal("Abort on an agent that answers nothing returned no error: the drain was told the turn ended")
	}
	s.mu.Lock()
	status := s.Status
	s.mu.Unlock()
	if status != "running" {
		t.Fatalf("status after an unacknowledged cut = %q, want \"running\": the bridge would be calling idle a run it never saw end", status)
	}

	// And the ending the bridge is allowed to believe in is the agent's own. Delivered, it clears the
	// label and the run closes — which is the promise the old Abort made directly and could not keep.
	s.feedHarnessEvent(map[string]any{
		"type": "agent_end",
		"messages": []any{
			map[string]any{
				"role":       "assistant",
				"stopReason": "stop",
				"content":    []any{map[string]any{"type": "text", "text": "Останавливаюсь."}},
			},
		},
	})
	s.mu.Lock()
	ended := s.Status
	s.mu.Unlock()
	if ended != "idle" {
		t.Fatalf("status after the agent's own end = %q, want \"idle\"", ended)
	}
}

// TestTheValveIsShutWhileTheCompactionClockRuns is the boundary row 12.4 draws between two promises this
// bridge has already made: a reader's stop that ends a run, and a compaction the bridge promised to wait
// out however long it takes. The clock that says a compaction is running is the same one that drives the
// announcement and the follow-ups, so the valve reads the fact the reader is already being told about
// rather than a second opinion of it.
func TestTheValveIsShutWhileTheCompactionClockRuns(t *testing.T) {
	m := NewManager("", nil, "", 2)
	s := &Session{
		ConvID:  convOf(11),
		Dir:     "/tmp",
		Status:  "running",
		Manager: m,
		ctx:     context.Background(),
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.cutValveOpen() {
		t.Fatal("a session with no compaction clock held the valve shut: a run the agent will not end would keep its process")
	}
	s.compactionStarted = time.Now()
	if s.cutValveOpen() {
		t.Fatal("a session whose compaction clock is running opened the valve: the reader's stop would end minutes of local summary work that nothing can resume")
	}
	// The clock is the whole answer: when the end report clears it, the same session's next stop may use
	// the valve again. Nothing here waits on a timer to learn that.
	s.compactionStarted = time.Time{}
	if !s.cutValveOpen() {
		t.Fatal("the valve stayed shut after the compaction clock was cleared: the session is ordinary again")
	}
}
