package manager

import (
	"context"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// TestTheProjectsAskOfTheCentreFollowsTheSessionTheChatIsPutOn states the same fact as the row above through
// the door the bridge actually asks: a screen that opens a session of another project calls ReattachChatSession
// with the directory that session carries and then reads the project back through ChatWorkingDir. The bridge
// holds no directory of its own, so this seam is the whole of what its file command, its status and its status
// line read.
func TestTheProjectsAskOfTheCentreFollowsTheSessionTheChatIsPutOn(t *testing.T) {
	m := NewManager("", nil, t.TempDir(), 2)
	newFakeAgent(m, convOf(42))
	centre := NewCentreFor(m, nil)
	conv := contract.ConversationIDFromInt64(42)
	left, joined := t.TempDir(), t.TempDir()

	if err := centre.RememberChatSession(conv, left); err != nil {
		t.Fatalf("RememberChatSession: %v", err)
	}
	if err := centre.ReattachChatSession(context.Background(), conv, joined); err != nil {
		t.Fatalf("ReattachChatSession: %v", err)
	}

	if got := centre.ChatWorkingDir(conv); got != joined {
		t.Fatalf("ChatWorkingDir = %q, want the project of the session the chat was put on (%q)", got, joined)
	}
}
