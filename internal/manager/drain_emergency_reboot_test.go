package manager

// Section 6 of restart-ends-the-host-and-stop-ends-the-bridge: the reader's rule, said on 2026-11-16 after a
// restart he asked for stood 6m51s and had to be killed - "the /reboot command must restart the service under any
// circumstances and without any drain". The code came close: RequestReboot (drain.go:728) spends no grace and no
// window, yet answers RestartDuringShutdown when a drain is already underway, and the only door a real deployment
// has refuses when the recorded directory cannot hold a rebuild. In both cases the emergency control does nothing.

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// nowCapableDoor is the door of a deployment that can also do what an emergency asks: restart the service on the
// artifact already installed, without building anything. The capability is optional in the interface, so a door
// that only knows RequestRestart keeps answering the ordinary control.
type nowCapableDoor struct {
	recordingRestartDoor
	mu       sync.Mutex
	nowCalls []contract.StopCause
}

func (d *nowCapableDoor) RequestRestartNow(_ context.Context, cause contract.StopCause) error {
	d.mu.Lock()
	d.nowCalls = append(d.nowCalls, cause)
	d.mu.Unlock()
	return nil
}

func (d *nowCapableDoor) nowCount() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.nowCalls)
}

// fDriverCut reads how many turns the driver was asked to end, through the same seam the drain fixture uses.
func fDriverCut(d *cutRunDriver) int { return d.cutCount() }

var _ agent.RestartDoor = (*nowCapableDoor)(nil)

// TestAnEmergencyRebootAskedDuringADrainIsNotRefused states the reader's rule in the circumstance the code
// refuses today. A drain is underway - the ordinary leaving that a stop began - and the reader asks for the service
// back now. The ask supersedes that leaving rather than being turned away by it: the door is asked once, in the
// form that does not build, no turn is politely cut on top of the drain's own order, and the journal names the
// drain that was standing.
func TestAnEmergencyRebootAskedDuringADrainIsNotRefused(t *testing.T) {
	logs := captureLog(t)
	runs := &RunLedger{}
	windows := &DeliveryWindows{}
	driver := &cutRunDriver{}
	door := &nowCapableDoor{}
	d := NewDrain(runs, windows, &fakeDrainChat{}, drainWindow, driver, door)

	runs.OpenRun(drainTestChat, drainTestSession, time.Now())
	windows.Set(drainTestChat, true)
	d.Begin()

	outcome, err := d.RequestReboot(context.Background(), drainTestChat, contract.StopCause("the reader asked for the daemon back now"))
	if err != nil {
		t.Fatalf("RequestReboot returned %v, want the emergency ask answered as a value", err)
	}
	if outcome != RestartIssued {
		t.Fatalf("outcome = %v, want RestartIssued: a drain already underway is not a reason the emergency control may refuse: %q", outcome, logs.String())
	}
	if got := door.nowCount(); got != 1 {
		t.Fatalf("the emergency ask asked the door for the restart that builds %d time(s); the emergency wants the service back on what is installed: %q", got, logs.String())
	}
	if got := door.calls(); got != 0 {
		t.Fatalf("the emergency ask also asked the ordinary door %d time(s): one leaving per ask, and the emergency is the one that must not wait for a build", got)
	}
	if got := fDriverCut(driver); got != 0 {
		t.Fatalf("the emergency path cut %d turn(s): a reboot spends no grace and no cut bound, it only closes the record", got)
	}
	if countLines(logs, "supersedes the drain this process is already doing") != 1 {
		t.Fatalf("the drain that was standing when the emergency ask arrived was not named in the journal: %q", logs.String())
	}
}
