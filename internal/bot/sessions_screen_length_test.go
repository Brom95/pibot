package bot

import (
	"context"
	"fmt"
	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/manager"
	"strings"
	"testing"
)

// TestTheSessionsScreenStaysSendableWhenTheAgentReportsDozensOfCommands is row 13.1.a, measured in the
// live journal on 2026-11-03: `Bad Request: message is too long` at 17:48:43 and again at 17:49:49, each one
// right after `parsed nav action="forward" screen="sessions" id="2" page=0`. The reader pressed forward on
// the sessions page and Telegram refused the whole message, because Bot::SendSessionList glues the full
// agent-command block underneath the list and agentCommandListText writes one line per command with an
// 80-character description. With the live menu measured at total=59 bot=11 agent=48 that block alone is
// about 4.3 thousand characters, so the sessions, their navigation and the error disappear together.
// What this test holds: whatever the command list looks like, the reader still gets the sessions. Row 13.1
// closed later the same evening by removal rather than bounding (the Master picked it), so this screen now
// carries no command block at all and the bound is the trivial one: the list plus its navigation.
func TestTheSessionsScreenStaysSendableWhenTheAgentReportsDozensOfCommands(t *testing.T) {
	const telegramMessageCharacterLimit = 4096
	var cmds []manager.AgentCommand
	for i := 0; i < 48; i++ {
		cmds = append(cmds, manager.AgentCommand{
			Name:        fmt.Sprintf("command-number-%02d-with-a-long-name", i),
			Description: strings.Repeat("describes something the reader has to parse ", 3),
			Source:      "extension",
			SourcePath:  "/tmp/some-project/pi-extensions/cmd/extensions/cmd.ts",
		})
	}

	h := &stubAgent{
		dirs: []string{"/home/user/go/project-x"},
		sessions: []agent.SessionMeta{
			{Ref: agent.SessionRef("/home/user/go/project-x/20261024-120000-abcdef1234567890.jsonl"), Current: true},
			{Ref: agent.SessionRef("/home/user/go/project-x/20261024-130000-fedcba09876543210987.jsonl"), Current: false},
		},
		agentCommands: cmds,
	}
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, h)

	if err := b.SendSessionList(context.Background(), 42, "/home/user/go/project-x", 1, nil); err != nil {
		t.Fatalf("SendSessionList: %v", err)
	}
	if len(ft.sentTexts) == 0 {
		t.Fatalf("the sessions screen sent no text at all")
	}
	text := strings.Join(ft.sentTexts, "\n")
	if len(text) > telegramMessageCharacterLimit {
		t.Fatalf("the sessions screen asked Telegram for %d characters, over the %d it accepts: the reader gets no sessions and no error, only a refused message", len(text), telegramMessageCharacterLimit)
	}
	if !strings.Contains(text, "Sessions in project-x") {
		t.Fatalf("the screen the reader did get is not the sessions screen:\n%s", text)
	}
	// The sessions themselves ride the keyboard, not the text: SendSessionList hands every entry to
	// sessionListKeyboard, which turns each one into a nav:action:sessions: control. A screen that fits but
	// lost its sessions is the same failure in a different hat.
	markup := richFlatten(ft.lastMarkup)
	if !strings.Contains(markup, "nav:action:sessions:") {
		t.Fatalf("the bounded screen kept its command block but lost the session controls the reader asked for: %s", markup)
	}
}
