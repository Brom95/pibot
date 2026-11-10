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
	if loopReplyCeiling <= 30*time.Second {
		t.Fatalf("loopReplyCeiling = %v, want greater than the legacy 30s default", loopReplyCeiling)
	}
}

// TestPiCommandCarriesModeRpcBeforeCallerArgs pins the command line the adapter
// starts pi with, including the ordering the protocol depends on: mode-rpc comes
// first and the caller's own arguments follow it. A .js cliPath is run through
// node with the script first, and the working directory is the project the
// conversation works in.
func TestPiCommandCarriesModeRpcBeforeCallerArgs(t *testing.T) {
	cmd, err := piCommand(context.Background(), "pi", []string{"--no-session"}, "/tmp/project")
	if err != nil {
		t.Fatalf("piCommand for a bare command name failed: %v", err)
	}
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

	js := filepath.Join(t.TempDir(), "cli.js")
	if err := os.WriteFile(js, []byte("// bundle\n"), 0o644); err != nil {
		t.Fatalf("write bundle: %v", err)
	}
	nodeDir := t.TempDir()
	node := filepath.Join(nodeDir, "node")
	if err := os.WriteFile(node, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatalf("write node: %v", err)
	}
	t.Setenv("PATH", nodeDir)
	jsCmd, err := piCommand(context.Background(), js, nil, "/tmp/project")
	if err != nil {
		t.Fatalf("piCommand for a .js bundle failed: %v", err)
	}
	if !strings.HasSuffix(jsCmd.Args[0], "/node") {
		t.Fatalf("argv[0] = %q, want node resolved for a .js cliPath", jsCmd.Args[0])
	}
	if jsCmd.Args[1] != js || jsCmd.Args[2] != "--mode" || jsCmd.Args[3] != "rpc" {
		t.Fatalf("argv = %v, want [node <bundle> --mode rpc]", jsCmd.Args)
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

	// One request of each class waits on the same process: the prompt the bridge sends is
	// bounded by the work ending, the state read is bounded by the quick ceiling, and a death
	// has to release both.
	settled := make(chan error, 2)
	go func() {
		_, err := c.SendAwaiting(ctx, map[string]any{"type": "prompt", "message": "hello"}, "prompt preflight", Minutes(5))
		settled <- err
	}()
	go func() {
		_, err := c.Send(ctx, map[string]any{"type": "get_state"})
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

	for i := 0; i < 2; i++ {
		select {
		case err := <-settled:
			if !errors.Is(err, ErrProcessGone) {
				t.Fatalf("a sender waiting on a dead process returned %v, want ErrProcessGone", err)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("sender %d of 2 is still waiting on a process that is gone; it is waiting out its ceiling", i+1)
		}
	}
}

// TestSendAwaitingWaitsForTheWorkAndNotForAClock pins what the two classes of send are for. The
// quick class is a read pi answers from its event loop, so the adapter owns its ceiling. The
// awaiting class is a piece of work — a prompt waiting for preflight to end, and an automatic
// context compaction belongs to that same preflight — so the sender states the bound and the
// answer is what ends the wait. The test states its bound in milliseconds and is over in
// milliseconds, because a bridge is a layer that names time rather than sitting inside it. The
// single ceiling of the old code reported this honest case as a client that stopped answering,
// and sendPrompt answered that report by replacing a healthy client and burning the compaction.
func TestSendAwaitingWaitsForTheWorkAndNotForAClock(t *testing.T) {
	c := NewSilentClient()
	answered := make(chan error, 1)
	go func() {
		_, err := c.SendAwaiting(context.Background(), map[string]any{"type": "prompt", "message": "hello"}, "prompt preflight", Milliseconds(400))
		answered <- err
	}()

	time.Sleep(200 * time.Millisecond) // past the moment any clock the adapter owned would have given up
	c.DeliverLine(`{"type":"response","id":"req_0","command":"prompt","success":true}`)

	select {
	case err := <-answered:
		if err != nil {
			t.Fatalf("an awaiting wait gave up early: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the awaiting send never took the response it was given")
	}
}

// TestSendAwaitingGivesUpAtTheBoundTheSenderStated: the backstop is there for a model request
// that never answers at all, and the one sentence it must never say is that the work finished.
// It carries what was being awaited, so the reason reaches whoever logs it. The bound is stated
// by the sender, which is also what lets this test finish in 60ms.
func TestSendAwaitingGivesUpAtTheBoundTheSenderStated(t *testing.T) {
	c := NewSilentClient()
	_, err := c.SendAwaiting(context.Background(), map[string]any{"type": "compact"}, "compaction", Milliseconds(60))
	if !errors.Is(err, ErrAwaitingCeiling) {
		t.Fatalf("the backstop returned %v, want ErrAwaitingCeiling", err)
	}
	if !strings.Contains(err.Error(), "compaction") {
		t.Fatalf("the give-up lost what it was waiting for: %v", err)
	}
}

// TestQuickReadGivesUpAtItsOwnBound keeps the other class honest: a read of state that is never
// answered really is a client not working, and it must still be named. The bound is handed to the
// one wait both classes share, so the test names its own instead of sitting through the 120s a
// production read is held to.
func TestQuickReadGivesUpAtItsOwnBound(t *testing.T) {
	c := NewSilentClient()
	_, err := c.awaitReply(context.Background(), map[string]any{"type": "get_state"}, Milliseconds(60).duration(), ErrRPCTimeout, "")
	if !errors.Is(err, ErrRPCTimeout) {
		t.Fatalf("a read that was never answered returned %v, want ErrRPCTimeout", err)
	}
}

// TestCallerDeadlineKeepsTheTwoClassesApart is the seam the whole change rests on. When the
// caller's own deadline passes first, a read still counts as the client not answering — the
// bridge replaces a client that answers nothing inside the window it was given, which is what
// withFreshClient does — while a wait on the agent's work counts as the caller giving up, and
// must not be mistaken for a client failure. That mistake is what replaced a client sitting
// inside a compaction, and a compaction that is cut appends nothing.
func TestCallerDeadlineKeepsTheTwoClassesApart(t *testing.T) {
	c := NewSilentClient()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()

	_, quickErr := c.Send(ctx, map[string]any{"type": "get_state"})
	if !errors.Is(quickErr, ErrRPCTimeout) {
		t.Fatalf("a read the caller outlived returned %v, want it to still count as not answered", quickErr)
	}
	if !errors.Is(quickErr, context.DeadlineExceeded) {
		t.Fatalf("a read the caller outlived lost the caller's reason: %v", quickErr)
	}

	_, awaitingErr := c.SendAwaiting(ctx, map[string]any{"type": "prompt", "message": "hello"}, "prompt preflight", Minutes(30))
	if !errors.Is(awaitingErr, context.DeadlineExceeded) {
		t.Fatalf("a wait the caller outlived returned %v, want the caller's reason alone", awaitingErr)
	}
	if errors.Is(awaitingErr, ErrAwaitingCeiling) {
		t.Fatalf("a caller's deadline was reported as the work being given up: %v", awaitingErr)
	}
}
