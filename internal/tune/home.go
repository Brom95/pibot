package tune

import (
	"fmt"
	"os"
	"path/filepath"
)

// The tuner measures the inference engine this machine runs and derives the compaction engine's
// numbers from what it measured. A value with no measurement behind it is never written: the design
// rule the change exists to hold (blackhole-config-tuner-measured-on-the-model D5).
//
// The tuner reads and writes one pi home, and it resolves that home through the order below so the
// same tool works against the global pi today and against a pibot-owned pi kernel later
// (pi-kernel-and-own-extension-set 2.2 and 2.4 feed that home).

// The three branches a resolve can land on, named in the report so a reader can see which home the
// tuner actually read.
const (
	KindPibotOwned  = "pibot-owned"
	KindEnvironment = "environment"
	KindDefault     = "default"
)

// agentDirEnv is the variable the pi kernel itself reads for its agent directory
// (pi docs/environment-variables.md:81). The tuner reads the same variable rather than inventing its
// own name for the same home.
const agentDirEnv = "PI_CODING_AGENT_DIR"

// engineConfigRel is the engine config path inside an agent home, the same shape the vendor builds
// from the agent directory (vendor pi-blackhole src/core/unified-config.ts:55-58).
const engineConfigRel = "pi-blackhole/pi-blackhole-config.json"

type ResolveOptions struct {
	// PibotPiHome is the candidate pibot-owned kernel home. Empty selects the deployment default
	// <HOME>/.pibot/pi, which is the path pi-kernel-and-own-extension-set 2.2 plans to create.
	PibotPiHome string
	// HomeDir overrides HOME for a test. Empty reads the environment.
	HomeDir string
}

type AgentHome struct {
	Dir string
	// Kind names which branch resolved: pibot-owned, environment or default.
	Kind string
	// Source names the input that produced Dir: the candidate path, the variable read, or "HOME".
	Source string
}

func (h AgentHome) EngineConfigPath() string {
	return filepath.Join(h.Dir, filepath.FromSlash(engineConfigRel))
}

func (h AgentHome) String() string {
	return fmt.Sprintf("%s (branch %s, from %s)", h.Dir, h.Kind, h.Source)
}

// ResolveAgentHome picks the one agent home the tuner reads and writes. Order: the pibot-owned kernel
// home when it exists as a directory, then PI_CODING_AGENT_DIR when it names a directory that exists,
// then <HOME>/.pi/agent. A missing HOME is refused with the variable named, not guessed at.
func ResolveAgentHome(opts ResolveOptions) (AgentHome, error) {
	var base string
	if opts.HomeDir != "" {
		base = opts.HomeDir
	} else if v := os.Getenv("HOME"); v != "" {
		base = v
	} else {
		return AgentHome{}, fmt.Errorf("cannot resolve a pi home: HOME is not set, and PI_CODING_AGENT_DIR is not set either")
	}
	candidate := opts.PibotPiHome
	if candidate == "" {
		candidate = filepath.Join(base, ".pibot", "pi")
	}
	if isDir(candidate) {
		return AgentHome{Dir: candidate, Kind: KindPibotOwned, Source: candidate}, nil
	}
	if v := os.Getenv(agentDirEnv); v != "" && isDir(v) {
		return AgentHome{Dir: v, Kind: KindEnvironment, Source: agentDirEnv}, nil
	}
	return AgentHome{Dir: filepath.Join(base, ".pi", "agent"), Kind: KindDefault, Source: "HOME"}, nil
}

func isDir(path string) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
