package app

// Rows 6.2 and 6.3 of restart-ends-the-host-and-stop-ends-the-bridge. The rule is the reader's, said on
// 2026-11-16 after the restart he asked for stood 6m51s and had to be killed: the emergency control must bring
// the service back in any circumstance, and it must not spend a drain or a build doing it. Every case here
// stands on the transientUnitStarter seam, which records what was asked of the init system: no test run can
// restart a live service, and that is why the seam exists.

import (
	"bytes"
	"context"
	"log"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// joinedRestartOnly is the emergency request in the one-line form a reader would recognise: the argv of the
// program named, with no shell in front of it.
func joinedRestartOnly() string { return strings.Join(restartOnlyArgv(), " ") }

// captureAppLog sends the process log into a buffer for the duration of one test, so a case can read the
// sentence the deployment leaves in the journal rather than guess at it.
func captureAppLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	buf := &bytes.Buffer{}
	previous := log.Default()
	writer := log.Writer()
	flags := log.Flags()
	log.SetOutput(buf)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(writer)
		log.SetFlags(flags)
		_ = previous
	})
	return buf
}

// TestTheEmergencyRebootRestartScript states the two halves of the split: the emergency asks the init system
// for the service and nothing else, and the ordinary control still carries the rebuild its promise is about.
func TestTheEmergencyRebootRestartScript(t *testing.T) {
	emergency := joinedRestartOnly()
	if !strings.Contains(emergency, "systemctl --user restart") {
		t.Fatalf("the emergency control does not ask the init system for the service: %q", emergency)
	}
	if strings.Contains(emergency, "go build") {
		t.Fatalf("the emergency control spends a build: %q - the service must come back on the artifact installed", emergency)
	}
	if strings.Contains(emergency, ";") || strings.Contains(emergency, "&&") || strings.Contains(emergency, "|") {
		t.Fatalf("the emergency path composes a shell command instead of naming one: %q", emergency)
	}

	ordinary := strings.Join(rebuildArgv("/home/brom/storage/Projects/personal/pibot", "/home/brom/.local/bin/pibot"), " ")
	if !strings.Contains(ordinary, "go build") || !strings.Contains(ordinary, "systemctl --user restart") {
		t.Fatalf("the ordinary control lost its rebuild or its restart: %q", ordinary)
	}
	// The directory is an argument, never text folded into a command: a path that carries shell metacharacters
	// must reach bash as one value.
	if strings.Contains(ordinary, "cd \"$1\"") == false {
		t.Fatalf("the rebuild path folds the directory into the script instead of passing it as $1: %q", ordinary)
	}
}

// TestAnEmergencyRebootOverAnUnrebuildableDeploymentStillStartsTheUnit answers the deployment that recorded no
// directory a rebuild can happen in. The ordinary control refuses it, and rightly so: its promise is a rebuilt
// binary. The emergency control has no such promise, so it asks for the service on the artifact installed.
func TestAnEmergencyRebootOverAnUnrebuildableDeploymentStillStartsTheUnit(t *testing.T) {
	logs := captureAppLog(t)
	var units []string
	var asked []string
	previous := transientUnitStarter
	transientUnitStarter = func(_ context.Context, unit string, argv []string) (string, error) {
		units = append(units, unit)
		asked = append(asked, strings.Join(argv, " "))
		return "", nil
	}
	defer func() { transientUnitStarter = previous }()

	door := restartDoor{dir: "/nowhere/that/could/hold/a/checkout"}
	if err := door.RequestRestart(context.Background(), contract.StopCause("the reader asked for a rebuild")); err == nil {
		t.Fatal("the ordinary control promised a rebuild it could not perform: the refusal must stay")
	}

	if err := door.RequestRestartNow(context.Background(), contract.StopCause("the reader asked for the daemon back now")); err != nil {
		t.Fatalf("the emergency control refused a deployment it cannot rebuild: %v", err)
	}
	if len(units) != 1 || !strings.HasPrefix(units[0], "pibot-reboot-") {
		t.Fatalf("the emergency control started %v, want one transient pibot-reboot unit", units)
	}
	if len(asked) != 1 || asked[0] != joinedRestartOnly() {
		t.Fatalf("the emergency unit was asked for %q, want the restart-only command", asked)
	}
	if !strings.Contains(logs.String(), "the binary was NOT rebuilt") {
		t.Fatalf("the journal did not say which binary the reader is getting back: %q", logs.String())
	}
}
