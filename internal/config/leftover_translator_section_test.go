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

// Row 2.1 of the-bridge-stops-translating-in-both-directions. The bridge runs no translation service, so a
// translator section an older deployment left in the bridge's runtime file leaves that file and goes nowhere:
// no second file is written, and the journal names the file and the removal. This is requirement "The runtime
// configuration file has one authority", scenario "A leftover translator section leaves the bridge's own file
// and goes nowhere".
//
// Run: go test ./internal/config/ -run LeftoverTranslatorSection

// writeBridgeConfig writes a bridge runtime document in a temporary directory and names it to the
// loader the way an operator names one: PI_CONFIG_FILE. A test that wrote into the agent home of the
// machine running it would be editing the deployment's own settings.
func writeBridgeConfig(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, ConfigFileName)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("writing the fixture bridge configuration: %v", err)
	}
	t.Setenv("PI_CONFIG_FILE", path)
	t.Setenv("PIBOT_TELEGRAM_BOT_TOKEN", "fixture-token")
	t.Setenv("PIBOT_TELEGRAM_ALLOWED_USER_ID", "42")
	return path
}

func TestALeftoverTranslatorSectionLeavesTheBridgesFileAndGoesNowhere(t *testing.T) {
	bridgeFile := writeBridgeConfig(t, `{"telegramBotToken":"fixture-token","telegramAllowedUserId":42,"translator":{"enabled":true,"endpoint":"http://127.0.0.1:18083/v1/chat/completions","readerLanguage":"Russian"}}`)

	logged := &bytes.Buffer{}
	previous := log.Writer()
	log.SetOutput(logged)
	t.Cleanup(func() { log.SetOutput(previous) })

	Load()

	data, err := os.ReadFile(bridgeFile)
	if err != nil {
		t.Fatalf("reading the bridge runtime file after the load: %v", err)
	}
	document := map[string]json.RawMessage{}
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatalf("the bridge runtime file is not JSON this test can read: %v", err)
	}
	if _, holds := document["translator"]; holds {
		t.Fatalf("%s still carries a translator section after the load", bridgeFile)
	}

	entries, err := os.ReadDir(filepath.Dir(bridgeFile))
	if err != nil {
		t.Fatalf("reading the directory beside the bridge runtime file: %v", err)
	}
	for _, entry := range entries {
		if entry.Name() == ConfigFileName {
			continue
		}
		t.Fatalf("the load wrote a second file, %s: a translator section goes nowhere now, not into a settings file of a service this bridge does not run", filepath.Join(filepath.Dir(bridgeFile), entry.Name()))
	}

	line := logged.String()
	if !strings.Contains(line, "translator") || !strings.Contains(line, bridgeFile) {
		t.Fatalf("the removal was not journaled with the file it happened in. log read: %q", line)
	}
}
