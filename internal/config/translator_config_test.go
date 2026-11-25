package config

import (
	"os"
	"path/filepath"
	"testing"
)

// Row 4.1 of the-readers-side-of-the-bridge-speaks-his-language: the translator is a stated word, not a default
// the bridge takes on its own. A pibot.json without the translator section must load to exactly the configuration
// it loaded before this change existed - same fields, same values, no endpoint the bridge would call.
//
// Run: go test ./internal/config/ -run Translator

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, ConfigFileName)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("writing the fixture config: %v", err)
	}
	t.Setenv("PI_CONFIG_FILE", path)
	t.Setenv("PIBOT_TELEGRAM_BOT_TOKEN", "fixture-token")
	t.Setenv("PIBOT_TELEGRAM_ALLOWED_USER_ID", "42")
	return path
}

func TestNoTranslatorSectionMeansNoCall(t *testing.T) {
	writeConfig(t, `{"telegramBotToken":"fixture-token","telegramAllowedUserId":42}`)
	c := Load()
	if c.Translator.Enabled {
		t.Fatalf("a config with no translator section enabled the translator")
	}
	if c.Translator.Endpoint != "" || c.Translator.ReaderLanguage != "" {
		t.Fatalf("the bridge inherited a translator it was never given: %+v", c.Translator)
	}
	// The rest of the configuration is untouched by the new section. Credentials are the one part Load is
	// allowed to rewrite from telegram.json (that reconciliation predates this change), so they are not what this
	// test holds - the defaults and the absence of a translator are.
	if c.MaxSessions <= 0 || c.StateFile == "" || c.TempDir == "" || c.LogFile == "" {
		t.Fatalf("the defaults stopped standing: %+v", c)
	}
	if c.PiCLIPath == "" || c.WorkingDir == "" {
		t.Fatalf("the deployment defaults stopped standing: %+v", c)
	}
}

func TestTheTranslatorSectionIsReadAsWritten(t *testing.T) {
	writeConfig(t, `{"telegramBotToken":"fixture-token","telegramAllowedUserId":42,"translator":{"enabled":true,"endpoint":"http://127.0.0.1:18083/v1/chat/completions","model":"hy-mt3","readerLanguage":"Russian","timeoutMs":8000}}`)
	c := Load()
	if !c.Translator.Enabled {
		t.Fatalf("the reader wrote enabled true and it was not read")
	}
	if c.Translator.Endpoint != "http://127.0.0.1:18083/v1/chat/completions" {
		t.Errorf("endpoint: %q", c.Translator.Endpoint)
	}
	if c.Translator.ReaderLanguage != "Russian" {
		t.Errorf("readerLanguage: %q", c.Translator.ReaderLanguage)
	}
	if c.Translator.ModelName != "hy-mt3" || c.Translator.TimeoutMs != 8000 {
		t.Errorf("model and timeout: %+v", c.Translator)
	}
}

// A reader who wrote the section and wants it off says so; deleting the file is not the only way to stop a call.
func TestTheSectionStandsButSaysNo(t *testing.T) {
	writeConfig(t, `{"telegramBotToken":"fixture-token","telegramAllowedUserId":42,"translator":{"enabled":false,"endpoint":"http://127.0.0.1:18083/v1/chat/completions","readerLanguage":"Russian"}})`)
	c := Load()
	if c.Translator.Enabled {
		t.Fatalf("enabled false was read as yes")
	}
}

// The section has to carry everything a client needs, because the bridge builds the client from the config
// alone - it names no endpoint and no language of its own.
func TestTheSectionCarriesWhatAClientNeeds(t *testing.T) {
	writeConfig(t, `{"telegramBotToken":"fixture-token","telegramAllowedUserId":42,"translator":{"enabled":true,"endpoint":"http://127.0.0.1:18083/v1/chat/completions","model":"hy-mt3","readerLanguage":"Russian"}}`)
	c := Load()
	if c.Translator.Endpoint == "" || c.Translator.ReaderLanguage == "" || c.Translator.ModelName == "" {
		t.Fatalf("the section does not carry a client: %+v", c.Translator)
	}
	if c.Translator.TimeoutMs != 0 && c.Translator.TimeoutMs < 1000 {
		t.Errorf("timeoutMs is below one second: %d", c.Translator.TimeoutMs)
	}
}
