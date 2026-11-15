package bot

import (
	"bytes"
	"context"
	"errors"
	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/manager"
	"log"
	"os"
	"strings"
	"testing"
)

// Row 4.14 is the reader-visible half of row 4.12: a command list the interface declares
// is only useful when the reader is handed it whole. What was measured on 2026-11-03 is
// that after a restart it is not - the journal said "menu registered chat=123456789
// total=11 bot=11 agent=0", because the only menu application a restart performs is keyed
// on the bridge's own memory of the last chat, which dies with the process, while the
// centre's state file does know which project each chat was bound to and which agent
// session it was working in.
//
// These tests are written before the startup warm exists, so they fail for that reason
// first. What they pin: the startup warm is driven by what the centre remembers, a chat
// remembered with no session is not warmed at all, a warm that lands ends up as a menu
// whose composition names the agent's commands, and a warm that fails still leaves the
// reader with the interface's declared half.

func warmedMenuHarness(answers []agent.CommandSpec, chats []manager.PersistedChat, warmErr error) *stubAgent {
	return &stubAgent{
		lastDir:        "/tmp/remembered-project",
		agentCommands:  answers,
		warmedOnly:     true,
		warmErr:        warmErr,
		persistedChats: chats,
	}
}

func TestAChatTheCentreRemembersGetsItsMenuRebuiltAtStartupFromTheWarmedAnswer(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	answers := agentCommandsUnderRoot("/tmp/remembered-project", 3)
	ft := &fakeTransport{}
	h := warmedMenuHarness(answers, []manager.PersistedChat{
		{ConvID: convOf(42), Dir: "/tmp/remembered-project", Session: "/tmp/remembered-project/session.jsonl"},
		{ConvID: convOf(43), Dir: "/tmp/other-project", Session: ""},
	}, nil)
	agentStub := h
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub)

	b.warmMenusAtStartup(context.Background())

	if len(h.warmCalls) != 1 || h.warmCalls[0] != 42 {
		t.Fatalf("the startup warmed %v: only the chat the state file remembers a session for may be warmed", h.warmCalls)
	}
	if len(ft.setCommands) == 0 {
		t.Fatal("the startup registered no menu at all")
	}
	var registered bool
	for _, offer := range ft.setCommands {
		names := map[string]bool{}
		for _, c := range offer {
			names[c.Command] = true
		}
		if names["tool_0"] && names["tool_2"] {
			registered = true
			break
		}
	}
	if !registered {
		t.Fatalf("the warmed answer never reached the reader's menu: %d offer(s), none carrying the agent's commands", menuOffers(ft))
	}
	recorded := buf.String()
	if !strings.Contains(recorded, "menu registered chat=42") || !strings.Contains(recorded, "agent=3") {
		t.Fatalf("the startup menu composition does not name the agent commands it carried, got %q", recorded)
	}
}

func TestAStartupWarmThatFailedLeavesTheReaderTheInterfacesOwnMenu(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	ft := &fakeTransport{}
	h := warmedMenuHarness(agentCommandsForFallbackTest(3), []manager.PersistedChat{
		{ConvID: convOf(42), Dir: "/tmp/remembered-project", Session: "/tmp/remembered-project/session.jsonl"},
	}, errors.New("the agent refused"))
	agentStub2 := h
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub2)

	b.warmMenusAtStartup(context.Background())

	if len(ft.setCommands) == 0 {
		t.Fatal("a failed warm left the reader with no menu registration at all")
	}
	final := ft.setCommands[len(ft.setCommands)-1]
	for _, c := range final {
		if strings.HasPrefix(c.Command, "tool_") {
			t.Fatalf("a warm that failed still put an agent command %q in the menu, which is the frozen-menu failure this row exists to stop", c.Command)
		}
	}
	recorded := buf.String()
	if !strings.Contains(recorded, "warm") {
		t.Fatalf("the journal does not say the startup warm failed, got %q", recorded)
	}
	if !strings.Contains(recorded, "menu registered chat=42") || !strings.Contains(recorded, "agent=0") {
		t.Fatalf("the declared half was not registered after a failed warm, got %q", recorded)
	}
}
