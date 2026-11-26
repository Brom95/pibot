package config

import (
	"os"
	"path/filepath"
	"testing"
)

// Row 3.1 of a-long-answer-is-translated-in-chunks-or-says-so, read through row 1.1 of
// the-translator-captures-questions-and-keeps-its-own-file: the two budgets the answer path needs are settings
// the reader names in the translator's own file, with the default the design names, and they stay unreachable
// when no translator file was written at all.
//
// Run: go test ./internal/config/ -run Budget

// loadSettings stands a deployment up: the bridge's runtime file, and - when the caller writes one - the
// translator's own file beside it, which is where the loader looks when no variable names another place.
func loadSettings(t *testing.T, bridgeBody string, translatorBodies ...string) *Config {
	t.Helper()
	dir := t.TempDir()
	bridgePath := filepath.Join(dir, ConfigFileName)
	if err := os.WriteFile(bridgePath, []byte(bridgeBody), 0o600); err != nil {
		t.Fatalf("seed the settings file: %v", err)
	}
	t.Setenv("PI_CONFIG_FILE", bridgePath)
	if len(translatorBodies) > 0 {
		translatorPath := filepath.Join(dir, TranslatorConfigFileName)
		if err := os.WriteFile(translatorPath, []byte(translatorBodies[0]), 0o600); err != nil {
			t.Fatalf("seed the translator settings file: %v", err)
		}
	}
	return Load()
}

func TestTheAnswerBudgetsCarryTheDefaultsTheDesignNames(t *testing.T) {
	cfg := loadSettings(t, `{}`, `{"enabled":true,"endpoint":"http://127.0.0.1:18083/v1/chat/completions","readerLanguage":"Russian"}`)
	if cfg.Translator.MaxBytesPerCall != 3000 {
		t.Errorf("maxBytesPerCall: %d, want the design default 3000", cfg.Translator.MaxBytesPerCall)
	}
	// The reader's word of 2026-11-25: a time limit is something only he writes, so nothing is defaulted into it.
	if cfg.Translator.AnswerBudgetMs != 0 {
		t.Errorf("answerBudgetMs: %d - a time restriction was defaulted where the reader named none", cfg.Translator.AnswerBudgetMs)
	}
	if cfg.Translator.TimeoutMs != 0 {
		t.Errorf("timeoutMs: %d - the deadline of one call was defaulted too", cfg.Translator.TimeoutMs)
	}
	// The default the bridge filled in lands in the translator's own file, the only file those settings may be
	// written to, and not in the bridge's runtime document.
	written, err := os.ReadFile(translatorConfigFileFor(os.Getenv("PI_CONFIG_FILE")))
	if err != nil {
		t.Fatalf("reading the translator settings file back: %v", err)
	}
	const want = "\"maxBytesPerCall\": 3000"
	if !contains(string(written), want) {
		t.Errorf("the default was not written to the translator settings file: %s", written)
	}
}

// contains is strings.Contains kept local to this file so the fixture above stays the only thing it compares.
func contains(haystack string, needle string) bool {
	return len(needle) == 0 || (len(haystack) >= len(needle) && indexOf(haystack, needle) >= 0)
}

func indexOf(haystack string, needle string) int {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return i
		}
	}
	return -1
}

func TestTheReaderMayNameTheBudgetsHimself(t *testing.T) {
	cfg := loadSettings(t, `{}`, `{"enabled":true,"endpoint":"http://127.0.0.1:18083/v1/chat/completions","readerLanguage":"Russian","maxBytesPerCall":1200,"answerBudgetMs":9000}`)
	if cfg.Translator.MaxBytesPerCall != 1200 || cfg.Translator.AnswerBudgetMs != 9000 {
		t.Errorf("the budgets the reader wrote were not read: %+v", cfg.Translator)
	}
}

// No translator file written is no translator reachable, and the budgets stay at zero rather than being
// defaulted into a bridge that never asked for one.
func TestABridgeWithNoTranslatorFileCarriesNoBudgets(t *testing.T) {
	cfg := loadSettings(t, `{"workingDir":"/tmp"}`)
	if cfg.Translator.MaxBytesPerCall != 0 || cfg.Translator.AnswerBudgetMs != 0 {
		t.Errorf("budgets were invented for a bridge with no translator file: %+v", cfg.Translator)
	}
}
