package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Config is the bridge's runtime configuration. configPath is where this particular Config came
// from, remembered on the Config itself rather than looked up again later: the file a configuration
// was loaded from is the only file it may be written back to, and a configuration that was loaded
// from no file has no file to write to at all. It is unexported so it never enters the JSON.
type Config struct {
	TelegramBotToken      string `json:"telegramBotToken"`
	TelegramAllowedUserID int64  `json:"telegramAllowedUserId"`
	// Harness carries the reader's agent-harness selection - the value of PIBOT_HARNESS, or a runtime
	// file's own recorded value - unchanged. The config package names no harness but the default and maps
	// no harness to a CLI: the agent layer owns the table, the refusal of an unknown value and the
	// resolution against the CLI path (row 2.x of pibot-selects-its-agent-harness).
	Harness     string   `json:"harness"`
	PiCLIPath   string   `json:"piCliPath"`
	PiArgs      []string `json:"piArgs"`
	PiProvider  string   `json:"piProvider"`
	PiModel     string   `json:"piModel"`
	WorkingDir  string   `json:"workingDir"`
	MaxSessions int      `json:"maxSessions"`
	// HandoffWindowMs is PIBOT_HANDOFF_WINDOW_MS: how long an act of ending one host and raising another stands
	// against the next order read for the same conversation. It is read from the environment and written to the
	// document only when the reader stated it; zero leaves the centre default (manager.defaultHandoffWindow).
	HandoffWindowMs int    `json:"handoffWindowMs,omitempty"`
	StateFile       string `json:"stateFile"`
	TempDir         string `json:"tempDir"`
	LogFile         string `json:"logFile"`
	// StatusCueEmoji maps a run state (running, idle, stopped) to the identifier of a custom emoji the
	// reader attached to this bot's stickers (row 2.2 of telegram-rich-surfaces). The Bot API gives a bot no
	// way to list a chat's custom emoji, so cues travel as custom emoji only from this named map: the default
	// map is empty and cues stay the plain emoji they are today.
	StatusCueEmoji map[string]string `json:"statusCueEmoji,omitempty"`

	configPath string
}

// ConfigFile is the location of the pibot runtime configuration inside the
// pi agent home directory (defaults to ~/.pi/agent/pibot.json).
const ConfigFileName = "pibot.json"

func ConfigFile() string {
	if v := os.Getenv("PI_CONFIG_FILE"); v != "" {
		return v
	}
	return filepath.Join(homeDir(), ".pi", "agent", ConfigFileName)
}

func Load() *Config {
	path := ConfigFile()
	defaults := defaultConfig()
	c := defaultConfig()
	// changed is what decides whether the file is written at the end of Load. Loading a file that
	// needs nothing leaves it alone; the unconditional rewrite is what turned one test's leftovers
	// into the daemon's own settings.
	changed := false
	data, err := os.ReadFile(path)
	if err == nil {
		if err := json.Unmarshal(data, c); err == nil {
			// pibot.json can hold stale or corrupted non-credential values.
			// Never trust empty or sentinel values; fall back to defaults (which
			// respect env vars) so the bot keeps working across reboots.
			if c.PiCLIPath == "" {
				c.PiCLIPath = defaults.PiCLIPath
				changed = true
			} else if c.PiCLIPath != defaults.PiCLIPath && !usablePiCLI(c.PiCLIPath) {
				log.Printf("pibot: config records piCliPath %q, which cannot be run as the pi CLI; the deployment default %q is used instead", c.PiCLIPath, defaults.PiCLIPath)
				c.PiCLIPath = defaults.PiCLIPath
				changed = true
			}
			if c.WorkingDir == "" || c.WorkingDir == "/tmp" {
				c.WorkingDir = defaults.WorkingDir
				changed = true
			} else if !usableDir(c.WorkingDir) {
				log.Printf("pibot: config records workingDir %q, which cannot be used as a directory; the deployment default %q is used instead", c.WorkingDir, defaults.WorkingDir)
				c.WorkingDir = defaults.WorkingDir
				changed = true
			}
			if c.MaxSessions <= 0 {
				c.MaxSessions = defaults.MaxSessions
				changed = true
			}
			if c.StateFile == "" {
				c.StateFile = defaults.StateFile
				changed = true
			} else if !usableDir(filepath.Dir(c.StateFile)) {
				log.Printf("pibot: config records stateFile %q in a directory that cannot be used; the deployment default %q is used instead, and the run ledger written beside it", c.StateFile, defaults.StateFile)
				c.StateFile = defaults.StateFile
				changed = true
			}
			if c.TempDir == "" {
				c.TempDir = defaults.TempDir
				changed = true
			}
			if c.LogFile == "" {
				c.LogFile = defaults.LogFile
				changed = true
			}
		} else {
			c = defaults
			changed = true
		}
	} else {
		c = defaults
		changed = true
	}
	// telegram.json is the authoritative source for credentials and the
	// allowed user id. Always reconcile pibot.json against it so the bot
	// keeps working across reboots even if pibot.json gets corrupted.
	tgCfg := filepath.Join(homeDir(), ".pi", "agent", "telegram.json")
	if td, rerr := os.ReadFile(tgCfg); rerr == nil {
		tc := map[string]any{}
		if uerr := json.Unmarshal(td, &tc); uerr == nil {
			if t, ok := tc["botToken"].(string); ok && t != "" && t != c.TelegramBotToken {
				c.TelegramBotToken = t
				changed = true
			}
			if val, ok := tc["allowedUserId"]; ok {
				u := int64(0)
				switch v := val.(type) {
				case int64:
					u = v
				case int:
					u = int64(v)
				case float64:
					u = int64(v)
				}
				if u > 0 && u != c.TelegramAllowedUserID {
					c.TelegramAllowedUserID = u
					changed = true
				}
			}
		}
	}
	c.configPath = path
	// A deployment whose runtime file still carries a translator section from the time this bridge translated
	// has it taken out once, and written nowhere else.
	dropped := dropLegacyTranslatorSection(data, path)
	// A deployment whose runtime file still carries the retired project-root key has it taken out once, and
	// written nowhere else (row 2.2 of the-new-project-directory-selection-starts-at-working-dir).
	droppedProjectRoot := dropLegacyProjectRootKey(data, path)
	if changed || dropped || droppedProjectRoot {
		if serr := Save(c); serr != nil {
			log.Printf("pibot: config Save failed: %v", serr)
		}
	}
	return c
}

// dropLegacyTranslatorSection says what a bridge that runs no translation service does with a translator
// section an older deployment left in its runtime document: the section leaves that file and goes nowhere.
// Nothing is written to a second file - there is no service whose settings file it could move into - and the
// journal names the file the section left. The answer says whether the file has to be rewritten without it.
// (requirement "The runtime configuration file has one authority", scenario "A leftover translator section
// leaves the bridge's own file and goes nowhere"; row 2.1 of the-bridge-stops-translating-in-both-directions).
func dropLegacyTranslatorSection(bridgeBytes []byte, bridgePath string) bool {
	if len(bridgeBytes) == 0 {
		return false
	}
	document := map[string]json.RawMessage{}
	if err := json.Unmarshal(bridgeBytes, &document); err != nil {
		return false
	}
	if _, holds := document["translator"]; !holds {
		return false
	}
	log.Printf("pibot: %s carried a translator section; this bridge runs no translation service, so the section was dropped from that file and written to no other file", bridgePath)
	return true
}

// dropLegacyProjectRootKey says what a bridge that binds the new-project directory selection to the working
// directory does with a project-root key an older deployment left in its runtime document: the key leaves that
// file and goes nowhere. Nothing is written to a second file - the working directory is the only root now -
// and the journal names the file the key left. The answer says whether the file has to be rewritten without it.
// (requirement "The runtime configuration file has one authority", scenario "A retired project-root setting
// leaves the bridge's file and is read nowhere"; row 2.2 of the-new-project-directory-selection-starts-at-working-dir).
func dropLegacyProjectRootKey(bridgeBytes []byte, bridgePath string) bool {
	if len(bridgeBytes) == 0 {
		return false
	}
	document := map[string]json.RawMessage{}
	if err := json.Unmarshal(bridgeBytes, &document); err != nil {
		return false
	}
	if _, holds := document["telegramProjectRoot"]; !holds {
		return false
	}
	log.Printf("pibot: %s carried a retired project-root key; the new-project directory selection is bound to the working directory, so the key was dropped from that file and written to no other file", bridgePath)
	return true
}

// usableDir says whether a recorded directory can actually be used as one. A path recorded in the
// runtime file is only a promise about the past: a test's temporary directory, a mount that is gone,
// or a directory that was simply deleted all satisfy "recorded", and none of them can be worked in,
// written to, or used to keep a run ledger beside the state file.
func usableDir(dir string) bool {
	if strings.TrimSpace(dir) == "" {
		return false
	}
	info, err := os.Stat(dir)
	return err == nil && info.IsDir()
}

// usablePiCLI says whether a recorded piCliPath can actually be run as the pi CLI. A value that
// spells a bare command name is left alone: the adapter hands such a name to the OS, which resolves
// it against a PATH this function cannot see, and refusing it here would refuse a name it is not in
// a position to judge. A value that spells a path is judged by what the adapter does with it - a
// ".js" path is handed to node, so it only has to exist as a readable file, while anything else is
// exec'd directly and so has to carry its own executable bit. A recorded path is only a promise about
// the past: the pi install this daemon once pointed at has moved, and a recorded path outlives it by
// exactly one update.
func usablePiCLI(path string) bool {
	if strings.TrimSpace(path) == "" {
		return false
	}
	if !strings.Contains(path, string(os.PathSeparator)) {
		return true
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	if strings.HasSuffix(path, ".js") {
		return true
	}
	return info.Mode().Perm()&0o111 != 0
}

// ErrNoConfigFile is what Save reports for a configuration that was never loaded from a file. It is
// exported because a caller needs to tell that refusal apart from a write that genuinely failed: one
// is the guard working, the other is a deployment that cannot persist what it was asked to persist.
var ErrNoConfigFile = errors.New("this configuration was not loaded from a file, so it has no file to save to and nothing was written")

// Save writes the configuration back to the file it was loaded from, and to no other file. A
// configuration that was not loaded from a file has no destination, and inventing one because a
// caller asked is exactly how a test's throwaway configuration became the daemon's own settings.
func Save(c *Config) error {
	if c == nil {
		return fmt.Errorf("no configuration to save")
	}
	if c.configPath == "" {
		return ErrNoConfigFile
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(c.configPath, data, 0600)
}

func defaultConfig() *Config {
	c := &Config{}
	c.TelegramBotToken = getenv("TELEGRAM_BOT_TOKEN", "")
	c.TelegramAllowedUserID = int64(atoiEnv("TELEGRAM_ALLOWED_USER_ID", 0))
	// The harness selection is carried, not judged: PIBOT_HARNESS arrives unchanged, and the config
	// names no harness but the default CLI. The agent layer resolves the selection against the CLI path
	// at start (internal/agent/pi ResolveAgentCLI); an operator keeps an explicit choice through
	// PI_CLI_PATH or piCliPath in the runtime file, which outranks the selection.
	c.Harness = strings.TrimSpace(os.Getenv("PIBOT_HARNESS"))
	c.PiCLIPath = getenv("PI_CLI_PATH", "pi")
	if c.PiCLIPath == "" {
		c.PiCLIPath = "pi"
	}
	c.PiArgs = splitArgsEnv("PI_ARGS")
	c.PiProvider = getenv("PI_PROVIDER", "")
	c.PiModel = getenv("PI_MODEL", "")
	// The parent directory of the projects this deployment keeps, under the home the environment
	// names. It was a mounted volume path of the author's machine, which is a location, not a default.
	c.WorkingDir = getenv("PI_WORKDIR", homeDir())
	c.MaxSessions = atoiEnv("PI_MAX_SESSIONS", 8)
	// A chain of orders is legal work bounded by rate; the reader may name the rate, and only then does it land in
	// the document (row 4.4 of bridge-doors-and-session-handoff).
	c.HandoffWindowMs = atoiEnv("PIBOT_HANDOFF_WINDOW_MS", 0)
	c.StateFile = getenv("PI_STATE_FILE", filepath.Join(homeDir(), ".pi", "agent", "pibot-state.json"))
	c.TempDir = getenv("PI_TEMP_DIR", filepath.Join(homeDir(), ".pi", "agent", "tmp", "pibot"))
	c.LogFile = getenv("PI_LOG_FILE", "/tmp/pibot-bot.log")
	return c
}

// homeDir answers the home the environment names. HOME is the first word; os.UserHomeDir reads the
// account database for the process's uid, which is what a service unit without a typed environment
// still has. The last resort is the root: this deployment always has a home, and an environment that
// has none is not answered by guessing a user's directory - a path under the root fails the loader's
// own usability guard and gets named in the log, which is the fate a wrong guess deserves and is better
// than a state file quietly written into whoever's working directory the daemon happens to run in.
func homeDir() string {
	if h := os.Getenv("HOME"); h != "" {
		return h
	}
	if h, err := os.UserHomeDir(); err == nil && h != "" {
		return h
	}
	return string(os.PathSeparator)
}

func getenv(key string, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func atoiEnv(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func splitArgsEnv(key string) []string {
	v := os.Getenv(key)
	if v == "" {
		return nil
	}
	return strings.Split(v, ",")
}
