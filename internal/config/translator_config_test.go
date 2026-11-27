package config

import (
	"bytes"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Rows 1.1 and 1.2 of the-translator-captures-questions-and-keeps-its-own-file: the translator is a service of
// its own (its own repository installs it, and openspec/specs/project-workspace-layout/spec.md is where a
// service like that stands as a unit of its own), so its
// settings live in a file of their own instead of a section inside the bridge's runtime document. A bridge with
// no such file makes no translation call at all - the state a reader who never asked for a translator is in.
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

// writeTranslatorSettings writes the translator's own settings file and names it to the loader the way an
// operator names it: PIBOT_TRANSLATOR_CONFIG. A test that wrote the settings into the home directory of the
// machine running the test would be editing the reader's own service settings.
func writeTranslatorSettings(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "pibot-translator.json")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("writing the fixture translator settings: %v", err)
	}
	t.Setenv("PIBOT_TRANSLATOR_CONFIG", path)
	return path
}

// The whole point of the separate file: the bridge reads what the reader wrote there.
func TestTheTranslatorSettingsComeFromTheirOwnFile(t *testing.T) {
	writeConfig(t, `{"telegramBotToken":"fixture-token","telegramAllowedUserId":42}`)
	writeTranslatorSettings(t, `{"enabled":true,"endpoint":"http://127.0.0.1:18083/v1/chat/completions","model":"hy-mt3","readerLanguage":"Russian","timeoutMs":8000}`)
	c := Load()
	if !c.Translator.Enabled {
		t.Fatalf("the translator file said enabled true and the bridge read nothing")
	}
	if c.Translator.Endpoint != "http://127.0.0.1:18083/v1/chat/completions" {
		t.Errorf("endpoint: %q - the translator's own file was never read", c.Translator.Endpoint)
	}
	if c.Translator.ReaderLanguage != "Russian" {
		t.Errorf("readerLanguage: %q", c.Translator.ReaderLanguage)
	}
	if c.Translator.ModelName != "hy-mt3" || c.Translator.TimeoutMs != 8000 {
		t.Errorf("model and timeout: %+v", c.Translator)
	}
}

// The translator settings have their own authority (requirement "The runtime configuration file has one
// authority"): writing the bridge's configuration back must not put translator settings into it.
func TestSavingTheBridgeConfigurationWritesNoTranslatorSettings(t *testing.T) {
	bridgeFile := writeConfig(t, `{"telegramBotToken":"fixture-token","telegramAllowedUserId":42,"maxSessions":0}`)
	writeTranslatorSettings(t, `{"enabled":true,"endpoint":"http://127.0.0.1:18083/v1/chat/completions","readerLanguage":"Russian"}`)
	c := Load()
	if c.Translator.Endpoint == "" {
		t.Fatalf("the bridge kept no translator settings to write anywhere: %+v", c.Translator)
	}
	if err := Save(c); err != nil {
		t.Fatalf("saving the bridge configuration: %v", err)
	}
	raw, err := os.ReadFile(bridgeFile)
	if err != nil {
		t.Fatalf("reading the bridge configuration back: %v", err)
	}
	document := map[string]json.RawMessage{}
	if err := json.Unmarshal(raw, &document); err != nil {
		t.Fatalf("the bridge configuration is not the JSON this project writes: %v", err)
	}
	if _, holds := document["translator"]; holds {
		t.Errorf("the bridge's runtime file carries translator settings again: %s", raw)
	}
	for _, key := range []string{"endpoint", "readerLanguage"} {
		if translatorFileHolds(t, key) {
			return
		}
	}
	t.Errorf("the translator settings were not written where they belong: %+v", c.Translator)
}

// translatorFileHolds says whether the translator's own file carries one JSON key.
func translatorFileHolds(t *testing.T, key string) bool {
	t.Helper()
	path := os.Getenv("PIBOT_TRANSLATOR_CONFIG")
	if path == "" {
		return false
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	var document map[string]json.RawMessage
	if err := json.Unmarshal(raw, &document); err != nil {
		return false
	}
	_, holds := document[key]
	return holds
}

// Row 4.1: the tool names the reader wants translated are settings like every other one - written by him in the
// translator's own file, read from it, and nothing is defaulted into them.
func TestTheTranslatorFileNamesTheToolsItCovers(t *testing.T) {
	writeConfig(t, `{"telegramBotToken":"fixture-token","telegramAllowedUserId":42}`)
	writeTranslatorSettings(t, `{"enabled":true,"endpoint":"http://127.0.0.1:18083/v1/chat/completions","readerLanguage":"Russian","tools":["service_journal","vcc_recall"]}`)
	c := Load()
	if len(c.Translator.Tools) != 2 || c.Translator.Tools[0] != "service_journal" || c.Translator.Tools[1] != "vcc_recall" {
		t.Fatalf("the tool names in the translator's own file were not read: %+v", c.Translator)
	}
}

// Row 1.2: a reader whose translator settings still sit inside the bridge's runtime file - which is exactly the
// state this machine was in on 2026-11-25 - finds them moved into the translator's own file, once, with the move
// named in the log. The bridge's file comes back without the section, because a configuration cannot be written
// to a file it was not read from.
func TestALegacyTranslatorSectionMovesIntoItsOwnFileOnce(t *testing.T) {
	bridgeFile := writeConfig(t, `{"telegramBotToken":"fixture-token","telegramAllowedUserId":42,"translator":{"enabled":true,"endpoint":"http://127.0.0.1:18083/v1/chat/completions","model":"hy-mt3","readerLanguage":"Russian","timeoutMs":15000}}`)
	own := filepath.Join(filepath.Dir(bridgeFile), TranslatorConfigFileName)
	var logged bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logged)
	defer log.SetOutput(previous)

	c := Load()
	if c.Translator.Endpoint != "http://127.0.0.1:18083/v1/chat/completions" || c.Translator.ReaderLanguage != "Russian" || c.Translator.TimeoutMs != 15000 {
		t.Fatalf("the settings in the bridge file were not carried to the bridge: %+v", c.Translator)
	}
	raw, err := os.ReadFile(own)
	if err != nil {
		t.Fatalf("the translator settings did not land in their own file %s: %v", own, err)
	}
	for _, want := range []string{"http://127.0.0.1:18083/v1/chat/completions", "hy-mt3", "Russian", "15000"} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("the moved settings do not carry %q: %s", want, raw)
		}
	}
	if bridgeHoldsTranslatorSection(t, bridgeFile) {
		t.Errorf("the bridge runtime file still carries a translator section")
	}
	line := logged.String()
	if !strings.Contains(line, "translator") || !strings.Contains(line, bridgeFile) || !strings.Contains(line, own) {
		t.Errorf("the move is not named in the log with both files: %q", line)
	}

	// Once means once: a second load of the moved settings moves nothing and says nothing.
	logged.Reset()
	again := Load()
	if again.Translator.TimeoutMs != 15000 {
		t.Fatalf("the moved settings did not survive the next load: %+v", again.Translator)
	}
	if strings.Contains(logged.String(), "moved") {
		t.Errorf("the settings moved a second time: %q", logged.String())
	}
}

// bridgeHoldsTranslatorSection reads the bridge runtime document back and says whether it still carries the
// translator section the reader wrote before this file existed.
func bridgeHoldsTranslatorSection(t *testing.T, path string) bool {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading the bridge configuration back: %v", err)
	}
	document := map[string]json.RawMessage{}
	if err := json.Unmarshal(raw, &document); err != nil {
		t.Fatalf("the bridge configuration is not the JSON this project writes: %v", err)
	}
	_, holds := document["translator"]
	return holds
}

// No translator file, and nothing in the bridge's file: the bridge sends the text it was given.
func TestNoTranslatorSettingsMeansNoCall(t *testing.T) {
	writeConfig(t, `{"telegramBotToken":"fixture-token","telegramAllowedUserId":42}`)
	c := Load()
	if c.Translator.Enabled {
		t.Fatalf("a bridge with no translator file enabled the translator")
	}
	if c.Translator.Endpoint != "" || c.Translator.ReaderLanguage != "" {
		t.Fatalf("the bridge invented a translator it was never given: %+v", c.Translator)
	}
	// The rest of the configuration is untouched by the new file.
	if c.MaxSessions <= 0 || c.StateFile == "" || c.TempDir == "" || c.LogFile == "" {
		t.Fatalf("the defaults stopped standing: %+v", c)
	}
	if c.PiCLIPath == "" || c.WorkingDir == "" {
		t.Fatalf("the deployment defaults stopped standing: %+v", c)
	}
}

// A reader who wrote the file and wants the translator off says so; the file standing is not the translator
// being on.
func TestTheTranslatorFileStandsButSaysNo(t *testing.T) {
	writeConfig(t, `{"telegramBotToken":"fixture-token","telegramAllowedUserId":42}`)
	writeTranslatorSettings(t, `{"enabled":false,"endpoint":"http://127.0.0.1:18083/v1/chat/completions","readerLanguage":"Russian"}`)
	c := Load()
	if c.Translator.Enabled {
		t.Fatalf("enabled false was read as yes")
	}
}
