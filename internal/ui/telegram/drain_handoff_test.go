package telegram

import (
	"context"
	"github.com/brom/pibot/internal/manager"
	"github.com/brom/pibot/internal/telegram"
	"log"
	"strings"
	"sync"
	"testing"
	"time"
)

// Row 12.12 released the park the poll loop makes in a *fetch*, and the live journal showed the drain's
// window beginning the moment the stop signal arrived. The same signal, four minutes later, found a second
// park the release could not reach. Measured on 2026-11-07: `received signal terminated` at `19:56:52`, the
// drain's own first line only at `19:57:13` - **21 s**, and no `a drain began while a poll was in flight;
// the poll is let go` line anywhere in between.
//
// The loop was not fetching. It had fetched a batch and was handing one of those updates to the working
// side, whose worker was standing inside the long run this very drain was trying to stand behind. A send on
// a channel is a park no context ends: the fetch context the drain cancels is not the thing the loop waits
// on, and the queue does not empty itself while the worker is busy. So the drain's grace, cut and delivery
// had not begun counting 21 s after the reader asked for the daemon back - and the 75 s of give-up arithmetic
// that followed was measured from a start that had not happened yet.

// laneBusyTransport answers the first poll with a batch wide enough that the loop cannot fit it into the
// working side, and parks in every poll after that. It is the shape the live journal showed: a fetch that
// came back, and a hand-off that never did.
type laneBusyTransport struct {
	*fakeTransport

	batch []telegram.TelegramUpdate

	mu    sync.Mutex
	polls int
}

func (t *laneBusyTransport) GetUpdates(ctx context.Context, offset int64, limit int, timeoutSec int, allowedUpdates []string) ([]telegram.TelegramUpdate, error) {
	t.mu.Lock()
	t.polls++
	first := t.polls == 1
	t.mu.Unlock()
	if first {
		return t.batch, nil
	}
	<-ctx.Done()
	return nil, ctx.Err()
}

// lockedLog catches what the bridge printed while the test measured it. The bridge logs from the loop and
// from its workers, so the buffer is written under a lock.
type lockedLog struct {
	mu    sync.Mutex
	lines []string
}

func (l *lockedLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, string(p))
	return len(p), nil
}

func (l *lockedLog) has(sub string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, s := range l.lines {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

func (l *lockedLog) count(sub string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, s := range l.lines {
		if strings.Contains(s, sub) {
			n++
		}
	}
	return n
}

// hasAny answers whether the drain has begun speaking at all. `Finish` opens with one of two lines - the
// runs it will stand still for, or the absence of any - and the fact this test measures is that the window
// began, not which of the two the ledger made it say.
func (l *lockedLog) hasAny(subs ...string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, s := range l.lines {
		for _, sub := range subs {
			if strings.Contains(s, sub) {
				return true
			}
		}
	}
	return false
}

// TestADrainThatBeginsWhileTheLoopIsHandingAnUpdateAwayDoesNotWaitForThatLane is row 12.14: a drain asked
// for while the loop is parked handing an update to a busy working side starts its window at once, because
// the hand-off is the park the request is talking about. The bound is 500 ms against a worker that stays
// parked through the measurement, so the test measures the release and never the run behind it.
func TestADrainThatBeginsWhileTheLoopIsHandingAnUpdateAwayDoesNotWaitForThatLane(t *testing.T) {
	const batch = updateQueueDepth + 6
	updates := make([]telegram.TelegramUpdate, 0, batch)
	for i := 0; i < batch; i++ {
		id := int64(i + 1)
		updates = append(updates, telegram.TelegramUpdate{
			UpdateID: id,
			Message: &telegram.TelegramMessage{
				ID:   id,
				Chat: telegram.TelegramChat{ID: 4242, Type: "private"},
				Date: 2,
				Text: "keep working",
			},
		})
	}

	tr := &laneBusyTransport{fakeTransport: &fakeTransport{}, batch: updates}
	b := newPollBot(t, tr)
	b.runs = newRunLedger(t.TempDir() + "/pibot-runs.json")
	// The window is a fixture, not a wait: the drain's own give-up point is grace + cut + delivery, which
	// this arithmetic puts at 100 ms, so the test measures the release rather than a production window.
	b.SetDrainWindow(manager.DrainWindow{Total: 400 * time.Millisecond, Grace: 20 * time.Millisecond, Cut: 40 * time.Millisecond, Delivery: 40 * time.Millisecond})

	agent := &stubAgent{sendPark: make(chan struct{}), sendParked: make(chan struct{})}
	wireAllPorts(b, agent)
	releaseWorker := sync.OnceFunc(func() { close(agent.sendPark) })
	t.Cleanup(releaseWorker)

	var logged lockedLog
	out := log.Writer()
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(out) })

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- b.Run(ctx) }()

	// The working side is inside a run that will not end on its own, which is what a drain is asked for.
	select {
	case <-agent.sendParked:
	case <-time.After(2 * time.Second):
		t.Fatal("the prompt side never took an update, so this test measured nothing")
	}
	// Let the loop fill the queue and park on the hand-off. Enqueueing a batch of pointers is microseconds;
	// this wait is a real goroutine reaching a state, not a bound being waited out.
	time.Sleep(50 * time.Millisecond)

	b.BeginDrain()

	deadline := time.After(500 * time.Millisecond)
	for {
		if logged.hasAny("drain: waiting up to", "drain: nothing was in flight") {
			break
		}
		select {
		case <-deadline:
			t.Fatalf("the drain was requested and the loop never started its window: the loop was parked handing an "+
				"update to a busy side, and releasing the poll did not reach that park.\nlogs:\n%s",
				strings.Join(logged.snapshot(), ""))
		case <-time.After(5 * time.Millisecond):
		}
	}

	// The park that was let go is named, so a later reader of the journal can tell which park the drain
	// ended: the fetch of row 12.12 and the hand-off of row 12.14 are different parks of the same loop.
	if logged.count("a drain began while a poll was in flight") != 0 {
		t.Fatal("the fetch release was reported for a loop that was not fetching, which points a reader of the " +
			"journal at the wrong park")
	}
	if !logged.has("a drain began while an update was waiting for room in the queue") {
		t.Fatalf("the window began without the journal saying which park was let go; logs:\n%s",
			strings.Join(logged.snapshot(), ""))
	}

	// The wind-down is owed to the reader as well: the updates the loop could not hand away stay
	// unacknowledged, and the bridge still ends without reporting a problem.
	releaseWorker()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("the poll loop reported an error on the drain it was asked to start: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the poll loop never came back from a drain it had started")
	}
}

func (l *lockedLog) snapshot() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.lines...)
}

// TestAHandoffEndedByShutdownStillEndsTheBridgeQuietly holds the neighbouring case that row 12.12 set up for
// the fetch: the process being told to stop is not a drain, and a hand-off that ends because of it has
// always ended the bridge without a reported problem. The test keeps the drain's release from turning a
// shutdown into a drain that was never asked for.
func TestAHandoffEndedByShutdownStillEndsTheBridgeQuietly(t *testing.T) {
	const batch = updateQueueDepth + 6
	updates := make([]telegram.TelegramUpdate, 0, batch)
	for i := 0; i < batch; i++ {
		id := int64(i + 1)
		updates = append(updates, telegram.TelegramUpdate{
			UpdateID: id,
			Message: &telegram.TelegramMessage{
				ID:   id,
				Chat: telegram.TelegramChat{ID: 4242, Type: "private"},
				Date: 2,
				Text: "keep working",
			},
		})
	}
	tr := &laneBusyTransport{fakeTransport: &fakeTransport{}, batch: updates}
	b := newPollBot(t, tr)
	b.runs = newRunLedger(t.TempDir() + "/pibot-runs.json")

	agent := &stubAgent{sendPark: make(chan struct{}), sendParked: make(chan struct{})}
	wireAllPorts(b, agent)
	releaseWorker := sync.OnceFunc(func() { close(agent.sendPark) })
	t.Cleanup(releaseWorker)

	var logged lockedLog
	out := log.Writer()
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(out) })

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- b.Run(ctx) }()

	select {
	case <-agent.sendParked:
	case <-time.After(2 * time.Second):
		t.Fatal("the prompt side never took an update, so this test measured nothing")
	}
	time.Sleep(50 * time.Millisecond)

	cancel()
	// The worker is let go at once here: this is the guard case, not the measurement, and the promise it
	// holds is only that a shutdown is never described as a drain that nobody asked for.
	releaseWorker()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("a shutdown that ended the hand-off was reported as a problem: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the poll loop sat through a cancelled shutdown context while handing an update away")
	}
	if logged.has("a drain began while an update was waiting for room in the queue") {
		t.Fatal("a shutdown was described as a drain that was never requested")
	}
	releaseWorker()
}
