package tune

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Row 3.1, the configured half of it. The three files that name a model on this machine disagree in
// their own ways: pibot.json carries an empty piProvider and piModel (measured 13:14:49 UTC), the
// pi settings file carries defaultProvider and defaultModel, and models.json is not strict JSON
// because of a trailing comma after the last model (measured 13:01 UTC). The reader has to name where
// each value came from and report the malformed file without repairing it.

const modelsJSONFixture = `{
  "providers": {
    "strata": {
      "baseUrl": "http://127.0.0.1:8080/v1",
      "api": "openai-completions",
      "models": [
        {
          "id": "qwen3.8-flash-next-iq3_xxs",
          "reasoning": true,
          "contextWindow": 250000,
          "maxTokens": 80000,
          "thinkingLevelMap": {
            "off": "none",
            "low": "low"
          }
        },
      ]
    }
  }
}`

func writeModelFixture(t *testing.T, pibotBody, settingsBody string) string {
	t.Helper()
	agentHome := t.TempDir()
	if err := os.WriteFile(filepath.Join(agentHome, "models.json"), []byte(modelsJSONFixture), 0o600); err != nil {
		t.Fatalf("cannot write models.json: %v", err)
	}
	if pibotBody != "" {
		if err := os.WriteFile(filepath.Join(agentHome, "pibot.json"), []byte(pibotBody), 0o600); err != nil {
			t.Fatalf("cannot write pibot.json: %v", err)
		}
	}
	if settingsBody != "" {
		if err := os.WriteFile(filepath.Join(agentHome, "settings.json"), []byte(settingsBody), 0o600); err != nil {
			t.Fatalf("cannot write settings.json: %v", err)
		}
	}
	return agentHome
}

func TestModelConfigFallsBackWhenTheBridgeValuesAreEmpty(t *testing.T) {
	// The live pibot.json shape: piProvider and piModel present but empty.
	agentHome := writeModelFixture(t, `{"piProvider":"","piModel":""}`, `{"defaultProvider":"strata","defaultModel":"qwen3.8-flash-next-iq3_xxs"}`)
	got, err := ReadModelConfig(agentHome, "", "")
	if err != nil {
		t.Fatalf("read refused: %v", err)
	}
	if got.Provider != "strata" || got.ModelID != "qwen3.8-flash-next-iq3_xxs" {
		t.Fatalf("the settings fallback did not produce the model: got %q / %q", got.Provider, got.ModelID)
	}
	if !strings.Contains(got.ModelFrom, "settings.json") {
		t.Errorf("the model source is not named: %q", got.ModelFrom)
	}
	if got.BaseURL != "http://127.0.0.1:8080/v1" {
		t.Errorf("the provider base URL: got %q", got.BaseURL)
	}
	if got.ConfiguredContextWindow != 250000 {
		t.Errorf("the configured window: got %d", got.ConfiguredContextWindow)
	}
	if got.ThinkingLevelMap["off"] != "none" {
		t.Errorf("the thinking level map was not read: %v", got.ThinkingLevelMap)
	}
	found := false
	for _, note := range got.Notes {
		if strings.Contains(note, "trailing comma") && strings.Contains(note, "line 16") {
			found = true
		}
	}
	if !found {
		t.Errorf("the malformed model file is not reported as a finding: %v", got.Notes)
	}
}

func TestModelFileIsReportedNotRepaired(t *testing.T) {
	agentHome := writeModelFixture(t, "", `{"defaultProvider":"strata","defaultModel":"qwen3.8-flash-next-iq3_xxs"}`)
	path := filepath.Join(agentHome, "models.json")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot read the fixture: %v", err)
	}
	if _, err := ReadModelConfig(agentHome, "", ""); err != nil {
		t.Fatalf("read refused: %v", err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot re-read the fixture: %v", err)
	}
	if string(before) != string(after) {
		t.Fatal("the read changed models.json: the tuner is allowed to write the engine config only")
	}
}

func TestModelConfigPrefersTheBridgeFileAndThenTheFlag(t *testing.T) {
	agentHome := writeModelFixture(t, `{"piProvider":"strata","piModel":"qwen3.8-flash-next-iq3_xxs"}`, `{"defaultProvider":"other","defaultModel":"other-model"}`)
	got, err := ReadModelConfig(agentHome, "", "")
	if err != nil {
		t.Fatalf("read refused: %v", err)
	}
	if !strings.Contains(got.ProviderFrom, "pibot.json") || !strings.Contains(got.ModelFrom, "pibot.json") {
		t.Errorf("the bridge file did not win over the settings file: %q / %q", got.ProviderFrom, got.ModelFrom)
	}
	flagged, err := ReadModelConfig(agentHome, "strata", "qwen3.8-flash-next-iq3_xxs")
	if err != nil {
		t.Fatalf("read with the flag refused: %v", err)
	}
	if !strings.Contains(flagged.ModelFrom, "-model") || !strings.Contains(flagged.ProviderFrom, "-provider") {
		t.Errorf("the flag did not name itself as the source: %q / %q", flagged.ProviderFrom, flagged.ModelFrom)
	}
}

func TestModelConfigRefusesAnUnknownModelAndNamesWhatExists(t *testing.T) {
	agentHome := writeModelFixture(t, "", `{"defaultProvider":"strata","defaultModel":"no-such-model"}`)
	_, err := ReadModelConfig(agentHome, "", "")
	if err == nil {
		t.Fatal("an unknown model was accepted")
	}
	if !strings.Contains(err.Error(), "no-such-model") || !strings.Contains(err.Error(), "qwen3.8-flash-next-iq3_xxs") {
		t.Errorf("the refusal does not name the model asked for and the models that exist: %v", err)
	}
}
