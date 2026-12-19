package manager

import (
	"context"
	"github.com/brom/pibot/internal/agent"
	"testing"
)

// TestAgentCommandsCarryWhereEachOneCameFrom is row 13.2 of the plan, and it is red against the tree that
// still throws the provenance away. The agent adapter already knows where a command came from:
// CommandSpecs (internal/agent/pi/commands.go) reads name, description, source, and sourceInfo with origin,
// scope and path out of pi's own get_commands answer, and the centre carries those values up rather than
// throwing the provenance away - which is the distinction the Master asked about when he said the command
// list is «filled with who knows what».
func TestAgentCommandsCarryWhereEachOneCameFrom(t *testing.T) {
	answered := []agent.CommandSpec{
		{Name: "opsx-propose", Description: "propose a change", Kind: "prompt", Origin: "top-level", Scope: "project", SourcePath: "/srv/pibot/prompts/opsx-propose.md"},
		{Name: "goal", Description: "draft a goal", Kind: "extension", Origin: "package", Scope: "user"},
	}

	// The centre no longer re-cuts the command values into a shape of its own (row 16.8), so the
	// question this row asked - does the provenance survive the trip upward? - is now a question about
	// the door: what the agent answered is what the port answers back.
	m := NewManager("/bin/false", nil, "/tmp", 8)
	if err := m.SetAgentCommands(context.Background(), 42, answered); err != nil {
		t.Fatalf("SetAgentCommands: %v", err)
	}
	held, err := m.AgentCommands(context.Background(), 42)
	if err != nil {
		t.Fatalf("AgentCommands: %v", err)
	}
	if len(held) != 2 {
		t.Fatalf("the centre answered %d command(s) for the two the agent answered", len(held))
	}
	if held[0].Origin != "top-level" || held[0].Scope != "project" || held[0].SourcePath == "" {
		t.Errorf("the project prompt template lost its provenance: %+v - without it the interface cannot tell this project's commands from the reader's agent-environment commands", held[0])
	}
	if held[1].Origin != "package" || held[1].Scope != "user" {
		t.Errorf("the installed agent-package command lost its provenance: %+v", held[1])
	}
}
