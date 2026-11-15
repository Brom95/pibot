package manager

import (
	"context"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

// TestWithTraceIDCarriesCorrelationID verifies that the delivery correlation id
// travels through the context: the Telegram update id attached to a prompt
// must be readable downstream (park / handoff / finalise / deliver stages).
func TestWithTraceIDCarriesCorrelationID(t *testing.T) {
	ctx := contract.WithTraceID(context.Background(), "987654321")
	if got := contract.TraceIDFrom(ctx); got != "987654321" {
		t.Fatalf("contract.TraceIDFrom(ctx) = %q, want %q", got, "987654321")
	}
	if got := contract.TraceIDFrom(context.Background()); got != "" {
		t.Fatalf("TraceID(background) = %q, want empty", got)
	}
}

// TestRunEndCarriesTraceID verifies that the run terminal event carries the
// correlation id of the Telegram update that delivered the prompt, so the
// final answer delivery can be traced back to the originating update.
func TestRunEndCarriesTraceID(t *testing.T) {
	m := NewManager("", nil, "", 2)
	out := make(chan contract.Event, 8)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	s := &Session{ConvID: convOf(42), Dir: "/tmp", Status: "idle", Manager: m, ctx: contract.WithTraceID(context.Background(), "555"), draftID: "7"}
	s.feedHarnessEvent(map[string]any{
		"type": "agent_end",
		"messages": []any{
			map[string]any{
				"role":       "assistant",
				"stopReason": "stop",
				"content": []any{
					map[string]any{"type": "text", "text": "Final answer."},
				},
			},
		},
	})

	var ev contract.Event
	for i := 0; i < 2; i++ {
		select {
		case ev = <-out:
		case <-time.After(2 * time.Second):
			t.Fatal("timed out waiting for run_end event")
		}
		if ev.Kind == contract.RunEnd {
			break
		}
	}
	if ev.Kind != contract.RunEnd {
		t.Fatalf("event kind = %v, want %v", ev.Kind, contract.RunEnd)
	}
	if ev.Trace != "555" {
		t.Fatalf("run_end trace id = %q, want %q", ev.Trace, "555")
	}
}

// TestSendPromptParkKeepsCorrelationID verifies that a prompt parked while
// the agent is running keeps the delivery correlation id it was parked with,
// so the eventual handoff still traces back to the Telegram update.
func TestSendPromptParkKeepsCorrelationID(t *testing.T) {
	m := NewManager("", nil, "", 2)
	ctx := contract.WithTraceID(context.Background(), "777")
	s := &Session{ConvID: convOf(55), Dir: "/tmp", Status: "running", Manager: m, ctx: ctx}
	m.sessions[convOf(55)] = s

	if err := m.SendPrompt(ctx, 55, "/tmp", "queued?", nil, nil); err != nil {
		t.Fatalf("SendPrompt: %v", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.queue.Len() != 1 {
		t.Fatalf("parked queue len = %d, want 1", s.queue.Len())
	}
	if got := s.queue.Pending()[0].Trace; got != "777" {
		t.Fatalf("parked prompt trace id = %q, want %q", got, "777")
	}
}
