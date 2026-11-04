package pi

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Row 13.5 of layered-module-architecture asks why a stop leaves agent children behind, and the
// answer here is measured on this machine rather than assumed.
//
// The children are group leaders of their own. ps -eo pid,ppid,pgid,args on 2026-11-04 showed ripwire
// at pid 2775389 with ppid 2775358 and pgid 2775389, and npm exec duckduckgo-websearch at pid 2775390
// with its own pgid 2775390 (its sh -c wrapper and node inherit that group). So the group the adapter
// kills (client.go:105-110: Setpgid plus Kill(-pid, SIGKILL)) does not contain them, because pi starts
// its MCP servers detached, each in a group of its own.
//
// pi ends those children itself when it is asked politely. rpc-mode.js:275-287 installs a SIGTERM and
// SIGHUP handler whose first act is killTrackedDetachedChildren(), followed by a shutdown that reaches
// runtimeHost.dispose() (rpc-mode.js:585-595). A SIGKILL never gives pi that chance, and Client.Stop
// (client.go:254-266) together with cmd.Cancel (:107-111) is exactly that SIGKILL. The journal shows
// the result on every stop job of 2026-11-04 - 13:11:37, 13:17:28, 17:17:57, 17:28:54 and again at
// 17:50:20 after the CloseAll fix - each carrying "Killing process ... (ripwire) with signal SIGKILL"
// and the same for duckdu, sh and node-MainThread: systemd finishing what the daemon left open.

// TestAStopLetsTheChildEndItsOwnChildren states the ask the adapter has to answer: ending a pi
// instance gives that instance the chance to close what it spawned, and only then reaches for the hard
// signal. It fails while Stop sends SIGKILL straight away, because the detached grandchild outlives
// the child that spawned it.
func TestAStopLetsTheChildEndItsOwnChildren(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "child.sh")
	pidFile := filepath.Join(dir, "grandchild.pid")
	// A child that starts a process in a group of its own - the shape of an MCP server pi starts - and
	// ends that process when it is asked politely, which is what pi own SIGTERM handler does.
	body := "#!/bin/sh\nsetsid sleep 300 &\ngrand=$!\necho $grand > " + pidFile + "\ntrap 'kill $grand 2>/dev/null; exit 0' TERM\nwait\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatalf("the child script cannot be written: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	client, err := Start(ctx, script, nil, dir)
	if err != nil {
		t.Fatalf("the child could not be started: %v", err)
	}

	grand := 0
	deadline := time.Now().Add(5 * time.Second)
	for grand == 0 && time.Now().Before(deadline) {
		raw, err := os.ReadFile(pidFile)
		if err == nil && strings.TrimSpace(string(raw)) != "" {
			var pid int
			if _, scanErr := fmt.Sscanf(strings.TrimSpace(string(raw)), "%d", &pid); scanErr == nil {
				grand = pid
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	if grand == 0 {
		t.Fatal("the child never reported the process it started in its own group")
	}

	if err := client.Stop(context.Background()); err != nil {
		t.Fatalf("Stop: %v", err)
	}

	if alive(grand) {
		t.Fatalf("the process the child started (pid %d, its own group) is still running after Stop: a SIGKILL to the child group cannot reach it, and nothing closes it but the supervisor", grand)
	}
}

// alive reports whether the process still exists as a running one. A zombie entry is not alive: a
// killed child waiting to be reaped is not a process anyone can still work for.
func alive(pid int) bool {
	raw, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "stat"))
	if err != nil {
		return false
	}
	fields := strings.Fields(string(raw))
	if len(fields) < 3 {
		return false
	}
	return fields[2] != "Z"
}
