package manager

// Row 1.2 of a-blocked-wake-up-names-the-process-it-could-not-read: the diagnosis a raise builds -
// the process it started and what that process was doing while each state read waited - has to reach
// the conversation, not stop at the journal line. The blocked wake-up report is the only place this
// centre shows that failure to the reader, so this test follows the error through the drive.

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

func TestABlockedWakeUpCarriesTheRaiseDiagnosisToTheConversation(t *testing.T) {
	_ = captureLog(t)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("PIBOT_SYSTEMD_UNIT", "pibot.service")
	t.Setenv("PIBOT_RESTART_CONTROL", "systemctl --user restart pibot.service")
	dir := "/media/brom/storage/Projects/personal/pibot"
	asked := time.Now().Add(-60 * time.Second)
	ask := "читатель выбрал «перезапусти host сейчас»"
	raiseErr := errors.New("the harness raised for " + dir + " answered no usable read of itself, twice " +
		"(started as pi --mode rpc in " + dir + "); " +
		"attempt 1 - probe asked at +0s and given 15s to answer, answered in 15.001s: the read get_state failed: pi rpc timeout: " +
		"the harness did not answer the read: context deadline exceeded; the process was alive and the channel answered with nothing; " +
		"attempt 2 - probe asked at +15.102s and given 8s to answer, answered in 8.002s: the read get_state failed: pi process exited " +
		"while the request was waiting; the process had exited")

	m := NewManager("", nil, "", 2)
	m.harness = blockedHarness{err: raiseErr}
	out := make(chan contract.Event, 8)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	writeSelfRestartMarker(t, dir, asked, 10*time.Minute, ask)
	m.noteSelfWake(convOf(21), owedSelfWake{Ask: ask, At: asked, Dir: dir})
	m.bindings.Ensure(21).BindDir(dir)
	m.driveSelfWake(21)

	deadline := time.After(2 * time.Second)
	for {
		select {
		case ev := <-out:
			if ev.Kind != contract.AgentReport || ev.Block == nil {
				continue
			}
			report := ev.Block.Report
			if report.Kind != contract.ReportSelfRestartWakeBlocked {
				continue
			}
			for _, want := range []string{"started as pi --mode rpc", "the process was alive and the channel answered with nothing", "the process had exited", "given 15s to answer", "given 8s to answer"} {
				if !strings.Contains(report.Detail, want) {
					t.Errorf("the blocked wake-up report drops %q: %q", want, report.Detail)
				}
			}
			return
		case <-deadline:
			t.Fatal("no blocked-wake-up report reached the conversation")
		}
	}
}
