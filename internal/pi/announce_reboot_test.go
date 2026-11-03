package pi

import (
	"context"
	"testing"
	"time"
)

// TestEveryRememberedSessionIsWokenAndToldAtTheStartOfTheCentre is the rule the Master gave on 2026-11-03
// («Уведомлять сессию нужно независимо от того, закончен ран или нет»). This centre holds no run records at
// all - the ledger belongs to the bridge - so every chat announced here is announced without any statement
// that its run was cut or finished. That is the point of the test: the notice does not wait for a record
// that says the agent needs it.
func TestEveryRememberedSessionIsWokenAndToldAtTheStartOfTheCentre(t *testing.T) {
	dirA, dirB := t.TempDir(), t.TempDir()
	m := NewManager("", nil, dirA, 4)
	m.bindings.Replace(map[int64]*ChatState{7: {Dir: dirA}, 9: {Dir: dirB}})

	started := make(chan string, 4)
	m.startClientFreshFn = func(_ context.Context, d string) (*Client, error) {
		started <- d
		return newSilentClient(), nil
	}

	m.AnnounceReboots(context.Background())

	seen := map[string]bool{}
	deadline := time.After(12 * time.Second)
	for len(seen) < 2 {
		select {
		case got := <-started:
			seen[got] = true
		case <-deadline:
			t.Fatalf("the centre woke %v of the %d sessions it remembers: a remembered chat gets the notice whether or not its run finished", keys(seen), 2)
		}
	}
	if !seen[dirA] || !seen[dirB] {
		t.Fatalf("the centre woke sessions in %v: each remembered chat must be woken in its own recorded directory", keys(seen))
	}
}

// TestTheOwedCutRunNoticeIsSpentByTheWakeupAndNotLeftForALaterPrompt keeps one restart to one telling:
// the notice the bridge owed a session is taken by the wake-up announcement, and a later reader prompt
// does not carry the same restart a second time.
func TestTheOwedCutRunNoticeIsSpentByTheWakeupAndNotLeftForALaterPrompt(t *testing.T) {
	dir := t.TempDir()
	m := NewManager("", nil, dir, 2)
	m.bindings.Replace(map[int64]*ChatState{11: {Dir: dir}})
	m.stateMu.Lock()
	m.noteCutRunLocked(11, "the daemon restarted while this run was working")
	m.stateMu.Unlock()
	m.startClientFreshFn = func(_ context.Context, _ string) (*Client, error) {
		return newSilentClient(), nil
	}

	m.AnnounceReboots(context.Background())
	deadline := time.After(12 * time.Second)
	for m.takeRestartNotice(11) == "" {
		select {
		case <-deadline:
			t.Fatalf("the wake-up announcement left the cut-run notice owed as well: the agent of this session would be told about one restart twice")
		case <-time.After(20 * time.Millisecond):
		}
	}
}

func keys(seen map[string]bool) []string {
	out := make([]string, 0, len(seen))
	for dir := range seen {
		out = append(out, dir)
	}
	return out
}
