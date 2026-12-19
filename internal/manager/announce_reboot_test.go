package manager

import (
	"context"
	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
	"strings"
	"testing"
	"time"
)

// TestTheStartupWarmTellsEveryRememberedSessionItWarmed is the rule the Master gave on 2026-11-03
// («the session must be notified regardless of whether the run is finished or not») put inside the one loop that already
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
	// The raising of a live agent is the launcher's, so what a test stands in for it is the agent side
	// itself: one fake that answers the ports this centre holds, and says which directory it was asked
	// to raise in.
	a := newFakeAgent(m, contract.ConversationIDFromInt64(7))
	a.raiseHook = func(_ contract.ConversationID, d string) { started <- d }
	// A remembered session is reached through the switch RPC, and the sentence is handed over the agent door.
	// A client with no pi behind it answers neither, so without these two seams the warm never reaches its
	// agent — which is how this test came to assert the starting of two processes while its name claimed the
	// telling of two sessions. Measured 2026-11-06 while row 8.6 of carry-agent-questions-to-the-interface
	// wired the same door for real: the warm of a remembered chat failed with "the command warm for chat=10
	// reached no agent … pi rpc timeout", and no wake-up sentence was spoken at all.
	m.switchSession = func(_ context.Context, _ int64, _ string) error { return nil }
	m.sendPromptFn = func(_ context.Context, _ *Session, _ agent.Prompt) (*sendAnswer, error) {
		return &sendAnswer{Success: true}, nil
	}
	logs := captureLog(t)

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
	// The telling itself: one sentence per woken chat, said out loud in the journal, and neither chat left
	// out because the other was warmed first.
	for waited := 0; countLines(logs, "reboot announced to chat=") != 2; waited++ {
		if waited > 600 {
			t.Fatalf("the warm started both sessions and told %d of them, want both:\n%s",
				countLines(logs, "reboot announced to chat="), logs.String())
		}
		time.Sleep(20 * time.Millisecond)
	}
	for _, want := range []string{"reboot announced to chat=7", "reboot announced to chat=9"} {
		if countLines(logs, want) != 1 {
			t.Fatalf("the warm did not tell one of the two sessions it woke, want %q, journal was:\n%s", want, logs.String())
		}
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
	a := newFakeAgent(m, contract.ConversationIDFromInt64(11))
	a.answer = startedRun()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = m.WarmAgentCommands(ctx, 11)

	// The warm woke the session and told its agent about the restart in the same breath. What the row
	// promises is one restart told once, and the way to read that through the ports is the ask itself:
	// the reason the bridge owes appears in exactly one send, and nothing is left owed for a later
	// reader prompt to say a second time.
	const reason = "the daemon restarted while this run was working"
	deadline := time.After(3 * time.Second)
	for len(a.sent()) == 0 {
		select {
		case <-deadline:
			t.Fatalf("the warm never spoke to the session it woke: the owed notice %q is left for someone else to carry", reason)
		case <-time.After(10 * time.Millisecond):
		}
	}
	if owed := m.takeRestartNotice(11); owed != "" {
		t.Fatalf("the warm left %q owed after waking the session: a later reader prompt would tell the agent about one restart twice", owed)
	}
	if a.raises != 1 {
		t.Fatalf("the warm raised %d live agents for this conversation, want the one it woke", a.raises)
	}
	mentions := 0
	for _, prompt := range a.sent() {
		// The wake-up names the restart as the fact it is stating, in the Reason field of the prompt; the
		// sentence those words become belongs to the agent side and is counted there, in
		// internal/agent/pi/live_test.go. A reader prompt that carries the notice still says it in its text.
		mentions += strings.Count(prompt.Reason, reason) + strings.Count(prompt.Text, reason)
	}
	if mentions != 1 {
		t.Fatalf("the restart was named %d times across %d sends, want exactly once", mentions, len(a.sent()))
	}
}

func keys(seen map[string]bool) []string {
	out := make([]string, 0, len(seen))
	for dir := range seen {
		out = append(out, dir)
	}
	return out
}
