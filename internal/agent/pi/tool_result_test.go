package pi

import (
	"strings"
	"testing"
)

// The envelopes below are copied from the installed bundle's documentation of these events
// (docs/json.md, "Tool execution events"), which is what task 1 of
// openspec/changes/readable-codemode-tool-output measured before writing tool_result.go.

func TestToolResultFromEventDecodesTheReportedEnvelope(t *testing.T) {
	ev := map[string]any{
		"type":       "tool_execution_end",
		"toolCallId": "call_abc123",
		"toolName":   "bash",
		"result":     map[string]any{"output": "total 8 drwxr-xr-x 2 brom brom", "exit_code": 0},
		"isError":    false,
		"durationMs": float64(1234),
	}
	res, ok := ToolResultFromEvent(ev)
	if !ok {
		t.Fatal("a tool_execution_end naming bash was refused")
	}
	if res.CallID != "call_abc123" {
		t.Fatalf("CallID = %q, want the id the event carried", res.CallID)
	}
	if res.Name != "bash" {
		t.Fatalf("Name = %q, want bash", res.Name)
	}
	if !strings.Contains(res.Text, "total 8") || !strings.Contains(res.Text, "exit_code") {
		t.Fatalf("Text = %q, want the result as it arrived", res.Text)
	}
	if res.IsError {
		t.Fatal("IsError = true, want the flag the event carried")
	}
	if res.DurationMS != 1234 {
		t.Fatalf("DurationMS = %d, want 1234", res.DurationMS)
	}
}

func TestToolResultFromEventKeepsTextResultsAsTextAndRefusesNamelessEvents(t *testing.T) {
	res, ok := ToolResultFromEvent(map[string]any{
		"type": "tool_execution_end", "toolCallId": "c1", "toolName": "read", "result": "file contents",
	})
	if !ok || res.Text != "file contents" {
		t.Fatalf("a text result was rewritten: ok=%v text=%q", ok, res.Text)
	}
	if res.DurationMS != 0 {
		t.Fatalf("DurationMS = %d, want 0 for an event that carried none (pi documents durationMs absent for a tool that did not run)", res.DurationMS)
	}
	if _, ok := ToolResultFromEvent(map[string]any{"type": "tool_execution_end", "toolCallId": "c2", "result": "x"}); ok {
		t.Fatal("an end event naming no tool decoded a finished call: a nameless payload would pair with whatever call is open")
	}
}

func TestToolActionFromEventCarriesTheCallIDToPairOn(t *testing.T) {
	a, ok := ToolActionFromEvent(map[string]any{
		"type": "tool_execution_start", "toolCallId": "call_abc123", "toolName": "bash",
		"args": map[string]any{"command": "ls -la"},
	})
	if !ok {
		t.Fatal("a tool_execution_start naming bash was refused")
	}
	if a.CallID != "call_abc123" {
		t.Fatalf("CallID = %q, want the id the start event carried", a.CallID)
	}
}

// TestFinishedCallPairsByCallIDNotByName is the rule this row exists for: several calls of one
// tool run in one real run all the time, and a result attached by name would land on the wrong
// line.
func TestFinishedCallPairsByCallIDNotByName(t *testing.T) {
	rs := NewRunStream()
	first, _ := ToolActionFromEvent(map[string]any{"type": "tool_execution_start", "toolCallId": "call_1", "toolName": "bash", "args": map[string]any{"command": "go build"}})
	second, _ := ToolActionFromEvent(map[string]any{"type": "tool_execution_start", "toolCallId": "call_2", "toolName": "bash", "args": map[string]any{"command": "go test"}})
	rs.ToolStarted(first)
	rs.ToolStarted(second)

	got, ok := rs.ToolFinished(ToolResult{CallID: "call_2", Name: "bash", Text: "ok  github.com/brom/pibot", DurationMS: 7})
	if !ok {
		t.Fatal("the result of call_2 did not pair with the second bash call")
	}
	if got.Result == nil || !strings.Contains(got.Result.Text, "github.com/brom/pibot") {
		t.Fatalf("the paired action carries no result text: %+v", got)
	}
	actions := rs.ToolActions()
	if actions[0].Result != nil {
		t.Fatalf("the first bash call inherited a parallel call's result: %+v", actions[0].Result)
	}
	if actions[1].Result == nil {
		t.Fatal("the second bash call carries no result")
	}

	// A result whose id no action carries stays unpaired rather than taking a same-named call.
	if _, ok := rs.ToolFinished(ToolResult{CallID: "call_unknown", Name: "bash", Text: "stray"}); ok {
		t.Fatal("an unknown call id paired with an open call of the same name - the fallback this rule refuses")
	}
	if _, ok := rs.ToolFinished(ToolResult{CallID: "", Name: "bash", Text: "no id"}); ok {
		t.Fatal("a result with no call id paired with something")
	}
}
