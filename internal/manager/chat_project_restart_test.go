package manager

import (
	"context"
	"path/filepath"
	"testing"
)

// TestTheProjectAChatWorksInSurvivesARestartOfTheDaemon is the same switch read the next morning: the project
// a chat works in is written into the state file the daemon reads back at startup, so a restart must not put
// the reader back into the project he left. The state file is the one TestSetRegisteredPersistsAndReloads
// already reads; what is new here is that the write comes from a session switch and not from a registered
// project.
func TestTheProjectAChatWorksInSurvivesARestartOfTheDaemon(t *testing.T) {
	dir := t.TempDir()
	stateFile := filepath.Join(dir, "pibot-state.json")
	left, joined := t.TempDir(), t.TempDir()

	m := NewManager("", nil, t.TempDir(), 2)
	m.SetStateFile(stateFile)
	newFakeAgent(m, convOf(42))
	if err := m.SetRegistered(42, left); err != nil {
		t.Fatalf("SetRegistered: %v", err)
	}
	if _, err := m.Reattach(context.Background(), 42, joined); err != nil {
		t.Fatalf("Reattach: %v", err)
	}

	restarted := NewManager("", nil, t.TempDir(), 2)
	restarted.SetStateFile(stateFile)
	if err := restarted.Init(context.Background()); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if got := restarted.LastDir(42); got != joined {
		t.Fatalf("LastDir after a restart = %q, want the project of the session the chat works in (%q)", got, joined)
	}
}
