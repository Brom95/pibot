package app

import (
	"testing"

	"github.com/brom/pibot/internal/config"
)

// Row 4.1 / 2.2 of the-readers-side-of-the-bridge-speaks-his-language: the root is the only place that reads a
// settings file, and the bridge sees the translator as its own Settings shape. A reader who wrote the section
// into pibot.json has to find it on the other side of the wiring, and a reader who wrote nothing has to find
// nothing there.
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

func TestNoTranslatorSectionLeavesTheBridgeAsItWas(t *testing.T) {
	settings, _ := settingsForConfig(&config.Config{WorkingDir: "/tmp"})
	if settings.Translator.Endpoint != "" || settings.Translator.ReaderLanguage != "" {
		t.Errorf("the wiring invented a translator: %+v", settings.Translator)
	}
}
