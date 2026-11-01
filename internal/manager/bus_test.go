package manager

import (
	"sync"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// TestHubDeliversToEverySubscriber is the baseline a bus exists for: two readers of
// the same run output both get it.
func TestHubDeliversToEverySubscriber(t *testing.T) {
	h := NewHub[int]()
	a := make(chan int, 4)
	b := make(chan int, 4)
	h.Subscribe(a)
	h.Subscribe(b)
	h.Publish(7)
	if got := <-a; got != 7 {
		t.Fatalf("subscriber a received %d", got)
	}
	if got := <-b; got != 7 {
		t.Fatalf("subscriber b received %d", got)
	}
}

// TestHubDoesNotStallWhenASubscriberIsFull is the non-blocking rule made testable: a
// reader that has stopped draining loses the event, keeps the events it could take,
// and does not cost the other reader anything. If Publish blocks here the test times
// out rather than failing with a message, which is the honest shape of this property.
func TestHubDoesNotStallWhenASubscriberIsFull(t *testing.T) {
	h := NewHub[int]()
	full := make(chan int, 2)
	healthy := make(chan int, 8)
	h.Subscribe(full)
	h.Subscribe(healthy)

	full <- 1
	full <- 2 // the buffer is now full and nobody is reading it

	for i := 1; i <= 5; i++ {
		h.Publish(i)
	}

	if got := len(healthy); got != 5 {
		t.Fatalf("the healthy subscriber received %d of 5 events: %v", got, drain(healthy))
	}
	if got := len(full); got != cap(full) {
		t.Fatalf("the full subscriber holds %d of its capacity %d", got, cap(full))
	}
}

// TestHubStopsDeliveringAfterUnsubscribe keeps a subscription from outliving its
// reader: a channel left registered keeps receiving run output nobody is draining,
// which is how a bus fills up and starts dropping events for everyone.
func TestHubStopsDeliveringAfterUnsubscribe(t *testing.T) {
	h := NewHub[int]()
	ch := make(chan int, 4)
	h.Subscribe(ch)
	h.Publish(1)
	if got := <-ch; got != 1 {
		t.Fatalf("the first event did not arrive: %d", got)
	}
	h.Unsubscribe(ch)
	h.Publish(2)
	if len(ch) != 0 {
		t.Fatalf("a subscriber that left the bus still received %v", drain(ch))
	}
	// Unsubscribing a channel that was never registered is not an error.
	h.Unsubscribe(make(chan int))
}

// TestHubRegistersAChannelOnce pins the map semantics someone would otherwise change
// to a slice: a channel subscribed twice receiving every event twice looks to its
// reader like a stream that arrived twice.
func TestHubRegistersAChannelOnce(t *testing.T) {
	h := NewHub[int]()
	ch := make(chan int, 8)
	h.Subscribe(ch)
	h.Subscribe(ch)
	h.Publish(3)
	if got := <-ch; got != 3 {
		t.Fatalf("the event arrived as %d", got)
	}
	if len(ch) != 0 {
		t.Fatalf("the same event arrived twice: %v", drain(ch))
	}
}

// TestHubWithNoSubscribersLosesNothingStructurally keeps publishing a no-op rather
// than an error: run output published while nobody is listening is a run whose output
// nobody saw, not a failure of the bus.
func TestHubWithNoSubscribersLosesNothingStructurally(t *testing.T) {
	h := NewHub[int]()
	h.Publish(1)
	h.Publish(2)
	ch := make(chan int, 4)
	h.Subscribe(ch)
	h.Publish(3)
	if got := <-ch; got != 3 {
		t.Fatalf("a subscriber that joined later received %d, want only later events", got)
	}
}

// TestOutputBusCarriesRunOutputUnchanged is what the interface promises: an event
// published by the centre arrives at an interface with its identity, conversation,
// text and correlation intact.
func TestOutputBusCarriesRunOutputUnchanged(t *testing.T) {
	bus := NewBus()
	ch := make(chan contract.Event, 4)
	bus.Subscribe(ch)
	defer bus.Unsubscribe(ch)

	want := contract.Event{
		Kind:         contract.RunBlock,
		Conversation: contract.ConversationIDFromInt64(123456789),
		Run:          contract.RunRef("4"),
		Text:         "thinking out loud",
		Block:        &contract.Block{Kind: contract.BlockThinking, Text: "thinking out loud"},
		Trace:        contract.TraceID("99"),
	}
	bus.Publish(want)

	got := <-ch
	if got.Kind != want.Kind || got.Conversation != want.Conversation || got.Run != want.Run ||
		got.Text != want.Text || got.Trace != want.Trace {
		t.Fatalf("the bus changed the event on its way out: %+v", got)
	}
	if got.Block == nil || got.Block.Kind != contract.BlockThinking || got.Block.Text != want.Block.Text {
		t.Fatalf("the interim block did not survive the bus: %+v", got.Block)
	}
}

// TestHubSurvivesConcurrentPublishingAndSubscribing is the shape the tree actually
// uses: a run publishes from one goroutine while another subscribes or leaves.
func TestHubSurvivesConcurrentPublishingAndSubscribing(t *testing.T) {
	h := NewHub[int]()
	var wg sync.WaitGroup

	readers := make([]chan int, 8)
	for i := range readers {
		readers[i] = make(chan int, 64)
	}

	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for n := 0; n < 50; n++ {
				h.Publish(n)
			}
		}(i)
	}
	for i, ch := range readers {
		wg.Add(1)
		go func(i int, ch chan int) {
			defer wg.Done()
			h.Subscribe(ch)
			for n := 0; n < 200; n++ {
				select {
				case v := <-ch:
					if v < 0 || v > 49 {
						t.Errorf("reader %d received %d, which nothing published", i, v)
						return
					}
				default:
					return
				}
			}
			h.Unsubscribe(ch)
		}(i, ch)
	}

	// A subscriber that has left the bus must not be delivered what is published after
	// it left, even while other publishers and readers are still moving.
	joiner := make(chan int, 8)
	h.Subscribe(joiner)
	h.Unsubscribe(joiner)
	for n := 0; n < 20; n++ {
		h.Publish(n % 50)
	}
	for len(joiner) > 0 {
		t.Errorf("a subscriber was delivered an event after it left the bus: %d", <-joiner)
	}

	wg.Wait()
}

func drain(ch chan int) []int {
	var out []int
	for {
		select {
		case v := <-ch:
			out = append(out, v)
		default:
			return out
		}
	}
}
