package pi

import (
	"bytes"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// TestResolveAgentCLILetsTheSelectionNameTheCLI states the agent layer's harness knowledge (row 1.1 of
// pibot-selects-its-agent-harness): an explicit CLI path that is not a harness's own command name
// outranks the selection, otherwise the selection names the CLI, and an unknown harness value falls
// back to the default harness named in the journal.
func TestResolveAgentCLILetsTheSelectionNameTheCLI(t *testing.T) {
	cases := []struct {
		harness string
		cliPath string
		want    string
	}{
		{"omp", "/opt/custom/agent-cli", "/opt/custom/agent-cli"}, // explicit path outranks the selection
		{"", "/opt/custom/agent-cli", "/opt/custom/agent-cli"},    // explicit path with no selection
		{"", "", DefaultCLIName},                                  // nothing stated: the default harness
		{"pi", "", "pi"},                                          // the default harness by name
		{"omp", "", "omp"},                                        // the selection names its CLI
		{"omp", "pi", "omp"},                                      // the selection beats another harness's own name
		{"pi", "pi", "pi"},                                        // agreement changes nothing
		{"", "omp", "omp"},                                        // a recorded harness CLI with no selection stands
		{"claude-code", "", DefaultCLIName},                       // unknown: the default answers
		{"claude-code", "/opt/custom/agent-cli", "/opt/custom/agent-cli"}, // unknown: the explicit path still stands
	}
	for _, tc := range cases {
		if got := ResolveAgentCLI(tc.harness, tc.cliPath); got != tc.want {
			t.Errorf("ResolveAgentCLI(%q, %q) = %q, want %q", tc.harness, tc.cliPath, got, tc.want)
		}
	}
}

// TestResolveAgentCLINamesAnUnknownHarnessInTheJournal states the refusal: a harness value this bridge
// does not know is not started, and the journal names both the value and what was started instead.
func TestResolveAgentCLINamesAnUnknownHarnessInTheJournal(t *testing.T) {
	var logBuf bytes.Buffer
	log.SetOutput(&logBuf)
	defer log.SetOutput(os.Stderr)

	got := ResolveAgentCLI("claude-code", "")
	if got != DefaultCLIName {
		t.Fatalf("ResolveAgentCLI = %q, want the default harness", got)
	}
	if !bytes.Contains(logBuf.Bytes(), []byte("claude-code")) {
		t.Fatalf("the refusal of the unknown harness was not named in the journal:\n%s", logBuf.String())
	}
	if !bytes.Contains(logBuf.Bytes(), []byte(DefaultCLIName)) {
		t.Fatalf("the journal does not name what was started instead:\n%s", logBuf.String())
	}
}

// TestInstalledHarnessesAnswersWhatTheMachineHas states the detection over the search path: a harness
// whose CLI the PATH resolves is offered, and one the PATH does not resolve is not.
func TestInstalledHarnessesAnswersWhatTheMachineHas(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the search-path fixture places executable files; the windows shell resolves them differently")
	}
	dir := t.TempDir()
	// omp stands on the path, pi does not.
	omp := filepath.Join(dir, "omp")
	if err := os.WriteFile(omp, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatalf("place the fake omp CLI: %v", err)
	}
	t.Setenv("PATH", dir)

	got := InstalledHarnesses()
	if len(got) != 1 || got[0] != "omp" {
		t.Fatalf("InstalledHarnesses() = %v, want exactly [omp]", got)
	}
}
