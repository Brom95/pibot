package config

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfigTelegramProjectRoot(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("TELEGRAM_PROJECT_ROOT", "")
	c := defaultConfig()
	if c.TelegramProjectRoot != home {
		t.Fatalf("TelegramProjectRoot = %q, want %q", c.TelegramProjectRoot, home)
	}
}

func TestDefaultConfigTelegramProjectRootFromEnv(t *testing.T) {
	t.Setenv("TELEGRAM_PROJECT_ROOT", "/custom/project/root")
	c := defaultConfig()
	if c.TelegramProjectRoot != "/custom/project/root" {
		t.Fatalf("TelegramProjectRoot = %q, want %q", c.TelegramProjectRoot, "/custom/project/root")
	}
}

// A value Load fills in is a value it changed, and a changed value is written: that is the one
// ordinary reason Load writes the runtime file at all. The configuration is seeded as a file rather
// than saved, because a configuration nobody loaded from a file has no file to save to.
func TestLoadPersistsTelegramProjectRoot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pibot.json")
	if err := os.WriteFile(path, []byte(`{"workingDir":"","telegramProjectRoot":""}`), 0o600); err != nil {
		t.Fatalf("seed the runtime file: %v", err)
	}
	t.Setenv("PI_CONFIG_FILE", path)
	t.Setenv("TELEGRAM_PROJECT_ROOT", "/media/brom/storage/Projects")

	loaded := Load()
	if loaded.TelegramProjectRoot != "/media/brom/storage/Projects" {
		t.Fatalf("loaded TelegramProjectRoot = %q, want /media/brom/storage/Projects", loaded.TelegramProjectRoot)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read the runtime file back: %v", err)
	}
	if !bytes.Contains(data, []byte("/media/brom/storage/Projects")) {
		t.Fatalf("Load filled the value in but did not persist it:\n%s", data)
	}
}

// A Config that was not loaded from a file has no file to save to, and the deployment's runtime
// file is not a substitute for one. This is how the Master's live daemon configuration was poisoned
// twice on 2026-11-01: a hand-built Config was saved, and Save wrote the file the daemon reads.
func TestASavedConfigNeverWritesAFileItWasNotLoadedFrom(t *testing.T) {
	dir := t.TempDir()
	runtimeFile := filepath.Join(dir, "pibot.json")
	seeded := []byte(`{"workingDir":"/media/brom/storage/Projects/personal","stateFile":"` +
		filepath.Join(dir, "pibot-state.json") + `","telegramAllowedUserId":0}`)
	if err := os.WriteFile(runtimeFile, seeded, 0o600); err != nil {
		t.Fatalf("seed the runtime file: %v", err)
	}
	t.Setenv("PI_CONFIG_FILE", runtimeFile)

	c := &Config{
		WorkingDir: filepath.Join(dir, "somewhere-else"),
		StateFile:  filepath.Join(dir, "somewhere-else", "pibot-state.json"),
	}
	if err := Save(c); !errors.Is(err, ErrNoConfigFile) {
		t.Fatalf("Save refused for the wrong reason: %v", err)
	}

	got, err := os.ReadFile(runtimeFile)
	if err != nil {
		t.Fatalf("read the runtime file back: %v", err)
	}
	if !bytes.Equal(got, seeded) {
		t.Fatalf("saving an unrelated configuration changed the runtime file:\n%s", got)
	}
}

// Loading a configuration that needs nothing must not rewrite it. The unconditional save at the end
// of Load is what turned one test's leftovers into the daemon's own settings, and it silently drops
// anything the struct does not know about.
func TestLoadDoesNotRewriteAConfigurationItChangedNothing(t *testing.T) {
	dir := t.TempDir()
	runtimeFile := filepath.Join(dir, "pibot.json")
	seeded := []byte(`{"workingDir":"` + dir + `","stateFile":"` + filepath.Join(dir, "pibot-state.json") +
		`","tempDir":"` + filepath.Join(dir, "tmp") + `","logFile":"` + filepath.Join(dir, "pibot.log") +
		`","telegramProjectRoot":"` + dir + `","maxSessions":8,"piCliPath":"pi","someKeyTheStructDoesNotKnow":true}`)
	if err := os.WriteFile(runtimeFile, seeded, 0o600); err != nil {
		t.Fatalf("seed the runtime file: %v", err)
	}
	t.Setenv("HOME", t.TempDir())
	t.Setenv("PI_CONFIG_FILE", runtimeFile)

	before, err := os.ReadFile(runtimeFile)
	if err != nil {
		t.Fatalf("read the runtime file: %v", err)
	}

	loaded := Load()

	after, err := os.ReadFile(runtimeFile)
	if err != nil {
		t.Fatalf("read the runtime file back: %v", err)
	}
	if !bytes.Equal(before, after) {
		t.Fatalf("Load rewrote a configuration it changed nothing in.\nbefore: %s\nafter:  %s", before, after)
	}
	if loaded.StateFile != filepath.Join(dir, "pibot-state.json") {
		t.Fatalf("Load did not keep the recorded state file: %q", loaded.StateFile)
	}
}

// A path recorded in the runtime file that cannot be used is not the deployment's path. Trusting
// one is what made the ledger unwritable (…/pibot-runs.json.tmp: no such file or directory) and
// left the daemon working in a deleted test directory.
func TestARecordedPathThatDoesNotExistIsNotUsed(t *testing.T) {
	dir := t.TempDir()
	gone := filepath.Join(dir, "a-test-directory-since-deleted")
	runtimeFile := filepath.Join(dir, "pibot.json")
	seeded := []byte(`{"workingDir":"` + gone + `","stateFile":"` + filepath.Join(gone, "pibot-state.json") +
		`","maxSessions":8,"piCliPath":"pi","telegramProjectRoot":"` + dir + `"}`)
	if err := os.WriteFile(runtimeFile, seeded, 0o600); err != nil {
		t.Fatalf("seed the runtime file: %v", err)
	}
	t.Setenv("HOME", t.TempDir())
	t.Setenv("PI_CONFIG_FILE", runtimeFile)

	c := Load()
	defaults := defaultConfig()

	if c.WorkingDir == gone {
		t.Fatalf("the daemon accepted a working directory that does not exist: %q", c.WorkingDir)
	}
	if c.WorkingDir != defaults.WorkingDir {
		t.Fatalf("the substitution was not the deployment default: got %q, want %q", c.WorkingDir, defaults.WorkingDir)
	}
	if c.StateFile == filepath.Join(gone, "pibot-state.json") {
		t.Fatalf("the daemon accepted a state file in a directory that does not exist: %q", c.StateFile)
	}
	if err := os.MkdirAll(filepath.Dir(c.StateFile), 0o700); err != nil {
		t.Fatalf("the substituted state file's directory is not creatable: %v", err)
	}
	if c.StateFile != defaults.StateFile {
		t.Fatalf("the substituted state file is not the deployment default: got %q, want %q", c.StateFile, defaults.StateFile)
	}
}

// The fallback is for paths that cannot be used, not a preference for defaults: a recorded path that
// exists and is writable is used exactly as recorded.
func TestAUsableRecordedPathIsRespected(t *testing.T) {
	dir := t.TempDir()
	runtimeFile := filepath.Join(dir, "pibot.json")
	seeded := []byte(`{"workingDir":"` + dir + `","stateFile":"` + filepath.Join(dir, "pibot-state.json") +
		`","tempDir":"` + filepath.Join(dir, "tmp") + `","logFile":"` + filepath.Join(dir, "pibot.log") +
		`","telegramProjectRoot":"` + dir + `","maxSessions":8,"piCliPath":"pi"}`)
	if err := os.WriteFile(runtimeFile, seeded, 0o600); err != nil {
		t.Fatalf("seed the runtime file: %v", err)
	}
	t.Setenv("HOME", t.TempDir())
	t.Setenv("PI_CONFIG_FILE", runtimeFile)

	c := Load()
	if c.WorkingDir != dir {
		t.Fatalf("a usable recorded working directory was replaced: got %q, want %q", c.WorkingDir, dir)
	}
	if c.StateFile != filepath.Join(dir, "pibot-state.json") {
		t.Fatalf("a usable recorded state file was replaced: got %q", c.StateFile)
	}
}

// TestARecordedPiCLIPathThatCannotBeRunIsReplacedWithTheDefault is the regression the live daemon
// actually walked into: pibot.json recorded the pi CLI of an older install, that install moved, and
// the file kept promising a path that no longer exists. A recorded CLI path is judged the way a
// recorded directory already is, so a stale one is replaced by the deployment default instead of
// being handed to the process spawner.
func TestARecordedPiCLIPathThatCannotBeRunIsReplacedWithTheDefault(t *testing.T) {
	dir := t.TempDir()
	gone := filepath.Join(dir, "pi-cli-from-an-install-that-moved.js")
	runtimeFile := filepath.Join(dir, "pibot.json")
	seeded := []byte(`{"workingDir":"` + dir + `","stateFile":"` + filepath.Join(dir, "pibot-state.json") +
		`","tempDir":"` + filepath.Join(dir, "tmp") + `","logFile":"` + filepath.Join(dir, "pibot.log") +
		`","telegramProjectRoot":"` + dir + `","maxSessions":8,"piCliPath":"` + gone + `"}`)
	if err := os.WriteFile(runtimeFile, seeded, 0o600); err != nil {
		t.Fatalf("seed the runtime file: %v", err)
	}
	t.Setenv("HOME", t.TempDir())
	t.Setenv("PI_CONFIG_FILE", runtimeFile)

	c := Load()
	defaults := defaultConfig()

	if c.PiCLIPath == gone {
		t.Fatalf("the daemon accepted a pi CLI path that cannot be run: %q", c.PiCLIPath)
	}
	if c.PiCLIPath != defaults.PiCLIPath {
		t.Fatalf("the substitution was not the deployment default: got %q, want %q", c.PiCLIPath, defaults.PiCLIPath)
	}
}

// TestAPiCLIPathIsJudgedByWhatTheAdapterDoesWithIt states the rule the guard applies: the adapter runs
// a bare command name through the OS, a ".js" bundle through node, and everything else directly, so
// only the last case has to carry an executable bit.
func TestAPiCLIPathIsJudgedByWhatTheAdapterDoesWithIt(t *testing.T) {
	dir := t.TempDir()
	launcher := filepath.Join(dir, "pi")
	if err := os.WriteFile(launcher, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatalf("write the executable launcher: %v", err)
	}
	bundle := filepath.Join(dir, "cli.js")
	if err := os.WriteFile(bundle, []byte("#!/usr/bin/env node\n"), 0o644); err != nil {
		t.Fatalf("write the node bundle: %v", err)
	}
	unrunnable := filepath.Join(dir, "pi-without-the-executable-bit")
	if err := os.WriteFile(unrunnable, []byte("#!/bin/sh\n"), 0o644); err != nil {
		t.Fatalf("write the launcher that cannot be exec'd: %v", err)
	}

	cases := []struct {
		what string
		path string
		want bool
	}{
		{"a bare command name belongs to the OS to resolve", "pi", true},
		{"an executable launcher is run as it stands", launcher, true},
		{"a node bundle is read by node, not exec'd", bundle, true},
		{"a recorded bundle that no longer exists is not usable", filepath.Join(dir, "cli-of-a-moved-install.js"), false},
		{"a launcher missing its executable bit cannot be exec'd", unrunnable, false},
		{"an empty value is never usable", "", false},
	}
	for _, tc := range cases {
		if got := usablePiCLI(tc.path); got != tc.want {
			t.Errorf("%s: usablePiCLI(%q) = %v, want %v", tc.what, tc.path, got, tc.want)
		}
	}
}
