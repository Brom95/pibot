package pi

import (
	"context"
	"strings"
	"testing"
	"time"
)

// A raise that gives up owes its reader more than the sentence "answered no usable read of itself, twice".
// That sentence cannot say which read was asked, what it answered, or how long each attempt took - and a
// probe that throws away the answer it got is not evidence about the harness (row 2.1 of
// the-self-restart-wake-up-opens-its-session, measured 2026-11-20: a fresh host answers the state read at
// +441ms in a bare directory, +624ms over the largest session record on this machine and +837ms over this
// repository, so the failure is not a slow read and not an unreadable one).
func TestRaiseFailureNamesTheReadItAsked(t *testing.T) {
	dir := t.TempDir()
	l := &Launcher{cliPath: "/bin/false"}
	start := func(ctx context.Context, cliPath string, args []string, cwd string) (*Client, error) {
		return Start(ctx, cliPath, args, cwd)
	}

	started := time.Now()
	_, err := l.raiseReady(context.Background(), start, dir)
	if err == nil {
		t.Fatal("a raise over a process that answers nothing was reported as ready")
	}
	text := err.Error()
	t.Logf("the raise gave up after %s with: %s", time.Since(started).Round(time.Millisecond), text)

	// The read the probe asked, named.
	if !strings.Contains(text, "get_state") {
		t.Errorf("the failure names no state read: %q carries no get_state, so a reader cannot tell which read the probe asked", text)
	}
	// What each attempt answered or errored with.
	if !strings.Contains(text, "the read get_state failed") && !strings.Contains(text, "answered with no session file") {
		t.Errorf("the failure quotes no answer or error of a probe: %q", text)
	}
	// How long each attempt took and when it was asked, so a read that answers late and a process that
	// died at once are told apart.
	if !strings.Contains(text, "probe asked at") || !strings.Contains(text, "answered in") {
		t.Errorf("the failure carries no timing for the probes: %q", text)
	}
	for _, want := range []string{"attempt 1", "attempt 2"} {
		if !strings.Contains(text, want) {
			t.Errorf("the failure names %s of the two probes it made: %q", want, text)
		}
	}
}
