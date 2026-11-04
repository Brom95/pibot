package manager

import (
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// TestAWindowStillHeldAfterTheRunReportedItsEnd is the row 5.4 half of the delivery window: the stretch
// between "the run said it is done" and "the answer is on screen" is not the run being in flight, but
// it is still a conversation a drain may not walk away from and a chat the resume director must not
// drive a second agent into. Today only the bridge knows the difference, in a field of its own buffer
// record; this test asks the centre to hold both halves of the stretch as its own fact.
func TestAWindowStillHeldAfterTheRunReportedItsEnd(t *testing.T) {
	w := &DeliveryWindows{}
	conv := contract.ConversationID("42")

	w.Set(conv, true)
	if !w.Running(conv) || !w.InProgress(conv) {
		t.Fatalf("a chat with a run in flight is not reported as one: Running=%v InProgress=%v", w.Running(conv), w.InProgress(conv))
	}

	// The run reported its end; the answer is still being written and the run record is still open.
	w.Set(conv, false)
	w.Settle(conv, true)
	if w.Running(conv) {
		t.Fatalf("a chat whose run ended is still reported as a run in flight, so the bridge would keep flushing buffer messages for it")
	}
	if !w.InProgress(conv) {
		t.Fatalf("a chat whose answer is still in the water was reported as idle: the resume director would drive a second agent into it")
	}
	if got := w.InProgressCount(); got != 1 {
		t.Fatalf("a drain counting the conversations it may not walk away from sees %d, want this settling chat counted", got)
	}

	// The answer is delivered and the record is closed: the window is gone, and with it the wait.
	w.Settle(conv, false)
	if w.InProgress(conv) || w.Running(conv) {
		t.Fatalf("a delivered answer still holds the window open: InProgress=%v Running=%v", w.InProgress(conv), w.Running(conv))
	}
	if got := w.InProgressCount(); got != 0 {
		t.Fatalf("after the answer was delivered a drain still counts %d conversations, want none", got)
	}
}

// TestBothHalvesOfTheStretchCountOnce names the leak the shape must not introduce: a chat that is both
// running and settling is one conversation, not two waits on a drain.
func TestBothHalvesOfTheStretchCountOnce(t *testing.T) {
	w := &DeliveryWindows{}
	conv := contract.ConversationID("7")
	w.Set(conv, true)
	w.Settle(conv, true)
	if got := w.InProgressCount(); got != 1 {
		t.Fatalf("InProgressCount reports %d for one conversation holding both halves of the stretch, want 1", got)
	}
}
