package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Row 13.6 of layered-module-architecture. The Master's standing rule (2026-11-03) is the plain path:
// «use the plain rebuild of the binary and a direct restart of the service; all these hacks are not needed for you»,
// and AGENTS.md writes it as go build -o ~/.local/bin/pibot . then systemctl --user restart
// pibot.service. The agent routine has followed it since; the daemon's own /restart door did not - it
// started a unit running ./install.sh --non-interactive, which put the installer's token and settings
// logic into a restart that changes none of the things the installer is for. The unit stays outside
// this process's cgroup, because that is the half the mechanism was built for; only the command changes.

// TestTheSelfRestartRebuildsPlainlyAndRestartsTheServiceDirectly holds the command the restart unit
// runs. The installer must not appear in it: a self-restart rebuilds the binary and asks the init
// system for the restart, and nothing else.
func TestTheSelfRestartRebuildsPlainlyAndRestartsTheServiceDirectly(t *testing.T) {
	script := plainRestartScript("/home/brom/storage/Projects/personal/pibot", "/home/brom/.local/bin/pibot")

	for _, want := range []string{
		`cd "/home/brom/storage/Projects/personal/pibot"`,
		`go build -o "/home/brom/.local/bin/pibot" .`,
		`systemctl --user restart pibot.service`,
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("the restart command is %q, want it to carry %q", script, want)
		}
	}
	if strings.Contains(script, "install.sh") {
		t.Fatalf("the self-restart still runs the installer, which is what this row removes: %q", script)
	}
}

// TestARebuildDirectoryIsJudgedByWhatAPlainRebuildNeeds is the same refusal measured against the new
// command: a directory a plain rebuild can run in is one carrying the Go module the build reads, and a
// directory that does not carry it is refused before any unit is started.
func TestARebuildDirectoryIsJudgedByWhatAPlainRebuildNeeds(t *testing.T) {
	rebuildable := t.TempDir()
	if err := os.WriteFile(filepath.Join(rebuildable, "go.mod"), []byte("module github.com/brom/pibot\n"), 0o644); err != nil {
		t.Fatalf("write the module record: %v", err)
	}
	if err := os.WriteFile(filepath.Join(rebuildable, "main.go"), []byte("package main\n"), 0o644); err != nil {
		t.Fatalf("write the module entry: %v", err)
	}
	if err := rebuildDirProblem(rebuildable); err != nil {
		t.Fatalf("a directory carrying the module a rebuild reads was refused: %v", err)
	}

	// An installer sitting alone in a directory is no longer enough: the plain rebuild reads the module.
	installerOnly := t.TempDir()
	if err := os.WriteFile(filepath.Join(installerOnly, "install.sh"), []byte("#!/usr/bin/env bash\nexit 0\n"), 0o755); err != nil {
		t.Fatalf("write the installer: %v", err)
	}
	err := rebuildDirProblem(installerOnly)
	if err == nil {
		t.Fatal("a directory carrying only an installer was taken as a rebuild directory")
	}
	if !strings.Contains(err.Error(), "go.mod") {
		t.Fatalf("the refusal says %q, want it to name the module record a rebuild reads", err)
	}

	if err := rebuildDirProblem(""); err == nil || !strings.Contains(err.Error(), restartEnvVar) {
		t.Fatalf("no recorded directory was refused as %v, want the record named", err)
	}
}
