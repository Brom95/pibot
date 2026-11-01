package pi

import (
	"strings"
	"testing"

	"github.com/brom/pibot/internal/agent"
)

// statsResponse builds the payload shape pi documents for an rpc response so these tests
// read the same shape the wire carries rather than a shape invented for the test.
func statsResponse(data map[string]any) *RpcResponse {
	return &RpcResponse{Type: "response", Command: "get_session_stats", Success: true, Data: data}
}

// TestSessionStatsReportsWhatTheAgentSaysAboutItself is pinned against the payload pi
// documents for get_session_stats. The reading is here, not in a centre, because which key
// names the context estimate and which names the session totals is pi's decision.
func TestSessionStatsReportsWhatTheAgentSaysAboutItself(t *testing.T) {
	stats, err := tokenStatsFromResponse(statsResponse(map[string]any{
		"sessionFile": "/path/to/session.jsonl",
		"sessionId":   "abc123",
		"tokens": map[string]any{
			"input":      50000,
			"output":     10000,
			"cacheRead":  40000,
			"cacheWrite": 5000,
			"total":      105000,
		},
		"cost": 0.45,
		"contextUsage": map[string]any{
			"tokens":        60000,
			"contextWindow": 200000,
			"percent":       30,
		},
	}))
	if err != nil {
		t.Fatalf("tokenStatsFromResponse: %v", err)
	}
	want := agent.TokenStats{
		ContextUsed:    60000,
		ContextWindow:  200000,
		ContextPercent: 30,
		Input:          50000,
		Output:         10000,
		Total:          105000,
		Cost:           0.45,
	}
	if stats != want {
		t.Fatalf("tokenStatsFromResponse = %+v, want %+v", stats, want)
	}
}

// TestSessionStatsReportsAnUnreportedFigureAsUnreported pins the pi rule that contextUsage
// is omitted when no model or context window is available, and that its tokens and percent
// are null immediately after compaction until a fresh assistant response lands. A caller has
// to be able to tell "the agent said zero" from "the agent has not measured yet", and this
// is where that difference is preserved rather than flattened.
func TestSessionStatsReportsAnUnreportedFigureAsUnreported(t *testing.T) {
	// contextUsage omitted entirely.
	stats, err := tokenStatsFromResponse(statsResponse(map[string]any{
		"tokens": map[string]any{"input": 120, "output": 40, "total": 160},
		"cost":   0.01,
	}))
	if err != nil {
		t.Fatalf("tokenStatsFromResponse: %v", err)
	}
	if stats.ContextUsed != 0 || stats.ContextWindow != 0 || stats.ContextPercent != 0 {
		t.Errorf("context figures = %d/%d/%g, want the unreported figures left unreported", stats.ContextUsed, stats.ContextWindow, stats.ContextPercent)
	}
	if stats.Input != 120 || stats.Output != 40 || stats.Total != 160 {
		t.Errorf("session totals = %+v, want the totals pi reported kept despite the missing estimate", stats)
	}

	// contextUsage present with null figures: the post-compaction state.
	stats, err = tokenStatsFromResponse(statsResponse(map[string]any{
		"tokens":       map[string]any{"input": 120, "output": 40, "total": 160},
		"contextUsage": map[string]any{"tokens": nil, "contextWindow": 200000, "percent": nil},
	}))
	if err != nil {
		t.Fatalf("tokenStatsFromResponse: %v", err)
	}
	if stats.ContextUsed != 0 || stats.ContextPercent != 0 {
		t.Errorf("post-compaction figures = used %d, percent %g, want null reported as unreported", stats.ContextUsed, stats.ContextPercent)
	}
	if stats.ContextWindow != 200000 {
		t.Errorf("ContextWindow = %d, want the window pi did report kept beside the nulls", stats.ContextWindow)
	}
}

// TestSessionStatsTakesTheAlternativeTokenSpellingsThisTreeHasAlwaysAccepted keeps the
// reading this centre has been doing for payloads that spell the totals flat instead of in a
// tokens object, and the total derived from input plus output when pi reported neither. It
// moves with the reading rather than being quietly dropped on the way.
func TestSessionStatsTakesTheAlternativeTokenSpellingsThisTreeHasAlwaysAccepted(t *testing.T) {
	stats, err := tokenStatsFromResponse(statsResponse(map[string]any{
		"input_tokens":  70,
		"output_tokens": 30,
		"total_tokens":  120,
	}))
	if err != nil {
		t.Fatalf("tokenStatsFromResponse: %v", err)
	}
	if stats.Input != 70 || stats.Output != 30 || stats.Total != 120 {
		t.Fatalf("flat spellings = %+v, want the same figures a tokens object would have carried", stats)
	}

	stats, err = tokenStatsFromResponse(statsResponse(map[string]any{"tokens": 999}))
	if err != nil {
		t.Fatalf("tokenStatsFromResponse: %v", err)
	}
	if stats.Total != 999 {
		t.Errorf("tokens as a bare number = %+v, want it carried as the total", stats)
	}

	stats, err = tokenStatsFromResponse(statsResponse(map[string]any{
		"tokens": map[string]any{"input": 8, "output": 5},
	}))
	if err != nil {
		t.Fatalf("tokenStatsFromResponse: %v", err)
	}
	if stats.Total != 13 {
		t.Errorf("Total = %d, want the total rebuilt from the parts pi reported: %+v", stats.Total, stats)
	}
}

// TestSessionStatsRefusalAndSilenceAreNotTheSameThing keeps the two answers a caller has to
// treat differently: an agent that refused to answer, and an agent that answered with
// nothing usable.
func TestSessionStatsRefusalAndSilenceAreNotTheSameThing(t *testing.T) {
	stats, err := tokenStatsFromResponse(&RpcResponse{Command: "get_session_stats", Success: false, Error: "no session"})
	if err == nil {
		t.Fatalf("tokenStatsFromResponse = %+v, %v, want the refusal reported", stats, err)
	}
	if !strings.Contains(err.Error(), "no session") {
		t.Errorf("error = %q, want it to carry the reason the agent gave", err.Error())
	}

	stats, err = tokenStatsFromResponse(statsResponse(nil))
	if err != nil {
		t.Fatalf("an answer with nothing in it should not be an error: %v", err)
	}
	if stats != (agent.TokenStats{}) {
		t.Errorf("tokenStatsFromResponse(nil payload) = %+v, want nothing claimed", stats)
	}

	stats, err = tokenStatsFromResponse(nil)
	if err == nil {
		t.Errorf("tokenStatsFromResponse(nil response) = %+v, want a missing response reported", stats)
	}
}

// TestModelStateReadsTheAgentsOwnModelIdentifiers pins the get_state model object onto the
// abstraction's ModelRef: provider and id as pi names them, the name it publishes as the
// label, and the figures pi declares about the model.
func TestModelStateReadsTheAgentsOwnModelIdentifiers(t *testing.T) {
	ref, err := modelRefFromResponse(&RpcResponse{Command: "get_state", Success: true, Data: map[string]any{
		"thinkingLevel": "medium",
		"model": map[string]any{
			"id":            "claude-sonnet-4-20250514",
			"name":          "Claude Sonnet 4",
			"api":           "anthropic-messages",
			"provider":      "anthropic",
			"reasoning":     true,
			"input":         []any{"text", "image"},
			"contextWindow": 200000,
			"maxTokens":     16384,
			"cost":          map[string]any{"input": 3.0, "output": 15.0},
		},
	}})
	if err != nil {
		t.Fatalf("modelRefFromResponse: %v", err)
	}
	want := agent.ModelRef{
		Provider:      "anthropic",
		ID:            "claude-sonnet-4-20250514",
		Label:         "Claude Sonnet 4",
		Reasoning:     true,
		ContextWindow: 200000,
		MaxOutput:     16384,
	}
	if ref != want {
		t.Fatalf("modelRefFromResponse = %+v, want %+v", ref, want)
	}
}

// TestModelStateWhenTheAgentHasNoModelSelected pins the documented case that get_state
// omits the model object when no model is selected: no model, and no error pretending the
// agent answered something else.
func TestModelStateWhenTheAgentHasNoModelSelected(t *testing.T) {
	ref, err := modelRefFromResponse(&RpcResponse{Command: "get_state", Success: true, Data: map[string]any{
		"isStreaming": false,
	}})
	if err != nil {
		t.Fatalf("an agent with no model selected is a state, not a failure: %v", err)
	}
	if ref != (agent.ModelRef{}) {
		t.Errorf("modelRefFromResponse = %+v, want no model claimed where pi named none", ref)
	}

	ref, err = modelRefFromResponse(&RpcResponse{Command: "get_state", Success: false, Error: "session closed"})
	if err == nil {
		t.Fatalf("modelRefFromResponse = %+v, %v, want the refusal reported", ref, err)
	}
	if !strings.Contains(err.Error(), "session closed") {
		t.Errorf("error = %q, want it to carry the reason the agent gave", err.Error())
	}
}
