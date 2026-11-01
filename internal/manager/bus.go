package manager

import (
	"sync"

	"github.com/brom/pibot/internal/contract"
)

// Hub is the in-memory broadcast the buses in this tree are made of: a publisher
// hands one event to every subscriber, and a subscriber that cannot keep up loses
// that event instead of holding the publisher.
//
// The non-blocking rule is the whole design. A publisher here is whatever is reading
// an agent's output or finishing a run, and the cost of blocking it is not a delayed
// event — it is a run that stops producing output while nobody reads, which is the
// same symptom as a wedged agent. Dropping is the cheaper failure, and it is
// deliberate: it is why a subscriber's buffer size matters and why a subscriber that
// is not draining is a bug in the subscriber rather than a bug here.
//
// It is safe for concurrent use: publishing and (un)subscribing happen from different
// goroutines in every run today.
type Hub[T any] struct {
	mu          sync.Mutex
	subscribers map[chan T]struct{}

	// dropped counts the events this broadcast threw away because a subscriber's
	// buffer was full. It exists because the dropping is silent by design: without a
	// count, a reader quietly starving is indistinguishable from a reader keeping up.
	// The total survives every subscriber that leaves.
	dropped      map[chan T]int
	droppedTotal int
}

// NewHub returns an empty broadcast with no subscribers.
func NewHub[T any]() *Hub[T] {
	return &Hub[T]{subscribers: map[chan T]struct{}{}, dropped: map[chan T]int{}}
}

// Publish hands e to every subscriber that is on the bus while the event is handed out,
// without waiting for any of them.
//
// The lock is held for the whole delivery rather than only for the list-building. A snapshot
// taken under the lock and delivered after releasing it leaves a window where a subscriber
// that already left is handed the event anyway. For a reader that is a wrong answer: "I left,
// why is this still arriving?" For the daemon it is worse than wrong in one ordinary case: a
// run that finished unsubscribes and then closes its own channel, and a send on a closed
// channel is a Go runtime panic — the process dies over one event nobody is reading. Holding
// the lock across the send costs nothing here because every send is non-blocking: the bus
// still never waits for a reader, which is the rule this type exists to keep.
func (h *Hub[T]) Publish(e T) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subscribers {
		select {
		case ch <- e:
		default:
			// A subscriber that is full loses this event. The publisher keeps going,
			// including to the subscribers after this one in the list: one stalled
			// reader must not cost every other reader their event.
			h.dropped[ch]++
			h.droppedTotal++
		}
	}
}

// Subscribe registers ch to receive later events. Registering the same channel twice
// is one registration: a channel that received every event twice would look like a
// duplicated stream to whoever is reading it.
func (h *Hub[T]) Subscribe(ch chan T) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.subscribers[ch] = struct{}{}
}

// Unsubscribe removes ch. A channel that was never registered is not an error; a
// subscriber that unsubscribes twice is a caller being careful, not a caller being
// wrong.
func (h *Hub[T]) Unsubscribe(ch chan T) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.subscribers, ch)
	// What the reader missed while it was here is already inside Dropped. Its own entry
	// is dropped with it, so a long-running daemon does not accumulate a count per
	// session that ended.
	delete(h.dropped, ch)
}

// Dropped reports how many events this broadcast threw away since it was created, for
// every subscriber, including subscribers that have since left. A publish that found no
// subscriber on the bus is not a loss: nothing was thrown away from anyone.
func (h *Hub[T]) Dropped() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.droppedTotal
}

// DroppedFrom reports how many events a subscriber that is on the bus right now has
// missed. A channel that already left is answered with 0 and its misses stay in
// Dropped: a per-subscriber history is kept only while that subscriber is here.
func (h *Hub[T]) DroppedFrom(ch chan T) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.dropped[ch]
}

// OutputHub is the bus universal run output is published on: the centre publishes, an
// interface subscribes.
type OutputHub interface {
	Publish(e contract.Event)
	Subscribe(ch chan contract.Event)
	Unsubscribe(ch chan contract.Event)
}

// NewBus returns an empty in-memory output bus.
func NewBus() OutputHub {
	return NewHub[contract.Event]()
}
