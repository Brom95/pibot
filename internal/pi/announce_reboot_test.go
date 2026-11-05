package pi

import (
	"context"
	"testing"
	"time"
)

// TestTheStartupWarmTellsEveryRememberedSessionItWarmed is the rule the Master gave on 2026-11-03
// («Уведомлять сессию нужно независимо от того, закончен ран или нет») put inside the one loop that already
// raises a remembered session: the startup command warm. Measured the same day in the live journal, the two
// loops over the same chats collided - startLocked 17:08:45 and command warm 17:08:45 from the bridge warm
// loop, reboot announced 17:08:46 from a separate announcement goroutine, and onProcessExit for the same
// session in that same second - so the sentence now belongs to the warm that owns the session rather than to
// a second visitor that walks up to the same freshly started process. This centre holds no run records at
// all (the ledger belongs to the bridge), so every chat told here is told with no statement at all about
// how its run ended. That is the point of the test.
func TestTheStartupWarmTellsEveryRememberedSessionItWarmed(t *testing.T) {
	dirA, dirB := t.TempDir(), t.TempDir()
	m, _ := aWarmedManager(t, map[int64]map[string]string{
		7: rememberedChat(dirA, dirA+"/session.jsonl"),
		9: rememberedChat(dirB, dirB+"/session.jsonl"),
	})

	started := make(chan string, 4)
	m.startClientFreshFn = func(_ context.Context, d string) (*Client, error) {
		started <- d
		return newSilentClient(), nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for _, remembered := range m.PersistedChats() {
		chatID, _ := remembered.ConvID.Int64()
		_ = m.WarmAgentCommands(ctx, chatID)
	}

	seen := map[string]bool{}
	deadline := time.After(12 * time.Second)
	for len(seen) < 2 {
		select {
		case got := <-started:
			seen[got] = true
		case <-deadline:
			t.Fatalf("the warm woke %v of the %d sessions it remembers: a session the warm raises is told it was restarted, whatever its run did", keys(seen), 2)
		}
	}
	if !seen[dirA] || !seen[dirB] {
		t.Fatalf("the warm woke sessions in %v: each remembered chat is woken in its own recorded directory and told there", keys(seen))
	}
}

// TestTheWakeupNoticeSpendsTheOwedCutRunNotice keeps one restart to one telling: the cut-run notice the
// bridge owed a session is taken by the wake-up sentence the warm carries, so a later reader prompt does not
// tell the agent about the same restart a second time.
func TestTheWakeupNoticeSpendsTheOwedCutRunNotice(t *testing.T) {
	dir := t.TempDir()
	m, _ := aWarmedManager(t, map[int64]map[string]string{11: rememberedChat(dir, dir+"/session.jsonl")})
	m.stateMu.Lock()
	m.noteCutRunLocked(11, "the daemon restarted while this run was working")
	m.stateMu.Unlock()
	m.startClientFreshFn = func(_ context.Context, _ string) (*Client, error) {
		return newSilentClient(), nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = m.WarmAgentCommands(ctx, 11)

	deadline := time.After(12 * time.Second)
	for m.takeRestartNotice(11) == "" {
		select {
		case <-deadline:
			t.Fatalf("the warm left the cut-run notice owed as well: the agent of this session would be told about one restart twice")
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
