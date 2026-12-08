package pi

import (
	"context"
	"fmt"

	"github.com/brom/pibot/internal/agent"
)

// SessionStats asks this agent what it reports about itself and answers in the abstraction's
// own TokenStats value. The reading is here because the answer is pi's: which key carries the
// current context estimate, which carry the session totals, and that the estimate is missing
// outright when no model or context window is available are pi's decisions.
//
// The two ways an agent can give you nothing are kept apart. A refusal is an error carrying
// pi's own reason. An answer with nothing usable is a zero TokenStats with no error, because
// agent.TokenStats documents a zero context figure as "the agent did not report one" — and pi
// really does omit contextUsage entirely in that case, and nulls its tokens and percent
// immediately after compaction until a fresh assistant response lands.
//
// The cache halves pi reports (cacheRead, cacheWrite) are not carried, because
// agent.TokenStats names no field for them. Turns is left zero: pi counts messages, and
// calling a message count "turns" would be this adapter inventing a figure.
func (c *Client) SessionStats(ctx context.Context) (agent.TokenStats, error) {
	resp, err := c.GetSessionStats(ctx)
	if err != nil {
		return agent.TokenStats{}, err
	}
	return tokenStatsFromResponse(resp)
}

// ModelState asks this agent which model it is answering with and answers in the
// abstraction's own ModelRef value: provider and id exactly as pi names them, pi's own display
// name as the label, and the figures pi declares about the model.
//
// A state with no model selected is a state, not a failure: pi documents that the model object
// is omitted in that case, so this answers with no model and no error.
func (c *Client) ModelState(ctx context.Context) (agent.ModelRef, error) {
	resp, err := c.GetState(ctx)
	if err != nil {
		return agent.ModelRef{}, err
	}
	return modelRefFromResponse(resp)
}

// tokenStatsFromResponse reads pi's get_session_stats payload. The alternative flat spellings
// of the totals, and the total rebuilt from input plus output when pi reported neither, are
// the readings this tree has always accepted; they move with the reading instead of being
// dropped on the way.
func tokenStatsFromResponse(resp *RpcResponse) (agent.TokenStats, error) {
	if resp == nil {
		return agent.TokenStats{}, fmt.Errorf("pi get_session_stats: no response")
	}
	if !resp.Success {
		return agent.TokenStats{}, fmt.Errorf("pi get_session_stats failed: %s", resp.Error)
	}
	var stats agent.TokenStats
	data := resp.Data
	if data == nil {
		return stats, nil
	}

	if cost, ok := jsonFloat(data["cost"]); ok {
		stats.Cost = cost
	}
	if usage, ok := data["contextUsage"].(map[string]any); ok {
		if v, ok := jsonInt(usage["tokens"]); ok {
			stats.ContextUsed = v
		}
		if v, ok := jsonInt(usage["contextWindow"]); ok {
			stats.ContextWindow = v
		}
		if v, ok := jsonFloat(usage["percent"]); ok {
			stats.ContextPercent = v
		}
	}

	var input, output, total int64
	if tokens, ok := data["tokens"].(map[string]any); ok {
		if v, ok := jsonInt(tokens["input"]); ok {
			input = int64(v)
		}
		if v, ok := jsonInt(tokens["output"]); ok {
			output = int64(v)
		}
		if v, ok := jsonInt(tokens["total"]); ok {
			total = int64(v)
		} else if input > 0 && output > 0 && total == 0 {
			total = input + output
		}
	} else {
		// The flat spellings this tree has accepted since the reading existed.
		if v, ok := jsonInt(data["tokens"]); ok {
			total = int64(v)
		}
		if v, ok := jsonInt(data["total_tokens"]); ok {
			total = int64(v)
		}
		if v, ok := jsonInt(data["input_tokens"]); ok {
			input = int64(v)
		}
		if v, ok := jsonInt(data["output_tokens"]); ok {
			output = int64(v)
		}
		if input > 0 && output > 0 && total == 0 {
			total = input + output
		}
	}
	stats.Input, stats.Output, stats.Total = input, output, total
	return stats, nil
}

// ThinkingState asks this agent which thinking level this conversation is on and answers in the
// agent's own word. A state that names no level is a state, not a failure: the level is reported as
// the empty word rather than as one this adapter happens to prefer.
func (c *Client) ThinkingState(ctx context.Context) (agent.ThinkingLevel, error) {
	resp, err := c.GetState(ctx)
	if err != nil {
		return "", err
	}
	if resp == nil {
		return "", fmt.Errorf("pi get_state: no response")
	}
	if !resp.Success {
		return "", fmt.Errorf("pi get_state failed: %s", resp.Error)
	}
	level, _ := resp.Data["thinkingLevel"].(string)
	return agent.ThinkingLevel(level), nil
}

// AvailableThinkingLevels asks this agent which thinking levels its model accepts and answers the list
// the agent reported, in its own words. A model without reasoning support answers the single level
// "off" (pi's documented answer), and this side composes nothing onto the list.
func (c *Client) AvailableThinkingLevels(ctx context.Context) ([]agent.ThinkingLevel, error) {
	resp, err := c.GetAvailableThinkingLevels(ctx)
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, fmt.Errorf("pi get_available_thinking_levels: no response")
	}
	if !resp.Success {
		return nil, fmt.Errorf("pi get_available_thinking_levels failed: %s", resp.Error)
	}
	raw, _ := resp.Data["levels"].([]any)
	levels := make([]agent.ThinkingLevel, 0, len(raw))
	for _, v := range raw {
		if s, ok := v.(string); ok {
			levels = append(levels, agent.ThinkingLevel(s))
		}
	}
	return levels, nil
}

// modelRefFromResponse reads pi's get_state model object, which pi documents as omitted when
// no model is selected. Costs are not read because agent.ModelRef names no field for them.
func modelRefFromResponse(resp *RpcResponse) (agent.ModelRef, error) {
	if resp == nil {
		return agent.ModelRef{}, fmt.Errorf("pi get_state: no response")
	}
	if !resp.Success {
		return agent.ModelRef{}, fmt.Errorf("pi get_state failed: %s", resp.Error)
	}
	var ref agent.ModelRef
	model, ok := resp.Data["model"].(map[string]any)
	if !ok {
		return ref, nil
	}
	ref.Provider, _ = model["provider"].(string)
	ref.ID, _ = model["id"].(string)
	ref.Label, _ = model["name"].(string)
	ref.Reasoning, _ = model["reasoning"].(bool)
	if v, ok := jsonInt(model["contextWindow"]); ok {
		ref.ContextWindow = v
	}
	if v, ok := jsonInt(model["maxTokens"]); ok {
		ref.MaxOutput = v
	}
	return ref, nil
}

// jsonInt reads a count out of a JSON value, which decodes every number as a float64 and can
// carry an integer as int, int64 or a narrower float.
func jsonInt(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case int64:
		return int(n), true
	case float64:
		return int(n), true
	case float32:
		return int(n), true
	}
	return 0, false
}

// jsonFloat reads a money amount or a percentage out of a JSON value that may be spelled as an
// integer.
func jsonFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	}
	return 0, false
}
