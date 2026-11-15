package pi

import (
	"context"
	"github.com/brom/pibot/internal/manager"
	"testing"
	"time"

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
	m.SetDetailStore(detailStoreWith(t, manager.DetailFull, manager.DetailFull))

	out := make(chan contract.Event, 32)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	s := &Session{Manager: m, ConvID: convOf(42), ctx: context.Background()}

	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
	s.feedHarnessEvent(map[string]any{"type": "tool_execution_start", "toolCallId": "call_1", "toolName": "bash", "args": map[string]any{"command": "go build"}})
	s.feedHarnessEvent(map[string]any{"type": "tool_execution_start", "toolCallId": "call_2", "toolName": "bash", "args": map[string]any{"command": "go test"}})
	s.feedHarnessEvent(map[string]any{"type": "tool_execution_end", "toolCallId": "call_2", "toolName": "bash", "result": "ok github.com/brom/pibot", "isError": false, "durationMs": float64(7)})

	// What the reader is shown is what the pairing is for, so this is measured on the output bus: the
	// finished call arrives carrying its own result, on the line that same call opened, and not on the
	// parallel call of the same tool that is still standing.
	blocks := make([]*contract.Block, 0, 3)
	for len(blocks) < 3 {
		select {
		case ev := <-out:
			if ev.Kind == contract.RunBlock && ev.Block != nil {
				blocks = append(blocks, ev.Block)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("only %d of the two calls and their result reached the output bus", len(blocks))
		}
	}
	openFirst, openSecond, finished := blocks[0], blocks[1], blocks[2]
	if finished.CallRef != "call_2" {
		t.Fatalf("the finished call was carried as %q: a result is never handed to another call of the same tool", finished.CallRef)
	}
	if !finished.ResultKnown || finished.ResultText != "ok github.com/brom/pibot" {
		t.Fatalf("the finished call reached the reader without its result: %+v", finished)
	}
	if finished.ResultDurationMS != 7 || finished.ResultIsError {
		t.Fatalf("result envelope = %+v, want durationMs 7 and isError false", finished)
	}
	if finished.Text != openSecond.Text {
		t.Fatalf("the finished block did not carry the words its own open line carried, so the reader's draft churns: %q against %q", finished.Text, openSecond.Text)
	}
	if openFirst.ResultKnown || openFirst.CallRef != "call_1" {
		t.Fatalf("the first bash call inherited a parallel call's result: %+v", openFirst)
	}
}
