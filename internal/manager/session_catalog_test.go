package manager

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/agent"
	agentpi "github.com/brom/pibot/internal/agent/pi"
	"github.com/brom/pibot/internal/contract"
)

// writeSessionRecord puts one session record into a fake agent store the way the agent
// writes it: a per-project group directory holding a .jsonl record whose entries carry the
// working directory, what the user said, and what the agent named the session.
func writeSessionRecord(t *testing.T, storeDir, group, file, cwd, firstMsg, name string) string {
	t.Helper()
	groupDir := filepath.Join(storeDir, group)
	if err := os.MkdirAll(groupDir, 0o755); err != nil {
		t.Fatalf("store group: %v", err)
	}
	var sb strings.Builder
	append := func(entry map[string]any) {
		line, err := json.Marshal(entry)
		if err != nil {
			t.Fatalf("encode entry: %v", err)
		}
		sb.Write(line)
		sb.WriteString("\n")
	}
	append(map[string]any{"type": "session_info", "cwd": cwd, "name": name})
	textPart := func(text string) []any {
		return []any{map[string]any{"type": "text", "text": text}}
	}
	append(map[string]any{"type": "message", "cwd": cwd, "message": map[string]any{"role": "user", "content": textPart(firstMsg)}})
	append(map[string]any{"type": "message", "cwd": cwd, "message": map[string]any{"role": "assistant", "content": textPart("the answer for " + firstMsg)}})
	path := filepath.Join(groupDir, file)
	if err := os.WriteFile(path, []byte(sb.String()), 0o644); err != nil {
		t.Fatalf("write session record: %v", err)
	}
	return path
}

// TestSessionCatalogAnswersFromTheAgentsOwnStore is the port half of task 3.4: the declared
// agent.SessionCatalog had a declaration and no answerer, while the bridge read sessions
// through pi.SessionCatalogReader. The centre answers the port from the adapter store it
// already reaches, so a reader of the port gets the same catalog the bridge gets today.
func TestSessionCatalogAnswersFromTheAgentsOwnStore(t *testing.T) {
	storeDir := t.TempDir()
	projectDir := filepath.Join(t.TempDir(), "project")
	first := writeSessionRecord(t, storeDir, "group-a", "2026-11-01T09-00-00-aaaa.jsonl", projectDir, "first question", "Named session")
	second := writeSessionRecord(t, storeDir, "group-a", "2026-11-02T10-00-00-bbbb.jsonl", projectDir, "second question", "")

	m := NewManager("/bin/false", nil, projectDir, 2)
	m.SetStateFile(filepath.Join(t.TempDir(), "pibot-state.json"))
	m.SetSessionRecords(agentpi.SessionStore{Dir: storeDir})

	metas, err := m.Sessions(context.Background(), projectDir)
	if err != nil {
		t.Fatalf("Sessions: %v", err)
	}
	if len(metas) != 2 {
		t.Fatalf("Sessions reported %d sessions for %q, want 2: %v", len(metas), projectDir, metas)
	}
	byRef := map[agent.SessionRef]agent.SessionMeta{}
	for _, meta := range metas {
		byRef[meta.Ref] = meta
	}
	if _, ok := byRef[agent.SessionRef(first)]; !ok {
		t.Fatalf("the record %q is not listed by its identity: %v", first, metas)
	}
	named := byRef[agent.SessionRef(first)]
	if named.Name != "Named session" {
		t.Fatalf("the agent-side name did not travel: %q", named.Name)
	}
	if named.Dir != projectDir {
		t.Fatalf("the session reported dir %q, want the project directory %q it was listed under", named.Dir, projectDir)
	}
	if named.FirstPrompt != "first question" {
		t.Fatalf("the label for a session the reader has no name for came through as %q", named.FirstPrompt)
	}
	if unnamed := byRef[agent.SessionRef(second)]; unnamed.Name != "" {
		t.Fatalf("a session with no name reported %q: an empty name means no name", unnamed.Name)
	}

	meta, err := m.SessionByRef(context.Background(), agent.SessionRef(first))
	if err != nil {
		t.Fatalf("SessionByRef: %v", err)
	}
	if meta.Ref != agent.SessionRef(first) {
		t.Fatalf("SessionByRef answered with %q for %q", meta.Ref, first)
	}

	qa, err := m.History(context.Background(), agent.SessionRef(first), 0)
	if err != nil {
		t.Fatalf("History: %v", err)
	}
	if len(qa) != 1 || qa[0].Question != "first question" || qa[0].Answer != "the answer for first question" {
		t.Fatalf("History returned %+v, want the one exchange the record holds", qa)
	}
}

// TestSessionCatalogRefusesWhatTheAdapterCannotDo: a conversation with no session bound to
// it has no current session, and a session no live conversation holds cannot be named - the
// agent names a session through the session it is working in, and this bridge has no way to
// rename a finished record. The refusals have to be said, not answered with an empty value
// that looks like a session.
func TestSessionCatalogRefusesWhatTheAdapterCannotDo(t *testing.T) {
	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetStateFile(filepath.Join(t.TempDir(), "pibot-state.json"))
	m.SetSessionRecords(agentpi.SessionStore{Dir: t.TempDir()})

	conv := contract.ConversationIDFromInt64(88)

	if _, err := m.CurrentSession(context.Background(), conv); err == nil {
		t.Fatal("CurrentSession answered for a conversation with no session bound to it")
	}
	if _, err := m.SessionByRef(context.Background(), agent.SessionRef("/no/such/record.jsonl")); err == nil {
		t.Fatal("SessionByRef answered for a record the store does not hold")
	}
	if err := m.SetSession(context.Background(), conv, agent.SessionRef("/no/such/record.jsonl")); err == nil {
		t.Fatal("SetSession accepted a record the store does not hold")
	}
	if err := m.NameSession(context.Background(), agent.SessionRef("/no/such/record.jsonl"), "a name"); err == nil {
		t.Fatal("NameSession claimed it named a session no live conversation holds")
	}
	count, err := m.ClearSettled(context.Background(), conv)
	if err != nil {
		t.Fatalf("ClearSettled for a conversation with no bound project: %v", err)
	}
	if count != 0 {
		t.Fatalf("ClearSettled deleted %d sessions belonging to no conversation", count)
	}
}
