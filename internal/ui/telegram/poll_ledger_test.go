package telegram

import "testing"

// TestThePollLedgerStopsAtWorkThatHasNotFinished is the prefix rule two working sides need: an id that
// finished may not pull the acknowledged point past an id whose work is still standing, because the offset is
// what a restarted daemon reads from, and an acknowledged update is never read again.
func TestThePollLedgerStopsAtWorkThatHasNotFinished(t *testing.T) {
	saved := int64(0)
	l := newPollLedger(40, func(offset int64) { saved = offset })
	l.fetched(41)
	l.fetched(42)
	l.worked(42)
	if got := l.acknowledged(); got != 40 || saved != 0 {
		t.Fatalf("the acknowledged point moved to %d (written: %d) while update 41 was still being worked: a restart would read 42 again at most, and the prompt that was never worked would be lost", got, saved)
	}
	l.worked(41)
	if got := l.acknowledged(); got != 42 || saved != 42 {
		t.Fatalf("the acknowledged point is %d (written: %d) after every fetched update had been worked out: it should sit after the last one, or the next start reads work it already did", got, saved)
	}
}

// TestThePollLedgerDoesNotWaitForUpdatesTelegramNeverSent keeps the other half honest: ids below the first
// one Telegram delivered are not work this daemon is standing on, and a ledger that waits for them never
// moves the offset at all.
func TestThePollLedgerDoesNotWaitForUpdatesTelegramNeverSent(t *testing.T) {
	saved := int64(0)
	l := newPollLedger(0, func(offset int64) { saved = offset })
	l.fetched(41)
	l.worked(41)
	if got := l.acknowledged(); got != 41 || saved != 41 {
		t.Fatalf("the acknowledged point is %d (written: %d) after the only fetched update had been worked out: a restart would read that update a second time and answer it twice", got, saved)
	}
}
