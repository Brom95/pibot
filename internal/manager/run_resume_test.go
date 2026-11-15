package manager

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// The adapter keeps the sentence: the bridge hands over data and never composes the
// words the agent reads.
func TestTheAdapterOwnsTheNoticeSentence(t *testing.T) {
	notice := resumeNotice(agent.ResumeRequest{
		Conversation: contract.ConversationIDFromInt64(1),
		Session:      agent.SessionRef("ref"),
		LastDelivery: contract.DeliveryRef("13837"),
	})
	if !strings.Contains(notice, "restarted") {
		t.Fatalf("the notice does not state the restart: %q", notice)
	}
	if strings.Contains(notice, "13837") {
		t.Fatalf("the notice narrated a delivery identity only the bridge can interpret: %q", notice)
	}
	if !strings.Contains(notice, "delivered message") {
		t.Fatalf("the notice does not say a message was delivered: %q", notice)
	}
	// One fact, no instruction about how to resume and no claim about a result.
	for _, banned := range []string{"continue", "resume", "retry", "re-send", "call", "use", "answer", "result"} {
		if strings.Contains(strings.ToLower(notice), banned) {
			t.Fatalf("the notice instructs or claims (%q): %q", banned, notice)
		}
	}
}

// With nothing delivered yet, the notice states only what the bridge knows about itself.
func TestTheNoticeClaimsNoMoreThanTheBridgeKnows(t *testing.T) {
	notice := resumeNotice(agent.ResumeRequest{
		Conversation: contract.ConversationIDFromInt64(1),
		Session:      agent.SessionRef("ref"),
	})
	if !strings.Contains(notice, "no record") {
		t.Fatalf("the notice claims a fact the bridge does not hold: %q", notice)
	}
}

// TestResumingAColdChatGivesItASessionFirst pins what the live daemon showed: after a
// hard kill the live session map is empty while the persisted state still remembers the
// chat, and a resume that switches before the chat has a session stops at "no session
// for chat" -- giving up on exactly the case the resume exists for.
func TestResumingAColdChatGivesItASessionFirst(t *testing.T) {
	dir := t.TempDir()
	m := NewManager("", nil, dir, 2)
	m.bindings.Replace(map[int64]*ChatState{
		4242: {Dir: dir, Session: "/recorded/session-ref"},
	})

	var started []string
	a := newFakeAgent(m, contract.ConversationIDFromInt64(4242))
	a.raiseHook = func(_ contract.ConversationID, d string) { started = append(started, d) }
	// No switch fake here: the point is the real path that failed live, the one that
	// asks for a session the cold chat does not have yet.

	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	err := m.ResumeRun(ctx, agent.ResumeRequest{
		Conversation: contract.ConversationIDFromInt64(4242),
		Session:      agent.SessionRef("/recorded/session-ref"),
		LastDelivery: contract.DeliveryRef("13837"),
	})

	if len(started) == 0 {
		t.Fatalf("the resume gave up before giving the chat a session (err: %v)", err)
	}
	if started[0] != dir {
		t.Fatalf("the chat was opened in %q, want its own directory %q", started[0], dir)
	}
	if err != nil && strings.Contains(err.Error(), "no session for chat") {
		t.Fatalf("the resume stopped at a cold chat: %v", err)
	}
}
