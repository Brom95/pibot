package pi

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestRaiseDiagnosisShapes is the reading the change asks for: the three shapes a readiness probe of a
// raise can meet, read off real harness processes driven into them in a scratch working directory - a
// process that has exited, one alive and silent on the channel, and one alive and producing frames that
// are not the reply the probe asked for. It measures the wait each state read cost and the sentence
// whatTheProcessDid answered; it guards nothing and writes nothing outside the scratch directory.
//
// It starts real pi processes, so it runs only when asked for:
//
//	PIBOT_RAISE_PROBE=1 go test ./internal/agent/pi -run TestRaiseDiagnosisShapes -v -count=1
func TestRaiseDiagnosisShapes(t *testing.T) {
	if os.Getenv("PIBOT_RAISE_PROBE") == "" {
		t.Skip("drives real pi processes into the three failed-raise shapes; set PIBOT_RAISE_PROBE=1 to run it")
	}
	ctx := context.Background()

	// Shape 1: the process is gone. The bridge's own read fails at once, not at the end of the bound,
	// which is the difference a retry policy has to know about.
	t.Run("a harness whose process has exited", func(t *testing.T) {
		cli := startScratch(t, ctx)
		raised := time.Now()
		live, liveUsable := answersAStateRead(ctx, cli, time.Since(raised), quickReadWait)
		t.Logf("before the kill - %s (usable: %v)", live, liveUsable)
		pid := processPid(cli)
		if pid <= 0 {
			t.Fatalf("no process behind this client to end")
		}
		if err := syscall.Kill(-pid, syscall.SIGKILL); err != nil {
			t.Fatalf("kill the group of pid %d: %v", pid, err)
		}
		waitForExit(t, cli, 5*time.Second)
		attempt, attemptUsable := answersAStateRead(ctx, cli, time.Since(raised), quickReadWait)
		t.Logf("shape exited - %s (usable: %v)", attempt, attemptUsable)
		if !strings.Contains(attempt.observed, "exited") {
			t.Errorf("the reading did not name an exited process: %q", attempt.observed)
		}
		if attempt.took > 2*time.Second {
			t.Errorf("a dead process was waited on for %s, so the bound is paying for a wait it cannot change", attempt.took)
		}
	})

	// Shape 2: the process stands there and answers nothing on the channel. This is the shape that
	// spends the whole bound, and the shape a second fresh process is the answer to.
	t.Run("a harness alive and silent on the channel", func(t *testing.T) {
		cli := startScratch(t, ctx)
		raised := time.Now()
		live, liveUsable := answersAStateRead(ctx, cli, time.Since(raised), quickReadWait)
		t.Logf("before the stop - %s (usable: %v)", live, liveUsable)
		pid := processPid(cli)
		if pid <= 0 {
			t.Fatalf("no process behind this client to stop")
		}
		if err := syscall.Kill(-pid, syscall.SIGSTOP); err != nil {
			t.Fatalf("stop the group of pid %d: %v", pid, err)
		}
		t.Cleanup(func() { _ = syscall.Kill(-pid, syscall.SIGCONT) })
		attempt, attemptUsable := answersAStateRead(ctx, cli, time.Since(raised), quickReadWait)
		t.Logf("shape alive and silent - %s (usable: %v)", attempt, attemptUsable)
		if !strings.Contains(attempt.observed, "alive and the channel answered with nothing") {
			t.Errorf("the reading did not name a silent process: %q", attempt.observed)
		}
		_ = syscall.Kill(-pid, syscall.SIGCONT)
		if err := cli.Stop(ctx); err != nil {
			t.Logf("stop after the resume: %v", err)
		}
	})

	// Shape 3: the process is alive and the channel carries frames that are not the reply the probe
	// asked for. Frames are made real here: the harness is sent commands it does not know and answers
	// them, then it is stopped so the state read the probe asked for cannot be answered.
	t.Run("a harness alive and answering frames that are not the reply", func(t *testing.T) {
		cli := startScratch(t, ctx)
		raised := time.Now()
		live, liveUsable := answersAStateRead(ctx, cli, time.Since(raised), quickReadWait)
		t.Logf("before the frames - %s (usable: %v)", live, liveUsable)
		pid := processPid(cli)
		if pid <= 0 {
			t.Fatalf("no process behind this client to stop")
		}
		for i := 0; i < 3; i++ {
			frame, _ := json.Marshal(map[string]any{"type": "no-such-command-" + fmt.Sprint(i), "id": "scratch-" + fmt.Sprint(i)})
			if _, err := cli.stdin.Write(append(frame, byte('\n'))); err != nil {
				t.Fatalf("write the unknown command: %v", err)
			}
		}
		time.Sleep(400 * time.Millisecond)
		if err := syscall.Kill(-pid, syscall.SIGSTOP); err != nil {
			t.Fatalf("stop the group of pid %d: %v", pid, err)
		}
		t.Cleanup(func() { _ = syscall.Kill(-pid, syscall.SIGCONT) })
		attempt, attemptUsable := answersAStateRead(ctx, cli, time.Since(raised), quickReadWait)
		frames, exited, tail := cli.ChannelState()
		t.Logf("shape alive with other frames - %s (usable: %v, frames read: %d, exited: %v, stderr tail: %q)", attempt, attemptUsable, frames, exited, tail)
		if !strings.Contains(attempt.observed, "the channel produced") {
			t.Errorf("the reading did not name the frames it saw: %q", attempt.observed)
		}
		_ = syscall.Kill(-pid, syscall.SIGCONT)
		if err := cli.Stop(ctx); err != nil {
			t.Logf("stop after the resume: %v", err)
		}
	})
}

// startScratch raises one real harness in a scratch working directory, with its own session directory so
// the measurement leaves no session record behind in the machine's own records.
func startScratch(t *testing.T, ctx context.Context) *Client {
	t.Helper()
	dir := t.TempDir()
	cli, err := Start(ctx, "", []string{"--session-dir", dir}, dir)
	if err != nil {
		t.Fatalf("the harness never started: %v", err)
	}
	t.Cleanup(func() { _ = cli.Stop(context.WithoutCancel(ctx)) })
	return cli
}

func processPid(cli *Client) int {
	if cli == nil || cli.cmd == nil || cli.cmd.Process == nil {
		return -1
	}
	return cli.cmd.Process.Pid
}

func waitForExit(t *testing.T, cli *Client, bound time.Duration) {
	t.Helper()
	deadline := time.Now().Add(bound)
	for time.Now().Before(deadline) {
		if _, exited, _ := cli.ChannelState(); exited {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Logf("the process was not reported gone within %s", bound)
}
