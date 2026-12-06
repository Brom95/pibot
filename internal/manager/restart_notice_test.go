package manager

import (
	"testing"
)

// TestAConversationWhoseRunARestartCutOwesTheAgentOneNotice is the centre half of 12.7: the bridge says
// which conversation had its run cut by a restart, and the notice is carried once - not once per message
// and not forever.
func TestAConversationWhoseRunARestartCutOwesTheAgentOneNotice(t *testing.T) {
	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.NoteCutRun(42, "the daemon restarted while the run was in progress")
	first := m.takeRestartNotice(42)
	if first == "" {
		t.Fatalf("a conversation whose run was cut owes no notice; the agent of that session resumes blind")
	}
	if again := m.takeRestartNotice(42); again != "" {
		t.Fatalf("the notice was owed twice (%q); one notice per cut run is the rule the delta states", again)
	}
	if other := m.takeRestartNotice(7); other != "" {
		t.Fatalf("a conversation nobody reported as cut owes a notice: %q", other)
	}
}
