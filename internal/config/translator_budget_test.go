package config

import (
	"os"
	"path/filepath"
	"testing"
)

// Row 3.1 of a-long-answer-is-translated-in-chunks-or-says-so. The service cannot be asked what it can
// hold - measured on this machine, GET /props on the running llama-server answers without any
// n_ctx or total_tokens key - so the two budgets the answer path needs are settings the reader
// names, with the defaults the design names, and they stay unreachable when no translator section
// was written at all.
//
// Run: go test ./internal/config/ -run Budget

func loadSettings(t *testing.T, body string) *Config {
	t.Helper()
	path := filepath.Join(t.TempDir(), "pibot.json")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("seed the settings file: %v", err)
	}
	t.Setenv("PI_CONFIG_FILE", path)
	return Load()
}

func TestTheAnswerBudgetsCarryTheDefaultsTheDesignNames(t *testing.T) {
	cfg := loadSettings(t, `{"translator":{"enabled":true,"endpoint":"http://127.0.0.1:18083/v1/chat/completions","readerLanguage":"Russian"}}`)
	if cfg.Translator.MaxBytesPerCall != 3000 {
		t.Errorf("maxBytesPerCall: %d, want the design default 3000", cfg.Translator.MaxBytesPerCall)
	}
	// The reader's word of 2026-11-25: «for long responses, and for any response, we remove the
	// time-response limit ... if there is a timeout and you didn't stay within it, submit the report as it
	// is». A time limit is therefore something only he writes: nothing is defaulted into it.
	if cfg.Translator.AnswerBudgetMs != 0 {
		t.Errorf("answerBudgetMs: %d - a time restriction was defaulted where the reader named none", cfg.Translator.AnswerBudgetMs)
	}
	if cfg.Translator.TimeoutMs != 0 {
		t.Errorf("timeoutMs: %d - the deadline of one call was defaulted too", cfg.Translator.TimeoutMs)
	}
}

func TestTheReaderMayNameTheBudgetsHimself(t *testing.T) {
	cfg := loadSettings(t, `{"translator":{"enabled":true,"endpoint":"http://127.0.0.1:18083/v1/chat/completions","readerLanguage":"Russian","maxBytesPerCall":1200,"answerBudgetMs":9000}}`)
	if cfg.Translator.MaxBytesPerCall != 1200 || cfg.Translator.AnswerBudgetMs != 9000 {
		t.Errorf("the budgets the reader wrote were not read: %+v", cfg.Translator)
	}
}

// No section written is no translator reachable, and the budgets stay at zero rather than being
// defaulted into a bridge that never asked for one.
func TestABridgeWithNoTranslatorSectionCarriesNoBudgets(t *testing.T) {
	cfg := loadSettings(t, `{"workingDir":"/tmp"}`)
	if cfg.Translator.MaxBytesPerCall != 0 || cfg.Translator.AnswerBudgetMs != 0 {
		t.Errorf("budgets were invented for a bridge with no translator: %+v", cfg.Translator)
	}
}
