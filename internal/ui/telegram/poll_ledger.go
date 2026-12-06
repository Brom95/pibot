package telegram

import "sync"

// pollLedger is what one poll offset needs once more than one side works. The offset tells Telegram which
// updates this daemon has done the work behind, so it may only ever name work that actually finished: an
// answer that finished early may not pull the acknowledged point past a prompt that is still being worked, or
// a restart reads nothing and that prompt is gone. One working side got that rule for free - it worked updates
// in arrival order and wrote the offset after each one. Two working sides finish in different orders, so the
// prefix of finished work has to be tracked on purpose.
//
// The ledger only tracks ids it was told were fetched. Ids Telegram never delivered are not work this daemon
// is waiting for, and the acknowledged point moves past them.
type pollLedger struct {
	mu         sync.Mutex
	acked      int64
	minFetched int64
	maxFetched int64
	pending    map[int64]struct{}
	save       func(int64)
}

// newPollLedger starts from the offset this bridge has already acknowledged and writes through save whenever
// the acknowledged point can be moved.
func newPollLedger(start int64, save func(int64)) *pollLedger {
	return &pollLedger{acked: start, pending: map[int64]struct{}{}, save: save}
}

// fetched records that this id came out of Telegram and that its work has not been done yet.
func (l *pollLedger) fetched(id int64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if id > l.maxFetched {
		l.maxFetched = id
	}
	if l.minFetched == 0 || id < l.minFetched {
		l.minFetched = id
	}
	if id > l.acked {
		l.pending[id] = struct{}{}
	}
}

// worked says the work behind one fetched id is finished, and moves the acknowledged point along every id
// below it whose work finished too. It stops at the first id still being worked: that is the whole reason this
// ledger exists.
func (l *pollLedger) worked(id int64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.pending, id)
	if l.minFetched > 0 && l.acked < l.minFetched-1 {
		// Nothing Telegram delivered sits below the first id this ledger was told about, so there is no work
		// here to wait for.
		l.acked = l.minFetched - 1
	}
	moved := false
	for next := l.acked + 1; next <= l.maxFetched; next++ {
		if _, open := l.pending[next]; open {
			break
		}
		l.acked = next
		moved = true
	}
	if moved && l.save != nil {
		l.save(l.acked)
	}
}

// acknowledged is the offset this ledger has told Telegram it has done the work behind: the id the next poll
// asks Telegram to continue after.
func (l *pollLedger) acknowledged() int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.acked
}
