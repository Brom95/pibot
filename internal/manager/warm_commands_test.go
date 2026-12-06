package manager

import (
	"context"
	"encoding/json"
	"github.com/brom/pibot/internal/agent"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Row 4.14 is about the reader's menu surviving a restart. What was measured on
// 2026-11-03 is that it does not: after a restart the menu came up as
// "menu registered chat=123456789 total=11 bot=11 agent=0", because the only menu
// application a restart performs happens while no agent process exists for the chat,
// and AgentCommands deliberately answers empty in that state rather than record "no
// agent was asked" as "this agent has no commands". The centre already knows, in its
// state file, which project a chat is bound to and which session it was working in -
// that is what a warm has to be driven by, since the bridge's memory of the last chat
// dies with the process.
//
// These tests are written before the warm exists, so they fail for that reason first;
// the rules they pin are the ones the row states: an answer that really arrived is kept
// for the project it arrived from and served without asking again, a warm that failed
// keeps nothing, a chat with no remembered session is not warmed at all, and an answer
// from one project is never handed to a chat bound to another.
func aWarmedManager(t *testing.T, states map[int64]map[string]string) (*Manager, string) {
	t.Helper()
	dir := t.TempDir()
	statePath := filepath.Join(dir, "pibot-state.json")
	raw, err := json.Marshal(map[string]any{"chats": states})
	if err != nil {
		t.Fatalf("the remembered state does not encode: %v", err)
	}
	if err := os.WriteFile(statePath, raw, 0o600); err != nil {
		t.Fatalf("the remembered state cannot be written: %v", err)
	}
	m := NewManager("/bin/false", nil, dir, 2)
	m.SetStateFile(statePath)
	if err := m.Init(context.Background()); err != nil {
		t.Fatalf("the centre could not take up its remembered state: %v", err)
	}
	return m, dir
}

func rememberedChat(dir, session string) map[string]string {
	return map[string]string{"dir": dir, "session": session}
}

// TestACommandAnswerThatReallyArrivedIsServedForItsProjectWithoutAskingAgain is the
// restart shape: the answer is written down (which is what a successful warm ends by
// doing), and a later menu application must serve it even though no agent process
// exists yet. Today AgentCommands answers empty for a chat with no live session, which
// is right when nothing was ever asked and wrong when something was answered.
func TestACommandAnswerThatReallyArrivedIsServedForItsProjectWithoutAskingAgain(t *testing.T) {
	buf := captureLog(t)
	project := t.TempDir()
	m, _ := aWarmedManager(t, map[int64]map[string]string{
		1: rememberedChat(project, filepath.Join(project, "session.jsonl")),
	})
	ctx := context.Background()
	if err := m.SetAgentCommands(ctx, 1, []agent.CommandSpec{{Name: "goal", Description: "carry a goal", Kind: "extension"}}); err != nil {
		t.Fatalf("the centre refused an answer it was given: %v", err)
	}
	commands, err := m.AgentCommands(ctx, 1)
	if err != nil {
		t.Fatalf("serving the remembered answer failed: %v", err)
	}
	if len(commands) != 1 || commands[0].Name != "goal" {
		t.Fatalf("the answer that really arrived was not served for its project: got %d command(s) %+v", len(commands), commands)
	}
	recorded := buf.String()
	if strings.Contains(recorded, "GetSession err") {
		t.Fatalf("serving an answer that was already given spawned or tried to reach an agent again: %q", recorded)
	}
}

// TestAChatBoundToAnotherProjectIsNotServedTheAnswerOfTheFirst pins the scoping the
// agent's own answer carries: pi answers get_commands together with sourceInfo saying
// which project a command came from, so a command list resolved for one project is not
// this centre's knowledge about another.
func TestAChatBoundToAnotherProjectIsNotServedTheAnswerOfTheFirst(t *testing.T) {
	first := t.TempDir()
	second := t.TempDir()
	m, _ := aWarmedManager(t, map[int64]map[string]string{
		1: rememberedChat(first, filepath.Join(first, "session.jsonl")),
		2: rememberedChat(second, filepath.Join(second, "session.jsonl")),
	})
	ctx := context.Background()
	if err := m.SetAgentCommands(ctx, 1, []agent.CommandSpec{{Name: "goal", Description: "carry a goal", Kind: "extension"}}); err != nil {
		t.Fatalf("the centre refused an answer it was given: %v", err)
	}
	commands, err := m.AgentCommands(ctx, 2)
	if err != nil {
		t.Fatalf("asking about the second project failed: %v", err)
	}
	if len(commands) != 0 {
		t.Fatalf("a chat bound to %s was served %d command(s) remembered from %s: %+v", second, len(commands), first, commands)
	}
}

// TestAWarmThatReachedNoAgentCachesNothing is the rule that keeps this from becoming the
// bug it was written to fix: an answer that never arrived must not be recorded as an
// answer that there is nothing to answer with, because a menu frozen at "no agent
// commands" for the life of the process is exactly what the row exists to stop.
func TestAWarmThatReachedNoAgentCachesNothing(t *testing.T) {
	project := t.TempDir()
	m, _ := aWarmedManager(t, map[int64]map[string]string{
		1: rememberedChat(project, filepath.Join(project, "session.jsonl")),
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := m.WarmAgentCommands(ctx, 1); err == nil {
		t.Fatal("a warm that could not reach the agent was reported as a success")
	}
	m.agentCommandsMu.Lock()
	cached := len(m.agentCommands)
	m.agentCommandsMu.Unlock()
	if cached != 0 {
		t.Fatalf("a failed warm cached %d project command set(s): %v", cached, m.agentCommands)
	}
	commands, err := m.AgentCommands(ctx, 1)
	if err == nil && len(commands) != 0 {
		t.Fatalf("a failed warm still served %d command(s): %+v", len(commands), commands)
	}
	if _, ok := m.agentCommands[agentCommandsKey{kind: AgentKindPi, dir: project}]; ok {
		t.Fatal("a failed warm left an entry under this project")
	}
}

// TestAChatWithNoRememberedSessionIsNotWarmedAtAll keeps the warm from becoming a daemon
// that raises an agent process for every chat it has ever heard of: a chat the state
// file remembers only as a project, with no session it was working in, has nothing to
// resume and must not be asked about.
func TestAChatWithNoRememberedSessionIsNotWarmedAtAll(t *testing.T) {
	buf := captureLog(t)
	project := t.TempDir()
	m, _ := aWarmedManager(t, map[int64]map[string]string{
		1: rememberedChat(project, ""),
	})
	ctx := context.Background()
	if err := m.WarmAgentCommands(ctx, 1); err != nil {
		t.Fatalf("a chat with no remembered session was reported as a failed warm: %v", err)
	}
	m.agentCommandsMu.Lock()
	cached := len(m.agentCommands)
	m.agentCommandsMu.Unlock()
	if cached != 0 {
		t.Fatalf("a chat with no remembered session cached %d command set(s): %v", cached, m.agentCommands)
	}
	if recorded := buf.String(); strings.Contains(recorded, "GetSession") {
		t.Fatalf("a chat with no remembered session reached for an agent: %q", recorded)
	}
	chats := m.PersistedChats()
	if len(chats) != 1 {
		t.Fatalf("the centre remembered %d chat(s) from its state file, wanted 1", len(chats))
	}
	if chats[0].ConvID != convOf(1) || chats[0].Dir != project || chats[0].Session != "" {
		t.Fatalf("the centre read the remembered chat wrong: %+v", chats[0])
	}
}
