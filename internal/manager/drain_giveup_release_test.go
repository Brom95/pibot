package manager

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

// A drain that gives up on a run has said so, out loud, in the chat that was waiting: the answer is cut
// short, send your message again to continue. That sentence is a promise about the future - nothing is
// coming for this run - and the run record is the one thing in the centre that still contradicts it. A
// record left open is not a memory of what happened; it is a wait the next process inherits, because
// `Load()` restores it and the next drain stands still for it.
//
// Measured on 2026-11-07 at `19:57:13`: a restart waiting "up to 2m0s for 1 run(s) in flight" on a record
// whose `started_at` was `18:44:28` - over an hour older than the run that restart was cutting - and
// giving up on it at `19:58:28` having released nothing. The next restart pays that again (row 12.13).

// TestAConversationTheDrainGaveUpOnStopsBeingAWaitForTheNextProcess is the release the give-up owes. The
// chat is told, the run never answered the cut, and the record must not survive to make a later drain
// stand still for a run that has no future. The reason the chat was told is kept as the note on the way
// out, because the next process reads that note rather than guessing.
func TestAConversationTheDrainGaveUpOnStopsBeingAWaitForTheNextProcess(t *testing.T) {
	window := DrainWindow{Total: 2 * time.Second, Grace: 40 * time.Millisecond, Cut: 120 * time.Millisecond, Delivery: 80 * time.Millisecond}
	f := newDrainFixture(t, window)
	f.openARun(drainTestChat)
	f.driver.after = window.Cut // a run that ignores the cut, which is the case the give-up exists for

	f.drain.Begin()
	if err := f.drain.Finish(context.Background()); err != nil {
		t.Fatalf("Finish returned %v", err)
	}

	if len(f.chat.abandonments()) == 0 {
		t.Fatalf("the fixture was never given up on, so this test proved nothing about the release")
	}
	if f.runs.HasOpenRun(drainTestChat) {
		t.Fatalf("the drain told the chat it had given up and left the record open, so the wait is inherited by "+
			"the next restart rather than ending here: %+v", f.runs.OpenRuns())
	}
	if reason := f.runs.StopReason(drainTestChat); reason == "" {
		t.Fatal("the record was released without keeping the reason the chat was given up on, which is the note " +
			"the next process reads instead of guessing")
	}
}

// TestAGiveUpReleasesTheRecordInTheFileTheNextProcessReads is row 12.13 end to end, because a release kept
// only in the memory of the process that decided it dies with it. The drain is built over the durable store
// the bridge wires, a chat is given up on, and a second store reading the same file is the next process:
// what it finds is what the next drain will stand still for.
func TestAGiveUpReleasesTheRecordInTheFileTheNextProcessReads(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pibot-runs.json")
	store := NewRunLedgerStore(path)
	store.OpenRun(drainTestChat, drainTestSession)

	window := DrainWindow{Total: 2 * time.Second, Grace: 30 * time.Millisecond, Cut: 90 * time.Millisecond, Delivery: 60 * time.Millisecond}
	windows := &DeliveryWindows{}
	windows.Set(drainTestChat, true)
	d := NewDrain(store, windows, &fakeDrainChat{order: &eventLog{}}, window, &cutRunDriver{after: window.Cut}, nil)
	d.Begin()
	if err := d.Finish(context.Background()); err != nil {
		t.Fatalf("Finish returned %v", err)
	}

	// What the reader was told is the reason kept on the way out, so the next process reads a note about
	// the promise that chat has already been given rather than guessing one.
	if reason := store.StopReason(drainTestChat); reason == "" {
		t.Fatal("the give-up released the record without keeping the reason it released it for")
	}

	next := NewRunLedgerStore(path)
	next.Load()
	if next.HasOpenRun(drainTestChat) {
		t.Fatalf("the give-up never reached the file, so the next process inherits the wait: %+v", next.OpenRuns())
	}
}

// TestAGiveUpDoesNotIssueTheRestartHeldBehindTheRunItGaveUpOn holds the difference between a release and a
// settle. A run that reported its end hands over what was held behind it; a run the drain walked away from
// never reported anything, and issuing a restart from the give-up would start a daemon over an answer that
// may still be arriving in another chat. The request stays held, and it is the process that starts next
// which decides what it means.
func TestAGiveUpDoesNotIssueTheRestartHeldBehindTheRunItGaveUpOn(t *testing.T) {
	window := DrainWindow{Total: 2 * time.Second, Grace: 30 * time.Millisecond, Cut: 90 * time.Millisecond, Delivery: 60 * time.Millisecond}
	f := newDrainFixture(t, window)
	f.openARun(drainTestChat)
	f.driver.after = window.Cut

	outcome, err := f.drain.RequestRestart(context.Background(), drainTestChat, contract.StopCause("the reader asked for it"))
	if err != nil || outcome != RestartHeld {
		t.Fatalf("a restart over a run in flight was not held: outcome=%v err=%v", outcome, err)
	}

	f.drain.Begin()
	if err := f.drain.Finish(context.Background()); err != nil {
		t.Fatalf("Finish returned %v", err)
	}

	if calls := f.door.calls(); calls != 0 {
		t.Fatalf("a give-up issued the restart held behind the run it walked away from %d time(s); a run that "+
			"never reported its end has no settle point to hand it over at", calls)
	}
	if _, _, held := f.drain.HeldRestart(); !held {
		t.Fatal("the give-up consumed a request its run never settled: the reader asked for a restart and nobody " +
			"decided what became of it")
	}
}
