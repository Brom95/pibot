package manager

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/agent"
	agentpi "github.com/brom/pibot/internal/agent/pi"
	"github.com/brom/pibot/internal/contract"
)

// Row 4.2 of bridge-doors-and-session-handoff: a run that placed an order for its own next session is answered
// by the centre ending that conversation's host and raising a fresh process, with the conversation left bound to
// the session that is new. Red first this file does not build - the act is not on the centre, so neither the
// revive nor the prompt happens.

// handoffOrderLine is the record entry the bridge unit of the agent's extension surface appends at agent_end
// (row 3.2), spelled the way docs/session-format.md spells a custom entry.
const handoffOrderLine = `{"type":"custom","id":"m2n3o4p5","parentId":"f7g8h9i0","timestamp":"2026-11-20T12:04:00.000Z","customType":"pibot:session-handoff","data":{"command":"Check what the previous session committed and report what is still unverified.","reason":"the change is worked in more than one session","at":1763639040000}}`

const handoffAssistantLine = `{"type":"message","id":"f7g8h9i0","parentId":"a1","timestamp":"2026-11-20T08:59:00.000Z","message":{"role":"assistant","stopReason":"end_turn","content":[{"type":"text","text":"done"}]}}`

func writeHandoffRecord(t *testing.T, dir string, lines ...string) string {
	t.Helper()
	path := filepath.Join(dir, "ordering-record.jsonl")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatalf("write the record under test: %v", err)
	}
	return path
}

func TestTheCentreEndsTheHostAndRaisesAFreshProcessForAnOrderTheRunPlaced(t *testing.T) {
	ctx := context.Background()
	_ = ctx
	dir := t.TempDir()
	ordering := writeHandoffRecord(t, dir, `{"type":"session","id":"a1","timestamp":"2026-11-20T08:00:00.000Z"}`, handoffAssistantLine, handoffOrderLine)
	m, _ := aWarmedManager(t, map[int64]map[string]string{7: rememberedChat(dir, ordering)})
	m.SetSessionRecords(agentpi.SessionStore{Dir: dir})
	fake := newFakeAgent(m, contract.ConversationIDFromInt64(7))
	// The fresh host reports a session of its own, which is what the conversation must end up bound to.
	fake.session = agent.SessionMeta{Ref: agent.SessionRef(filepath.Join(dir, "fresh-record.jsonl"))}
	fake.answer = startedRun()
	m.driveSessionHandoff(7)

	if fake.revives != 1 {
		t.Fatalf("the act on one order raised %d fresh processes, want one: %+v", fake.revives, fake.revived)
	}
	if len(fake.prompts) != 1 || fake.prompts[0].Text != "Check what the previous session committed and report what is still unverified." {
		t.Fatalf("the ordered command did not reach the fresh process as a prompt: %+v", fake.prompts)
	}
	if got := m.LastSession(7); got != string(fake.session.Ref) {
		t.Fatalf("after the act the conversation is bound to %q, want the session the fresh process raised (%q); the ordering record was %q", got, fake.session.Ref, ordering)
	}
}

func TestAConversationWhoseRecordPlacedNoOrderIsLeftAlone(t *testing.T) {
	dir := t.TempDir()
	record := writeHandoffRecord(t, dir, `{"type":"session","id":"a1","timestamp":"2026-11-20T08:00:00.000Z"}`, handoffAssistantLine)
	m, _ := aWarmedManager(t, map[int64]map[string]string{8: rememberedChat(dir, record)})
	m.SetSessionRecords(agentpi.SessionStore{Dir: dir})
	fake := newFakeAgent(m, contract.ConversationIDFromInt64(8))
	fake.session = agent.SessionMeta{Ref: agent.SessionRef(record)}

	m.driveSessionHandoff(8)

	if fake.revives != 0 || len(fake.prompts) != 0 {
		t.Fatalf("a record holding no order moved the conversation: revives=%d prompts=%d", fake.revives, len(fake.prompts))
	}
	if got := m.LastSession(8); got != record {
		t.Fatalf("the binding moved without an order: %q, want %q", got, record)
	}
}
