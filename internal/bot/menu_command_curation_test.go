package bot

import (
	"fmt"
	"testing"

	"context"
	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/pi"
	"github.com/brom/pibot/internal/telegram"
)

// TestTheTelegramCommandMenuHoldsBackTheReaderAgentEnvironmentCommands is the other half of row 13.2,
// measured against pi own get_commands answer rather than a guess: of the 50 commands the live agent
// reports for this project, 33 are extension commands carried by packages installed into the reader own
// agent environment (blackhole, blackhole-memory, fusion, goal, sisyphus, bg, tasks, jobs, kill, logs,
// codemode, claude-cache, search-config and friends), 14 belong to this project (8 skills, 6 opsx prompt
// templates), 2 are pi own top-level extension commands and 1 is a single user skill. The Telegram command
// list is what the reader actually sees when he types /, and it was being filled to total=60 bot=11
// agent=49 with shortened=12 descriptions. The rule this test holds: the reader agent own package commands
// are held out of the Telegram offer, while this project commands stay in it - and nothing is lost, because
// the sessions screen still carries the full (bounded) command block and its keyboard controls.
func TestTheTelegramCommandMenuHoldsBackTheReaderAgentEnvironmentCommands(t *testing.T) {
	var cmds []pi.AgentCommand
	for i := 0; i < 30; i++ {
		cmds = append(cmds, pi.AgentCommand{Name: fmt.Sprintf("pkgcmd-%02d", i), Description: "from a package the reader installed", Source: "extension", Origin: "package", Scope: "user"})
	}
	cmds = append(cmds, pi.AgentCommand{Name: "opsx-propose", Description: "propose a change", Source: "prompt", Origin: "top-level", Scope: "project"})
	cmds = append(cmds, pi.AgentCommand{Name: "skill-log-diagnosis", Description: "read the journal first", Source: "skill", Origin: "top-level", Scope: "project"})

	h := &stubAgent{dirs: []string{"/home/user/go/project-x"}, lastDir: "/home/user/go/project-x", agentCommands: cmds}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: &fakeTransport{}}
	wireAllPorts(b, h)

	base := append([]telegram.Command{}, homeCommands...)
	resolved := b.menuCommands(context.Background(), 42, base)
	names := map[string]bool{}
	for _, c := range resolved {
		names[c.Command] = true
	}
	// The names arrive through the interface composition, which normalises them for what a menu entry can be
	// (opsx-propose becomes opsx_propose), so this is what the reader is actually offered.
	if !names["opsx_propose"] || !names["skill_log_diagnosis"] {
		t.Fatalf("the reader was offered %d menu entr(y/ies) and this project own commands are not among them: %v", len(resolved), names)
	}
	heldBack := 0
	for i := 0; i < 30; i++ {
		if names[fmt.Sprintf("pkgcmd_%02d", i)] {
			heldBack++
		}
	}
	if heldBack != 0 {
		t.Fatalf("%d command(s) from packages the reader installed into their own agent environment are still advertised in the Telegram command list, out of 30: the list the reader sees when he types / is filled with what his agent environment brought in, not with what this bridge can be driven by", heldBack)
	}
}
