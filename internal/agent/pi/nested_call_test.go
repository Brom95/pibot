package pi

import "testing"

// A call that another tool call made is a different fact about the run from a call the agent asked for,
// and the only thing that says so is the envelope this agent wraps the call in. The envelopes below are
// copied out of the installed bundle's own source (pi 1.5.2, dist/core/nested-tool-calls.js: lines 104-117
// build the nested call with the id "<callerId>/<n>" and emit its tool_execution_start with
// "parentToolCallId: callerId"; lines 155-164 do the same for tool_execution_end). docs/extensions.md
// line 2794 states the same shape in prose.
//
// The reader's request that these two calls be shown together (openspec change
// a-call-another-tool-makes-sits-inside-that-call) starts here, at the fact that one call made the other:
// an interface cannot place a call inside a call it was never told about.

func TestNestedCallEventNamesTheCallThatMadeIt(t *testing.T) {
	ev := map[string]any{
		"type":             "tool_execution_start",
		"toolCallId":       "call_abc123/1",
		"toolName":         "read",
		"args":             map[string]any{"path": "internal/ui/telegram/cadence.go"},
		"parentToolCallId": "call_abc123",
	}
	action, ok := ToolActionFromEvent(ev)
	if !ok {
		t.Fatal("a tool_execution_start naming read was refused")
	}
	if action.CallID != "call_abc123/1" {
		t.Fatalf("CallID = %q, want the id this agent gave the nested call", action.CallID)
	}
	if action.ParentCallID != "call_abc123" {
		t.Fatalf("ParentCallID = %q, want the call that made this one, named by the same event", action.ParentCallID)
	}
}

func TestNestedCallResultNamesTheCallThatMadeIt(t *testing.T) {
	ev := map[string]any{
		"type":             "tool_execution_end",
		"toolCallId":       "call_abc123/1",
		"toolName":         "read",
		"result":           map[string]any{"content": []any{map[string]any{"type": "text", "text": "package telegram"}}},
		"isError":          false,
		"durationMs":       float64(4),
		"parentToolCallId": "call_abc123",
	}
	res, ok := ToolResultFromEvent(ev)
	if !ok {
		t.Fatal("a tool_execution_end naming read was refused")
	}
	if res.ParentCallID != "call_abc123" {
		t.Fatalf("ParentCallID = %q, want the caller the same event names", res.ParentCallID)
	}
}

// TestBothArrivalsOfANestedCallCarryTheCaller is what the interface is given: the open block and the
// finished block of one nested call both name the call that made them, so the finished one lands where the
// open one was put.
func TestBothArrivalsOfANestedCallCarryTheCaller(t *testing.T) {
	r := NewRunReader()
	start := r.Read(map[string]any{
		"type":       "tool_execution_start",
		"toolCallId": "call_script",
		"toolName":   "codemode",
		"args":       map[string]any{"code": "await tools.read({ path: \"cadence.go\" })"},
	})
	if len(start) != 1 || start[0].Block == nil {
		t.Fatalf("the codemode call answered %d notices, want its one open block", len(start))
	}
	if start[0].Block.CallRef != "call_script" || start[0].Block.ParentCallRef != "" {
		t.Fatalf("the call the agent asked for carries caller %q, want none", start[0].Block.ParentCallRef)
	}

	nested := r.Read(map[string]any{
		"type":             "tool_execution_start",
		"toolCallId":       "call_script/1",
		"toolName":         "read",
		"args":             map[string]any{"path": "internal/ui/telegram/cadence.go"},
		"parentToolCallId": "call_script",
	})
	if len(nested) != 1 || nested[0].Block == nil {
		t.Fatalf("the nested call answered %d notices, want its one open block", len(nested))
	}
	if nested[0].Block.CallRef != "call_script/1" {
		t.Fatalf("CallRef = %q, want the id this agent gave the nested call", nested[0].Block.CallRef)
	}
	if nested[0].Block.ParentCallRef != "call_script" {
		t.Fatalf("ParentCallRef = %q on the open block, want the call that made it", nested[0].Block.ParentCallRef)
	}

	finished := r.Read(map[string]any{
		"type":             "tool_execution_end",
		"toolCallId":       "call_script/1",
		"toolName":         "read",
		"result":           map[string]any{"content": []any{map[string]any{"type": "text", "text": "package telegram"}}},
		"isError":          false,
		"durationMs":       float64(4),
		"parentToolCallId": "call_script",
	})
	if len(finished) != 1 || finished[0].Block == nil {
		t.Fatalf("the finished nested call answered %d notices, want its one block", len(finished))
	}
	if !finished[0].Block.ResultKnown {
		t.Fatal("the finished nested block does not say the call reported")
	}
	if finished[0].Block.ParentCallRef != "call_script" {
		t.Fatalf("ParentCallRef = %q on the finished block, want the same caller the open block carried", finished[0].Block.ParentCallRef)
	}
}

// TestAnIdWithASlashInventsNoCaller is Decision 2 of the change design: "<parent>/<n>" is this agent's own
// numbering, and reading a caller out of the spelling of an id would attribute a parent from a coincidence
// of spelling. A call whose envelope names no caller is a call the agent asked for.
func TestAnIdWithASlashInventsNoCaller(t *testing.T) {
	action, ok := ToolActionFromEvent(map[string]any{
		"type":       "tool_execution_start",
		"toolCallId": "call_script/1",
		"toolName":   "read",
		"args":       map[string]any{"path": "cadence.go"},
	})
	if !ok {
		t.Fatal("a tool_execution_start naming read was refused")
	}
	if action.ParentCallID != "" {
		t.Fatalf("ParentCallID = %q, want nothing: the caller is read from the field this agent names, never from the id spelling", action.ParentCallID)
	}
	blocks := NewRunReader().Read(map[string]any{
		"type":       "tool_execution_start",
		"toolCallId": "call_script/1",
		"toolName":   "read",
		"args":       map[string]any{"path": "cadence.go"},
	})
	if len(blocks) != 1 || blocks[0].Block == nil {
		t.Fatalf("the call answered %d notices, want its one open block", len(blocks))
	}
	if blocks[0].Block.ParentCallRef != "" {
		t.Fatalf("ParentCallRef = %q, want empty for an event that named no caller", blocks[0].Block.ParentCallRef)
	}
}
