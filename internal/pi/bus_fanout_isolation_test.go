package pi

import (
	"context"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// TestOneChatsAgentWorkIsNotReadAsAnotherChatsRun is the regression test for the shape the live session
// set leaves behind when more than one conversation is standing: each session subscribes to the centre's
// one agent bus, and what the bus does is hand every event to every subscriber.
//
// This is not a hypothetical the tree carries quietly. The daemon the Master runs holds one conversation,
// so the fan-out has always had exactly one reader; a second chat, or a session sitting in the detached
// pool while another chat works, is the case where it speaks. And what it produces is not a missed
// optimisation: a chat whose agent never said a word gets a run opened on its own draft, because its
// session handled another session's agent_start exactly as it handles its own.
//
// Row 14.5 of layered-module-architecture removes the shape rather than patching it. Today the only
// addressing on this path is a `Session` pointer riding on a broadcast; after the row, the door a live
// agent speaks through is `agent.RunNotices`, whose one method names the conversation the notice belongs
// to — so the routing is the parameter list, and there is no event on this bus that could arrive at the
// wrong session by being read by the wrong session.

// framesOn is one live agent's own words, delivered as that agent would deliver them.
type framesOn struct {
	client *Client
}

func (f framesOn) speak(t *testing.T, lines ...string) {
	t.Helper()
	if f.client == nil {
		t.Fatal("a conversation was asked to speak with no agent raised for it")
	}
	for _, line := range lines {
		f.client.DeliverLine(line)
	}
}

func TestOneChatsAgentWorkIsNotReadAsAnotherChatsRun(t *testing.T) {
	m := NewManager("", nil, "", 4)
	var raised []*Client
	m.startClientFreshFn = func(ctx context.Context, dir string) (*Client, error) {
		client := newSilentClient()
		raised = append(raised, client)
		return client, nil
	}
	out := make(chan contract.Event, 64)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	// The sessions are raised through startLocked rather than through GetSession, and the reason is a
	// measurement this test made the hard way: GetSession asks a live agent which session it is on
	// (captureSession), a silent client answers nothing, and the read sits out its own 120 s ceiling twice.
	// What is under test is which conversation an agent's words belong to — a fact startLocked settles.
	ctx := context.Background()
	m.mu.Lock()
	if _, err := m.startLocked(ctx, 11, "/project/one"); err != nil {
		t.Fatalf("the first conversation could not be raised: %v", err)
	}
	if _, err := m.startLocked(ctx, 12, "/project/two"); err != nil {
		t.Fatalf("the second conversation could not be raised: %v", err)
	}
	m.mu.Unlock()
	if len(raised) != 2 {
		t.Fatalf("the centre raised %d agents for two conversations", len(raised))
	}
	// Drain what the raising itself put on the bus, so the count below measures the run and nothing else.
	drainReports(t, out)

	// Conversation one opens a run. Conversation two says nothing at all — and must stay silent.
	framesOn{raised[0]}.speak(t, `{"type":"agent_start"}`, `{"type":"agent_settled"}`)

	evs := drainReports(t, out)
	seen := map[contract.ConversationID]int{}
	for _, ev := range evs {
		seen[ev.Conversation]++
	}
	if got := seen[convOf(12)]; got != 0 {
		t.Fatalf("a chat whose agent never spoke was carried %d event(s) of a run: %v — the centre read one conversation's agent work as another conversation's",
			got, kindsOf(evs))
	}
	if seen[convOf(11)] == 0 {
		t.Fatalf("the conversation that did speak reached nobody: %v", kindsOf(evs))
	}
}
