package manager

import (
	"testing"

	"github.com/brom/pibot/internal/agent"
)

// TestAgentCommandsCarryWhereEachOneCameFrom is row 13.2 of the plan, and it is red against the tree that
// still throws the provenance away. The agent adapter already knows where a command came from:
// CommandSpecs (internal/agent/pi/commands.go) reads name, description, source, and sourceInfo with origin,
// scope and path out of pi own get_commands answer. agentCommandsFrom then keeps name, description and
// source and drops origin and scope, so nothing further up the tree can tell this project own prompt
// template from a command the reader installed into their own agent environment - which is exactly the
// distinction the Master asked about when he said the command list is «забито непонятно чем».
func TestAgentCommandsCarryWhereEachOneCameFrom(t *testing.T) {
	specs := []agent.CommandSpec{
		{Name: "opsx-propose", Description: "propose a change", Kind: "prompt", Origin: "top-level", Scope: "project"},
		{Name: "goal", Description: "draft a goal", Kind: "extension", Origin: "package", Scope: "user"},
	}

	commands := agentCommandsFrom(specs)
	if len(commands) != 2 {
		t.Fatalf("agentCommandsFrom returned %d command(s) for 2 specs", len(commands))
	}
	if commands[0].Origin != "top-level" || commands[0].Scope != "project" {
		t.Fatalf("the project prompt template lost its provenance: origin=%q scope=%q - without it the interface cannot tell this project commands from the reader agent environment commands", commands[0].Origin, commands[0].Scope)
	}
	if commands[1].Origin != "package" || commands[1].Scope != "user" {
		t.Fatalf("the installed agent package command lost its provenance: origin=%q scope=%q", commands[1].Origin, commands[1].Scope)
	}
}
