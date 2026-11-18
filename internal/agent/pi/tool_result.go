package pi

import (
	"encoding/json"
	"strings"
)

// ToolResult is one finished tool call as pi reported it. The pair is the adapter's
// business: pi names the finished call by its own id, and the bridge pairs on that id,
// because two calls of one tool are the common shape of a real run, not an edge.
//
// Measured before this file existed, in the bundle the daemon runs (pi 1.5.0):
// docs/json.md "Tool execution events" - `tool_execution_start | toolCallId, toolName, args`
// and `tool_execution_end | toolCallId, toolName, result, isError, durationMs`, followed by
// "Use toolCallId to correlate the lifecycle." The open question task 1 of
// openspec change show-tool-calls-whole-while-they-run stands on: the result reaches the
// daemon, and it reaches it with the id the pairing needs.
type ToolResult struct {
	// CallID is pi's id for the call this result closes.
	CallID string
	// Name is the tool pi named on the same event.
	Name string
	// Text is the result as pi carried it: the tool's own text for a text result, the
	// JSON of the value otherwise. The adapter does not interpret it - reading a
	// codemode or a bash result is the presentation layer's work (row 3a).
	Text string
	// IsError is pi's own answer to "did this call fail"; the bridge does not guess it
	// from the text.
	IsError bool
	// DurationMS is how long the tool's execute() took, as pi measured it. Zero when the
	// event carried none, which is what pi documents for a tool that did not run.
	DurationMS int64
	// ParentCallID is pi's id for the call that made this one, when another call made it, read from the
	// same field the start event carries. A finished call needs it because the interface places the call
	// inside the block of whoever made it, and a result whose pairing was never seen still says who made
	// the call it closes.
	ParentCallID string
}

// ToolResultFromEvent decodes one tool_execution_end event. An event naming no tool names no
// finished call: a pairing rule that accepted it would attach a nameless payload to whatever
// call happens to be open.
func ToolResultFromEvent(ev map[string]any) (ToolResult, bool) {
	name, _ := ev["toolName"].(string)
	if name == "" {
		return ToolResult{}, false
	}
	res := ToolResult{Name: name, Text: toolResultText(ev["result"])}
	if id, ok := ev["toolCallId"].(string); ok {
		res.CallID = strings.TrimSpace(id)
	}
	if parent, ok := ev["parentToolCallId"].(string); ok {
		res.ParentCallID = strings.TrimSpace(parent)
	}
	if isErr, ok := ev["isError"].(bool); ok {
		res.IsError = isErr
	}
	switch d := ev["durationMs"].(type) {
	case float64:
		res.DurationMS = int64(d)
	case int64:
		res.DurationMS = d
	}
	return res, true
}

// toolResultText renders a result the way it arrived: text stays text, anything else keeps its
// JSON. A result the bridge rewrote into its own words would be a second claim about what the
// tool said.
func toolResultText(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case json.RawMessage:
		return string(t)
	default:
		if raw, err := json.Marshal(v); err == nil {
			return string(raw)
		}
		return ""
	}
}

// pairToolResultByID returns the index of the action a finished call belongs to, matched by
// pi's call id and by nothing else. ok is false when no action carries that id - falling back
// to the tool name would hand one call's result to a parallel call of the same tool, which is
// exactly the pairing this rule exists to refuse.
func pairToolResultByID(actions []ToolAction, res ToolResult) (int, bool) {
	if res.CallID == "" {
		return 0, false
	}
	for i, a := range actions {
		if a.CallID != "" && a.CallID == res.CallID {
			return i, true
		}
	}
	return 0, false
}

// ToolFinished records a finished call against the run's tool actions and reports the action it
// paired with. An unpaired result is still returned, with ok false, so the caller can carry the
// result on its own rather than lose it: a call pi ended before the stream saw its start is a
// real fact about the run.
func (rs *RunStream) ToolFinished(res ToolResult) (ToolAction, bool) {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if i, ok := pairToolResultByID(rs.tools, res); ok {
		rs.tools[i].Result = &res
		return rs.tools[i], true
	}
	return ToolAction{Name: res.Name, Result: &res}, false
}
