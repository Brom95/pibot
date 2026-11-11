package pi

import (
	"context"
	"testing"
)

// openspec/changes/the-call-as-text-ending-is-named-and-asked, row 2.1.
//
// closingAskChainLimit's own comment records the lesson of 2026-11-03: a run can be refused its closing ask
// because the budget was spent by earlier runs, and back then the only thing that refilled it was a prompt
// the reader sent. Steering (openspec/changes/reader-text-steers-the-run) opened a second door for a
// reader's message - a text that joins a run already in flight - and that door refills nothing, so the
// lesson came back through it: the reader spoke, the chain did not restart, and the next silent ending of
// that run closed with its outcome line and no continuation.

func spentBudgetSteeringSession(t *testing.T, asks *askRecorder, answer *RpcResponse, sendErr error) (*Manager, *Session, *[]map[string]any) {
	t.Helper()
	m, s, _ := askTestSession(t, asks)
	m.sessions[convOf(42)] = s
	s.Client = newSilentClient()
	s.Status = "running"
	s.draftID = "1"
	// The earlier runs of this chat already spent the whole chain.
	s.closingAskUsed = closingAskChainLimit
	frames, send := steerRecorder(answer, sendErr)
	m.sendSteerFn = send
	t.Cleanup(func() {
		m.mu.Lock()
		delete(m.sessions, convOf(42))
		m.mu.Unlock()
	})
	return m, s, frames
}

func TestASteeredReadersMessageRefillsTheAskBudget(t *testing.T) {
	logs := captureLog(t)
	asks := newAskRecorder()
	joined := &RpcResponse{Command: "steer", Success: true, Data: map[string]any{"disposition": "queued"}}
	m, s, frames := spentBudgetSteeringSession(t, asks, joined, nil)

	if err := m.SendPrompt(context.Background(), 42, "/tmp", "покажи сначала диф, потом отчёт", nil, nil); err != nil {
		t.Fatalf("the steered text returned an error: %v", err)
	}
	if len(*frames) != 1 {
		t.Fatalf("the reader's text did not join the run in flight (%d steer frames): the test is not driving the door it names", len(*frames))
	}

	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
	s.feedHarnessEvent(assistantEnd("stop", ""))
	waitForAsks(t, asks, 1)

	if countLines(logs, "run closed with no answer") != 1 {
		t.Fatalf("a reader's message joined the run and the next silent ending was still refused its ask: %s", logs.String())
	}
}

func TestAParkedReadersMessageRefillsTheAskBudget(t *testing.T) {
	logs := captureLog(t)
	asks := newAskRecorder()
	refused := &RpcResponse{Command: "steer", Success: false, Error: "the kernel took no steer"}
	m, s, frames := spentBudgetSteeringSession(t, asks, refused, nil)

	if err := m.SendPrompt(context.Background(), 42, "/tmp", "подожди с отчётом", nil, nil); err != nil {
		t.Fatalf("the parked text returned an error: %v", err)
	}
	if len(*frames) != 1 {
		t.Fatalf("the steer was not attempted (%d frames): the test is not driving the door it names", len(*frames))
	}

	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
	s.feedHarnessEvent(assistantEnd("stop", ""))
	waitForAsks(t, asks, 1)

	if countLines(logs, "run closed with no answer") != 1 {
		t.Fatalf("a reader's message waited for the run and the next silent ending was still refused its ask: %s", logs.String())
	}
}
