package manager

import (
	"context"
	"github.com/brom/pibot/internal/agent"
	agentpi "github.com/brom/pibot/internal/agent/pi"
	"path/filepath"
	"strings"
	"testing"
)

// TestNamingAChatSessionIsRefusedWhenThereIsNothingToName is the centre half of row 13.4 of
// layered-module-architecture (the Master picked agent-given session names with a reader door: «give names to
// the sessions, which the agent names»). The rule the centre already holds is what this protects: a session is
// named through the agent live in it - Manager.NameSession refuses a record no live conversation holds - and
// a chat with nothing bound to it has nothing to name. The happy path cannot be unit-tested here for an
// honest reason: naming goes over a live pi process, and a unit test has no live pi. It is verified on the
// daemon journal instead, and this test holds the two refusals.
func TestNamingAChatSessionIsRefusedWhenThereIsNothingToName(t *testing.T) {
	projectDir := filepath.Join(t.TempDir(), "project")
	storeDir := t.TempDir()
	m := NewManager("/bin/false", nil, projectDir, 2)
	m.SetStateFile(filepath.Join(t.TempDir(), "pibot-state.json"))
	m.SetSessionRecords(agentpi.SessionStore{Dir: storeDir})

	if _, err := m.NameChatSession(context.Background(), 7, "restart screen work"); err == nil || !strings.Contains(err.Error(), "no session bound to it") {
		t.Fatalf("a chat with nothing bound to it was answered as if it had a session to name: err=%v", err)
	}

	record := writeSessionRecord(t, storeDir, "group-a", "2026-11-03T10-00-00-cccc.jsonl", projectDir, "first question", "")
	m.bindings.Replace(map[int64]*ChatState{7: {Dir: projectDir, Session: record}})
	if _, err := m.NameChatSession(context.Background(), 7, "restart screen work"); err == nil || !strings.Contains(err.Error(), "no live conversation holds") {
		t.Fatalf("a finished record was named through a chat holding no live conversation: err=%v", err)
	}
	meta, err := m.SessionByRef(context.Background(), agent.SessionRef(record))
	if err != nil {
		t.Fatalf("SessionByRef(%s): %v", record, err)
	}
	if meta.Name != "" {
		t.Fatalf("the refused naming left a name on the record anyway: %q", meta.Name)
	}
}

// TestTheCentreReportsTheNameARecordCarriesRatherThanTheFirstMessage is the half of row 13.4 the measurement
// turned up rather than the one the plan expected: the reader label rule (sessionLabel in the bridge) already
// prefers a name over a first message, but the centre reader named SessionName - the one the bridge uses for
// the surface at bot.go:3144 - was returning entry.FirstMsg cut to 40 characters and never looked at the name
// at all. A session the agent named was therefore still shown by whatever its first message happened to be,
// which in this project is so often harness text (the measured journal window carried 🏁 27 times and 🧠 20
// times) that the reader reads emoji instead of a session. ChatSessionName is the answer the reader door
// needs to say whether a name exists at all, kept apart from the display fallback: it reports the name in the
// record and nothing else, empty when the record carries none or when the name was cleared.
func TestTheCentreReportsTheNameARecordCarriesRatherThanTheFirstMessage(t *testing.T) {
	projectDir := filepath.Join(t.TempDir(), "project")
	storeDir := t.TempDir()
	m := NewManager("/bin/false", nil, projectDir, 2)
	m.SetStateFile(filepath.Join(t.TempDir(), "pibot-state.json"))
	m.SetSessionRecords(agentpi.SessionStore{Dir: storeDir})

	named := writeSessionRecord(t, storeDir, "group-a", "2026-11-03T11-00-00-aaaa.jsonl", projectDir, "restart the screen work", "restart screen work")
	unnamed := writeSessionRecord(t, storeDir, "group-a", "2026-11-03T12-00-00-bbbb.jsonl", projectDir, "🏁 The run ended without writing an answer", "")
	m.bindings.Replace(map[int64]*ChatState{7: {Dir: projectDir, Session: named}, 8: {Dir: projectDir, Session: unnamed}})

	if name := m.ChatSessionName(7); name != "restart screen work" {
		t.Fatalf("ChatSessionName reported %q for a record whose session_info entry carries %q", name, "restart screen work")
	}
	if name := m.ChatSessionName(8); name != "" {
		t.Fatalf("ChatSessionName invented a name for a record that carries none: %q", name)
	}
	if name := m.SessionName(7); name != "restart screen work" {
		t.Fatalf("SessionName still reports the first message of a session the agent named: got %q, want %q - a name the agent gave is invisible in the surface this reader feeds", name, "restart screen work")
	}
	if name := m.SessionName(8); name == "" || !strings.Contains(name, "run ended") {
		t.Fatalf("a session with no name lost the first-message fallback it is meant to keep: %q", name)
	}
}
