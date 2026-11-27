package pi

import (
	"context"
	"strings"
	"testing"
	"time"
)

// Row 3 of a-blocked-wake-up-asks-again-before-it-names-the-block. Measured 2026-11-27 by driving a real
// harness (internal/agent/pi/raise_diagnosis_shapes_test.go): a process that had answered the probe and was
// then stopped was reported as "alive and the channel produced 2 lines, none of them the reply asked for" -
// the two lines were its answer to the earlier read. The sentence has to speak about the wait the probe
// stood in, because that is the difference between a process that never answers and one that stopped
// answering.
func TestRaiseDiagnosisNamesTheRead(t *testing.T) {
	t.Run("lines carried before the read waited are not blamed on the read", func(t *testing.T) {
		dir := t.TempDir()
		cli, err := Start(context.Background(), writeSilentHarness(t, dir, "exec sleep 20"), nil, dir)
		if err != nil {
			t.Fatalf("start the harness: %v", err)
		}
		defer func() { _ = cli.Stop(context.WithoutCancel(context.Background())) }()
		cli.DeliverLine(`{"type":"notice","event":"startup","id":"carried-before-1"}`)
		cli.DeliverLine(`{"type":"notice","event":"startup","id":"carried-before-2"}`)
		attempt, usable := answersAStateRead(context.Background(), cli, 0, 150*time.Millisecond)
		if usable {
			t.Fatal("a harness that answers nothing was reported as answering")
		}
		t.Logf("the reading: %s", attempt)
		if !strings.Contains(attempt.observed, "the channel answered with nothing") {
			t.Errorf("a silent process is described by lines the channel carried before the read was asked: %q", attempt.observed)
		}
	})

	t.Run("lines carried while the read waits are named", func(t *testing.T) {
		dir := t.TempDir()
		cli, err := Start(context.Background(), writeSilentHarness(t, dir, "exec sleep 20"), nil, dir)
		if err != nil {
			t.Fatalf("start the harness: %v", err)
		}
		defer func() { _ = cli.Stop(context.WithoutCancel(context.Background())) }()
		go func() {
			time.Sleep(40 * time.Millisecond)
			cli.DeliverLine(`{"type":"notice","event":"turn_started","id":"carried-during-1"}`)
		}()
		attempt, usable := answersAStateRead(context.Background(), cli, 0, 150*time.Millisecond)
		if usable {
			t.Fatal("a harness that answers nothing was reported as answering")
		}
		t.Logf("the reading: %s", attempt)
		if !strings.Contains(attempt.observed, "the channel produced 1 line") {
			t.Errorf("the reading does not name the line the channel produced while the read waited: %q", attempt.observed)
		}
	})
}
