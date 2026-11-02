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

// TestTheAdapterClosesTheProcessesItsChildStarted is 6.9(c)'s measurement made executable. The live
// daemon left a ripwire process running after its session process ended, and that leftover was killed
// by systemd at the end of the stop job rather than by the daemon that started it (2026-11-02 07:40:31
// - 07:44:55, and again at 07:53:54 where the leftover was killed in the same second the stop job ended).
//
// The question is ownership, and the answer this test insists on is the adapter's: a process exists
// because the adapter started the parent that started it, so closing it is the adapter's job and not
// something to leave for the supervisor's SIGKILL. A supervisor is a backstop, not a mechanism.
//
// The fake "agent" below is a shell script that ignores the rpc arguments and spawns one grandchild,
// which is the shape of an agent that starts an MCP server or a tool of its own.
func TestTheAdapterClosesTheProcessesItsChildStarted(t *testing.T) {
	dir := t.TempDir()
	pidFile := filepath.Join(dir, "grandchild.pid")
	script := filepath.Join(dir, "fake-agent.sh")
	body := `#!/bin/sh
sleep 30 &
echo $! > grandchild.pid
wait
`
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatalf("could not write the fake agent: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	c, err := Start(ctx, script, nil, dir)
	if err != nil {
		t.Fatalf("the adapter could not start its child: %v", err)
	}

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
		t.Fatalf("the fake agent never reported its grandchild, so there was nothing to test")
	}

	// The child must lead its own process group: that is what makes the group exactly the adapter's
	// subtree, and what makes a signal to the group unable to reach the daemon itself.
	if pgid, err := syscall.Getpgid(c.cmd.Process.Pid); err != nil {
		t.Fatalf("the adapter's child has no process group to be measured by: %v", err)
	} else if pgid != c.cmd.Process.Pid {
		t.Fatalf("the adapter's child is in group %d rather than its own group %d: closing the group would reach processes the adapter does not own", pgid, c.cmd.Process.Pid)
	}

	if err := syscall.Kill(grandchild, 0); err != nil {
		t.Fatalf("the grandchild (pid %d) is not running, so the test measured nothing: %v", grandchild, err)
	}

	if err := c.Stop(context.Background()); err != nil {
		t.Fatalf("the adapter reported a failure closing its child: %v", err)
	}

	gone := false
	deadline = time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && !gone {
		if err := syscall.Kill(grandchild, 0); err != nil {
			gone = true
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if !gone {
		t.Fatalf("the adapter closed its own child and left the process it started running (pid %d): the adapter owns what its child spawned, and leaving it for the supervisor is how a daemon ends up with processes it does not know about", grandchild)
	}
}
