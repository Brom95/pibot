package bot

import (
	"bytes"
	"context"
	"log"
	"os"
	"strings"
	"testing"
)

// TestAMenuTelegramRefusesIsNarrowedToTheInterfaceOwnCommands is the live shape measured on
// 2026-11-03 at 08:29:37: `menu refused chat=123456789 total=59 bot=11 agent=48` - the declared
// half plus the agent's own commands was refused outright, and the reader was left with whatever
// menu was already registered, which after a restart is the declared half alone. A refusal has to
// narrow the offer and say what it dropped, not walk away with a menu nobody can see.
func TestAMenuTelegramRefusesIsNarrowedToTheInterfaceOwnCommands(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	ft := &fakeTransport{}
	ft.setCommandsRefuseAbove = 30
	b := menuBot(t, ft, agentCommandsForFallbackTest(48)...)
	err := b.applyMenuCommands(context.Background(), 42)
	if err != nil {
		t.Fatalf("a menu that was narrowed to what Telegram can carry was reported as a failure: %v", err)
	}
	if len(ft.setCommands) < 2 {
		t.Fatalf("the bridge asked Telegram once (%d command(s)) and gave up after the refusal", len(ft.setCommands))
	}
	final := ft.setCommands[len(ft.setCommands)-1]
	if len(final) > 30 {
		t.Fatalf("the menu re-offered after the refusal still carried %d commands Telegram will not take", len(final))
	}
	names := map[string]bool{}
	for _, c := range final {
		names[c.Command] = true
	}
	for _, own := range []string{"start", "help", "new", "project", "info", "logs", "status", "compact", "stop", "detach", "restart"} {
		if !names[own] {
			t.Fatalf("the narrowed menu lost the interface's own /%s", own)
		}
	}
	if names["tool_0"] {
		t.Fatal("the narrowed menu still carried the agent commands Telegram refused")
	}
	recorded := buf.String()
	if !strings.Contains(recorded, "menu refused") || !strings.Contains(recorded, "menu narrowed") {
		t.Fatalf("the journal must name both the refusal and what was offered instead, got %q", recorded)
	}
	if !strings.Contains(recorded, "agent=48") {
		t.Fatalf("the refusal record does not name the 48 agent commands it offered, got %q", recorded)
	}
}
