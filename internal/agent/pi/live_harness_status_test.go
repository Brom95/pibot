package pi

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestLiveHarnessStatusReads reads the main statuses - get_state and get_session_stats - through the
// adapter's own client from the harness CLI the test names, so "the statuses read" is a measurement and
// not an assumption (row 4.1 of pibot-selects-its-agent-harness). It raises a real harness process, so
// it runs only when asked for:
//
//	PIBOT_LIVE_HARNESS=omp go test ./internal/agent/pi -run LiveHarnessStatusReads -v -count=1
//
// The harness must be installed and its CLI reachable - the same requirement the manager's probe places
// on a harness before it is chosen. A freshly raised process is given the same readiness window the
// manager's raise probe gives it before its first read is called a failure.
func TestLiveHarnessStatusReads(t *testing.T) {
	harness := os.Getenv("PIBOT_LIVE_HARNESS")
	if harness == "" {
		t.Skip("reads the main statuses from a live harness CLI; set PIBOT_LIVE_HARNESS=pi (or omp) to run it")
	}
	dir := t.TempDir()
	cli, err := Start(context.Background(), ResolveAgentCLI(harness, ""), nil, dir)
	if err != nil {
		t.Fatalf("the %q harness never started: %v", harness, err)
	}
	defer cli.Stop(context.Background())

	// get_state: the session reference the raise captures. A freshly raised process may still be
	// starting, so the read is polled within a readiness window before it is called a failure.
	ctx := context.Background()
	sessionPath, sessionID, err := readStateReady(ctx, cli)
	if err != nil {
		t.Fatalf("get_state from the %q harness failed: %v", harness, err)
	}
	if sessionPath == "" || sessionID == "" {
		t.Errorf("get_state from the %q harness answered no session reference: sessionFile=%q sessionId=%q", harness, sessionPath, sessionID)
	} else {
		t.Logf("get_state from %q: sessionFile=%q sessionId=%q", harness, sessionPath, sessionID)
	}

	// get_session_stats: the token figures the status line reads. A fresh harness holds no turns yet, so
	// the read is checked for answering, not for a non-zero figure.
	stats, err := cli.SessionStats(probeContext(ctx, quickReadWait))
	if err != nil {
		t.Fatalf("get_session_stats from the %q harness failed: %v", harness, err)
	}
	t.Logf("get_session_stats from %q: context %d/%d (%.1f%%), tokens in=%d out=%d total=%d, turns=%d, cost=%.4f",
		harness, stats.ContextUsed, stats.ContextWindow, stats.ContextPercent,
		stats.Input, stats.Output, stats.Total, stats.Turns, stats.Cost)
}

// readStateReady polls get_state within a readiness window and returns the session reference, so a
// freshly raised harness that answers slowly is still given the chance the manager gives it.
func readStateReady(ctx context.Context, cli *Client) (sessionPath, sessionID string, err error) {
	const total = 30 * time.Second
	deadline := time.Now().Add(total)
	for {
		sessionPath, sessionID, err = cli.SessionInfo(probeContext(ctx, 3*time.Second))
		if err == nil && sessionPath != "" {
			return sessionPath, sessionID, nil
		}
		if time.Now().After(deadline) {
			return sessionPath, sessionID, err
		}
		time.Sleep(250 * time.Millisecond)
	}
}
