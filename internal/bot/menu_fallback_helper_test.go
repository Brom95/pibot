package bot

import (
	"strconv"

	"github.com/brom/pibot/internal/pi"
)

// agentCommandsForFallbackTest is a command set shaped like the one the live agent answered on
// 2026-11-03: 48 commands the agent reported, each with a name Telegram can spell.
func agentCommandsForFallbackTest(n int) []pi.AgentCommand {
	out := make([]pi.AgentCommand, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, pi.AgentCommand{
			Name:        "tool_" + strconv.Itoa(i),
			Description: "agent command " + strconv.Itoa(i),
			Source:      "extension",
		})
	}
	return out
}
