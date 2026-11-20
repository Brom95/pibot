package manager

// Row 2.2 of the-self-restart-wake-up-opens-its-session. A self-restart whose fresh host answers no usable
// read leaves this conversation with a debt and no word: measured live on 2026-11-20, the wake-ups of
// 14:54:31 and 15:11:14 both ended at selfwake.go:514-519 - the raise error was logged, the debt put back
// owed, and the chat sat silent until its reader typed. A failure the conversation never hears is a failure
// the reader discovers by noticing that nothing answers him.

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// blockedHarness answers the raise the way the adapter answers it when a fresh harness will not say which
// session it is on: the read is named and each attempt is quoted, which is what row 2.1 put into
// errNoUsableRead (internal/agent/pi/live.go).
type blockedHarness struct{ err error }

func (h blockedHarness) Raise(ctx context.Context, conv contract.ConversationID, dir string, reports agent.RunNotices, asks agent.DialogHost) error {
	return h.err
}

func (h blockedHarness) Release(ctx context.Context, conv contract.ConversationID) error { return nil }

func (h blockedHarness) Revive(ctx context.Context, conv contract.ConversationID) error { return nil }

func TestAWakeUpWhoseRaiseFailedSaysSoToTheConversation(t *testing.T) {
	logs := captureLog(t)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("PIBOT_SYSTEMD_UNIT", "pibot.service")
	t.Setenv("PIBOT_RESTART_CONTROL", "systemctl --user restart pibot.service")
	dir := "/media/brom/storage/Projects/personal/pibot"
	asked := time.Now().Add(-90 * time.Second)
	ask := "читатель выбрал «перезапусти host сейчас»"
	raiseErr := errors.New("the harness raised for " + dir + " answered no usable read of itself, twice; " +
		"attempt 1 - probe asked at +0s and answered in 0s: the read get_state failed: pi process exited while " +
		"the request was waiting")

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
			if ev.Kind != contract.AgentReport || ev.Block == nil {
				continue
			}
			report := ev.Block.Report
			if report.Kind != contract.ReportSelfRestartWakeBlocked {
				continue
			}
			if !strings.Contains(report.Detail, "get_state") {
				t.Fatalf("the blocked wake-up reached the chat without naming the read that failed: %+v", report)
			}
			if !strings.Contains(report.Control, "pibot.service") {
				t.Fatalf("the blocked wake-up reached the chat without the control the reader can pull: %+v", report)
			}
			if report.Elapsed < 90*time.Second {
				t.Fatalf("the blocked wake-up carries an age of %v, want at least the 90 s the ask has stood: %+v", report.Elapsed, report)
			}
			if countLines(logs, "unit pibot.service, the control is systemctl --user restart pibot.service") != 1 {
				t.Fatalf("the journal did not name the unit and the control either: %q", logs.String())
			}
			return
		case <-deadline:
			t.Fatalf("the conversation was never told the wake-up could not open its session: the journal was:\n%s", logs.String())
		}
	}
}
