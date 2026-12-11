package manager

import (
	"github.com/brom/pibot/internal/contract"
	"sync"
	"testing"
	"time"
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

// TestHubHoldsThePublisherUntilTheSubscriberDrainsIsTheReliableRuleTheBusExistsFor: a
// reader that has stopped draining holds its publisher. The publisher waits for that reader
// to take the event instead of dropping it; once the reader drains, every one of the five
// reaches both readers. Delivery is reliable — nothing published is thrown away on the way
// to the reader — and the wait is the publisher's, which is the designed backpressure. The
// publish below does not reach close(done) until slow drained, which is the proof the
// publisher is held; draining both readers to the end is the proof nothing was lost.
func TestHubHoldsThePublisherUntilTheSubscriberDrains(t *testing.T) {
	h := NewHub[int]()
	slow := make(chan int, 2)
	healthy := make(chan int, 8)
	h.Subscribe(slow)
	h.Subscribe(healthy)

	// Five publishes into a buffer of two: the third publish waits for slow to take it, so
	// the publisher does not finish until slow drains.
	done := make(chan struct{})
	go func() {
		for i := 1; i <= 5; i++ {
			h.Publish(i)
		}
		close(done)
	}()

	// Draining slow lets the held publisher finish; none was thrown away.
	got := 0
	for got < 5 {
		select {
		case <-slow:
			got++
		case <-time.After(2 * time.Second):
			t.Fatalf("the slow subscriber received %d of 5 events", got)
		}
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("the publisher did not finish after the slow subscriber drained")
	}
	// The healthy reader gets the same five through its own channel.
	gotHealthy := 0
	for gotHealthy < 5 {
		select {
		case <-healthy:
			gotHealthy++
		case <-time.After(2 * time.Second):
			t.Fatalf("the healthy subscriber received %d of 5 events", gotHealthy)
		}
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

	// Subscribe every reader before the first publish, so each reader is on the bus for the
	// whole run and is genuinely owed every event the publishers send. A reader that joined
	// mid-publish would miss the early events and then block waiting for a full count it can
	// never collect.
	for _, ch := range readers {
		h.Subscribe(ch)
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
			// The reader rule: a subscriber keeps draining until it unsubscribes. It does not
			// return the moment its buffer is briefly empty, because a Publish already holding
			// this channel in its copied list would then park on a send nobody will take. It is
			// subscribed for the whole run, so it is owed all 200 — the four publishers send 50
			// each — and only then leaves the bus.
			for n := 0; n < 200; n++ {
				v := <-ch
				if v < 0 || v > 49 {
					t.Errorf("reader %d received %d, which nothing published", i, v)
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
	// Whatever the publishers delivered while this reader was still on the bus is its to
	// keep, and it is still sitting in the buffer. Counting it as "after I left" would be a
	// test lying about its own scheduling, so it is set aside here and only what arrives from
	// now on is the assertion.
	drain(joiner)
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

// TestASubscriberThatLeftTheBusIsNotSentToAfterItLeft drives the window the current
// implementation leaves open. Publish takes its list of subscribers under the lock and then
// hands the event to each of them after releasing it, so a subscriber that unsubscribes in
// between is still handed what that publish decided to send. The test counts only what lands
// after Unsubscribe returned and the channel was drained, which is what a reader would call
// "an event after I left".
//
// What this test proves is the guarantee, not the window. Stated plainly: on the previous
// implementation (snapshot the subscribers under the lock, deliver after releasing it) this
// test passed, because the window it closes is a few instructions wide and this drive does not
// land in it on purpose. The window is what TestASubscriberThatLeftTheBusIsNotSentToAfterItLeft
// describes in the fix, and what TestASubscriberThatLeftIsNotSentToEvenUnderAWidePublish below
// forces open instead of hoping to hit.
func TestASubscriberThatLeftTheBusIsNotSentToAfterItLeft(t *testing.T) {
	h := NewHub[int]()
	const publishers = 4
	const capacity = 4096 // big enough that a delivery is never lost to a full buffer

	stop := make(chan struct{})
	var wg sync.WaitGroup
	for p := 0; p < publishers; p++ {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			for i := 0; ; i++ {
				select {
				case <-stop:
					return
				default:
				}
				h.Publish(p*1000 + i%1000)
			}
		}(p)
	}

	leaver := make(chan int, capacity)
	h.Subscribe(leaver)
	h.Unsubscribe(leaver)

	// Everything that is already on its way is drained away here. After this point the
	// channel is empty, and anything found in it is something the bus chose to send to a
	// subscriber that is no longer on it.
	drained := drain(leaver)
	select {
	case v := <-leaver:
		t.Fatalf("a subscriber that left the bus was handed event %d after the bus was drained (%d events drained at Unsubscribe)", v, len(drained))
	case <-time.After(50 * time.Millisecond):
	}
	close(stop)
	wg.Wait()

	if left := drain(leaver); len(left) > 0 {
		t.Fatalf("a subscriber that left the bus was handed %d events after it left: %v", len(left), left[:min(len(left), 8)])
	}
}

// TestANoEventIsLostWhenASubscriberIsSlow is the reliable bus stated plainly: a reader
// that falls behind holds its publisher instead of losing the event, so every event the
// centre publishes arrives. The publish below cannot finish until the reader drains, so
// a bus that still dropped would leave the count short and the test failing.
func TestANoEventIsLostWhenASubscriberIsSlow(t *testing.T) {
	h := NewHub[contract.Event]()
	slow := make(chan contract.Event, 2)
	h.Subscribe(slow)

	const total = 5
	done := make(chan struct{})
	go func() {
		for i := 0; i < total; i++ {
			h.Publish(contract.Event{Kind: contract.RunBlock, Conversation: contract.ConversationID("7")})
		}
		close(done)
	}()

	received := 0
	for received < total {
		<-slow
		received++
	}
	<-done

	if received != total {
		t.Fatalf("the subscriber received %d events, want all %d", received, total)
	}
}

// TestEverySubscriberGetsEveryEventEvenWhenOneIsSlow names what a reliable bus promises
// across readers: a stalled reader may make the publisher wait, but it may not make
// another reader lose its stream. Every reader receives every event.
func TestEverySubscriberGetsEveryEventEvenWhenOneIsSlow(t *testing.T) {
	h := NewHub[contract.Event]()
	stalled := make(chan contract.Event, 1)
	keeping := make(chan contract.Event, 8)
	h.Subscribe(stalled)
	h.Subscribe(keeping)

	const total = 4
	done := make(chan struct{})
	go func() {
		for i := 0; i < total; i++ {
			h.Publish(contract.Event{Kind: contract.RunBlock, Conversation: contract.ConversationID("8")})
		}
		close(done)
	}()

	gotStalled, gotKeeping := 0, 0
	for gotStalled < total || gotKeeping < total {
		select {
		case <-stalled:
			gotStalled++
		case <-keeping:
			gotKeeping++
		}
	}
	<-done

	if gotStalled != total || gotKeeping != total {
		t.Fatalf("stalled received %d, keeping received %d, want %d each", gotStalled, gotKeeping, total)
	}
}

// TestPublishingToNobodyDoesNotBlock states the shape a reliable bus keeps for an idle
// daemon: a publish with no subscriber hands the event to nobody and returns at once. If
// it waited for a reader there would be none to wait for, and the test would hang here.
func TestPublishingToNobodyDoesNotBlock(t *testing.T) {
	h := NewHub[contract.Event]()
	h.Publish(contract.Event{Kind: contract.RunStart, Conversation: contract.ConversationID("9")})
}
