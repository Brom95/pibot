package pi

import (
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// msgUpdate builds one of pi's streaming message events the way the protocol
// actually sends it: a nested assistant message event carrying a content index and
// either a delta or the marker that closes the block.
func msgUpdate(index int, kind, delta string) map[string]any {
	ame := map[string]any{"type": kind}
	if delta != "" {
		ame["delta"] = delta
	}
	if index >= 0 {
		ame["contentIndex"] = float64(index)
	}
	return map[string]any{"type": "message_update", "assistantMessageEvent": ame}
}

// TestRunStreamCompletesABlockOnlyAtItsEndMarker pins the shape of a run's text:
// deltas accumulate and complete nothing, and the block arrives once, at its
// marker, carrying every piece that reached it.
func TestRunStreamCompletesABlockOnlyAtItsEndMarker(t *testing.T) {
	rs := NewRunStream()

	if block, ok := rs.MessageUpdate(msgUpdate(2, "text_delta", "Hello ")); ok {
		t.Fatalf("a delta completed a block: %+v", block)
	}
	if block, ok := rs.MessageUpdate(msgUpdate(2, "text_delta", "world")); ok {
		t.Fatalf("a second delta completed a block: %+v", block)
	}
	block, ok := rs.MessageUpdate(msgUpdate(2, "text_end", ""))
	if !ok {
		t.Fatal("the answer's end marker completed no block")
	}
	if block.Kind != contract.BlockAnswer || block.Text != "Hello world" {
		t.Fatalf("block = %+v, want an answer block carrying both deltas", block)
	}
	if block, ok := rs.MessageUpdate(msgUpdate(2, "text_end", "")); ok {
		t.Fatalf("a second end marker for the same content index produced %+v, want nothing", block)
	}
	if !rs.AnsweredLive() || rs.LiveAnswer() != "Hello world" {
		t.Fatalf("answeredLive=%v liveAnswer=%q, want the streamed answer recorded for the run's end", rs.AnsweredLive(), rs.LiveAnswer())
	}
}

// TestRunStreamReconstructsReasoningApartFromTheAnswer pins that a run's reasoning
// and its answer stay separate blocks, in the order their pieces finished, and that
// reasoning is recorded as streamed even when its text is empty: a centre decides
// what a reader may see of reasoning, and it must still know the reasoning arrived
// live rather than recover it a second time at the run's end.
func TestRunStreamReconstructsReasoningApartFromTheAnswer(t *testing.T) {
	rs := NewRunStream()

	rs.MessageUpdate(msgUpdate(0, "thinking_delta", "Looking at the failing test. "))
	rs.MessageUpdate(msgUpdate(1, "text_delta", "The fix is "))
	got, ok := rs.MessageUpdate(msgUpdate(0, "thinking_end", ""))
	if !ok || got.Kind != contract.BlockThinking || got.Text != "Looking at the failing test. " {
		t.Fatalf("thinking block = %+v ok=%v, want the reasoning as it was streamed", got, ok)
	}
	if !rs.ThoughtLive() || rs.AnsweredLive() {
		t.Fatalf("thoughtLive=%v answeredLive=%v, want reasoning streamed and the answer still open", rs.ThoughtLive(), rs.AnsweredLive())
	}
	got, ok = rs.MessageUpdate(msgUpdate(1, "text_end", ""))
	if !ok || got.Kind != contract.BlockAnswer || got.Text != "The fix is" {
		t.Fatalf("answer block = %+v ok=%v, want the answer as it was streamed", got, ok)
	}
	if rs.LiveAnswer() != "The fix is" {
		t.Fatalf("live answer = %q, want the answer the run streamed", rs.LiveAnswer())
	}
}

// TestRunStreamEndMarkerWithoutDeltasCompletesNothing is the regression test for a
// crash found while this reconstruction moved out of the bridge: pi closes a content
// block with an end marker whose deltas never arrived — an interrupted run — and the
// bridge read the block's text before checking the block existed, which panicked the
// goroutine that handles a conversation's events. A marker that arrived with nothing
// must complete nothing and must not take the event handling down with it.
func TestRunStreamEndMarkerWithoutDeltasCompletesNothing(t *testing.T) {
	rs := NewRunStream()

	if block, ok := rs.MessageUpdate(msgUpdate(3, "text_end", "")); ok {
		t.Fatalf("an end marker with no deltas produced %+v, want nothing", block)
	}
	if block, ok := rs.MessageUpdate(msgUpdate(4, "thinking_end", "")); ok {
		t.Fatalf("an end marker with no reasoning produced %+v, want nothing", block)
	}
	if _, ok := rs.MessageUpdate(msgUpdate(5, "text_delta", "tail")); ok {
		t.Fatal("a delta completed a block")
	}
	if block, ok := rs.MessageUpdate(msgUpdate(5, "text_end", "")); !ok || block.Text != "tail" {
		t.Fatalf("block = %+v ok=%v, want the run to keep streaming after a marker that carried nothing", block, ok)
	}
}

// TestRunStreamIgnoresToolCallDeltas keeps a tool action out of the run's text: pi
// also streams tool call deltas through message_update, and a run's answer would
// grow tool arguments inside it if this reconstruction accepted them.
func TestRunStreamIgnoresToolCallDeltas(t *testing.T) {
	rs := NewRunStream()

	if _, ok := rs.MessageUpdate(msgUpdate(0, "tool_call_delta", `{"command":"ls"}`)); ok {
		t.Fatal("a tool-call delta completed a block")
	}
	if _, ok := rs.MessageUpdate(msgUpdate(0, "tool_call_end", "")); ok {
		t.Fatal("a tool-call marker completed a block")
	}
	if rs.ToolCount() != 0 {
		t.Fatalf("tool count = %d, want a message event to record no tool action", rs.ToolCount())
	}
}

// TestRunStreamKeepsItsOwnToolLedger pins that the record of what a run did belongs
// to the run: actions accumulate in arrival order, the reconstruction hands them back
// as its own copy, and a later run starts with an empty ledger rather than inheriting
// the previous run's actions.
func TestRunStreamKeepsItsOwnToolLedger(t *testing.T) {
	rs := NewRunStream()
	rs.ToolStarted(ToolAction{Name: "bash"})
	rs.ToolStarted(ToolAction{Name: "read"})

	if got := rs.ToolCount(); got != 2 {
		t.Fatalf("tool count = %d, want two actions", got)
	}
	actions := rs.ToolActions()
	if len(actions) != 2 || actions[0].Name != "bash" || actions[1].Name != "read" {
		t.Fatalf("tool ledger = %+v, want the actions in the order they started", actions)
	}
	actions[0].Name = "changed"
	if again := rs.ToolActions(); again[0].Name != "bash" {
		t.Fatalf("the ledger handed out its own storage: %+v", again)
	}

	next := NewRunStream()
	if next.ToolCount() != 0 {
		t.Fatalf("a new run's tool count = %d, want an empty ledger", next.ToolCount())
	}
}

// TestToolActionFromEventComposesWhatARunDid names what one tool action of a run is,
// once, where the machine's own event shape is still readable: the tool pi named, its
// arguments as they arrived, and a bounded summary of them for the single line a run's
// stream carries. An event naming no tool names no action.
func TestToolActionFromEventComposesWhatARunDid(t *testing.T) {
	action, ok := ToolActionFromEvent(map[string]any{
		"type":     "tool_execution_start",
		"toolName": "bash",
		"args":     map[string]any{"command": "go test ./..."},
	})
	if !ok {
		t.Fatal("a tool event naming a tool produced no action")
	}
	if action.Name != "bash" {
		t.Fatalf("action name = %q, want the tool pi named", action.Name)
	}
	if action.Raw == "" || action.Summary != "go test ./..." {
		t.Fatalf("action = %+v, want the arguments and a summary of them", action)
	}

	long := ToolAction{}
	big := make([]byte, 3*toolActionSummaryMaxLen)
	for i := range big {
		big[i] = 'x'
	}
	long, ok = ToolActionFromEvent(map[string]any{"toolName": "write", "args": map[string]any{"content": string(big)}})
	if !ok {
		t.Fatal("a long tool call produced no action")
	}
	if len([]rune(long.Summary)) > toolActionSummaryMaxLen {
		t.Fatalf("summary is %d runes, want it bounded by %d", len([]rune(long.Summary)), toolActionSummaryMaxLen)
	}

	if _, ok := ToolActionFromEvent(map[string]any{"toolName": ""}); ok {
		t.Fatal("an event naming no tool produced an action")
	}
}
