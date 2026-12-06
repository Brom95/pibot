package telegram

import (
	"github.com/brom/pibot/internal/agent"
	"strconv"
)

// agentCommandsForFallbackTest is a command set shaped like the one the live agent answered on
// 2026-11-03: 48 commands the agent reported, each with a name Telegram can spell.
//
// agentCommandsTestRoot is the project a menuBot session is bound to; commands carried by a path
// under it are this project's own and the menu offers them.
const agentCommandsTestRoot = "/tmp/some-project"

func agentCommandsForFallbackTest(n int) []agent.CommandSpec {
	return agentCommandsUnderRoot(agentCommandsTestRoot, n)
}

// agentCommandsUnderRoot answers n commands carried by paths inside root, which is how the bridge
// decides they belong to the project the chat works in.
func agentCommandsUnderRoot(root string, n int) []agent.CommandSpec {
	out := make([]agent.CommandSpec, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, agent.CommandSpec{
			Name:        "tool_" + strconv.Itoa(i),
			Description: "agent command " + strconv.Itoa(i),
			Kind:        "extension",
			SourcePath:  root + "/pi-extensions/tool_/extensions/tool_.ts",
		})
	}
	return out
}
