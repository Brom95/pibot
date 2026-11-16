package manager

// Row 3.1 of restart-ends-the-host-and-stop-ends-the-bridge. The measured act is the file the machine wrote at
// 2026-11-16 16:29:31: /home/brom/.cache/pibot/self-restart/74f158241a1ea1ac.wake.json carried
// "spentMs":1794835771346, 24 s after the ask was accepted, in the same second in which the process that had
// just been woken died (`emit run_end chat=123456789 draft="3" text=""`). A wake-up marked spent by the act of
// handing it over is a wake-up owed to nobody: the conversation was left with a line saying it had been woken
// and no run that did anything. This test states the state the code was measured in, and it is the state the
// row exists to leave behind.

import (
	"encoding/json"
	"os"
	"testing"
	"time"
)

// TestAClaimedWakeUpIsNotYetSpent reads the record beside the marker at the moment the drive has taken the debt
// and before anything has been delivered. The record has the ask and the moment it was asked, and it does not
// say spent: what spends it is an ending that reached the conversation with something delivered.
func TestAClaimedWakeUpIsNotYetSpent(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	dir := "/media/brom/storage/Projects/personal/pibot"
	asked := time.Now().Add(-24 * time.Second)

	m := NewManager("", nil, "", 2)
	writeSelfRestartMarker(t, dir, asked, 10*time.Minute, "читатель выбрал «перезапусти host сейчас»")
	m.noteSelfWake(convOf(21), owedSelfWake{Ask: "читатель выбрал «перезапусти host сейчас»", At: asked, Dir: dir})

	if _, held := m.takeSelfWake(convOf(21)); !held {
		t.Fatal("the conversation ended by an accepted ask and owes nothing to its next process")
	}

	rec := readSelfWakeRecordForTest(t, dir)
	if rec.SpentMs != 0 {
		t.Fatalf("the wake-up was marked spent at the moment it was claimed (%d ms, %v after the ask), which is how the machine answered the death of the woken process with nothing owed to it",
			rec.SpentMs, time.Duration(rec.SpentMs-rec.AtMs)*time.Millisecond)
	}
	if rec.AtMs != asked.UnixMilli() {
		t.Fatalf("the record carries atMs %d, want the ask of %d: the marker keeps the ask whatever the claim does to the record", rec.AtMs, asked.UnixMilli())
	}
}

// readSelfWakeRecordForTest keeps this file's own reading beside itself: the record is the file the bridge
// reads beside the marker, and the reading is what the row's argument is about.
// TestAWokenRunThatReachedNothingOwesItsWakeUpAgain states the other half of row 3.1. The process the drive
// raised on 2026-11-16 died in the second it began, and its ending carried no words (`emit run_end
// chat=123456789 draft="3" text=""`); the conversation was left with a spent record and an agent that had done
// nothing. A claim that reached nothing leaves the debt owed, with the ask still in the record beside the
// marker, and the bound of maxSelfWakeClaims is what stops that from turning one accepted tap into a loop.
func TestAWokenRunThatReachedNothingOwesItsWakeUpAgain(t *testing.T) {
	logs := captureLog(t)
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	dir := "/media/brom/storage/Projects/personal/pibot"
	asked := time.Now().Add(-time.Minute)
	ask := "читатель выбрал «перезапусти host сейчас»"

	m := NewManager("", nil, "", 2)
	writeSelfRestartMarker(t, dir, asked, 10*time.Minute, ask)
	m.noteSelfWake(convOf(21), owedSelfWake{Ask: ask, At: asked, Dir: dir})

	if _, held := m.takeSelfWake(convOf(21)); !held {
		t.Fatal("the wake-up of an accepted ask was not owed to the drive")
	}
	m.settleSelfWake(convOf(21), false)

	if !m.selfWakeOwedFor(convOf(21)) {
		t.Fatalf("a wake-up whose run carried nothing left the conversation owing nothing: %q", logs.String())
	}
	if rec := readSelfWakeRecordForTest(t, dir); rec.SpentMs != 0 || rec.AtMs != asked.UnixMilli() || rec.Attempt != 1 {
		t.Fatalf("the record beside the marker stopped carrying the ask after a wake-up that reached nothing: %+v", rec)
	}

	// The bound: the same ask may be handed twice, and the second failure is the end of it. The reader is told
	// that in the journal rather than left waiting for a third wake-up that will not come.
	if _, held := m.takeSelfWake(convOf(21)); !held {
		t.Fatal("the re-owed wake-up was not offered again inside the ask's window")
	}
	m.settleSelfWake(convOf(21), false)
	if m.selfWakeOwedFor(convOf(21)) {
		t.Fatalf("a third offer of one accepted ask is still owed: the bound of %d claims is what the row names", maxSelfWakeClaims)
	}
	if countLines(logs, "is given up on: 2 wake-up(s) of the ask") != 1 {
		t.Fatalf("the ask given up on was not said in the journal: %q", logs.String())
	}
}

func readSelfWakeRecordForTest(t *testing.T, dir string) selfWakeRecord {
	t.Helper()
	raw, err := os.ReadFile(selfRestartWakeFile(dir))
	if err != nil {
		t.Fatalf("read the wake record beside the marker: %v", err)
	}
	var rec selfWakeRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatalf("the wake record is not readable: %v (%q)", err, raw)
	}
	return rec
}
