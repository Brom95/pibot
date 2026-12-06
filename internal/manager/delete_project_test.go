package manager

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/brom/pibot/internal/contract"

	agentpi "github.com/brom/pibot/internal/agent/pi"
)

// TestDeleteProjectEndsSessionsUnbindsChatsAndRemovesEveryRecord states the centre's ask for a
// whole deletion (delete-a-project-with-its-sessions, row 1.1): every session record of the project
// goes - including the record a live chat is on - the live sessions of the chats working in it are
// ended in both pools, those chats are unbound while their records (and so their settings) stay, and
// no other project's record or chat is touched.
func TestDeleteProjectEndsSessionsUnbindsChatsAndRemovesEveryRecord(t *testing.T) {
	dir := t.TempDir()
	sessionsDir := filepath.Join(dir, "sessions")
	group := filepath.Join(sessionsDir, "--proj")
	if err := os.MkdirAll(group, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	projectDir := "/tmp/proj-whole"
	otherDir := "/tmp/other-proj"
	aPath := filepath.Join(group, "a.jsonl")
	bPath := filepath.Join(group, "b.jsonl")
	otherPath := filepath.Join(group, "other.jsonl")
	writeFixtureSession(t, aPath, projectDir, 0)
	writeFixtureSession(t, bPath, projectDir, 0)
	writeFixtureSession(t, otherPath, otherDir, 0)

	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetStateFile(filepath.Join(dir, "pibot-state.json"))
	m.SetSessionRecords(agentpi.SessionStore{Dir: sessionsDir})

	// Chat 1 is routed and on a record of the project; chat 3 waits detached in the same project;
	// chat 2 works in another project and must survive untouched. One fake answers for the manager,
	// because newFakeAgent stands the fake in for every port at once: it records which conversations
	// the centre released, whichever of them the ask was made for.
	a := newFakeAgent(m, convOf(1))
	m.sessions[convOf(1)] = &Session{ConvID: convOf(1), Dir: projectDir, live: true}
	m.detached[convOf(3)] = &Session{ConvID: convOf(3), Dir: projectDir, live: true, detached: true}
	m.bindings.Replace(map[int64]*ChatState{
		1: {Dir: projectDir, Session: aPath},
		2: {Dir: otherDir, Session: otherPath},
		3: {Dir: projectDir, Session: bPath},
	})

	removed, err := m.DeleteProject(projectDir)
	if err != nil {
		t.Fatalf("DeleteProject: %v", err)
	}
	if removed != 2 {
		t.Fatalf("DeleteProject reported %d removed, want the 2 records of the project", removed)
	}
	for _, gone := range []string{aPath, bPath} {
		if _, err := os.Stat(gone); !os.IsNotExist(err) {
			t.Fatalf("the record %s of the deleted project survived (stat err = %v)", gone, err)
		}
	}
	if _, err := os.Stat(otherPath); err != nil {
		t.Fatalf("a record of another project was removed: %v", err)
	}

	// The chats working in the project are unbound but keep their records, and so their settings.
	for _, chatID := range []int64{1, 3} {
		st := m.bindings.Get(chatID)
		if st == nil {
			t.Fatalf("chat %d lost its whole record: the settings went with the binding", chatID)
		}
		if d := st.BoundDir(); d != "" {
			t.Fatalf("chat %d is still bound to %q", chatID, d)
		}
		if s := st.BoundSession(); s != "" {
			t.Fatalf("chat %d still points at the deleted record %q", chatID, s)
		}
	}
	st2 := m.bindings.Get(2)
	if st2 == nil || st2.BoundDir() != otherDir {
		t.Fatalf("chat 2, working in another project, was touched: %+v", st2)
	}

	// Both pools gave the project's sessions back.
	if _, ok := m.sessions[convOf(1)]; ok {
		t.Fatal("DeleteProject left the routed session of the deleted project running")
	}
	if _, ok := m.detached[convOf(3)]; ok {
		t.Fatal("DeleteProject left the detached session of the deleted project running")
	}
	released := map[contract.ConversationID]bool{}
	for _, conv := range a.released {
		released[conv] = true
	}
	if !released[convOf(1)] || !released[convOf(3)] {
		t.Fatalf("the centre released %v, want the conversations of both pools of the deleted project", a.released)
	}
	if released[convOf(2)] {
		t.Fatal("the centre released the agent of a chat working in another project")
	}

	// A second deletion of the same project removes nothing and errors nowhere.
	kept, err := m.DeleteProject(projectDir)
	if err != nil || kept != 0 {
		t.Fatalf("a second DeleteProject of the same project = %d, %v, want 0 and no error", kept, err)
	}
}
