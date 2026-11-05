package tune

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Row 2.1. The tuner reads and writes one pi home, and the order it picks that home in is the order
// the moved home has to satisfy: a pibot-owned home first when it exists, then the variable the pi
// kernel itself reads (PI_CODING_AGENT_DIR), then the default home under HOME.

func TestPibotOwnedHomeWinsWhenBothHomesExist(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PI_CODING_AGENT_DIR", filepath.Join(home, "elsewhere"))
	for _, dir := range []string{".pibot/pi", ".pi/agent", "elsewhere"} {
		if err := os.MkdirAll(filepath.Join(home, dir), 0o700); err != nil {
			t.Fatalf("cannot create %s: %v", dir, err)
		}
	}
	got, err := ResolveAgentHome(ResolveOptions{})
	if err != nil {
		t.Fatalf("resolve refused: %v", err)
	}
	want := filepath.Join(home, ".pibot", "pi")
	if got.Dir != want {
		t.Fatalf("the pibot-owned home did not win: got %q, want %q", got.Dir, want)
	}
	if got.Kind != KindPibotOwned {
		t.Errorf("the branch is not named: got %q, want %q", got.Kind, KindPibotOwned)
	}
	if got.Source != want {
		t.Errorf("the input is not named: got %q", got.Source)
	}
	wantConfig := filepath.Join(want, "pi-blackhole", "pi-blackhole-config.json")
	if got.EngineConfigPath() != wantConfig {
		t.Errorf("the engine config path is not built inside the chosen home: got %q, want %q", got.EngineConfigPath(), wantConfig)
	}
}

func TestEnvironmentHomeWinsWhenNoPibotHomeExists(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	agentDir := filepath.Join(home, "custom-agent")
	if err := os.MkdirAll(agentDir, 0o700); err != nil {
		t.Fatalf("cannot create the environment home: %v", err)
	}
	t.Setenv("PI_CODING_AGENT_DIR", agentDir)
	got, err := ResolveAgentHome(ResolveOptions{})
	if err != nil {
		t.Fatalf("resolve refused: %v", err)
	}
	if got.Dir != agentDir || got.Kind != KindEnvironment {
		t.Fatalf("the environment branch did not resolve: got %q kind %q", got.Dir, got.Kind)
	}
	if got.Source != "PI_CODING_AGENT_DIR" {
		t.Errorf("the resolve did not name the variable it read: got %q", got.Source)
	}
}

func TestDefaultHomeWhenNeitherBranchExists(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PI_CODING_AGENT_DIR", filepath.Join(home, "does-not-exist"))
	got, err := ResolveAgentHome(ResolveOptions{})
	if err != nil {
		t.Fatalf("resolve refused: %v", err)
	}
	want := filepath.Join(home, ".pi", "agent")
	if got.Dir != want || got.Kind != KindDefault {
		t.Fatalf("the default branch did not resolve: got %q kind %q, want %q", got.Dir, got.Kind, want)
	}
	if got.Source != "HOME" {
		t.Errorf("the default branch did not name its input: got %q", got.Source)
	}
}

func TestResolveNamesTheMissingHomeInsteadOfGuessing(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("PI_CODING_AGENT_DIR", "")
	_, err := ResolveAgentHome(ResolveOptions{})
	if err == nil {
		t.Fatal("a resolve with no HOME and no PI_CODING_AGENT_DIR was accepted")
	}
	if !strings.Contains(err.Error(), "HOME") {
		t.Errorf("the refusal does not name the variable the tuner is missing: %v", err)
	}
}

func TestExplicitPibotHomeOverrideIsNamed(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PI_CODING_AGENT_DIR", "")
	candidate := filepath.Join(home, "kernel", "pi")
	if err := os.MkdirAll(candidate, 0o700); err != nil {
		t.Fatalf("cannot create the candidate home: %v", err)
	}
	got, err := ResolveAgentHome(ResolveOptions{PibotPiHome: candidate})
	if err != nil {
		t.Fatalf("resolve refused: %v", err)
	}
	if got.Dir != candidate || got.Kind != KindPibotOwned {
		t.Fatalf("the override was not honoured: got %q kind %q", got.Dir, got.Kind)
	}
}
