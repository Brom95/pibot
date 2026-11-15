package bot

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/brom/pibot/internal/manager"
	"github.com/brom/pibot/internal/telegram"
)

// The live menu refusal of 2026-11-03 named total=59 bot=11 agent=48 and blamed
// BOT_COMMANDS_TOO_MUCH, while a probe made against the Bot API on this machine
// accepted 59 and 100 commands and refused the 101st - so what Telegram objected
// to was not the length of the list. testdata/live_pi_commands.json is the verbatim
// answer the real pi on this machine gave to get_commands for this project on that
// date: 35 extension, 6 prompt and 8 skill entries, some names carrying a colon and
// some descriptions well past 256 characters. This test is the standing guard that
// whatever the bridge presents is something Telegram can be handed, checked through
// the transport's own check rather than a copy of its rules, and it prints the exact
// offer it produced so that a probe can be made of these very entries.
func TestTheAgentAnswerTheBridgePresentsIsSomethingTelegramCanTake(t *testing.T) {
	raw, err := os.ReadFile("testdata/live_pi_commands.json")
	if err != nil {
		t.Fatalf("the captured agent command answer is missing: %v", err)
	}
	var captured []manager.AgentCommand
	if err := json.Unmarshal(raw, &captured); err != nil {
		t.Fatalf("the captured agent command answer does not read: %v", err)
	}
	if len(captured) == 0 {
		t.Fatal("the captured agent command answer is empty")
	}
	presented := presentAgentCommands(captured)
	if len(presented) == 0 {
		t.Fatal("the bridge presented no command at all")
	}
	longestName, longestDescription := 0, 0
	for _, p := range presented {
		c := telegram.Command{Command: p.Name, Description: p.Description}
		if reason := telegram.AdvertRefusal(c); reason != "" {
			t.Errorf("the bridge offers %q (agent name %q) as a command Telegram cannot carry: %s", p.Name, p.AgentName, reason)
		}
		if n := telegram.Characters(p.Name); n > longestName {
			longestName = n
		}
		if n := telegram.Characters(p.Description); n > longestDescription {
			longestDescription = n
		}
	}
	total := len(telegram.HomeCommands()) + len(presented)
	if total > telegram.MenuCommandsMax {
		t.Errorf("the offer is %d commands (declared %d plus presented %d), past Telegram's budget of %d", total, len(telegram.HomeCommands()), len(presented), telegram.MenuCommandsMax)
	}
	for _, p := range presented {
		blob, _ := json.Marshal(telegram.Command{Command: p.Name, Description: p.Description})
		t.Logf("OFFER %s", blob)
	}
	t.Logf("captured=%d presented=%d longestName=%d longestDescription=%d totalWithDeclared=%d", len(captured), len(presented), longestName, longestDescription, total)
}

// capturedAgentCommands reads the verbatim answer the real pi on this machine gave to
// get_commands for this project on 2026-11-03, which is the input the menu composition
// has to carry: 35 extension, 6 prompt and 8 skill entries.
func capturedAgentCommands(t *testing.T) []manager.AgentCommand {
	t.Helper()
	raw, err := os.ReadFile("testdata/live_pi_commands.json")
	if err != nil {
		t.Fatalf("the captured agent command answer is missing: %v", err)
	}
	var captured []manager.AgentCommand
	if err := json.Unmarshal(raw, &captured); err != nil {
		t.Fatalf("the captured agent command answer does not read: %v", err)
	}
	if len(captured) == 0 {
		t.Fatal("the captured agent command answer is empty")
	}
	return captured
}
