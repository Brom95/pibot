package pi

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestRPCTimeoutExceedsLegacyDefault guards against regression of the agent
// run timeout: the pi rpc client used to bound a single call at 30s, which is far
// too tight for long prompt generations (reasoning + tool loops). A prompt that
// took longer than the ceiling made Send fail with ErrRPCTimeout and the manager
// silently queued the prompt instead of running it.
func TestRPCTimeoutExceedsLegacyDefault(t *testing.T) {
	if rpcTimeout <= 30*time.Second {
		t.Fatalf("rpcTimeout = %v, want greater than the legacy 30s default", rpcTimeout)
	}
}

// TestPiCommandCarriesModeRpcBeforeCallerArgs pins the command line the adapter
// starts pi with, including the ordering the protocol depends on: mode-rpc comes
// first and the caller's own arguments follow it. A .js cliPath is run through
// node with the script first, and the working directory is the project the
// conversation works in.
func TestPiCommandCarriesModeRpcBeforeCallerArgs(t *testing.T) {
	cmd := piCommand(context.Background(), "pi", []string{"--no-session"}, "/tmp/project")
	if cmd.Args[0] != "pi" {
		t.Fatalf("argv[0] = %q, want the invoked program name", cmd.Args[0])
	}
	if got := cmd.Args[1:3]; len(got) < 2 || got[0] != "--mode" || got[1] != "rpc" {
		t.Fatalf("argv[1:3] = %v, want [--mode rpc] before any caller argument", got)
	}
	if cmd.Args[3] != "--no-session" {
		t.Fatalf("argv[3] = %q, want the caller argument after mode-rpc", cmd.Args[3])
	}
	if cmd.Dir != "/tmp/project" {
		t.Fatalf("cmd.Dir = %q, want the conversation's project directory", cmd.Dir)
	}

	js := piCommand(context.Background(), "/opt/pi/cli.js", nil, "/tmp/project")
	if !strings.HasSuffix(js.Args[0], "/node") {
		t.Fatalf("argv[0] = %q, want node resolved for a .js cliPath", js.Args[0])
	}
	if js.Args[1] != "/opt/pi/cli.js" || js.Args[2] != "--mode" || js.Args[3] != "rpc" {
		t.Fatalf("argv = %v, want [node /opt/pi/cli.js --mode rpc]", js.Args)
	}
}

// TestProcessExitReleasesWaiters guards the promise telegram-bridge makes in "Detect
// agent process death": a dead agent returns to the caller «instead of blocking until
// the request timeout». Send registers the request in pending and waits for the response
// line; a process that dies never writes one, and nothing else in this package resolves
// pending — Stop only signals the child's group, and the exit goroutine only runs onExit.
// Measured before the fix: the sender sat out the 120s rpcTimeout and came back
// ErrRPCTimeout, which Manager::sendPrompt read as a wedged client and answered by
// replacing it. A wait that can last as long as the work needs is only safe once death
// ends it, which is what this test pins.
func TestProcessExitReleasesWaiters(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "silent-pi.sh")
	// piCommand prepends "--mode rpc" to whatever the caller asked for, so the stand-in
	// ignores its arguments and stays alive until the test ends it.
	if err := os.WriteFile(script, []byte("#!/bin/sh\nwhile :; do sleep 0.05; done\n"), 0o755); err != nil {
		t.Fatalf("write the stand-in pi: %v", err)
	}

	ctx := context.Background()
	c, err := Start(ctx, script, nil, dir)
	if err != nil {
		t.Fatalf("start the stand-in pi: %v", err)
	}

	settled := make(chan error, 1)
	go func() {
		_, err := c.Send(ctx, map[string]any{"type": "prompt", "message": "hello"})
		settled <- err
	}()

	// Give the send time to register in pending and write its request, then end the process.
	time.Sleep(300 * time.Millisecond)
	if c.cmd == nil || c.cmd.Process == nil {
		t.Fatal("the stand-in pi has no process for the test to end")
	}
	if err := c.cmd.Process.Kill(); err != nil {
		t.Fatalf("end the stand-in pi: %v", err)
	}

	select {
	case err := <-settled:
		if !errors.Is(err, ErrProcessGone) {
			t.Fatalf("a sender waiting on a dead process returned %v, want ErrProcessGone", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the sender is still waiting on a process that is gone; it is waiting out rpcTimeout")
	}
}
