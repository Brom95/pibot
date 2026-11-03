package bot

import "github.com/brom/pibot/internal/pi"

// piAgentExtensionCommand is one command the agent reports as belonging to an extension: the
// name, a description, and the classification that says which side registered it. The richer
// origin facts - which file of which package - travel on agent.CommandSpec and are named by
// the agent adapter, not by this bridge.
func piAgentExtensionCommand(name, description string) pi.AgentCommand {
	return pi.AgentCommand{
		Name:        name,
		Description: description,
		Source:      "extension",
	}
}
