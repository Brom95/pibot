package pi

import (
	"context"
	"github.com/brom/pibot/internal/manager"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

// streamEvent builds one of pi's streaming message events for a test that must
// drive a conversation through the real event path rather than the reconstruction's
// own unit tests.
func streamEvent(index int, kind, delta string) map[string]any {
	ame := map[string]any{"type": kind, "contentIndex": float64(index)}
	if delta != "" {
		ame["delta"] = delta
	}
	return map[string]any{"type": "message_update", "assistantMessageEvent": ame}
}

func agentEndWith(messages ...any) map[string]any {
	return map[string]any{"type": "agent_end", "messages": messages}
}

func assistantMessage(text, stopReason string) map[string]any {
	return map[string]any{
		"role":       "assistant",
		"stopReason": stopReason,
		"content":    []any{map[string]any{"type": "text", "text": text}},
	}
}

// runEndOn waits for the run's outcome on the output bus.
func runEndOn(t *testing.T, out chan contract.Event) contract.Event {
	t.Helper()
	select {
	case ev := <-out:
		if ev.Kind != contract.RunEnd {
			t.Fatalf("event kind = %v, want %v", ev.Kind, contract.RunEnd)
		}
		return ev
	case <-time.After(2 * time.Second):
		t.Fatal("no run_end reached the output bus")
	}
	return contract.Event{}
}

// TestMessageUpdateEndMarkerWithoutDeltasKeepsTheConversationAlive is the bridge
// half of the regression test for a crash found while the run's reconstruction moved
// into internal/agent/pi: pi closed a content block with an end marker whose deltas
// never arrived, and this bridge read the block's text before checking the block
// existed. That panicked the goroutine draining a conversation's agent events, which
// is how a conversation stops replying. The conversation must keep streaming after a
// marker that carried nothing.
func TestMessageUpdateEndMarkerWithoutDeltasKeepsTheConversationAlive(t *testing.T) {
	m := NewManager("", nil, "", 2)
	m.SetDetailStore(detailStoreWith(t, manager.DetailFull, manager.DetailFull))
	out := make(chan contract.Event, 16)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	s := &Session{ConvID: convOf(71), Dir: "/tmp", Status: "running", Manager: m, ctx: context.Background()}
	m.sessions[convOf(71)] = s
	// The run is opened the way a live agent opens it, because the reading of a conversation starts its
	// reconstruction of a run when the turn announces itself: text that arrived before any turn began
	// belongs to no run, and a reconstruction of nothing would attribute another turn's pieces to this one.
	s.feedHarnessEvent(map[string]any{"type": "agent_start"})

	s.feedHarnessEvent(streamEvent(3, "text_end", ""))
	s.feedHarnessEvent(streamEvent(4, "thinking_end", ""))
	s.feedHarnessEvent(streamEvent(5, "text_delta", "still streaming"))
	s.feedHarnessEvent(streamEvent(5, "text_end", ""))

	for i := 0; i < 4; i++ {
		var ev contract.Event
		select {
		case ev = <-out:
		case <-time.After(2 * time.Second):
			t.Fatal("the streamed answer never reached the output bus: the event path died on an empty end marker")
		}
		if ev.Kind == contract.RunBlock && ev.Block != nil && ev.Block.Text == "still streaming" {
			return
		}
	}
	t.Fatal(`no answer block after a run streamed past empty end markers`)
}

// TestFinishCarriesTheAnswerWhenTheLiveStreamProducedNone is the regression test for
// an answer dropped in silence: a run whose answer block was closed by a marker that
// carried no text still counted as "answered live", and the answer extracted from the
// run's own messages was then thrown away — so the run's outcome carried nothing,
// which is exactly the dependence on the draft state the streamed-answer carry exists
// to remove.
func TestFinishCarriesTheAnswerWhenTheLiveStreamProducedNone(t *testing.T) {
	m := NewManager("", nil, "", 2)
	out := make(chan contract.Event, 16)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	s := &Session{ConvID: convOf(72), Dir: "/tmp", Status: "running", Manager: m, ctx: context.Background()}
	m.sessions[convOf(72)] = s
	s.draftID = "1"

	s.feedHarnessEvent(streamEvent(0, "text_end", ""))
	s.feedHarnessEvent(agentEndWith(assistantMessage("Recovered answer.", "stop")))

	if ev := runEndOn(t, out); ev.Text != "Recovered answer." {
		t.Fatalf("run_end text = %q, want the answer the run produced", ev.Text)
	}
}

// TestFinishDoesNotRepeatAnAnswerThatStreamedLive guards the other half of the same
// rule: an answer the reader already saw as a streamed block must not be appended a
// second time, and the run's outcome must carry the streamed text rather than the
// duplicate.
func TestFinishDoesNotRepeatAnAnswerThatStreamedLive(t *testing.T) {
	m := NewManager("", nil, "", 2)
	out := make(chan contract.Event, 16)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	s := &Session{ConvID: convOf(73), Dir: "/tmp", Status: "running", Manager: m, ctx: context.Background()}
	m.sessions[convOf(73)] = s
	s.draftID = "1"

	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
	s.feedHarnessEvent(streamEvent(0, "text_delta", "The answer "))
	s.feedHarnessEvent(streamEvent(0, "text_end", ""))
	s.feedHarnessEvent(agentEndWith(assistantMessage("The answer is here.", "stop")))

	var block *contract.Block
	var ev contract.Event
	// The run's opening reaches the bus before its answer does, so this waits for the two things the test
	// is about rather than counting events: a block carrying the answer, and the run's outcome.
	deadline := time.After(2 * time.Second)
	for block == nil || ev.Kind != contract.RunEnd {
		select {
		case got := <-out:
			switch {
			case got.Kind == contract.RunBlock && got.Block != nil:
				block = got.Block
			case got.Kind == contract.RunEnd:
				ev = got
			}
		case <-deadline:
			t.Fatalf("the streamed answer and the run outcome never both reached the output bus: block=%+v event=%+v", block, ev)
		}
	}
	if block == nil || block.Kind != contract.BlockAnswer || block.Text != "The answer" {
		t.Fatalf("streamed block = %+v, want the answer as it streamed", block)
	}
	if ev.Text != "The answer" {
		t.Fatalf("run_end text = %q, want the streamed answer the reader already saw", ev.Text)
	}
}

// TestSummaryLevelRunCollapsesItsOwnToolLedger pins that a run's actions are counted
// from the run itself: two tool actions in one run surface as one line at the run's
// end, and the next run does not inherit them.
func TestSummaryLevelRunCollapsesItsOwnToolLedger(t *testing.T) {
	m := NewManager("", nil, "", 2)
	m.SetDetailStore(detailStoreWith(t, manager.DetailFull, manager.DetailSummary))
	out := make(chan contract.Event, 16)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	s := &Session{ConvID: convOf(74), Dir: "/tmp", Status: "running", Manager: m, ctx: context.Background()}
	m.sessions[convOf(74)] = s
	s.startStream()

	for _, tool := range []string{"bash", "read"} {
		s.feedHarnessEvent(map[string]any{"type": "tool_execution_start", "toolName": tool, "args": map[string]any{}})
	}
	s.feedHarnessEvent(agentEndWith(assistantMessage("done", "stop")))

	var found bool
	deadline := time.After(2 * time.Second)
	for i := 0; i < 2; i++ {
		select {
		case ev := <-out:
			if ev.Kind == contract.RunBlock && ev.Block != nil && ev.Block.Text == "ran 2 actions" {
				found = true
			}
		case <-deadline:
			t.Fatal("the run's tool actions never collapsed onto the output bus")
		}
	}
	if !found {
		t.Fatal("no collapsed tool-action line for the run's two actions")
	}

	if count := s.runToolCount; count != 2 {
		t.Fatalf("run tool count = %d, want the run keeping its own account of its actions", count)
	}
	s.startStream()
	if count := s.runToolCount; count != 0 {
		t.Fatalf("new run tool count = %d, want a fresh run to start with nothing counted", count)
	}
}
