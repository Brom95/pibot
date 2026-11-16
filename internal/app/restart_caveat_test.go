package app

// The door half of row 6.3 of restart-ends-the-host-and-stop-ends-the-bridge. The emergency path does not
// rebuild, and the conversation is entitled to know which binary it is getting back. The door is the only party
// that knows this about itself, so it says it once and every layer above carries the same words.

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

func TestEachRestartDoorSaysWhatItsEmergencyPathWillNotDo(t *testing.T) {
	previous := transientUnitStarter
	var started []string
	transientUnitStarter = func(_ context.Context, unit string, argv []string) (string, error) {
		started = append(started, unit+" "+strings.Join(argv, " "))
		return "", nil
	}
	defer func() { transientUnitStarter = previous }()

	cannotRebuild := restartDoor{dir: "/nowhere/that/could/hold/a/checkout"}
	line := cannotRebuild.RestartCaveat()
	if !strings.Contains(line, "not rebuilt") || !strings.Contains(line, "/nowhere/that/could/hold/a/checkout") {
		t.Fatalf("the door that cannot rebuild did not name the fact and its reason: %q", line)
	}

	usable := t.TempDir()
	if err := os.WriteFile(usable+"/go.mod", []byte("module example.test/pibot\n"), 0o644); err != nil {
		t.Fatalf("write a go.mod into the usable rebuild directory: %v", err)
	}
	canRebuild := restartDoor{dir: usable}
	line = canRebuild.RestartCaveat()
	if !strings.Contains(line, "not rebuilt") || !strings.Contains(line, "artifact already installed") {
		t.Fatalf("the door that could rebuild let the emergency path promise a build: %q", line)
	}

	// The deployment that recorded no directory at all is refused by /restart, whose promise is a rebuilt
	// binary, and answered by the emergency path, whose promise is the daemon.
	dead := unavailableRestartDoor{reason: errors.New("PIBOT_RESTART_PROJECT_DIR is not recorded")}
	if err := dead.RequestRestart(context.Background(), contract.StopCause("the operator asked for a rebuild")); err == nil {
		t.Fatal("the ordinary control answered a deployment it cannot rebuild with a restart it cannot perform")
	}
	if err := dead.RequestRestartNow(context.Background(), contract.StopCause("the reader asked for the daemon back now")); err != nil {
		t.Fatalf("the emergency control refused a deployment that only needs its service back: %v", err)
	}
	if len(started) != 1 || !strings.Contains(started[0], "systemctl --user restart") {
		t.Fatalf("the emergency path over an unrecorded deployment started %v, want one restart-only transient unit", started)
	}
	line = dead.RestartCaveat()
	if !strings.Contains(line, "not rebuilt") || !strings.Contains(line, "PIBOT_RESTART_PROJECT_DIR is not recorded") {
		t.Fatalf("the unrecorded deployment was not given its reason to hand the chat: %q", line)
	}
}
