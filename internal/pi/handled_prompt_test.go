package pi

// A prompt the agent handled without a run must not hold the chat running.
//
// The reader's report of 2026-11-06: the message he sent never reached the agent. It reached the bridge and
// sat in the per-chat queue behind a run the agent never opened. The journal of chat 123456789 wrote it out:
// the command "/search-config" he tapped went over at 10:11:05 (stage=handoff), the agent answered with a
// notify and nothing else, and the reader's next message parked at 10:12:31 behind a mark nothing ever
// cleared. The agent had said what happened, in the answer the bridge threw away: pi answers a prompt with
// data.disposition, and docs/rpc.md:67 says of "handled" that "no run started for this prompt, so don't wait
// for agent_settled". Measured against the managed release 1.5.0 on this machine the same morning: /model
// answered {"disposition": "started"} and sent agent_start; /search-config answered
// {"disposition": "handled"} and sent no run events at all.

import (
	"context"
	"testing"
	"time"
)

// TestAHandledPromptNeverOpensARun is the regression test for the chat that stopped answering. A run the
// agent opened hands the reader's parked message over, and that handoff raises the running mark before it
// sends. When the agent answers the handed-over prompt by saying it handled it, no run opened, so no terminal
// event is coming: the bridge has to take its own mark back down. Otherwise the chat stays running forever,
// every later message parks, and /status keeps answering "running" while the agent has been idle for minutes.
func TestAHandledPromptNeverOpensARun(t *testing.T) {
	m := NewManager("", nil, "", 2)
	s := &Session{ConvID: convOf(41), Dir: "/tmp", Status: "idle", Manager: m, ctx: context.Background(), draftID: "1"}
	// The answer to a send comes from the agent side through the run driver: this test needs an
	// agent that says it started a run, and - where the park hands a tapped command over - one that
	// says it handled that one and opened nothing.
	a := newFakeAgent(m, convOf(41))
	a.answer = startedRun()
	a.answer2 = consumedRun()
	m.sessions[convOf(41)] = s
	s.live = true

	// A run the agent started: its prompt is answered "started", and the chat is running by the agent's word.
	go func() {
		_ = m.SendPrompt(context.Background(), 41, "/tmp", "write the report", nil, nil)
	}()
	waitForStatus(t, s, "running", "a prompt the agent started should have the chat running")

	// The reader taps a command while that run is going, so his tap waits in the per-chat queue.
	if err := m.SendPrompt(context.Background(), 41, "/tmp", "/search-config", nil, nil); err != nil {
		t.Fatalf("the parked prompt returned an error: %v", err)
	}
	s.mu.Lock()
	parked := s.queue.Len()
	s.mu.Unlock()
	if parked != 1 {
		t.Fatalf("the tapped command did not wait in the queue as it should: queue length %d, want 1", parked)
	}

	// That run ends with its answer, and the queue hands the tapped command over to the agent.
	s.feedHarnessEvent(runEndEvent("The report is written."))
	if waited := waitForQueueToEmpty(s); waited != 0 {
		t.Fatalf("the queue never handed the tapped command over: it still holds %d prompt(s) after the run ended", waited)
	}

	// The agent's answer to the handed-over command: it handled it, and it started no run. This is the answer
	// measured live on 2026-11-06 for /search-config, which needs interactive mode.

	// What the reader has to be able to rely on: the chat is not held by a run that never started, so his next
	// message reaches the agent instead of joining a queue behind it.
	s.mu.Lock()
	status := s.Status
	s.mu.Unlock()
	if status != "idle" {
		t.Fatalf("a prompt the agent handled left the chat %q: his next message parks behind a run the agent never started, and /status keeps answering running while pi has been idle", status)
	}
}

// TestAPromptTheAgentStartedKeepsTheRunOpen is the other side of the same answer. The bridge takes back its
// own mark only when the agent says it handled the prompt: when the agent says it started, the run is the
// agent's to end, and the mark stands until that ending arrives. Without this guard the fix would clear the
// mark on every prompt and let the reader's next message pile onto a run that is going.
func TestAPromptTheAgentStartedKeepsTheRunOpen(t *testing.T) {
	m := NewManager("", nil, "", 2)
	s := &Session{ConvID: convOf(43), Dir: "/tmp", Status: "idle", Manager: m, ctx: context.Background(), draftID: "1"}
	// The answer to a send comes from the agent side through the run driver: this test needs an
	// agent that says it started a run, and - where the park hands a tapped command over - one that
	// says it handled that one and opened nothing.
	a := newFakeAgent(m, convOf(43))
	a.answer = startedRun()
	m.sessions[convOf(43)] = s
	s.live = true

	go func() {
		_ = m.SendPrompt(context.Background(), 43, "/tmp", "hello", nil, nil)
	}()
	time.Sleep(200 * time.Millisecond)

	s.mu.Lock()
	status := s.Status
	s.mu.Unlock()
	if status != "running" {
		t.Fatalf("a run the agent started left the chat %q, want running: the bridge may take back its own mark, never the agent's run", status)
	}
}

// deliverAnswer answers the requests the client registered under the given ids, the way pi answers a prompt
// with its disposition. The silent client counts its requests from req_0, so the caller names the ids the
// stages of this test produce rather than guessing one. A response whose id no request waits under is dropped,
// so every id in the stage is offered again for as long as that stage's send may still be on its way.
func deliverAnswer(t *testing.T, client *Client, disposition string, ids ...string) {
	t.Helper()
	lines := make([]string, 0, len(ids))
	for _, id := range ids {
		lines = append(lines, `{"id":"`+id+`","type":"response","command":"prompt","success":true,"data":{"disposition":"`+disposition+`"}}`)
	}
	for i := 0; i < 40; i++ {
		for _, line := range lines {
			client.DeliverLine(line)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// waitForStatus waits for the session to carry the status a step is supposed to produce. The session lock is
// held for the whole duration of a send, so this only runs where no send is in flight.
func waitForStatus(t *testing.T, s *Session, want string, why string) {
	t.Helper()
	for i := 0; i < 60; i++ {
		s.mu.Lock()
		got := s.Status
		s.mu.Unlock()
		if got == want {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("%s: status never became %q", why, want)
}

// waitForQueueToEmpty waits for the queue to hand its prompt over, and reports how many prompts it still
// holds when the waiting ends.
func waitForQueueToEmpty(s *Session) int {
	for i := 0; i < 60; i++ {
		s.mu.Lock()
		waiting := s.queue.Len()
		s.mu.Unlock()
		if waiting == 0 {
			return 0
		}
		time.Sleep(20 * time.Millisecond)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.queue.Len()
}

// runEndEvent is an agent_end carrying an assistant answer, the ending a run produces when it wrote what the
// reader was waiting for. The package already names the event kind agentEndEvent.
func runEndEvent(answer string) map[string]any {
	return map[string]any{
		"type": "agent_end",
		"messages": []any{
			map[string]any{
				"role":       "assistant",
				"stopReason": "stop",
				"content":    []any{map[string]any{"type": "text", "text": answer}},
			},
		},
	}
}
