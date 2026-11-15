package manager

import (
	"context"
	"testing"
)

// TestADeadProcessNeverLeavesTheSessionMarkedRunning is the defect measured in the live journal on
// 2026-11-03 at 16:58:36: `onProcessExit chat=123456789 detached=false status="running" draft=""` - the pi
// process of the session started by the wake-up announcement exited while the session was still marked
// running, and the exit path returned without clearing that mark, because the session had no draft to
// finalise. The mark is what the reader hits afterwards: every later message parks behind a run that no
// longer exists, which is exactly what the journal shows one minute later (stage=park for the reader own
// message at 16:58:56) and what made the bridge unreadable to the Master.
func TestADeadProcessNeverLeavesTheSessionMarkedRunning(t *testing.T) {
	m := NewManager("", nil, t.TempDir(), 2)
	s := &Session{Manager: m, ConvID: convOf(42), ctx: context.Background()}
	m.mu.Lock()
	m.sessions[convOf(42)] = s
	m.mu.Unlock()
	s.mu.Lock()
	s.Status = "running"
	s.draftID = ""
	s.mu.Unlock()

	m.onProcessExit(s)

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Status == "running" {
		t.Fatalf("a dead process left the chat marked running with no draft to finalise: the next reader message would park behind a run that does not exist any more")
	}
	m.mu.Lock()
	held := m.sessions[convOf(42)]
	m.mu.Unlock()
	if held == s {
		t.Fatalf("the session of a dead process stayed bound to the chat: the next message would be sent to a client that is gone, instead of rebuilding a live one")
	}
}
