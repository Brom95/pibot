package bot

import "github.com/brom/pibot/internal/manager"

// piAgentExtensionCommand is one command the agent reports as belonging to an extension carried
// by a path inside the project the chat works in - the shape the live answer of 2026-11-06 measured
// for an extension a project ships under its own tree. The menu keeps only such commands (the offer
// rule of command-menu-carries-this-project), so the test command carries the path the bridge reads
// the project out of; menuBot binds the session to /tmp/some-project.
func piAgentExtensionCommand(name, description string) manager.AgentCommand {
	return manager.AgentCommand{
		Name:        name,
		Description: description,
		Source:      "extension",
		Origin:      "package",
		Scope:       "user",
		SourcePath:  "/tmp/some-project/pi-extensions/" + name + "/extensions/" + name + ".ts",
	}
}
