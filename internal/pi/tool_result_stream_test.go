package pi

import (
	"context"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// TestFinishedToolCallLandsOnTheCallItBelongsTo: the run keeps the result pi reported, on the
// action whose call id it names. Measured while openspec/changes/readable-codemode-tool-output
// was active - a plan the reader replaced the same day - that the event arrives (the journal
// counted 877 of them from 2026-11-01 onward) and reached no code.
// Two bash calls open and only the second closes - the ordinary shape of a real run - so pairing
// by tool name would put "go test" output on the "go build" line.
func TestFinishedToolCallLandsOnTheCallItBelongsTo(t *testing.T) {
	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetDetailStore(detailStoreWith(t, DetailFull, DetailFull))

	out := make(chan contract.Event, 32)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	s := &Session{Manager: m, ConvID: convOf(42), ctx: context.Background()}

	s.handleEvent(map[string]any{"type": "agent_start"})
	s.handleEvent(map[string]any{"type": "tool_execution_start", "toolCallId": "call_1", "toolName": "bash", "args": map[string]any{"command": "go build"}})
	s.handleEvent(map[string]any{"type": "tool_execution_start", "toolCallId": "call_2", "toolName": "bash", "args": map[string]any{"command": "go test"}})
	s.handleEvent(map[string]any{"type": "tool_execution_end", "toolCallId": "call_2", "toolName": "bash", "result": "ok github.com/brom/pibot", "isError": false, "durationMs": float64(7)})

	s.mu.Lock()
	rs := s.runStream
	s.mu.Unlock()
	if rs == nil {
		t.Fatal("the session carried no run stream")
	}
	actions := rs.ToolActions()
	if len(actions) != 2 {
		t.Fatalf("the run kept %d tool actions, want the two calls that opened", len(actions))
	}
	if actions[0].Result != nil {
		t.Fatalf("the first bash call inherited a parallel call's result: %+v", actions[0].Result)
	}
	if actions[1].Result == nil {
		t.Fatal("the finished call pi reported landed on nothing: the result was dropped again")
	}
	if actions[1].Result.Text != "ok github.com/brom/pibot" {
		t.Fatalf("result text = %q, want the result as the event carried it", actions[1].Result.Text)
	}
	if actions[1].Result.DurationMS != 7 || actions[1].Result.IsError {
		t.Fatalf("result envelope = %+v, want durationMs 7 and isError false", actions[1].Result)
	}
}
