package manager

import (
	"strconv"
	"sync"

	"github.com/brom/pibot/internal/contract"
)

// RunRefs issues the identity a run is known by while it is in flight.
//
// This belongs to the centre (task 5.1) because the identity is not a transport
// detail and not an engine detail: it is what the reader's screen, the log line and
// the agent's events all use to mean the same run. A run whose id can be produced in
// two places is a run that can be described by two ids at once, and matching a
// stream update to the message it belongs to is exactly the job that breaks quietly
// when that happens.
//
// Today one transitional harness issues these ids. The bridge keeps its own counter
// for a different namespace — the Telegram draft message id the interface edits —
// and those two counters are not the same concept wearing one name: one identifies a
// run, the other identifies a message the chat platform will rewrite. The number is
// the shape both need; the meaning is not shared, and nothing here compares them.
//
// Ids are non-zero integers, allocated once per issued reference, monotonically
// increasing, and never reused. They are safe for concurrent use.
type RunRefs struct {
	mu   sync.Mutex
	next uint64
}

// NewRunRefs starts an issuer. The first reference it issues is 1: a zero identity
// would read as "no run", and an empty run identity in an event is how a stream
// update ends up with nothing to belong to.
func NewRunRefs() *RunRefs {
	return &RunRefs{}
}

// Next issues the next run reference.
func (r *RunRefs) Next() contract.RunRef {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	return contract.RunRef(strconv.FormatUint(r.next, 10))
}
