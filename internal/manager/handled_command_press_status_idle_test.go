package manager

// Row 3.2 of `a-handled-prompt-never-opens-a-run` asked for a tap: a control whose command the agent handles
// without a run leaves `/status` answering idle, and the message the reader writes right after it reaches the
// agent. The assertion it wants is not about a tap - it is about what the centre says about the chat after an
// answer of `disposition: handled` - so the rule the Master set on 2026-11-07 («a criterion of the kind "press
// control, measure the log" is a bad criterion; a line has its Verify changed into a test») moves its Verify here, and the
// live reading the row recorded stays supplementary evidence rather than the criterion.
//
// `TestAHandledPromptNeverOpensARun` already holds the middle of that chain: the parked tap, its handoff, the
// handled answer, and the running mark coming down. What it does not read is the two ends the row states:
// what `/status` answers afterwards, and whether the reader's next message reaches the agent. This test reads
// exactly those, and it reads them through the same doors the reader's `/status` and the reader's next message
// travel through - `Manager.State` is the ask the interface side's bot.go makes for `/status`, and the queue length
// is the difference between his message reaching the agent and standing in a park behind a run that never
// started.
//
// The command is `/search-config`, the one the reader tapped at 10:11:05 on 2026-11-06 and which pi answered
// with `{"disposition": "handled"}` and no run events (AGENTS.md; `internal/agent/pi/disposition.go`).

import (
	"context"
	"testing"
)

func TestAHandledCommandPressLeavesStatusIdleAndSendsTheNextMessage(t *testing.T) {
	const chat = 45
	m := NewManager("", nil, "", 2)
	s := &Session{ConvID: convOf(chat), Dir: "/tmp", Status: "idle", Manager: m, ctx: context.Background(), draftID: "1"}
	// The answer to a send comes from the agent side through the run driver: this test needs an
	// agent that says it started a run, and - where the park hands a tapped command over - one that
	// says it handled that one and opened nothing.
	a := newFakeAgent(m, convOf(chat))
	a.answer = startedRun()
	a.answer2 = consumedRun()
	// The reader writes again after the handled command: that message opens its own run.
	a.answer3 = startedRun()
	m.sessions[convOf(chat)] = s
	s.live = true

	// The run that was already going when the reader tapped the control.
	go func() {
		_ = m.SendPrompt(context.Background(), chat, "/tmp", "write the report", nil, nil)
	}()
	waitForStatus(t, s, "running", "a prompt the agent started should have the chat running")

	// The tap: an agent command, which pi does not allow under steering at all, so it waits in the park.
	if err := m.SendPrompt(context.Background(), chat, "/tmp", "/search-config", nil, nil); err != nil {
		t.Fatalf("the parked command returned an error: %v", err)
	}
	s.mu.Lock()
	parked := s.queue.Len()
	s.mu.Unlock()
	if parked != 1 {
		t.Fatalf("the tapped command did not wait in the park as it should: queue length %d, want 1", parked)
	}

	// The run ends, and the park hands the command over.
	s.feedHarnessEvent(runEndEvent("The report is written."))
	if waited := waitForQueueToEmpty(s); waited != 0 {
		t.Fatalf("the park never handed the tapped command over: it still holds %d prompt(s) after the run ended", waited)
	}

	// The agent's answer to the handed-over command, as it was measured live: handled, and no run.

	// End one of the row, read through the door `/status` opens. State is the ask
	// the interface side's bot.go makes for `/status`, so an answer of "running" here is the «⏳ running» the reader
	// read at 10:13:24 on 2026-11-06 while pi had been idle for two minutes.
	state, err := m.State(context.Background(), chat)
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	if state != "idle" {
		t.Fatalf("after a command the agent handled, /status would answer %q: the chat is held by a run the agent never started", state)
	}

	// The other end of the row: the reader writes. That message has to reach the agent rather than join a park
	// behind a run that never opened. A parked message leaves the status idle and the park holding one prompt,
	// so these two readings together are the whole promise, not a restatement of one of them.
	go func() {
		_ = m.SendPrompt(context.Background(), chat, "/tmp", "Continue, I am writing you from telegram", nil, nil)
	}()
	waitForStatus(t, s, "running", "the message written after a handled command must travel to the agent, not park behind a run the agent never started")
	s.mu.Lock()
	waiting := s.queue.Len()
	s.mu.Unlock()
	if waiting != 0 {
		t.Fatalf("the message after a handled command is standing in the park while the agent is idle: queue holds %d prompt(s)", waiting)
	}

	// The centre's own fact about that message: it started its run, so it neither joined a run in flight nor
	// waits for one (row 3.2 of reader-text-steers-the-run spells the three states as names).
	if got := m.LastPromptArrival(chat); got != ArrivalNone {
		t.Fatalf("the message after a handled command reports arrival %v, want ArrivalNone: the centre thinks it joined or awaits a run in flight", got)
	}
}
