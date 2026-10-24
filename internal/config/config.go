package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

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
	StateFile             string   `json:"stateFile"`
	TempDir               string   `json:"tempDir"`
	LogFile               string   `json:"logFile"`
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
	c := defaultConfig()
	data, err := os.ReadFile(ConfigFile())
	if err == nil {
		if err := json.Unmarshal(data, c); err != nil {
			c = defaultConfig()
		}
	}
	return c
}

func Save(c *Config) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(ConfigFile(), data, 0600)
}

func defaultConfig() *Config {
	c := &Config{}
	c.TelegramBotToken = getenv("TELEGRAM_BOT_TOKEN", "")
	c.TelegramAllowedUserID = int64(atoiEnv("TELEGRAM_ALLOWED_USER_ID", 0))
	c.TelegramProjectRoot = getenv("TELEGRAM_PROJECT_ROOT", homeDir())
	c.PiCLIPath = getenv("PI_CLI_PATH", "/home/brom/.nvm/versions/node/v24.22.0/lib/node_modules/@earendil-works/pi-coding-agent/dist/cli.js")
	if c.PiCLIPath == "" {
		c.PiCLIPath = "pi"
	}
	c.PiArgs = splitArgsEnv("PI_ARGS")
	c.PiProvider = getenv("PI_PROVIDER", "")
	c.PiModel = getenv("PI_MODEL", "")
	c.WorkingDir = getenv("PI_WORKDIR", "/media/brom/storage/Projects/personal")
	c.MaxSessions = atoiEnv("PI_MAX_SESSIONS", 8)
	c.StateFile = getenv("PI_STATE_FILE", filepath.Join(homeDir(), ".pi", "agent", "pibot-state.json"))
	c.TempDir = getenv("PI_TEMP_DIR", filepath.Join(homeDir(), ".pi", "agent", "tmp", "pibot"))
	c.LogFile = getenv("PI_LOG_FILE", "/tmp/pibot-bot.log")
	return c
}

func homeDir() string {
	if h := os.Getenv("HOME"); h != "" {
		return h
	}
	return "/home/brom"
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
