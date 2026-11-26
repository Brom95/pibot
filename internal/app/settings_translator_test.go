package app

import (
	"testing"

	"github.com/brom/pibot/internal/config"
)

// Row 4.1 / 2.2 of the-readers-side-of-the-bridge-speaks-his-language, read through row 1.3 of
// the-translator-captures-questions-and-keeps-its-own-file: the root is the only place that reads a settings
// file - the bridge's own, and the translator's own - and the bridge sees the translator as its Settings shape.
// A reader who wrote translator settings has to find them on the other side of the wiring, and a reader who wrote
// nothing has to find nothing there.
//
// Run: go test ./internal/app/ -run Translator

func TestTheTranslatorSectionReachesTheBridgeSettings(t *testing.T) {
	settings, _ := settingsForConfig(&config.Config{
		Translator: config.TranslatorConfig{
			Enabled:        true,
			Endpoint:       "http://127.0.0.1:18083/v1/chat/completions",
			ModelName:      "hy-mt3",
			ReaderLanguage: "Russian",
			TimeoutMs:      8000,
		},
	})
	if settings.Translator.Endpoint != "http://127.0.0.1:18083/v1/chat/completions" {
		t.Errorf("the endpoint stopped on the way to the bridge: %+v", settings.Translator)
	}
	if settings.Translator.ReaderLanguage != "Russian" || settings.Translator.ModelName != "hy-mt3" {
		t.Errorf("the service or the language stopped on the way: %+v", settings.Translator)
	}
	if settings.Translator.TimeoutMs != 8000 {
		t.Errorf("timeoutMs: %d", settings.Translator.TimeoutMs)
	}
}

// A section the reader wrote and turned off stays off: the bridge must not call anything.
func TestATranslatorTheReaderTurnedOffReachesTheBridgeTurnedOff(t *testing.T) {
	settings, _ := settingsForConfig(&config.Config{Translator: config.TranslatorConfig{
		Enabled:        false,
		Endpoint:       "http://127.0.0.1:18083/v1/chat/completions",
		ReaderLanguage: "Russian",
	}})
	if settings.Translator.Endpoint != "" || settings.Translator.ReaderLanguage != "" {
		t.Errorf("a translator the reader turned off is still callable: %+v", settings.Translator)
	}
}

// Row 1.3 of the-translator-captures-questions-and-keeps-its-own-file: the tool names the reader wrote in the
// translator's own settings have to reach the bridge, because the bridge is the side that decides which tool's
// output it translates.
func TestTheToolNamesReachTheBridge(t *testing.T) {
	settings, _ := settingsForConfig(&config.Config{Translator: config.TranslatorConfig{
		Enabled:        true,
		Endpoint:       "http://127.0.0.1:18083/v1/chat/completions",
		ReaderLanguage: "Russian",
		Tools:          []string{"service_journal", "vcc_recall"},
	}})
	if len(settings.Translator.Tools) != 2 || settings.Translator.Tools[0] != "service_journal" || settings.Translator.Tools[1] != "vcc_recall" {
		t.Fatalf("the tool names stopped on the way to the bridge: %+v", settings.Translator)
	}
}

func TestNoTranslatorSectionLeavesTheBridgeAsItWas(t *testing.T) {
	settings, _ := settingsForConfig(&config.Config{WorkingDir: "/tmp"})
	if settings.Translator.Endpoint != "" || settings.Translator.ReaderLanguage != "" {
		t.Errorf("the wiring invented a translator: %+v", settings.Translator)
	}
}
