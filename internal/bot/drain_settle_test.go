package bot

import (
	"context"
	"github.com/brom/pibot/internal/contract"
	tui "github.com/brom/pibot/internal/ui/telegram"
	"strings"
	"testing"
	"time"
)

// A run that reports its end is not finished yet: the bridge still has to deliver the answer
// it was writing and close the run's record in the ledger. A drain that counts the run as over
// the moment it stops being in flight lets the process exit while that bookkeeping is
// mid-flight, and a record left open is exactly what makes the next process tell the chat about
// a restart its run did report.
//
// Red first: against a bridge that finishes the drain on the in-flight count alone, Run returns
// while the record is still open.
func TestDrainWaitsUntilTheRunThatReportedItsEndIsRecorded(t *testing.T) {
	ft := &fakeTransport{}
	b, _ := newDrainBot(t, ft)
	b.runs = newRunLedger(t.TempDir() + "/pibot-runs.json")
	b.runs.OpenRun(chatRef(42), "session-7")
	b.bufferMu.Lock()
	b.bufferStates[42] = &tui.BufferWindow{WindowStart: time.Now()}
	b.bufferMu.Unlock()
	b.deliveryWindows.Set(contract.ConversationIDFromInt64(42), true)

	// What the bridge does when a run reports its end, in the order it does it: the run stops
	// being in flight, the answer is delivered, and only then the run's record closes.
	go func() {
		time.Sleep(80 * time.Millisecond)
		b.beginRunSettlement(42)
		time.Sleep(320 * time.Millisecond)
		b.runs.RecordDelivery(chatRef(42), contract.DeliveryRef("14086"))
		b.runs.CloseRun(chatRef(42))
		b.endRunSettlement(42)
	}()

	b.drainTimeout = 3 * time.Second
	b.BeginDrain()
	start := time.Now()
	if err := b.Run(context.Background()); err != nil {
		t.Fatalf("Run during drain returned %v, want nil", err)
	}
	elapsed := time.Since(start)
	time.Sleep(400 * time.Millisecond) // let the finalisation finish so the verdict is about the exit, not a race

	if b.runs.HasOpenRun(chatRef(42)) {
		t.Errorf("the run's ledger record was still open when the drain finished: the next process " +
			"will resume a chat whose run already ended")
	}
	if elapsed < 320*time.Millisecond {
		t.Errorf("the drain finished after %v while the run was still being finalised: waiting for the "+
			"in-flight count alone is not waiting for the run", elapsed)
	}
	for _, c := range ft.plainSends {
		if strings.Contains(c.text, "drain wait") || strings.Contains(c.text, "daemon restart") {
			t.Fatalf("a run that reported its end was announced as cut: %q", c.text)
		}
	}
}

// The live restart of 09:10 on 2026-11-01 is what this stands for. The grace and the request to
// the manager worked, the run's answer arrived, and the chat still heard "The bridge restarted
// while your run was in progress" because the process was gone before the run's record closed.
// The harness here plays the whole order a reported end takes, so the drain has to outlast it.
func TestDrainStaysUntilTheRunItAskedTheManagerToEndIsRecorded(t *testing.T) {
	ft := &fakeTransport{}
	b, _ := newDrainBot(t, ft)
	b.runs = newRunLedger(t.TempDir() + "/pibot-runs.json")
	b.runs.OpenRun(chatRef(42), "session-7")
	h := &endingHarness{b: b, after: 50 * time.Millisecond, settle: 250 * time.Millisecond}
	wireAllPorts(b, h)
	b.bufferMu.Lock()
	b.bufferStates[42] = &tui.BufferWindow{WindowStart: time.Now()}
	b.bufferMu.Unlock()
	b.deliveryWindows.Set(contract.ConversationIDFromInt64(42), true)
	b.drainTimeout = 6 * time.Second
	b.BeginDrain()

	start := time.Now()
	if err := b.Run(context.Background()); err != nil {
		t.Fatalf("Run during drain returned %v, want nil", err)
	}
	elapsed := time.Since(start)

	if got := h.abortedChats(); len(got) == 0 {
		t.Fatal("the manager was never asked to end the run")
	}
	if b.runs.HasOpenRun(chatRef(42)) {
		t.Errorf("the drain let the process exit after %v with the run it asked about still open in "+
			"the ledger, which is what makes the next process resume a chat whose run already ended", elapsed)
	}
	if n := len(b.runs.OpenRuns()); n != 0 {
		t.Errorf("the ledger still holds %d open run(s) after the drain settled it", n)
	}
	for _, c := range ft.plainSends {
		if strings.Contains(c.text, "drain wait") {
			t.Fatalf("the drain announced a timeout for an answer it delivered: %q", c.text)
		}
	}
}
