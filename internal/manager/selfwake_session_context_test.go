package manager

// Row 5.1 of restart-ends-the-host-and-stop-ends-the-bridge, the half the live re-measurement found. The
// machine's own journal at 2026-11-16 20:19:09: a self-restart wake-up was driven to this conversation, and
// three seconds later the process it had raised was gone - "emit run_end chat=123456789 draft="3" text=""" -
// the same shape the journal carried at 16:29:31 and 16:58:36, and the shape the change believed it had left
// behind. The reason is here: the centre hands the agent side the context of whoever opened the session, and
// stores that same context as the session's own; the adapter binds the child process to exactly that context
// (exec.CommandContext in internal/agent/pi/client.go:281). The drive that wakes a conversation cancels its
// helper context the moment the session is open, so the woken process is killed by the hand that raised it,
// in the second it began.

import (
	"context"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

// TestAWokenConversationIsRaisedOnAContextThatOutlivesItsOpener drives a wake-up and asks the one question the
// death turns on: after the drive has returned, is the context the woken session is living on still live? The
// answer today is no, and the answer the row needs is yes.
func TestAWokenConversationIsRaisedOnAContextThatOutlivesItsOpener(t *testing.T) {
	m, _ := aChatRememberedWithARecord(t, 21, userTurn("the work that was left"), assistantTurn("stop", "the report that closed it"))
	wireTheAgentDoor(m)
	m.noteSelfWake(convOf(21), owedSelfWake{Ask: "Тап читателя: «перезапусти host сейчас»", At: time.Now().Add(-22 * time.Second)})

	m.driveSelfWake(21)

	s, ok := m.sessions[convOf(21)]
	if !ok {
		t.Fatal("the drive opened no session, so the question of what it is living on cannot be asked")
	}
	if err := s.ctx.Err(); err != nil {
		t.Fatalf("the woken conversation lives on a context its opener cancelled (%v): the agent process is bound to that context, so it dies in the second it was raised, which is the death this row measures", err)
	}
}

// TestAConversationOpenedOnAnExpiredContextStillCarriesItsTracing keeps the other half of the same act: the
// session's context is detached from its opener's cancellation, and it still carries what that context was
// carrying. A session that loses the trace it was opened with loses the line that ties its ending to the ask
// that opened it.
func TestAConversationOpenedOnAnExpiredContextStillCarriesItsTracing(t *testing.T) {
	dir := t.TempDir()
	chatID := int64(22)
	conv := convOf(chatID)

	m := NewManager("", nil, "", 2)
	fake := newFakeAgent(m, conv)

	opened, cancel := context.WithCancel(context.Background())
	opened = contract.WithTraceID(opened, "trace-for-the-opening-ask")
	m.mu.Lock()
	s, err := m.startLocked(opened, chatID, dir)
	m.mu.Unlock()
	if err != nil {
		t.Fatalf("startLocked: %v", err)
	}
	cancel()

	if err := s.ctx.Err(); err != nil {
		t.Fatalf("the session's own context died with the call that opened it (%v)", err)
	}
	if got := contract.TraceIDFrom(s.ctx); got != "trace-for-the-opening-ask" {
		t.Fatalf("the detached context lost what the opener was carrying: want %q, got %q", "trace-for-the-opening-ask", got)
	}
	if err := fake.raiseCtx.Err(); err != nil {
		t.Fatalf("the agent was raised on the opener's dead context (%v)", err)
	}
}
