package pi

import (
	"context"
	"fmt"

	"github.com/brom/pibot/internal/agent"
)

// AgentCommandSpecs asks this agent which commands it exposes and answers in the
// abstraction's own values. The reading is here because the answer is pi's: which key says
// a command's name, which key says what kind of thing pi calls it, and which key says where
// pi found it are pi's decisions, and a centre that read them would be composing agent
// facts from a wire map.
//
// A refusal comes back as an error carrying pi's own reason. No command list is invented
// beside it, and an agent that answers with nothing usable answers with an empty list — a
// caller can count that instead of having to suspect a nil.
func (c *Client) AgentCommandSpecs(ctx context.Context) ([]agent.CommandSpec, error) {
	resp, err := c.GetCommands(ctx)
	if err != nil {
		return nil, err
	}
	return commandSpecsFromResponse(resp)
}

// commandSpecsFromResponse separates "pi refused" from "pi answered with nothing". The
// difference matters to the caller: a refusal is reported, an empty answer is the agent
// saying it has no commands, and only the first is an error.
func commandSpecsFromResponse(resp *RpcResponse) ([]agent.CommandSpec, error) {
	if resp == nil {
		return nil, fmt.Errorf("pi get_commands: no response")
	}
	if !resp.Success {
		return nil, fmt.Errorf("pi get_commands failed: %s", resp.Error)
	}
	return CommandSpecs(resp.Data), nil
}

// CommandSpecs reads pi's command answer into agent.CommandSpec values.
//
// Kind carries pi's own classification — the word in the command's source field, such as
// "prompt", "extension" or "skill" — and carries the value "agent" when pi named none,
// which is the value a reader's fallback wording has been built on until the wording moves
// to the interface side. SourcePath, Scope and Origin come from pi's sourceInfo object and
// stay readable only by this adapter, as agent.CommandSpec declares.
func CommandSpecs(data map[string]any) []agent.CommandSpec {
	raw, ok := data["commands"].([]any)
	if !ok || len(raw) == 0 {
		return []agent.CommandSpec{}
	}
	specs := make([]agent.CommandSpec, 0, len(raw))
	for _, item := range raw {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		name, _ := m["name"].(string)
		if name == "" {
			continue
		}
		description, _ := m["description"].(string)
		kind, _ := m["source"].(string)
		if kind == "" {
			kind = "agent"
		}
		spec := agent.CommandSpec{
			Name:        name,
			Description: description,
			Kind:        kind,
		}
		if info, ok := m["sourceInfo"].(map[string]any); ok {
			spec.SourcePath, _ = info["path"].(string)
			spec.Scope, _ = info["scope"].(string)
			spec.Origin, _ = info["origin"].(string)
		}
		specs = append(specs, spec)
	}
	return specs
}
