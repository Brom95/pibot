package bot

import (
	"context"
	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/manager"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/config"
)

// TestTheSessionsScreenCarriesNoAgentCommandBlock closes row 13.1 the way the Master chose when the two
// shapes were on the table: he picked removal, not bounding. The screen he asked for is the sessions and
// their navigation, and nothing else - the agent command descriptions left this screen entirely, and where
// they live now is the Telegram command menu, curated in row 13.2 (total=28 bot=11 agent=17 after the fix,
// measured in the journal at 18:25:16, against total=60 bot=11 agent=49 before it). The keyboard half of that
// row - a control per command, kept so a command stayed pressable while the text block was gone - went on
// 2026-11-14, when the Master said what he made of those controls («Мне это не нравится») and row 4.1 of
// every-menu-redrawn-in-its-message took the command block off this screen altogether. A command is pressed by
// its name in Telegram's own list now; the sessions screen holds sessions and their navigation. Red first,
// measured against the tree that still glued the block underneath the list: the screen text carried "/compact"
// with its description.
func TestTheSessionsScreenCarriesNoAgentCommandBlock(t *testing.T) {
	h := &stubAgent{
		dirs: []string{"/home/user/go/project-x"},
		sessions: []agent.SessionMeta{
			{Ref: agent.SessionRef("/home/user/go/project-x/20261024-120000-abcdef1234567890.jsonl"), Current: true},
		},
		agentCommands: []manager.AgentCommand{
			{Name: "compact", Description: "Compact the session history", Source: "core"},
			{Name: "model", Description: "Show or switch the model", Source: "core"},
		},
	}
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, h)

	if err := b.SendSessionList(context.Background(), 42, "/home/user/go/project-x", 1, nil); err != nil {
		t.Fatalf("SendSessionList: %v", err)
	}
	text := strings.Join(ft.sentTexts, "\n")
	if !strings.Contains(text, "Sessions in project-x") {
		t.Fatalf("the screen the reader got is not the sessions screen:\n%s", text)
	}
	for _, unwanted := range []string{"/compact", "Compact the session history", "/model", "Show or switch the model"} {
		if strings.Contains(text, unwanted) {
			t.Fatalf("the sessions screen still carries the agent command block (it contains %q) out of a screen the Master asked to hold nothing but sessions and their navigation:\n%s", unwanted, text)
		}
	}
	markup := richFlatten(ft.lastMarkup)
	if strings.Contains(markup, "agentcmd:") {
		t.Fatalf("the sessions screen still carries a command control out of row 13.1: the keyboard half went too, on the Master's word of 2026-11-14, got %s", markup)
	}
}
