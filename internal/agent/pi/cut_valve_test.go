package pi

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// Row 12.4 of `emergency-stop-for-runs`: the cut has a bound, and an agent that never answers inside it
// leaves the reader with a true sentence («the agent did not confirm») and a run that is still running.
// The valve is what makes that sentence cost something: the process this bridge owns for that
// conversation is ended, inside the same bound, and only that process.
//
// These tests run against real children, because the claim is about a process. The stand-in is the one
// the tree already uses for a dead agent (client_test.go, TestProcessExitReleasesWaiters): a shell script
// that ignores the `--mode rpc` arguments piCommand prepends and stays alive. The assertions then go to
// what an operating reader could check: how long the cut took, which error it came back as, whether a
// send waiting on the child learned that the child is gone, and whether a second child survived.

// standInPi starts a child that never answers anything, the way a pi wedged in a state it cannot leave
// never answers an end-of-turn request. The body is the script's own behaviour: the default ignores its
// arguments and waits to be ended.
func standInPi(t *testing.T, name, body string) *Client {
	t.Helper()
	dir := t.TempDir()
	script := filepath.Join(dir, name)
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatalf("write the stand-in pi: %v", err)
	}
	c, err := Start(context.Background(), script, nil, dir)
	if err != nil {
		t.Fatalf("start the stand-in pi: %v", err)
	}
	t.Cleanup(func() { _ = c.Stop(context.Background()) })
	if c.cmd == nil || c.cmd.Process == nil {
		t.Fatal("the stand-in pi has no process for the valve to work on")
	}
	return c
}

const aliveStandIn = "#!/bin/sh\nwhile :; do sleep 0.05; done\n"

// stubbornStandIn answers SIGTERM the way a wedged process does - not at all - so the escalation the
// valve keeps back from its own ceiling is what has to finish the job.
const stubbornStandIn = "#!/bin/sh\ntrap '' TERM\nwhile :; do sleep 0.05; done\n"

// aRunInFlight parks a send on the child, so the cut has a run to end. The wait is not a clock the test
// races: 300 ms lets the goroutine reach the pipe (`AGENTS.md`, "No real time in tests" allows exactly
// this), and the send's own bound is the ceiling of the assertion below, not a wait the test sits through.
func aRunInFlight(t *testing.T, c *Client) <-chan error {
	t.Helper()
	released := make(chan error, 1)
	go func() {
		_, err := c.SendAwaiting(context.Background(),
			map[string]any{"type": "prompt", "message": "the run the reader will stop"},
			"a run to cut", Minutes(5))
		released <- err
	}()
	time.Sleep(300 * time.Millisecond)
	return released
}

// processAlive answers whether this bridge still owns a live process. A reaped child answers ESRCH; a child the
// valve was not allowed to touch answers 0.
func processAlive(t *testing.T, c *Client) bool {
	t.Helper()
	return syscall.Kill(c.cmd.Process.Pid, 0) == nil
}

// TestARunThatIgnoresTheCutLosesTheProcessThisBridgeOwns is the valve open: the agent had the whole
// ceiling and never acknowledged, so the child this bridge owns is ended and the sender waiting on it
// learns that from the death itself (ErrProcessGone), which is the release the compaction change built.
// The cut still comes back as the unacknowledged fact - the agent never said the run ended, and a kill
// this bridge performed does not put words in its mouth.
func TestARunThatIgnoresTheCutLosesTheProcessThisBridgeOwns(t *testing.T) {
	c := standInPi(t, "wedged-pi.sh", aliveStandIn)
	released := aRunInFlight(t, c)

	ceiling := Milliseconds(600)
	start := time.Now()
	err := c.Cut(context.Background(), "the reader stopped the run", ceiling, true)
	elapsed := time.Since(start)

	if !errors.Is(err, ErrCutUnacknowledged) {
		t.Fatalf("the cut of an agent that never answered returned %v, want the unacknowledged fact", err)
	}
	if elapsed > time.Duration(ceiling)+300*time.Millisecond {
		t.Fatalf("the cut answered %v after a ceiling of %v: the valve added time to the bound instead of taking it back from the ceiling", elapsed, time.Duration(ceiling))
	}

	select {
	case got := <-released:
		if !errors.Is(got, ErrProcessGone) {
			t.Fatalf("the send waiting on the ended child returned %v, want ErrProcessGone: the run outlived its own process", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("a sender is still waiting on a child the valve ended: the run kept its process")
	}
	if processAlive(t, c) {
		t.Fatalf("the process the valve was asked to end (pid %d) is still alive", c.cmd.Process.Pid)
	}
}

// TestAClosedValveLeavesTheAgentsProcessStanding is the same cut with the valve shut - the shape a
// session mid-compaction is in, where eleven minutes of local work stand behind the process and a
// reader's stop is not a licence to throw them away. The fact is still named; nothing else is done.
func TestAClosedValveLeavesTheAgentsProcessStanding(t *testing.T) {
	c := standInPi(t, "compacting-pi.sh", aliveStandIn)
	released := aRunInFlight(t, c)

	err := c.Cut(context.Background(), "the reader stopped the run mid-compaction", Milliseconds(400), false)
	if !errors.Is(err, ErrCutUnacknowledged) {
		t.Fatalf("the cut returned %v, want the unacknowledged fact", err)
	}
	if !processAlive(t, c) {
		t.Fatalf("a closed valve ended the child (pid %d) it was not authorised to touch", c.cmd.Process.Pid)
	}

	// The run is still there too: the bridge said «not confirmed», not «ended», and it means the first.
	select {
	case got := <-released:
		t.Fatalf("the run's own send came back as %v while the valve was shut: the shut valve still ended the run", got)
	case <-time.After(300 * time.Millisecond):
	}

	// Retiring the client is what ends the child here, and that is a different door with its own reason.
	if err := c.Stop(context.Background()); err != nil {
		t.Fatalf("stop the stand-in pi: %v", err)
	}
	select {
	case got := <-released:
		// Which of the two named ends arrives is a race this bridge does not settle and need not: Stop
		// asks the child's group to end before it sweeps the senders waiting on it, so the exit goroutine's
		// ErrProcessGone and Stop's own ErrStopped can win in either order. Both say the same thing the
		// reader is owed - the client this sender waited on is gone - and `sendPrompt` replaces the client
		// on either. What this test owns is that neither of them came from the valve.
		if !errors.Is(got, ErrStopped) && !errors.Is(got, ErrProcessGone) {
			t.Fatalf("a send released by a retirement returned %v, want one of the two named ends (ErrStopped, ErrProcessGone)", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("a sender outlived the retirement of the client it was waiting on")
	}
}

// TestTheValveEndsOnlyTheConversationItWasAskedAbout is the row's boundary drawn in processes: two
// children, one cut. The other conversation's agent is not in this bridge's reach, and the sender
// waiting on it is still waiting when the first cut is done - which is also the drain's promise that an
// unnamed chat keeps its ordinary wait.
func TestTheValveEndsOnlyTheConversationItWasAskedAbout(t *testing.T) {
	cutThis := standInPi(t, "cut-me.sh", aliveStandIn)
	letBe := standInPi(t, "let-be.sh", aliveStandIn)
	cutReleased := aRunInFlight(t, cutThis)
	letBeReleased := aRunInFlight(t, letBe)

	if err := cutThis.Cut(context.Background(), "the reader stopped this run", Milliseconds(600), true); !errors.Is(err, ErrCutUnacknowledged) {
		t.Fatalf("the cut returned %v, want the unacknowledged fact", err)
	}

	if !processAlive(t, letBe) {
		t.Fatalf("the valve reached another conversation's agent process (pid %d)", letBe.cmd.Process.Pid)
	}
	select {
	case got := <-letBeReleased:
		t.Fatalf("the other conversation's run was ended as %v: one chat's emergency became another chat's cut", got)
	case <-time.After(300 * time.Millisecond):
	}

	select {
	case got := <-cutReleased:
		if !errors.Is(got, ErrProcessGone) {
			t.Fatalf("the cut conversation's send returned %v, want ErrProcessGone", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the conversation the reader named is still waiting on a child the valve ended")
	}
}

// TestAChildThatIgnoresTheAskGetsTheHardSignalInsideTheRoomItWasGiven checks the accounting of the room
// the valve keeps back: a child that does not answer SIGTERM is escalated, and the whole cut - the
// acknowledgement wait included - still lands inside the ceiling the caller named.
func TestAChildThatIgnoresTheAskGetsTheHardSignalInsideTheRoomItWasGiven(t *testing.T) {
	c := standInPi(t, "stubborn-pi.sh", stubbornStandIn)
	released := aRunInFlight(t, c)

	ceiling := Milliseconds(900)
	start := time.Now()
	err := c.Cut(context.Background(), "the reader stopped a run in a wedged agent", ceiling, true)
	elapsed := time.Since(start)

	if !errors.Is(err, ErrCutUnacknowledged) {
		t.Fatalf("the cut returned %v, want the unacknowledged fact", err)
	}
	if elapsed > time.Duration(ceiling)+300*time.Millisecond {
		t.Fatalf("escalating past an ignored SIGTERM took %v against a ceiling of %v: the room was added to the bound, not taken from it",
			elapsed, time.Duration(ceiling))
	}
	select {
	case got := <-released:
		if !errors.Is(got, ErrProcessGone) {
			t.Fatalf("the send waiting on the escalated child returned %v, want ErrProcessGone", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("a child that ignored SIGTERM outlived the room the valve kept back for exactly this")
	}
}
