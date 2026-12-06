package config

import (
	"os"
	"path/filepath"
	"testing"
)

// TestHarnessSelectionStatesTheCarriedChoice tests the pass-through the runtime configuration owes the
// harness selection (row 2.1 of pibot-selects-its-agent-harness): the harness field carries PIBOT_HARNESS
// and a recorded value unchanged, and the config package names no harness but the default. It maps no
// harness to a CLI and refuses no value - the agent layer owns the table, the refusal and the resolution
// (row 1.x), and a config that refused or mapped here would answer the question twice.
func TestHarnessSelectionStatesTheCarriedChoice(t *testing.T) {
	t.Run("the environment's value is carried unchanged", func(t *testing.T) {
		t.Setenv("PIBOT_HARNESS", "omp")
		t.Setenv("PI_CLI_PATH", "")
		c := defaultConfig()
		if c.Harness != "omp" {
			t.Fatalf("Harness = %q, want the environment's own value carried unchanged", c.Harness)
		}
		// Config maps nothing: the CLI path stays the deployment default whatever the selection says,
		// and the agent layer resolves the selection against it at start.
		if c.PiCLIPath != "pi" {
			t.Fatalf("PiCLIPath = %q, want the deployment default - config maps no harness to a CLI", c.PiCLIPath)
		}
	})

	t.Run("an unknown value is carried unchanged too", func(t *testing.T) {
		t.Setenv("PIBOT_HARNESS", "claude-code")
		t.Setenv("PI_CLI_PATH", "")
		c := defaultConfig()
		if c.Harness != "claude-code" {
			t.Fatalf("Harness = %q, want the value carried unchanged - refusing it is the agent layer's act", c.Harness)
		}
	})

	t.Run("pi is the default when nothing is named", func(t *testing.T) {
		t.Setenv("PIBOT_HARNESS", "")
		t.Setenv("PI_CLI_PATH", "")
		c := defaultConfig()
		if c.Harness != "" {
			t.Fatalf("Harness = %q, want nothing named carried as nothing", c.Harness)
		}
		if c.PiCLIPath != "pi" {
			t.Fatalf("PiCLIPath = %q, want the deployment default", c.PiCLIPath)
		}
	})

	t.Run("an explicit CLI path stands beside the selection", func(t *testing.T) {
		t.Setenv("PIBOT_HARNESS", "omp")
		t.Setenv("PI_CLI_PATH", "/opt/custom/agent-cli")
		c := defaultConfig()
		if c.PiCLIPath != "/opt/custom/agent-cli" {
			t.Fatalf("PiCLIPath = %q, want the explicitly configured one", c.PiCLIPath)
		}
		if c.Harness != "omp" {
			t.Fatalf("Harness = %q, want the selection carried beside it", c.Harness)
		}
	})
}

// TestLoadCarriesTheRecordedHarnessUnchanged states the recorded half of the pass-through: a runtime
// file's harness field arrives unchanged, whether the value is known or not, and an empty recorded CLI
// path falls to the deployment default - the config refuses and maps nothing at load either.
func TestLoadCarriesTheRecordedHarnessUnchanged(t *testing.T) {
	t.Run("a recorded harness arrives unchanged", func(t *testing.T) {
		dir := t.TempDir()
		runtimeFile := filepath.Join(dir, "pibot.json")
		seeded := []byte("{\"harness\":\"omp\",\"piCliPath\":\"\",\"workingDir\":\"" + dir +
			"\",\"stateFile\":\"" + filepath.Join(dir, "pibot-state.json") +
			"\",\"tempDir\":\"" + filepath.Join(dir, "tmp") +
			"\",\"logFile\":\"" + filepath.Join(dir, "pibot.log") +
			"\",\"telegramProjectRoot\":\"" + dir + "\"}")
		if err := os.WriteFile(runtimeFile, seeded, 0o600); err != nil {
			t.Fatalf("seed the runtime file: %v", err)
		}
		t.Setenv("HOME", dir)
		t.Setenv("PI_CONFIG_FILE", runtimeFile)
		t.Setenv("PIBOT_HARNESS", "")
		t.Setenv("PI_CLI_PATH", "")
		c := Load()
		if c.Harness != "omp" {
			t.Fatalf("Harness = %q, want the recorded value carried unchanged", c.Harness)
		}
		if c.PiCLIPath != "pi" {
			t.Fatalf("PiCLIPath = %q, want the deployment default for an empty recorded path", c.PiCLIPath)
		}
	})

	t.Run("an unknown recorded harness arrives unchanged too", func(t *testing.T) {
		dir := t.TempDir()
		runtimeFile := filepath.Join(dir, "pibot.json")
		seeded := []byte("{\"harness\":\"claude-code\",\"piCliPath\":\"\",\"workingDir\":\"" + dir +
			"\",\"stateFile\":\"" + filepath.Join(dir, "pibot-state.json") +
			"\",\"tempDir\":\"" + filepath.Join(dir, "tmp") +
			"\",\"logFile\":\"" + filepath.Join(dir, "pibot.log") +
			"\",\"telegramProjectRoot\":\"" + dir + "\"}")
		if err := os.WriteFile(runtimeFile, seeded, 0o600); err != nil {
			t.Fatalf("seed the runtime file: %v", err)
		}
		t.Setenv("HOME", dir)
		t.Setenv("PI_CONFIG_FILE", runtimeFile)
		t.Setenv("PIBOT_HARNESS", "")
		t.Setenv("PI_CLI_PATH", "")
		c := Load()
		if c.Harness != "claude-code" {
			t.Fatalf("Harness = %q, want the recorded value carried unchanged - refusing it is the agent layer's act", c.Harness)
		}
	})
}
