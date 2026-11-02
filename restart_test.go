package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// These tests belong to the mechanism at the composition root: the door that starts the unit which
// rebuilds the service, and the record it reads to know where a rebuild can happen at all. The bridge
// is tested where the chat is (internal/bot/restart_test.go); what is tested here is the half that
// could actually start something.

// A directory that carries no installer is not a rebuild. The door refuses before it starts anything,
// so a chat is never told "Restarting:" about a unit that could only fail — which is what the live
// deployment would do today, because the daemon's working directory
// (/media/brom/storage/Projects/personal) carries no installer.
func TestARebuildDirectoryWithoutAnInstallerIsRefused(t *testing.T) {
	empty := t.TempDir()

	err := restartDoor{dir: empty}.RequestRestart(context.Background(), contract.StopCause("a test asked for it"))

	if err == nil {
		t.Fatalf("a rebuild directory with no install.sh was accepted and a unit was started for it: %s", empty)
	}
	if !strings.Contains(err.Error(), "install.sh") {
		t.Fatalf("the refusal does not name what is missing: %v", err)
	}
}

// The rebuild happens in the directory the deployment recorded, and in no other. The installer records
// it in the unit it writes (PIBOT_RESTART_PROJECT_DIR); the working directory is never the rebuild
// target and never a fallback.
func TestTheRebuildDirectoryIsTheOneTheDeploymentRecorded(t *testing.T) {
	project := t.TempDir()
	plain := t.TempDir()
	if err := os.WriteFile(filepath.Join(project, "install.sh"), []byte("#!/usr/bin/env bash\nexit 0\n"), 0o755); err != nil {
		t.Fatalf("write the installer: %v", err)
	}

	dir, ok := resolveRestartProjectDir(func(string) string { return project })
	if !ok || dir != project {
		t.Fatalf("the recorded directory was not the rebuild target: ok=%v dir=%q", ok, dir)
	}

	if got, taken := resolveRestartProjectDir(func(string) string { return plain }); taken {
		t.Fatalf("a directory carrying no install.sh was taken as a rebuild target: %q", got)
	}

	// No record is never filled in with wherever the process happens to be working. That is exactly
	// the mistake this deployment shipped with.
	if got, taken := resolveRestartProjectDir(func(string) string { return "" }); taken || got != "" {
		t.Fatalf("the working directory was used as a fallback for a missing record: ok=%v dir=%q", taken, got)
	}
}

// A door that cannot rebuild refuses the same way at the settle point it was held to, so a held request
// is consumed with its refusal reported rather than left waiting for a settle that already happened.
func TestAHeldRestartOverAnUnusableRebuildDirectoryIsRefusedAtTheSettlePoint(t *testing.T) {
	plain := t.TempDir()

	err := restartDoor{dir: plain}.RequestRestart(context.Background(), contract.StopCause("the operator asked for it"))

	if err == nil {
		t.Fatal("a held restart was issued over a directory that cannot rebuild")
	}
	if !strings.Contains(err.Error(), "install.sh") {
		t.Fatalf("the refusal does not name what is missing: %v", err)
	}
}

// A deployment that recorded nothing gets a door that says so, and it says the same thing every time
// it is asked: a refusal that changes its story per request is a refusal a reader cannot act on.
func TestADoorForAnUnrecordedDeploymentRefusesPlainlyEveryTime(t *testing.T) {
	door := unavailableRestartDoor{reason: rebuildDirProblem("")}

	for i := 0; i < 2; i++ {
		err := door.RequestRestart(context.Background(), contract.StopCause("the operator asked for it"))
		if err == nil {
			t.Fatalf("ask %d: a door with no recorded directory claimed it restarted the service", i+1)
		}
		if !strings.Contains(err.Error(), restartEnvVar) {
			t.Fatalf("ask %d: the refusal did not name what is missing: %v", i+1, err)
		}
	}
}
