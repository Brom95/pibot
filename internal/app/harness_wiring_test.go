package app

import (
	"bytes"
	"log"
	"os"
	"path/filepath"
	"testing"

	agentpi "github.com/brom/pibot/internal/agent/pi"
	"github.com/brom/pibot/internal/config"
	bridge "github.com/brom/pibot/internal/ui/telegram"
)

// TestTheRootResolvesTheHarnessSelectionThroughTheAgentLayer holds the wiring half of row 3.1 of
// pibot-selects-its-agent-harness: the root names the agent layer as the home of the harness knowledge
// and resolves the CLI through it - the selection against the configured CLI path - and changes nothing
// else about how the centre and the launcher are raised.
func TestTheRootResolvesTheHarnessSelectionThroughTheAgentLayer(t *testing.T) {
	cases := []struct {
		harness string
		cliPath string
		want    string
	}{
		{"omp", "pi", "omp"}, // the selection names its CLI over another harness's own default name
		{"", "/opt/custom/agent-cli", "/opt/custom/agent-cli"},    // an explicit path with no selection stands
		{"omp", "/opt/custom/agent-cli", "/opt/custom/agent-cli"}, // an explicit path outranks the selection
		{"pi", "", "pi"}, // the default harness
	}
	for _, tc := range cases {
		cfg := &config.Config{Harness: tc.harness, PiCLIPath: tc.cliPath}
		if got := resolvedAgentCLI(cfg); got != tc.want {
			t.Errorf("resolvedAgentCLI(harness=%q, cliPath=%q) = %q, want %q", tc.harness, tc.cliPath, got, tc.want)
		}
	}

	// An unknown harness value is refused by the agent layer with its replacement named in the journal.
	var logBuf bytes.Buffer
	log.SetOutput(&logBuf)
	defer log.SetOutput(os.Stderr)
	cfg := &config.Config{Harness: "claude-code", PiCLIPath: ""}
	if got := resolvedAgentCLI(cfg); got != agentpi.DefaultCLIName {
		t.Fatalf("resolvedAgentCLI = %q for an unknown harness, want the default harness", got)
	}
	if !bytes.Contains(logBuf.Bytes(), []byte("claude-code")) {
		t.Fatalf("the refusal of the unknown harness was not named in the journal:\n%s", logBuf.String())
	}
}

// TestTheSettingsCarryTheSelectionAndTheHarnessesTheMachineHas holds the other half of row 3.1: the
// bridge's Settings carry the reader's selection and the harnesses this machine has, stated in the
// interface side's own shape - the settings file stays behind the wiring (Decision 18 of
// layered-module-architecture), so the root restates both onto the settings it hands down.
func TestTheSettingsCarryTheSelectionAndTheHarnessesTheMachineHas(t *testing.T) {
	cfg := &config.Config{Harness: "omp", PiCLIPath: "omp", WorkingDir: "/tmp"}
	settings, _ := settingsForConfig(cfg)
	if settings.Harness != "omp" {
		t.Fatalf("Settings.Harness = %q, want the carried selection", settings.Harness)
	}
	installed := agentpi.InstalledHarnesses()
	if len(settings.Harnesses) != len(installed) {
		t.Fatalf("Settings.Harnesses = %v, want the harnesses the machine has %v", settings.Harnesses, installed)
	}
	for i, name := range installed {
		if settings.Harnesses[i] != name {
			t.Fatalf("Settings.Harnesses = %v, want the harnesses the machine have %v", settings.Harnesses, installed)
		}
	}
}

// TestTheStorePersistsANewHarnessSelection states the store's new hand: a selection the interface side
// learns while it runs is written back where the settings came from, and settings that were never loaded
// from a file answer the interface side's own refusal - the same shape KeepAllowedUser holds.
func TestTheStorePersistsANewHarnessSelection(t *testing.T) {
	dir := t.TempDir()
	settingsFile := filepath.Join(dir, "pibot.json")
	seeded := []byte("{\"workingDir\":\"/tmp\",\"stateFile\":\"" + filepath.Join(dir, "pibot-state.json") + "\"}")
	if err := os.WriteFile(settingsFile, seeded, 0o600); err != nil {
		t.Fatalf("seed the settings file: %v", err)
	}
	t.Setenv("PI_CONFIG_FILE", settingsFile)
	t.Setenv("PIBOT_HARNESS", "")

	_, store := settingsForConfig(config.Load())
	if err := store.KeepHarness("omp"); err != nil {
		t.Fatalf("the store refused to write a selection for settings that came from a file: %v", err)
	}
	got, err := os.ReadFile(settingsFile)
	if err != nil {
		t.Fatalf("read the settings file back: %v", err)
	}
	if !bytes.Contains(got, []byte("\"harness\": \"omp\"")) {
		// The file is dumped in full only when this fails, and a written settings file carries
		// credentials: name the fact, not the contents.
		t.Fatalf("the written settings do not name the selection the store was handed (the file is %d bytes)", len(got))
	}

	_, handMade := settingsForConfig(&config.Config{WorkingDir: "/tmp"})
	if err := handMade.KeepHarness("omp"); err != bridge.ErrNoSettingsFile {
		t.Fatalf("the store answered %v for settings never loaded from a file, want ErrNoSettingsFile", err)
	}
}
