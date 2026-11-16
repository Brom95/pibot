package app

// Row 4.1 of restart-ends-the-host-and-stop-ends-the-bridge. Measured on 2026-11-16: the drain reported
// forcing five streams closed at 18:58:24 and the process stood until the unit killed it; the second signal of
// the afternoon logged "exiting without waiting for the drain" and the process lived 3m01s more. The root
// waiting on the bridge is the thing that stayed, so the root - not the bridge - names a bound for its own
// leaving and returns the reason when that bound is spent. main.go turns the reason into the exit.

import (
	"bytes"
	"context"
	"errors"
	"log"
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/brom/pibot/internal/manager"
)

// blockingBridge is a bridge that began its run and never comes back: a worker inside a host that is already
// gone is the shape this bound exists for.
type blockingBridge struct {
	entered chan struct{}
	ran     chan struct{} // closed when Run returns, which the blocking case never does
}

func (b *blockingBridge) Run(ctx context.Context) error {
	close(b.entered)
	<-b.ran
	return nil
}

func (b *blockingBridge) BeginDrain() {}

func TestTheRootEndsItsWaitingByTheBoundItNamed(t *testing.T) {
	buf := captureLeavingLog(t)
	t.Setenv("PIBOT_DRAIN_WINDOW_SECONDS", "1")
	t.Setenv("PIBOT_LEAVING_MARGIN_SECONDS", "0")

	bridge := &blockingBridge{entered: make(chan struct{}), ran: make(chan struct{})}
	d := &Daemon{runner: bridge, window: manager.DrainWindow{Total: time.Second}}

	errc := make(chan error, 1)
	go func() { errc <- d.Start(context.Background()) }()

	// The signal handler is installed before Run is called, so once Run has been entered the signal below is
	// caught by this Start and not by the default disposition.
	select {
	case <-bridge.entered:
	case <-time.After(2 * time.Second):
		t.Fatal("the bridge never began its run")
	}
	if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatalf("send SIGTERM to this test process: %v", err)
	}

	select {
	case err := <-errc:
		if !errors.Is(err, ErrLeavingBoundSpent) {
			t.Fatalf("Start returned %v, want ErrLeavingBoundSpent: the bound is what ends the waiting", err)
		}
		if !bytes.Contains(buf.Bytes(), []byte("the bound this process named for its own leaving is spent after 1s")) {
			t.Fatalf("the journal did not name the bound the process left by: %q", buf.String())
		}
		return
	case <-time.After(4 * time.Second):
		t.Fatalf("the process is still waiting behind a run that will not come back; the journal was: %q", buf.String())
	}
}

// captureLeavingLog sends the process log into a buffer for one test.
func captureLeavingLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	buf := &bytes.Buffer{}
	writer, flags := log.Writer(), log.Flags()
	log.SetOutput(buf)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(writer)
		log.SetFlags(flags)
		_ = syscall.Kill(os.Getpid(), syscall.SIGCONT) // leave no pending stop request behind the test
	})
	return buf
}
