package pi

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

// Rows 1.1 and 1.3 of a-blocked-wake-up-names-the-process-it-could-not-read: a raise that gives up
// names the process it started and, per attempt, what that process was doing while the state read
// waited. Measured 2026-11-25 on this machine: the two probes of a real wake-up both hit the 15s
// bound, and the failure said only «answered no usable read of itself, twice» - it could not say
// whether the process was alive, whether the channel produced anything, or what command was run.
// The same machine answers the first state read of a fresh raise at +450ms to +1.0s, so the missing
// thing is the diagnosis, not a wider bound.

func writeDummyHarness(t *testing.T, dir string, body string) string {
	t.Helper()
	path := filepath.Join(dir, "dummy-harness.sh")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatalf("write the dummy harness: %v", err)
	}
	return path
}

// Each case gives up fast: probeWait is the seam the raise bounds its own state reads with, and a
// unit test is not a place to sit through two 15-second production bounds.
func TestRaiseFailureNamesWhatTheProcessDid(t *testing.T) {
	cases := []struct {
		name string
		body string
		want string
	}{
		{"a process that went away", "exit 1", "the process had exited"},
		{"a process alive and silent on the channel", "exec sleep 20", "the process was alive and the channel answered with nothing"},
		{"a process alive and printing something that is not the reply", "while :; do echo '{\"type\":\"notice\",\"event\":\"startup\"}'; sleep 0.05; done", "none of them the reply asked for"},
	}
	for _, tc := range cases {
		dir := t.TempDir()
		harness := writeDummyHarness(t, dir, tc.body)
		l := NewLauncher(harness, nil)
		l.probeWait = 150 * time.Millisecond
		l.freshProbeWait = 150 * time.Millisecond
		start := time.Now()
		err := l.Raise(context.Background(), contract.ConversationID("conv-"+tc.name), dir, nil, nil)
		if err == nil {
			t.Fatalf("%s: a raise over %q was reported as ready", tc.name, tc.body)
		}
		text := err.Error()
		t.Logf("%s: the raise gave up after %s: %s", tc.name, time.Since(start).Round(time.Millisecond), text)
		if !strings.Contains(text, tc.want) {
			t.Errorf("%s: the failure never says %q: %q", tc.name, tc.want, text)
		}
	}
}

func TestRaiseFailureNamesTheProcessItStarted(t *testing.T) {
	dir := t.TempDir()
	harness := writeDummyHarness(t, dir, "exit 1")
	l := NewLauncher(harness, []string{"--thinking", "high"})
	l.probeWait = 150 * time.Millisecond
	l.freshProbeWait = 150 * time.Millisecond
	err := l.Raise(context.Background(), contract.ConversationID("conv-named"), dir, nil, nil)
	if err == nil {
		t.Fatal("a raise over a harness that answers nothing was reported as ready")
	}
	text := err.Error()
	if !strings.Contains(text, "started as "+harness) {
		t.Errorf("the failure names no command it started: %q", text)
	}
	if !strings.Contains(text, "--thinking high") {
		t.Errorf("the failure omits the arguments the harness was started with: %q", text)
	}
	if !strings.Contains(text, "in "+dir) {
		t.Errorf("the failure omits the directory the harness was started in: %q", text)
	}
}
