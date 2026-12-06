package pi

// Row 1.1 of reader-text-joins-the-run-at-the-nearest-boundary: reader texts that wait for the same
// boundary have to share it. pi dequeues one queued steering message per boundary unless it is told
// otherwise - its steeringMode setting defaults to one-at-a-time (docs/settings.md of the installed
// release, and /home/brom/.pi/agent/settings.json on this machine names no other value) - and the frame
// that changes it is set_steering_mode (docs/rpc-commands.md). This is the adapter's share: the raise
// asks once, when the process has proven that it answers.

import (
	"context"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// raiseOverHarness raises one conversation over a harness that keeps every frame the launcher sent.
func raiseOverHarness(t *testing.T, auto func(id, command string) string, conv int64) (*Launcher, *harness) {
	t.Helper()
	l := NewLauncher("pi", nil)
	var got *harness
	l.SetSpawn(func(context.Context, string, []string, string) (*Client, error) {
		h := newHarness()
		h.session = "/project/session.jsonl"
		h.auto = auto
		got = h
		return h.cli, nil
	})
	if err := l.Raise(context.Background(), contract.ConversationIDFromInt64(conv), "/project", newNotices(), nil); err != nil {
		t.Fatalf("the raise failed: %v", err)
	}
	if got == nil {
		t.Fatal("the raise sent no frame at all: the harness saw nothing")
	}
	return l, got
}

// framesTyped answers which of the frames a harness recorded carry the named command.
func framesTyped(h *harness, command string) []map[string]any {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []map[string]any
	for _, frame := range h.sent {
		if typ, _ := frame["type"].(string); typ == command {
			out = append(out, frame)
		}
	}
	return out
}

func TestARaiseAsksTheAgentToTakeEveryQueuedReaderTextAtOneBoundary(t *testing.T) {
	_, h := raiseOverHarness(t, nil, 7)
	sent := framesTyped(h, "set_steering_mode")
	if len(sent) == 0 {
		t.Fatalf("no set_steering_mode frame was sent: the agent is left on its default of one queued reader text per boundary")
	}
	if len(sent) != 1 {
		t.Fatalf("the raise sent %d set_steering_mode frames, want one ask per harness", len(sent))
	}
	if mode, _ := sent[0]["mode"].(string); mode != "all" {
		t.Fatalf("the frame asked for mode %v, want all: every reader text waiting at a boundary shares that boundary", sent[0]["mode"])
	}
}

// TestARaiseStillServesAConversationWhoseAgentRefusesTheModeAsk holds the ask to being an ask: a pi that
// answers success:false is still a pi the conversation is served on, and the frame still reached it.
func TestARaiseStillServesAConversationWhoseAgentRefusesTheModeAsk(t *testing.T) {
	declining := func(id, command string) string {
		if command == "set_steering_mode" {
			return "{\"type\":\"response\",\"id\":\"" + id + "\",\"command\":\"set_steering_mode\",\"success\":false,\"error\":\"the agent declined\"}"
		}
		return "{\"type\":\"response\",\"id\":\"" + id + "\",\"command\":\"" + command + "\",\"success\":true,\"data\":{}}"
	}
	_, h := raiseOverHarness(t, declining, 8)
	if len(framesTyped(h, "set_steering_mode")) == 0 {
		t.Fatal("no mode ask reached the agent that refused one, so the refusal says nothing about a default this bridge never questioned")
	}
}
