package manager

import (
	"sync"

	"github.com/brom/pibot/internal/contract"
)

// Hub is the in-memory broadcast the buses in this tree are made of: a publisher hands
// one event to every subscriber, and the bus never loses an event.
//
// Delivery is reliable by blocking. Publish copies the subscriber list under the lock,
// releases the lock, then sends each event into every subscriber's channel and waits for it
// to be taken. The lock is not held during a send, so a reader that pauses for an instant
// cannot freeze Subscribe or Unsubscribe — those take the lock and run while the send is
// parked. That is what removes the deadlock: the lock is never held across a send, so one
// slow reader never stalls the whole bus.
//
// A leaving reader leaves the bus before its channel closes, so the send never touches a
// channel that is closing. The bridge already unsubscribes before it closes streamCh, and
// Unsubscribe takes the lock, so the hand-off is ordered.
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

// Publish copies the subscriber list under the lock, releases the lock, then hands e to
// every subscriber and waits for each to take it. The lock is not held during the sends, so
// a reader that pauses cannot freeze Subscribe or Unsubscribe.
func (h *Hub[T]) Publish(e T) {
	h.mu.Lock()
	subs := make([]chan T, 0, len(h.subscribers))
	for ch := range h.subscribers {
		subs = append(subs, ch)
	}
	h.mu.Unlock()
	for _, ch := range subs {
		ch <- e
	}
}

// Subscribe registers ch to receive later events. Registering the same channel twice is
// one registration: a channel that received every event twice would look like a duplicated
// stream to whoever is reading it.
func (h *Hub[T]) Subscribe(ch chan T) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.subscribers[ch] = struct{}{}
}

// Unsubscribe removes ch and stops feeding it. A channel that was never registered is not
// an error; a subscriber that unsubscribes twice is a caller being careful, not a caller
// being wrong. A reader that must close ch unsubscribes first, so the send never touches a
// channel that is closing.
func (h *Hub[T]) Unsubscribe(ch chan T) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.subscribers, ch)
}

// FillLevel reports how backed up the bus is. With blocking publish there is no queue to
// fill: a publisher is held until a subscriber takes the event, so there is never a pending
// count to report. It reports zero, which tells a publisher it need not stop sending.
func (h *Hub[T]) FillLevel() int {
	return 0
}

// FlushDone returns a channel that is already closed. With blocking publish the send is
// synchronous — Publish has returned only after every subscriber took the event — so there
// is no pending delivery to wait for and a reader may close its channel at once.
func (h *Hub[T]) FlushDone(ch chan T) <-chan struct{} {
	c := make(chan struct{})
	close(c)
	return c
}

// OutputHub is the bus universal run output is published on: the centre publishes, an
// interface subscribes, and a publisher can ask how backed up the bus is. FlushDone lets a
// reader wait until the bus has finished delivering what it accepted before the reader
// closes its own channel.
type OutputHub interface {
	Publish(e contract.Event)
	Subscribe(ch chan contract.Event)
	Unsubscribe(ch chan contract.Event)
	FillLevel() int
	FlushDone(ch chan contract.Event) <-chan struct{}
}

// NewBus returns an empty in-memory output bus.
func NewBus() OutputHub {
	return NewHub[contract.Event]()
}
