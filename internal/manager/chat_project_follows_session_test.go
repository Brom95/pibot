package manager

import (
	"context"
	"testing"
)

// TestTheProjectAChatWorksInFollowsTheSessionItIsPutOn is the reader's report of 2026-12-07: he opened a
// session of another project through the bridge and the file command kept listing the project he had left.
// The daemon journal carries it - startLocked ran at 09:33:31 with dir ".../yanatranslate" after the press on
// a session of that project, and the /files presses at 09:33:37 and 09:33:51 were still answered from
// pibot_project. The chat's agent works where its session was raised, while the project every answer reads
// - the file listing, /status, the status line - stayed on the directory the chat was bound to before the
// switch. Putting a chat on a session of a project therefore has to move the project the chat works in.
func TestTheProjectAChatWorksInFollowsTheSessionItIsPutOn(t *testing.T) {
	m := NewManager("", nil, t.TempDir(), 2)
	left, joined := t.TempDir(), t.TempDir()
	newFakeAgent(m, convOf(42))

	if err := m.SetRegistered(42, left); err != nil {
		t.Fatalf("SetRegistered: %v", err)
	}
	if _, err := m.Reattach(context.Background(), 42, joined); err != nil {
		t.Fatalf("Reattach: %v", err)
	}

	if got := m.LastDir(42); got != joined {
		t.Fatalf("LastDir = %q, want the project of the session the chat was put on (%q): every answer that reads the chat's project keeps speaking for the project it left", got, joined)
	}
}
