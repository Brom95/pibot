package pi

import (
	"strings"
	"testing"

	"github.com/brom/pibot/internal/agent"
)

// TestCommandSpecsReadTheAgentsOwnCommandAnswer is this test's own file moved out of
// internal/pi with the reading it tests. What a command is — its name, its description,
// which kind of thing the agent says it is, and where the agent found it — is decided by
// the agent's answer, so the reading belongs to the adapter and the values it produces are
// the abstraction's, not strings the centre assembled from a wire map.
func TestCommandSpecsReadTheAgentsOwnCommandAnswer(t *testing.T) {
	data := map[string]any{
		"commands": []any{
			map[string]any{"name": "deploy", "description": "Deploy the service", "source": "extension"},
			map[string]any{"name": "skill:code-review", "source": "skill"},
			map[string]any{"description": "no name here"},
			"not-a-map",
		},
	}
	specs := CommandSpecs(data)
	if len(specs) != 2 {
		t.Fatalf("CommandSpecs = %d specs, want the two the agent named: %+v", len(specs), specs)
	}
	if specs[0].Name != "deploy" || specs[0].Description != "Deploy the service" || specs[0].Kind != "extension" {
		t.Fatalf("first spec = %+v, want the name, description and kind the agent gave it", specs[0])
	}
	if specs[1].Name != "skill:code-review" || specs[1].Kind != "skill" || specs[1].Description != "" {
		t.Fatalf("second spec = %+v, want a kind with no description carried as none", specs[1])
	}
}

// TestCommandClassifiesACommandInTheAgentsOwnWords pins the value a reader's fallback
// wording is built on: pi's own source word is carried as the kind, and a command pi did not
// classify is classified as "agent" — the one spelling this tree has always shown a reader
// when pi named none. It is pinned here because the fallback sentence itself belongs to the
// interface side, not to either of these layers.
func TestCommandClassifiesACommandInTheAgentsOwnWords(t *testing.T) {
	specs := CommandSpecs(map[string]any{"commands": []any{
		map[string]any{"name": "fix-tests", "source": "prompt"},
		map[string]any{"name": "bare"},
	}})
	if len(specs) != 2 {
		t.Fatalf("CommandSpecs = %d specs, want two: %+v", len(specs), specs)
	}
	if specs[0].Kind != "prompt" {
		t.Errorf("Kind = %q, want the word pi used for what kind of command this is", specs[0].Kind)
	}
	if specs[1].Kind != "agent" {
		t.Errorf("Kind = %q, want the standing classification for an agent that named none", specs[1].Kind)
	}
}

// TestCommandSpecsCarryWhereTheAgentFoundTheCommand pins the half of the answer only the
// adapter may hold: a command's path, scope and origin come from the agent's sourceInfo and
// stay on the adapter side of CommandSpec, where no other layer can act on them.
func TestCommandSpecsCarryWhereTheAgentFoundTheCommand(t *testing.T) {
	data := map[string]any{
		"commands": []any{
			map[string]any{
				"name":        "fix-tests",
				"description": "Fix failing tests",
				"source":      "prompt",
				"sourceInfo": map[string]any{
					"path":   "/home/user/myproject/.pi/agent/prompts/fix-tests.md",
					"source": "local",
					"scope":  "project",
					"origin": "top-level",
				},
			},
		},
	}
	specs := CommandSpecs(data)
	if len(specs) != 1 {
		t.Fatalf("CommandSpecs = %d specs, want one: %+v", len(specs), specs)
	}
	got := specs[0]
	if got.SourcePath != "/home/user/myproject/.pi/agent/prompts/fix-tests.md" {
		t.Errorf("SourcePath = %q, want the path the agent reported", got.SourcePath)
	}
	if got.Scope != "project" {
		t.Errorf("Scope = %q, want the scope the agent reported", got.Scope)
	}
	if got.Origin != "top-level" {
		t.Errorf("Origin = %q, want the origin the agent reported", got.Origin)
	}
	if got.Kind != "prompt" {
		t.Errorf("Kind = %q, want the agent's own classification of what kind of command this is", got.Kind)
	}
}

// TestCommandSpecsOfAnAgentThatSaysNothing pins the shape of "the agent answered with
// nothing usable": an empty list, not a nil a caller has to suspect, and no invented command
// filling the gap.
func TestCommandSpecsOfAnAgentThatSaysNothing(t *testing.T) {
	for name, data := range map[string]map[string]any{
		"no commands key":    {},
		"empty list":         {"commands": []any{}},
		"not a list":         {"commands": "nope"},
		"only nameless ones": {"commands": []any{map[string]any{"description": "unnamed"}, "junk"}},
	} {
		specs := CommandSpecs(data)
		if specs == nil {
			t.Errorf("%s: CommandSpecs = nil, want an empty list a caller can count", name)
			continue
		}
		if len(specs) != 0 {
			t.Errorf("%s: CommandSpecs = %+v, want nothing invented", name, specs)
		}
	}
}

// TestCommandSpecsFromAnAgentThatRefusedToAnswer pins what a refusal costs the caller: the
// agent's own reason comes back as the error, and no command list is invented beside it. The
// success check and the reason live here rather than in a centre that would have to know
// which word the wire uses for "no".
func TestCommandSpecsFromAnAgentThatRefusedToAnswer(t *testing.T) {
	specs, err := commandSpecsFromResponse(&RpcResponse{Success: false, Error: "no commands configured"})
	if err == nil {
		t.Fatalf("commandSpecsFromResponse = %+v, %v, want the refusal reported", specs, err)
	}
	if specs != nil {
		t.Errorf("commandSpecsFromResponse returned %+v beside the error, want none to misuse", specs)
	}
	if !strings.Contains(err.Error(), "no commands configured") {
		t.Errorf("error = %q, want it to carry the reason the agent gave", err.Error())
	}

	specs, err = commandSpecsFromResponse(&RpcResponse{Success: true, Data: map[string]any{
		"commands": []any{map[string]any{"name": "deploy", "source": "extension"}},
	}})
	if err != nil {
		t.Fatalf("commandSpecsFromResponse: %v", err)
	}
	if len(specs) != 1 || specs[0].Name != "deploy" || specs[0].Kind != "extension" {
		t.Fatalf("commandSpecsFromResponse = %+v, want the one command the agent exposed as %T values", specs, agent.CommandSpec{})
	}
}
