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
	TelegramBotToken      string   `json:"telegramBotToken"`
	TelegramAllowedUserID int64    `json:"telegramAllowedUserId"`
	TelegramProjectRoot   string   `json:"telegramProjectRoot"`
	PiCLIPath             string   `json:"piCliPath"`
	PiArgs                []string `json:"piArgs"`
	PiProvider            string   `json:"piProvider"`
	PiModel               string   `json:"piModel"`
	WorkingDir            string   `json:"workingDir"`
	MaxSessions           int      `json:"maxSessions"`
	// HandoffWindowMs is PIBOT_HANDOFF_WINDOW_MS: how long an act of ending one host and raising another stands
	// against the next order read for the same conversation. It is read from the environment and written to the
	// document only when the reader stated it; zero leaves the centre default (manager.defaultHandoffWindow).
	HandoffWindowMs int    `json:"handoffWindowMs,omitempty"`
	StateFile       string `json:"stateFile"`
	TempDir         string `json:"tempDir"`
	LogFile         string `json:"logFile"`
	// Translator is the reader's side of the language (spec telegram-bridge, "The translator keeps its own
	// settings file"). It is read from the translator's own file and never from the bridge's runtime document, so it
	// carries no JSON tag here: writing this configuration cannot put translator settings into the bridge's file.
	// An empty Endpoint or an empty ReaderLanguage is the bridge saying "no translator here".
	Translator TranslatorConfig `json:"-"`

	configPath string
	// translatorConfigPath is where the translator settings this Config carries came from, remembered the same way
	// configPath is: the file a setting was read from is the only file it may be written back to.
	translatorConfigPath string
}

// TranslatorConfig names the local translation service and the reader's language. Nothing is defaulted into it: an
// empty Endpoint or an empty ReaderLanguage is the bridge saying "no translator here", and the bridge then sends
// the text it was given unchanged. ModelName is only what the service is asked to answer as - llama.cpp answers
// with the model it loaded regardless of this field.
type TranslatorConfig struct {
	Enabled        bool   `json:"enabled"`
	Endpoint       string `json:"endpoint"`
	ModelName      string `json:"model"`
	ReaderLanguage string `json:"readerLanguage"`
	TimeoutMs      int    `json:"timeoutMs,omitempty"`
	// MaxBytesPerCall and AnswerBudgetMs belong to a-long-answer-is-translated-in-chunks-or-says-so: the
	// service cannot be asked what it can hold (measured 2026-11-25: GET /props on the running llama-server
	// answers without any n_ctx or total_tokens key), so the piece size and the time an answer may cost are
	// named here. They are filled only for a translator the reader switched on.
	MaxBytesPerCall int `json:"maxBytesPerCall,omitempty"`
	AnswerBudgetMs  int `json:"answerBudgetMs,omitempty"`
	// Tools names the agent tools whose reported output the reader wants translated (spec telegram-bridge,
	// "The reader names the tools whose output the translator translates"). Nothing is defaulted into it: no list
	// is the reader saying he wants no tool output translated, which is the state this machine was put in on
	// 2026-11-26.
	Tools []string `json:"tools,omitempty"`
}

const (
	// defaultTranslatorMaxBytesPerCall is the design's answer to a measured ceiling: the service holds a
	// 4140-character source and truncates at 12060, so a piece of at most 3000 bytes is one it can finish.
	// There is deliberately no default time budget beside it - the reader's word of 2026-11-25 removed the
	// time-response limit, and a limit exists only when he writes one.
	defaultTranslatorMaxBytesPerCall = 3000
)

// ConfigFile is the location of the pibot runtime configuration inside the
// pi agent home directory (defaults to ~/.pi/agent/pibot.json).
const ConfigFileName = "pibot.json"

func ConfigFile() string {
	if v := os.Getenv("PI_CONFIG_FILE"); v != "" {
		return v
	}
	return filepath.Join(homeDir(), ".pi", "agent", ConfigFileName)
}

// TranslatorConfigFileName is the translator's own settings file. The translator is a service this repository
// installs on its own (its own repository, its own unit and its own record), so its settings stand beside the
// bridge's runtime file instead of inside it - the shape openspec/specs/project-workspace-layout/spec.md
// names for a unit that stands on its own.
const TranslatorConfigFileName = "pibot-translator.json"

// TranslatorConfigFile answers which file holds the translator settings: PIBOT_TRANSLATOR_CONFIG names one
// outright (the seam a test - and an operator - uses), otherwise it stands beside the bridge's runtime file.
func TranslatorConfigFile() string {
	if v := os.Getenv("PIBOT_TRANSLATOR_CONFIG"); v != "" {
		return v
	}
	return filepath.Join(homeDir(), ".pi", "agent", TranslatorConfigFileName)
}

// translatorConfigFileFor is TranslatorConfigFile with one thing known: a deployment that moved its runtime file
// moved its translator settings along with it, so the default place is beside that file rather than beside a
// home directory the deployment is not using.
func translatorConfigFileFor(configPath string) string {
	if v := os.Getenv("PIBOT_TRANSLATOR_CONFIG"); v != "" {
		return v
	}
	if configPath == "" {
		return TranslatorConfigFile()
	}
	return filepath.Join(filepath.Dir(configPath), TranslatorConfigFileName)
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
			if c.TelegramProjectRoot == "" {
				c.TelegramProjectRoot = defaults.TelegramProjectRoot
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
	// A deployment whose translator settings still sit inside the bridge's runtime file has them moved out once,
	// and then every translator setting is read from - and written back to - the translator's own file.
	moved := moveLegacyTranslatorSettings(c, data, path)
	loadTranslatorSettings(c)
	if changed || moved {
		if serr := Save(c); serr != nil {
			log.Printf("pibot: config Save failed: %v", serr)
		}
	}
	return c
}

// moveLegacyTranslatorSettings takes the translator settings out of the bridge's runtime document, which is
// where they lived before the translator kept a file of its own. The move happens once: after it the bridge's
// file carries no translator section, and a section found there while the translator's own file already exists
// is a stale claim about where the settings live rather than a second set of values.
func moveLegacyTranslatorSettings(c *Config, bridgeBytes []byte, bridgePath string) bool {
	if len(bridgeBytes) == 0 {
		return false
	}
	document := map[string]json.RawMessage{}
	if err := json.Unmarshal(bridgeBytes, &document); err != nil {
		return false
	}
	legacy, holds := document["translator"]
	if !holds {
		return false
	}
	own := translatorConfigFileFor(bridgePath)
	if info, err := os.Stat(own); err == nil && info.Mode().IsRegular() {
		log.Printf("pibot: %s still carries a translator section that %s already holds; the section was dropped from the bridge configuration", bridgePath, own)
		return true
	}
	settings := TranslatorConfig{}
	if err := json.Unmarshal(legacy, &settings); err != nil {
		log.Printf("pibot: the translator section in %s is not the JSON this bridge can carry (%v), so nothing was moved", bridgePath, err)
		return false
	}
	c.Translator = settings
	c.translatorConfigPath = own
	if err := SaveTranslator(c); err != nil {
		log.Printf("pibot: the translator settings could not be moved into %s: %v", own, err)
		return false
	}
	log.Printf("pibot: the translator settings moved from %s to %s; the translator keeps its own settings file now", bridgePath, own)
	return true
}

// loadTranslatorSettings reads the translator's own file. No file is no translator: the bridge sends the text
// it was given and makes no call, which is the state a reader who never asked for a translation service is in.
func loadTranslatorSettings(c *Config) {
	path := translatorConfigFileFor(c.configPath)
	c.translatorConfigPath = path
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	settings := TranslatorConfig{}
	if err := json.Unmarshal(data, &settings); err != nil {
		log.Printf("pibot: the translator settings file %s is not the JSON this bridge speaks (%v), so no translation is asked for", path, err)
		return
	}
	c.Translator = settings
	// A translator the reader switched on gets the piece budget the design names; one he did not switch on keeps
	// zeros so nothing of this is reachable. No time restriction is defaulted (the reader's word of 2026-11-25):
	// answerBudgetMs and timeoutMs stay exactly as written, and zero means the bridge waits as long as the
	// service takes.
	if c.Translator.Enabled && c.Translator.MaxBytesPerCall <= 0 {
		c.Translator.MaxBytesPerCall = defaultTranslatorMaxBytesPerCall
		if serr := SaveTranslator(c); serr != nil {
			log.Printf("pibot: the default piece budget could not be written to the translator settings file %s: %v", path, serr)
		}
	}
}

// SaveTranslator writes the translator settings to the file they were read from, and to no other file. A
// translator settings path this Config does not have - a Config built in a test rather than loaded - is refused
// the same way Save refuses a configuration with no file of its own.
func SaveTranslator(c *Config) error {
	if c == nil {
		return fmt.Errorf("no translator settings to save")
	}
	if c.translatorConfigPath == "" {
		return ErrNoConfigFile
	}
	data, err := json.MarshalIndent(c.Translator, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(c.translatorConfigPath, data, 0600)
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
	c.TelegramProjectRoot = getenv("TELEGRAM_PROJECT_ROOT", homeDir())
	// The managed pi launcher rather than one copy of pi's dist under one node version: the launcher
	// resolves the install's current release itself, so updating pi moves the daemon along with it
	// instead of leaving it aimed at a path the update removed.
	// A command name, not a location: the operating system resolves it against the PATH the process
	// is given, so a pi update - or a different machine - moves the daemon along with it. The adapter
	// names the same word as its own protocol default (internal/agent/pi DefaultCLIName); an operator
	// keeps the choice through PI_CLI_PATH or piCliPath in the runtime file.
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
