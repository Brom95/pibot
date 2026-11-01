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
}

// NewHub returns an empty broadcast with no subscribers.
func NewHub[T any]() *Hub[T] {
	return &Hub[T]{subscribers: map[chan T]struct{}{}}
}

// Publish hands e to every current subscriber without waiting for any of them.
func (h *Hub[T]) Publish(e T) {
	h.mu.Lock()
	subs := make([]chan T, 0, len(h.subscribers))
	for ch := range h.subscribers {
		subs = append(subs, ch)
	}
	h.mu.Unlock()
	for _, ch := range subs {
		select {
		case ch <- e:
		default:
			// A subscriber that is full loses this event. The publisher keeps going,
			// including to the subscribers after this one in the list: one stalled
			// reader must not cost every other reader their event.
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
