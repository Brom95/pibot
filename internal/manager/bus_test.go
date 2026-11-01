package manager

import (
	"sync"
	"testing"
	"time"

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

// TestAChannelClosedByASubscriberThatLeftIsNotSentTo is the same window and the reason it is
// not academic. A subscriber that leaves and then closes its own channel is an ordinary thing
// for a run that finished to do, and a send on a closed channel is a Go runtime panic: the
// daemon dies over one event nobody is reading. The bus is loaded with a crowd so the publish
// that already decided to include this reader is still walking when the channel closes.
//
// Honest scope: nothing in this tree closes a bus channel today (the harness only calls
// Unsubscribe), so this hazard is latent rather than live. The test is here so that the first
// subscriber that ever does close one does not find the window waiting for it.
func TestAChannelClosedByASubscriberThatLeftIsNotSentTo(t *testing.T) {
	h := NewHub[int]()
	const crowd = 2000
	for i := 0; i < crowd; i++ {
		h.Subscribe(make(chan int))
	}

	stop := make(chan struct{})
	var wg sync.WaitGroup
	for p := 0; p < 2; p++ {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				h.Publish(p * 1000)
			}
		}(p)
	}

	for round := 0; round < 20; round++ {
		dead := make(chan int, 64)
		h.Subscribe(dead)
		h.Unsubscribe(dead)
		drain(dead)
		close(dead) // the run that owned this channel is over, mid-publish or not
		time.Sleep(time.Millisecond)
	}
	close(stop)
	wg.Wait()
}

// TestASubscriberThatLeftIsNotSentToEvenUnderAWidePublish forces the window open instead of
// trying to fall into it. The bus carries enough subscribers that one publish takes long enough
// to walk, so a reader that leaves during a publish leaves in the middle of a delivery that had
// already decided to include it. Rounds are repeated because one attempt is a coin flip about
// where in the walk the reader left; the point is that the bus never hands an event to someone
// who is not on it, not that a particular schedule was caught.
func TestASubscriberThatLeftIsNotSentToEvenUnderAWidePublish(t *testing.T) {
	h := NewHub[int]()
	const crowd = 2000
	// Unbuffered channels nobody reads: every send to them is dropped on the spot, so the
	// crowd costs the publish its walking time and nothing else.
	for i := 0; i < crowd; i++ {
		h.Subscribe(make(chan int))
	}

	stop := make(chan struct{})
	var wg sync.WaitGroup
	for p := 0; p < 2; p++ {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				h.Publish(p * 1000)
			}
		}(p)
	}

	const capacity = 4096
	var caught []int
	for round := 0; round < 20; round++ {
		left := make(chan int, capacity)
		h.Subscribe(left)
		h.Unsubscribe(left)
		drain(left) // what it got while it was on the bus is its to keep
		time.Sleep(time.Millisecond)
		if got := drain(left); len(got) > 0 {
			caught = append(caught, got...)
		}
	}
	close(stop)
	wg.Wait()

	if len(caught) > 0 {
		t.Fatalf("a subscriber that left the bus was handed %d events from publishes that had already decided to send to it: %v", len(caught), caught[:min(len(caught), 6)])
	}
}

// TestABoundedSubscriberMakesTheBusCountWhatItThrewAway is the half of 5.3 the old bus
// never had: it drops non-blocking, but nothing ever reported what it dropped, so a
// reader quietly starving looked exactly like a reader keeping up.
func TestABoundedSubscriberMakesTheBusCountWhatItThrewAway(t *testing.T) {
	h := NewHub[contract.Event]()
	full := make(chan contract.Event, 2)
	h.Subscribe(full)

	for i := 0; i < 5; i++ {
		h.Publish(contract.Event{Kind: contract.RunBlock, Conversation: contract.ConversationID("7")})
	}

	if buffered := len(full); buffered != 2 {
		t.Fatalf("a buffer of 2 holds %d events after five publishes, want 2", buffered)
	}
	if got := h.Dropped(); got != 3 {
		t.Fatalf("the bus says it threw away %d events, want 3", got)
	}
	if got := h.DroppedFrom(full); got != 3 {
		t.Fatalf("the bus attributes %d misses to the stalled subscriber, want 3", got)
	}

	// A subscriber that leaves stops being tracked on its own, but what it missed stays
	// in the total: a later health readout has to say how much output this bus lost,
	// not only how much the readers still on it lost.
	h.Unsubscribe(full)
	if got := h.Dropped(); got != 3 {
		t.Fatalf("the total reads %d after the stalled subscriber left, want 3", got)
	}
	if got := h.DroppedFrom(full); got != 0 {
		t.Fatalf("a subscriber that left is counted per-subscriber as %d, want 0", got)
	}
}

// TestOneFullSubscriberDoesNotCostAnotherItsEventsNamesTheRuleTheBusExistsFor, and
// counts it per reader: a stalled reader may not make another reader lose its stream.
func TestOneFullSubscriberDoesNotCostAnotherItsEventsAndEachIsCountedApart(t *testing.T) {
	h := NewHub[contract.Event]()
	stalled := make(chan contract.Event, 1)
	keeping := make(chan contract.Event, 8)
	h.Subscribe(stalled)
	h.Subscribe(keeping)

	for i := 0; i < 4; i++ {
		h.Publish(contract.Event{Kind: contract.RunBlock, Conversation: contract.ConversationID("8")})
	}

	if got := len(keeping); got != 4 {
		t.Fatalf("the reader that kept up received %d of 4 events, want 4", got)
	}
	if got := len(stalled); got != 1 {
		t.Fatalf("the stalled reader holds %d events, want its buffer of 1", got)
	}
	if got := h.Dropped(); got != 3 {
		t.Fatalf("the bus reports %d events thrown away, want 3", got)
	}
	if got := h.DroppedFrom(keeping); got != 0 {
		t.Fatalf("the reader that kept up is charged %d misses, want 0", got)
	}
	if got := h.DroppedFrom(stalled); got != 3 {
		t.Fatalf("the stalled reader is charged %d misses, want 3", got)
	}
}

// TestPublishingToNobodyIsNotAGdrop states the semantic the counter has to honour: a
// publish with no subscriber on the bus lost nothing, and counting it as a loss would
// make an idle daemon look broken.
func TestPublishingToNobodyIsNotALoss(t *testing.T) {
	h := NewHub[contract.Event]()
	h.Publish(contract.Event{Kind: contract.RunStart, Conversation: contract.ConversationID("9")})
	if got := h.Dropped(); got != 0 {
		t.Fatalf("a publish with no subscriber is counted as %d losses, want 0", got)
	}
}
