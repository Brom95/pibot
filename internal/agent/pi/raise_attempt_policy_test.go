package pi

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

// Row 2 of a-blocked-wake-up-asks-again-before-it-names-the-block. Measured 2026-11-27 by driving real
// harness processes (internal/agent/pi/raise_diagnosis_shapes_test.go): a fresh harness answers its first
// state read in 586ms, 588ms and 591ms, while a read asked of a process that had already been ended waited
// the whole 15s bound - 15.000452142s for a process that had been gone for well under a second. A raise
// that is giving up therefore spends its second bound on a process that was started seconds ago and either
// answers at once or answers never, and a probe of a process the client already knows is gone waits for a
// reply that cannot exist.

func writeSilentHarness(t *testing.T, dir string, body string) string {
	t.Helper()
	path := filepath.Join(dir, "silent-harness.sh")
	if err := os.WriteFile(path, []byte("#!/bin/sh" + "\n" + body + "\n"), 0o755); err != nil {
		t.Fatalf("write the harness: %v", err)
	}
	return path
}

// A readiness read asked of a process the client knows is gone answers at once, with the shape named.
func TestRaiseReadOfAGoneProcessEndsAtOnce(t *testing.T) {
	dir := t.TempDir()
	cli, err := Start(context.Background(), writeSilentHarness(t, dir, "exit 1"), nil, dir)
	if err != nil {
		t.Fatalf("start the harness: %v", err)
	}
	defer func() { _ = cli.Stop(context.WithoutCancel(context.Background())) }()
	if !waitUntilGone(cli, 2*time.Second) {
		t.Fatal("the client never reported the process gone, so this test cannot ask it for a read")
	}
	const bound = 2 * time.Second
	started := time.Now()
	attempt, usable := answersAStateRead(context.Background(), cli, 0, bound)
	took := time.Since(started)
	t.Logf("the read of a process known gone answered in %s: %s", took.Round(time.Millisecond), attempt)
	if usable {
		t.Fatal("a read of a process that had exited was reported as a usable one")
	}
	if !strings.Contains(attempt.observed, "exited") {
		t.Errorf("the reading does not name the exited process: %q", attempt.observed)
	}
	if took >= bound/2 {
		t.Errorf("a process known gone was waited on for %s of a %s bound; the answer was already known", took.Round(time.Millisecond), bound)
	}
}

// The second readiness read - the one asked of a process the raise just started - is bounded by what a
// healthy raise measured, and a raise that fails twice stops at two.
func TestRaiseAttemptPolicy(t *testing.T) {
	dir := t.TempDir()
	harness := writeSilentHarness(t, dir, "exec sleep 20")
	l := NewLauncher(harness, nil)
	l.probeWait = 400 * time.Millisecond
	l.freshProbeWait = 100 * time.Millisecond
	started := time.Now()
	err := l.Raise(context.Background(), contract.ConversationID("conv-attempt-policy"), dir, nil, nil)
	spent := time.Since(started)
	if err == nil {
		t.Fatal("a raise over a harness that answers nothing was reported as ready")
	}
	var failure errNoUsableRead
	if !errors.As(err, &failure) {
		t.Fatalf("the raise ended as %T, not errNoUsableRead: %v", err, err)
	}
	if len(failure.attempts) != 2 {
		t.Fatalf("the raise took %d readiness reads, want two: %s", len(failure.attempts), err)
	}
	second := failure.attempts[1].took
	t.Logf("the raise gave up after %s; first read %s, second read %s", spent.Round(time.Millisecond), failure.attempts[0].took.Round(time.Millisecond), second.Round(time.Millisecond))
	if second >= l.probeWait {
		t.Errorf("the second read of a freshly raised process waited %s, the first read's bound, rather than the %s a fresh harness was measured to need", second.Round(time.Millisecond), l.freshProbeWait)
	}
	if second < l.freshProbeWait {
		t.Errorf("the second read ended in %s, under the %s it was given", second.Round(time.Millisecond), l.freshProbeWait)
	}
	// The reader of a blocked wake-up has to be able to tell a read that ran out of its bound from a
	// read that was never given one, so each attempt names the wait it stood in.
	text := err.Error()
	for _, want := range []string{"given 400ms to answer", "given 100ms to answer"} {
		if !strings.Contains(text, want) {
			t.Errorf("the failure never names the bound a readiness read was given (%q): %q", want, text)
		}
	}
}

func waitUntilGone(cli *Client, bound time.Duration) bool {
	deadline := time.Now().Add(bound)
	for time.Now().Before(deadline) {
		if _, exited, _ := cli.ChannelState(); exited {
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return false
}
