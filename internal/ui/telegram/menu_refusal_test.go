package telegram

import (
	"bytes"
	"context"
	"errors"
	"github.com/brom/pibot/internal/agent"
	"log"
	"os"
	"strings"
	"testing"
)

// TestARefusedMenuRegistrationNamesWhatItOffered is the observability half of row 4.12's live
// measurement. The daemon recorded the menu composition only when Telegram accepted the list,
// so when it refused - three times on 2026-11-03 at 06:03:56, 06:04:01 and 06:04:04, each one
// "Bad Request: BOT_COMMANDS_TOO_MUCH" out of the stopRun re-register path - no composition
// line exists anywhere in the journal and the number Telegram refused cannot be recovered
// from it. A refusal has to name what was offered, not just that something failed.
func TestARefusedMenuRegistrationNamesWhatItOffered(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	ft := &fakeTransport{}
	ft.setCommandsErr = errors.New("telegram api error: method=setMyCommands ok=false error_code=400 description=Bad Request: BOT_COMMANDS_TOO_MUCH")
	b := menuBot(t, ft, agent.CommandSpec{Name: "deploy", Description: "Deploy the service", Kind: "extension", SourcePath: "/tmp/some-project/pi-extensions/deploy/extensions/deploy.ts"})

	err := b.applyMenuCommands(context.Background(), 42)
	if err == nil {
		t.Fatalf("a registration Telegram refused was reported as a registered menu")
	}

	recorded := buf.String()
	if !strings.Contains(recorded, "menu refused") {
		t.Fatalf("the daemon hid the composition of a menu Telegram refused: %q", recorded)
	}
	// 15 contextual commands plus the agent command: the contextual set gained /name with row 13.4 (session
	// naming), the restart command it gained earlier, /reboot with emergency-stop-for-runs row 8 - the emergency
	// door, which has to be a name of its own because it makes a different promise about the run in flight -
	// /files with files-travel-between-the-chat-and-the-project row 2.1, the reader's own file door, and
	// /thinking with pibot-selects-its-reasoning-level row 4.1, the reasoning-level door.
	if !strings.Contains(recorded, "total=16") || !strings.Contains(recorded, "agent=1") {
		t.Fatalf("the refusal record must name the composition it offered, got %q", recorded)
	}
	// The measured live refusal of 2026-11-03 named 59 commands while a probe of this change showed
	// Telegram accepting 59 and 100 and refusing 101 - so the count was not what Telegram objected
	// to. The refusal record has therefore to name the shape it offered: how long the longest command
	// name and the longest description were, which is the difference between a list that was too
	// long and a list carrying an entry Telegram would not take.
	if !strings.Contains(recorded, "longestName=") || !strings.Contains(recorded, "longestDescription=") {
		t.Fatalf("the refusal record does not name the shape of what it offered, got %q", recorded)
	}
}
