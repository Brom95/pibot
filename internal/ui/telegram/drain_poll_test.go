package telegram

import (
	"context"
	"github.com/brom/pibot/internal/manager"
	"github.com/brom/pibot/internal/telegram"
	"sync"
	"testing"
	"time"
)

// A drain is asked for in the second the stop signal arrives, and it says so: "drain requested, the poll
// loop will stop fetching new updates". But the loop had already parked in a long poll, and a poll parked
// for its own bound is a poll that answers nothing. Measured live twice on 2026-11-07: signal at
// `18:42:53` and the drain's own first line at `18:43:17` (24 s); signal at `19:12:09` and the same line at
// `19:12:39` - the poll's bound, exactly (row 12.12). Every restart pays that, before the grace, the cut
// and the delivery of row 12.5 have even begun counting.
//
// The updates are not lost by ending the park: Telegram keeps them unacknowledged until a getUpdates
// returns them, and the offset is saved only once they are handled - which is the same promise
// `finishDrain` already makes to the process that starts next.

// parkedTransport is a Telegram that never answers a long poll on its own. It says when a poll arrived and
// returns only when the poll's own context ends, which is the only fact this row is about.
type parkedTransport struct {
	*fakeTransport

	arrived chan struct{} // closed the first time the bridge parks in a poll
	once    sync.Once

	mu            sync.Mutex
	pollSawCancel bool
}

func (p *parkedTransport) GetUpdates(ctx context.Context, offset int64, limit int, timeoutSec int, allowedUpdates []string) ([]telegram.TelegramUpdate, error) {
	p.once.Do(func() { close(p.arrived) })
	<-ctx.Done()
	p.mu.Lock()
	p.pollSawCancel = true
	p.mu.Unlock()
	return nil, ctx.Err()
}

func (p *parkedTransport) sawCancel() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.pollSawCancel
}

// TestADrainThatBeginsWhileAPollIsInFlightDoesNotWaitForThatPoll is row 12.12: a drain asked for while the
// bridge is parked in a fetch starts spending its window at once, because the fetch it was parked in is
// the one thing the drain just said it is done with. The bound the test waits by is a millisecond bound
// against a 30 s poll, so the test measures the mechanism and never the poll.
func TestADrainThatBeginsWhileAPollIsInFlightDoesNotWaitForThatPoll(t *testing.T) {
	pt := &parkedTransport{fakeTransport: &fakeTransport{}, arrived: make(chan struct{})}
	b := newPollBot(t, pt)
	b.runs = newRunLedger(t.TempDir() + "/pibot-runs.json")
	b.SetDrainWindow(manager.DrainWindow{Total: 2 * time.Second, Grace: 20 * time.Millisecond})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- b.Run(ctx) }()

	select {
	case <-pt.arrived:
	case <-time.After(2 * time.Second):
		t.Fatal("the bridge never parked in a long poll, so this test measured nothing")
	}

	b.BeginDrain()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("the poll loop reported an error on the drain it was asked to start: %v", err)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatalf("the drain asked the poll loop to stop fetching and then waited out the long poll's own bound; "+
			"the drain's window had not begun %v after the request", 500*time.Millisecond)
	}

	if !pt.sawCancel() {
		t.Fatal("the loop left the park on its own rather than being released from it, which is the accident the row is about")
	}
}

// TestAParkEndedByShutdownStillEndsTheBridgeQuietly holds the neighbouring case: the shutdown context
// ending the poll is not a drain and not a failure, and it has always ended the loop without an error.
// The test keeps the new release of the park from turning a shutdown into a reported problem.
func TestAParkEndedByShutdownStillEndsTheBridgeQuietly(t *testing.T) {
	pt := &parkedTransport{fakeTransport: &fakeTransport{}, arrived: make(chan struct{})}
	b := newPollBot(t, pt)
	b.runs = newRunLedger(t.TempDir() + "/pibot-runs.json")

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- b.Run(ctx) }()

	select {
	case <-pt.arrived:
	case <-time.After(2 * time.Second):
		t.Fatal("the bridge never parked in a long poll, so this test measured nothing")
	}

	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("a shutdown that ended the poll was reported as a problem: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the poll loop sat through a cancelled shutdown context")
	}
}
