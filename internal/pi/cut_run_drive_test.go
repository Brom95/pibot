package pi

import (
	"context"
	"testing"
	"time"
)

// TestAConversationWhoseRunARestartCutIsDrivenItsNotice is row 12.8 as the Master asked it on 2026-11-03:
// «достаточно просто отправлять в последнюю сессию сообщение при каждом пробуждении» - when the bridge
// reports that a restart cut this conversation's run, the centre does not only hold the fact until the
// reader writes again: it wakes the chat's own session and puts the notice in front of the agent.
func TestAConversationWhoseRunARestartCutIsDrivenItsNotice(t *testing.T) {
	dir := t.TempDir()
	m := NewManager("", nil, dir, 2)
	m.bindings.Replace(map[int64]*ChatState{42: {Dir: dir}})

	started := make(chan string, 4)
	m.startClientFreshFn = func(_ context.Context, d string) (*Client, error) {
		started <- d
		return newSilentClient(), nil
	}

	m.NoteCutRun(42, "the daemon restarted while this conversation's run was in progress")

	select {
	case got := <-started:
		if got != dir {
			t.Fatalf("the notice drive opened the session in %q, want the conversation's own directory %q", got, dir)
		}
	case <-time.After(6 * time.Second):
		t.Fatalf("the cut conversation was marked and never driven: no session was started for it")
	}

	// The drive took the notice with it: one restart is said once, and a later prompt must not repeat it.
	if owed := m.takeRestartNotice(42); owed != "" {
		t.Fatalf("the drive left %q owed as well: the agent would be told about one restart twice", owed)
	}
}

// TestAConversationWithNoSessionBindingIsNotDrivenKeepsTheNoticeOwed: a chat the centre has no working
// directory for cannot be woken, and the notice stays owed rather than being spent on nothing.
func TestAConversationWithNoSessionBindingIsNotDrivenKeepsTheNoticeOwed(t *testing.T) {
	m := NewManager("", nil, t.TempDir(), 2)
	m.startClientFreshFn = func(_ context.Context, _ string) (*Client, error) {
		return newSilentClient(), nil
	}
	m.NoteCutRun(99, "the daemon restarted while this conversation's run was in progress")
	time.Sleep(250 * time.Millisecond)
	if m.takeRestartNotice(99) == "" {
		t.Fatalf("a chat with no session binding had its notice spent on a drive that could not happen")
	}
}
