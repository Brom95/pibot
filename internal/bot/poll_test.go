package bot

import (
	"context"
	"errors"
	tui "github.com/brom/pibot/internal/ui/telegram"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/telegram"
)

// conflictPollError is the text Telegram answers with when a second consumer of the same bot token
// starts polling. Three daemons died with exactly this on 2026-11-01 (08:11:49, 08:12:36,
// 08:15:44), each panic followed by a systemd restart that overlapped the process it replaced,
// which produced the next panic.
const conflictPollError = "telegram api error: method=getUpdates ok=false error_code=409 " +
	"description=Conflict: terminated by other getUpdates request; which other may be running with same token"

// webhookPollError is the other 409 Telegram gives a poller: a webhook holds the updates, so
// getUpdates cannot be used at all until the webhook is deleted. The two ask the operator for
// different things, which is why they are told apart.
const webhookPollError = "telegram api error: method=getUpdates ok=false error_code=409 " +
	"description=Conflict: can't use getUpdates method while webhook is active; use deleteWebhook to delete the webhook"

// conflictTransport answers the first `fail` polls with `reason` and remembers the offset each poll
// asked for, so a test can see whether the bridge kept polling and from where.
type conflictTransport struct {
	*fakeTransport
	fail   int
	reason string

	// mu guards offsets because the bridge polls on its own goroutine while a test reads what it
	// polled. Without it the race detector reports exactly that pair, and the test fails under load
	// even when nobody runs it with -race.
	mu      sync.Mutex
	offsets []int64
}

func (c *conflictTransport) GetUpdates(ctx context.Context, offset int64, limit int, timeoutSec int, allowedUpdates []string) ([]telegram.TelegramUpdate, error) {
	c.mu.Lock()
	c.offsets = append(c.offsets, offset)
	failed := c.fail > 0
	if failed {
		c.fail--
	}
	c.mu.Unlock()
	if failed {
		return nil, errors.New(c.reason)
	}
	return c.fakeTransport.GetUpdates(ctx, offset, limit, timeoutSec, allowedUpdates)
}

// polledOffsets returns a copy, so a test reading it while the bridge is still polling reads a
// snapshot rather than a slice being appended to.
func (c *conflictTransport) polledOffsets() []int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]int64(nil), c.offsets...)
}

// newPollBot builds a bridge with the poll retry delay lowered so a retry test does not sleep in
// real time. Zero means the production default.
func newPollBot(t *testing.T, tg telegram.Transport) *Bot {
	t.Helper()
	b := &Bot{
		cfg:            &config.Config{WorkingDir: "/tmp", StateFile: t.TempDir() + "/pibot-state.json"},
		tg:             tg,
		drafts:         map[int64]*tui.Draft{},
		batches:        map[int64]*tui.BatchRun{},
		pendingDirName: map[int64]string{},
		bufferStates:   map[int64]*tui.BufferWindow{},
		stoppedChats:   map[int64]bool{},
		pollRetryDelay: 10 * time.Millisecond,
	}
	wireAllPorts(b, &stubAgent{})
	return b
}

// TestAPollFailureIsRetriedAndDoesNotEndTheBridge is the failure that killed the daemon three
// times on 2026-11-01: Telegram answered the poll with 409, the poll loop returned the error, and
// main panicked. A poll that did not work is one request that did not work, and the bridge must
// still be running after it.
func TestAPollFailureIsRetriedAndDoesNotEndTheBridge(t *testing.T) {
	ct := &conflictTransport{fakeTransport: &fakeTransport{}, fail: 2, reason: conflictPollError}
	b := newPollBot(t, ct)
	b.savePollOffset(41)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- b.Run(ctx) }()

	select {
	case err := <-done:
		t.Fatalf("the poll loop ended after Telegram answered 409: %v", err)
	case <-time.After(150 * time.Millisecond):
	}

	if len(ct.polledOffsets()) < 3 {
		t.Fatalf("the bridge gave up after %d polls; a transient Telegram failure must be retried", len(ct.polledOffsets()))
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("the poll loop reported an error after shutdown: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the poll loop did not stop when the shutdown context was cancelled")
	}

	for i, offset := range ct.polledOffsets() {
		if offset != 41 {
			t.Fatalf("poll %d asked for offset %d, but the bridge had already reached 41: a retry must not re-consume or reset the offset", i+1, offset)
		}
	}
}

// TestAPollFailureIsRetriedAfterTheCeilingOnly keeps a retrying bridge from polling in a tight
// loop while Telegram is unreachable: the wait grows and stops growing.
func TestAPollRetryWaitGrowsAndStopsGrowing(t *testing.T) {
	b := newPollBot(t, &fakeTransport{})
	b.pollRetryDelay = 0

	if got := b.pollRetryWait(1); got != time.Second {
		t.Fatalf("the first retry waits %s, expected the base delay of 1s", got)
	}
	if got := b.pollRetryWait(3); got != 4*time.Second {
		t.Fatalf("the third retry waits %s, expected 4s", got)
	}
	if got := b.pollRetryWait(30); got > 15*time.Second {
		t.Fatalf("retry 30 waits %s, the ceiling is 15s", got)
	}
}

// TestAPollConflictIsNamedAsACollisionWithAnotherConsumer exists because the fix is the operator's,
// not the bridge's: a conflict means something else polls this bot, and the log has to say what to
// look for. A network blip must not be reported as a second bot.
func TestAPollConflictIsNamedAsACollisionWithAnotherConsumer(t *testing.T) {
	reason := pollFailureReason(errors.New(conflictPollError))
	if !strings.Contains(reason, "another consumer") {
		t.Fatalf("a 409 conflict was reported as %q; it must name the other consumer polling this bot", reason)
	}
	if strings.Contains(reason, "no such host") {
		t.Fatalf("a conflict reason carried the raw error instead of an action: %q", reason)
	}

	other := pollFailureReason(errors.New("dial tcp: lookup api.telegram.org: no such host"))
	if strings.Contains(other, "another consumer") {
		t.Fatalf("a network failure was reported as a second consumer: %q", other)
	}
	if !strings.Contains(other, "no such host") {
		t.Fatalf("the ordinary failure lost its own detail: %q", other)
	}
}

// TestAPollConflictWithAWebhookNamesTheWebhook keeps the two 409 descriptions apart: one asks
// whoever is reading the log to stop a second poller, the other to delete a webhook.
func TestAPollConflictWithAWebhookNamesTheWebhook(t *testing.T) {
	reason := pollFailureReason(errors.New(webhookPollError))
	if !strings.Contains(reason, "webhook") {
		t.Fatalf("the webhook variant of 409 was reported as %q; it must name the webhook", reason)
	}
	if strings.Contains(reason, "another consumer") {
		t.Fatalf("a webhook holding the updates was reported as a second poller: %q", reason)
	}
}

// TestAStartupMenuFailureDoesNotRefuseToRun: the command menu is set again on the next delivery, so
// a menu that could not be set is a logged inconvenience, not a reason for the bridge to sit down.
func TestAStartupMenuFailureDoesNotRefuseToRun(t *testing.T) {
	ft := &fakeTransport{setCommandsErr: errors.New("telegram api error: method=setMyCommands ok=false error_code=502 description=Bad Gateway")}
	ct := &conflictTransport{fakeTransport: ft}
	b := newPollBot(t, ct)
	b.lastChat = 4242

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- b.Run(ctx) }()

	select {
	case err := <-done:
		t.Fatalf("the bridge refused to run because the menu could not be set: %v", err)
	case <-time.After(100 * time.Millisecond):
	}

	cancel()
	if err := <-done; err != nil {
		t.Fatalf("the poll loop reported an error after shutdown: %v", err)
	}
	if len(ct.polledOffsets()) == 0 {
		t.Fatal("the bridge never polled")
	}
}
