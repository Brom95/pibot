package pi

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestTheAdapterWaitsOnlyAsLongAsTheDelayItWroteDown is the leftover-process case of 6.9 and 13.5 made
// executable from the other side: not "does the adapter kill what it started" (process_group_test.go
// measures that) but "how long does the adapter stand waiting for a process that will not let go of the
// pipe it shares with it".
//
// The shape below is what the live daemon did on 2026-11-02: the session process ended, a tool it had
// started kept running, and the wait for the session process stayed open because that tool still held
// the read pipe the adapter was draining. Measured live, the wait ended only when the stop job's SIGKILL
// decided it (07:40:31 - 07:44:55). The adapter's own bound - exec.Cmd.WaitDelay, written at client.go
// next to the reason for it - is what replaces the supervisor's deadline with the adapter's own number.
//
// Red was demonstrated by removing the bound: with WaitDelay zero this test reported the wait running
// past the grandchild's own sleep instead of inside the delay the adapter wrote down.
func TestTheAdapterWaitsOnlyAsLongAsTheDelayItWroteDown(t *testing.T) {
	dir := t.TempDir()
	pidFile := filepath.Join(dir, "grandchild.pid")
	script := filepath.Join(dir, "stubborn-agent.sh")
	// The parent exits at once. What it started stays alive for eight seconds and inherits the
	// standard output the adapter is reading, so the read has nothing to close it: the wait would
	// end only when that process decides to stop.
	body := "#!/bin/sh\nsleep 8 &\necho $! > grandchild.pid\nexit 0\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatalf("could not write the stubborn child: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	c, err := Start(ctx, script, nil, dir)
	if err != nil {
		t.Fatalf("the adapter could not start its child: %v", err)
	}
	defer func() {
		if err := c.Stop(context.Background()); err != nil {
			t.Errorf("the adapter reported a failure closing its child: %v", err)
		}
	}()

	grandchild := 0
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) && grandchild == 0 {
		raw, err := os.ReadFile(pidFile)
		if err == nil {
			if pid, err := strconv.Atoi(strings.TrimSpace(string(raw))); err == nil && pid > 0 {
				grandchild = pid
			}
		}
		if grandchild == 0 {
			time.Sleep(20 * time.Millisecond)
		}
	}
	if grandchild == 0 {
		t.Fatalf("the stubborn child never reported its grandchild, so no pipe was being held: nothing was measured")
	}

	exited := make(chan time.Time, 1)
	c.SetOnExit(func() { exited <- time.Now() })

	start := time.Now()
	var waited time.Duration
	select {
	case at := <-exited:
		waited = at.Sub(start)
	case <-time.After(15 * time.Second):
		t.Fatalf("the adapter is still waiting after 15s for a child that exited on its own: the wait was open for a process the adapter does not own to let go of the pipe, which is the stop job's decision and not the adapter's")
	}

	// The bound the adapter wrote down is two seconds (client.go). Half a second of slack is the test's
	// own scheduling, not part of the rule; eight seconds is the grandchild's own lifetime, which is the
	// number an unbounded wait would have been measured against.
	if waited > 5*time.Second {
		t.Fatalf("the adapter waited %s for its own exit to be reported, past the delay it wrote down (2s) and inside the %s the process it does not own chose for itself: a wait that a foreign process decides is a stop job's deadline, not an adapter's bound", waited, 8*time.Second)
	}

	if err := syscall.Kill(grandchild, 0); err != nil {
		t.Fatalf("the grandchild was already gone at %s, so the wait proved nothing about a held pipe: %v", waited, err)
	}

	if err := c.Stop(context.Background()); err != nil {
		t.Fatalf("closing the group failed: %v", err)
	}
	gone := false
	deadline = time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && !gone {
		if err := syscall.Kill(grandchild, 0); err != nil {
			gone = true
		} else {
			time.Sleep(25 * time.Millisecond)
		}
	}
	if !gone {
		t.Fatalf("the grandchild (pid %d) outlived the adapter's own stop: the adapter owns what its child started", grandchild)
	}
}
