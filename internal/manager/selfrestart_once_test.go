package manager

// Row 5.8 of work-resumes-on-the-readers-word: one accepted ask ends one host, and the fact has to outlive the
// process that learned it.
//
// Measured live 2026-11-17, in the extension's and the bridge's own lines: the ask armed at 13:25:27 ended the host
// of this conversation at 13:26:05 ("self-restart act chat=123456789: the accepted ask of 2026-11-17T13:25:27+03:00
// still stands when its run ended and this conversation's host is still answering…"), a fresh host pid 2293857 was
// raised at 13:26:06 and its wake-up was driven at 13:26:09 - and then the very same ask ended that fresh host too,
// at 13:29:35, with the same act line naming the same stamp, a second "self-restart exit chat=123456789: the accepted
// ask of 2026-11-17T13:25:27+03:00 is owed to the next process" at 13:29:36 and a second wake-up driven at 13:29:38.
// One tap ended two processes and woke the conversation twice, and it would have gone on until the marker's window
// closed at 13:35:27: each run the wake-up opened ended its own host at its settle, and each ending raised the next.
//
// The reason is shape, not a race. endHostForSelfRestartAsk keeps the memory of its act in the Session object
// (selfRestartActedAt), and the host the act raised answers as a new Session with that field empty. The marker is a
// file, the wake debt is a file, and the act's own fact was the one thing kept only in memory.

import (
	"context"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

// The act, then the fresh host the act raised, then the same ask again: the second answer must be "nothing to do",
// and the centre must have been asked to replace a process exactly once.
func TestOneAcceptedAskEndsOneHostAcrossTheRaisingOfAFreshHost(t *testing.T) {
	logs := captureLog(t)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	dir := t.TempDir()
	conv := contract.ConversationIDFromInt64(4341)
	writeSelfRestartMarker(t, dir, time.Now().Add(-time.Minute), 10*time.Minute, "one tap, and the fresh host must not be ended by it again")

	m, a, first := selfRestartTestSession(t, dir, conv)
	if !first.endHostForSelfRestartAsk(time.Now()) {
		t.Fatal("the first host was not ended by the standing ask: the fixture is wrong before the row is measured")
	}
	if a.revives != 1 {
		t.Fatalf("the centre was asked to replace the host %d times, want 1", a.revives)
	}

	// The fresh process the act raised: the same conversation, the same project directory, the same standing marker,
	// and an empty memory of what its predecessor already did.
	raised := &Session{Manager: m, ConvID: conv, Dir: dir, live: true, Status: "running", ctx: context.Background(),
		hostStartedAt: time.Now()}
	if raised.endHostForSelfRestartAsk(time.Now()) {
		t.Fatalf("the same accepted ask ended the fresh host too: %d revives, want 1. The journal was:\n%s", a.revives, logs.String())
	}
	if a.revives != 1 {
		t.Fatalf("the fresh host was asked to be replaced as well: %d revives, want 1", a.revives)
	}
	if got := countLines(logs, "self-restart act chat=4341"); got > 1 {
		t.Fatalf("one accepted ask spoke %d act lines, want at most one: %q", got, logs.String())
	}
}

// The other end of the same fact: an exit seen for a conversation whose wake-up was already spent on the run it
// opened owes nothing to the next process. The marker is still inside its window, so the age test alone says
// "owed" - which is how the conversation of 13:29:36 was told its wake-up was still standing.
func TestAWakeUpAlreadySpentIsNotOwedToTheNextHost(t *testing.T) {
	logs := captureLog(t)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	dir := t.TempDir()
	at := time.Now().Add(-4 * time.Minute)
	writeSelfRestartMarker(t, dir, at, 10*time.Minute, "one tap, already woken once")
	if !writeSelfWakeRecord(dir, selfWakeRecord{
		Ask:     "one tap, already woken once",
		AtMs:    at.UnixMilli(),
		SpentMs: time.Now().Add(-2 * time.Minute).UnixMilli(),
	}) {
		t.Fatal("the fixture could not write the wake record beside the marker")
	}

	m := NewManager("", nil, "", 2)
	s := &Session{ConvID: convOf(4342), Dir: dir, Status: "idle", Manager: m, ctx: context.Background(), draftID: "1",
		hostStartedAt: time.Now().Add(-30 * time.Minute)}

	m.noteSelfRestartExit(s)

	if m.selfWakeOwedFor(convOf(4342)) {
		t.Fatal("a wake-up already spent on a run that reached the conversation was owed again: one ask woke it twice")
	}
	if got := countLines(logs, "self-restart exit chat=4342"); got != 0 {
		t.Fatalf("an ask whose wake-up was spent spoke %d exit lines, want none: %q", got, logs.String())
	}
}
