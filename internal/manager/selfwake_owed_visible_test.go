package manager

// Row 3.2 of restart-ends-the-host-and-stop-ends-the-bridge. The reader spent 6m51s on 2026-11-16 waiting for a
// restart whose wake-up had been spent at the moment it was handed over: nothing in the conversation or the
// journal said that a wake-up was owed, how long it had stood, or what control he could pull instead. This test
// states both halves of what must be visible while a wake-up is owed and no run has been woken from it to a
// delivered ending: one line in the conversation carrying the age, and the journal carrying the unit and the
// control by name.

import (
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

func TestAWakeOwedToTheConversationNamesItsAgeAndTheDoorTheReaderHas(t *testing.T) {
	logs := captureLog(t)
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("PIBOT_SYSTEMD_UNIT", "pibot.service")
	t.Setenv("PIBOT_RESTART_CONTROL", "systemctl --user restart pibot.service")
	dir := "/media/brom/storage/Projects/personal/pibot"
	asked := time.Now().Add(-90 * time.Second)
	ask := "читатель выбрал «перезапусти host сейчас»"

	m := NewManager("", nil, "", 2)
	out := make(chan contract.Event, 8)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	writeSelfRestartMarker(t, dir, asked, 10*time.Minute, ask)
	m.noteSelfWake(convOf(21), owedSelfWake{Ask: ask, At: asked, Dir: dir})
	if _, held := m.takeSelfWake(convOf(21)); !held {
		t.Fatal("the drive did not take the wake-up it was owed")
	}

	// The run the wake-up opened reached the conversation with nothing, so the debt went back owed. Everything
	// row 3.2 asks for belongs to the wait that starts here.
	m.settleSelfWake(convOf(21), false)

	deadline := time.After(2 * time.Second)
	var owed *contract.Block
	for owed == nil {
		select {
		case ev := <-out:
			if ev.Kind == contract.AgentReport && ev.Block != nil && ev.Block.Report.Kind == contract.ReportSelfRestartWakeOwed {
				owed = ev.Block
			}
		case <-deadline:
			t.Fatalf("the conversation was never told a wake-up stood owed: the journal was:\n%s", logs.String())
		}
	}
	if owed.Report.Elapsed < 90*time.Second {
		t.Fatalf("the owed line carries an age of %v, want at least the 90 s the ask has stood: %+v", owed.Report.Elapsed, owed.Report)
	}
	if countLines(logs, "unit pibot.service, the control is systemctl --user restart pibot.service") != 1 {
		t.Fatalf("the owed wake-up did not name the unit and the control the reader can pull: %q", logs.String())
	}
}

// TestADeploymentThatRecordedNoControlStillNamesAUnit keeps the other half honest: a unit written before the
// installer recorded these two facts still gets a journal line the reader can act on, and the centre never
// invents the mechanism it is not allowed to know.
func TestADeploymentThatRecordedNoControlStillNamesAUnit(t *testing.T) {
	logs := captureLog(t)
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("PIBOT_SYSTEMD_UNIT", "")
	t.Setenv("PIBOT_RESTART_CONTROL", "")
	dir := "/media/brom/storage/Projects/personal/pibot"
	asked := time.Now().Add(-time.Minute)
	ask := "читатель выбрал «перезапусти host сейчас»"

	m := NewManager("", nil, "", 2)
	writeSelfRestartMarker(t, dir, asked, 10*time.Minute, ask)
	m.noteSelfWake(convOf(21), owedSelfWake{Ask: ask, At: asked, Dir: dir})
	if _, held := m.takeSelfWake(convOf(21)); !held {
		t.Fatal("the drive did not take the wake-up it was owed")
	}
	m.settleSelfWake(convOf(21), false)

	if countLines(logs, "unit pibot.service, the control is the restart of pibot.service through the unit manager") != 1 {
		t.Fatalf("a deployment with no recorded control named neither a unit nor a control: %q", logs.String())
	}
}
