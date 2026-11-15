package app

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/brom/pibot/internal/config"
	bridge "github.com/brom/pibot/internal/ui/telegram"
)

// TestTheSettingsStoreWritesWhereTheSettingsCameFrom holds the half of Decision 18 of
// layered-module-architecture (row 16.14) that belongs to the wiring: the interface side states the id
// it learned, and this side writes it where the settings came from - and nowhere else. A configuration
// that was never loaded from a file has no file to write, and the store answers with the interface
// side's own refusal rather than the settings package's, which is what lets the bridge log the sentence
// it has always logged.
func TestTheSettingsStoreWritesWhereTheSettingsCameFrom(t *testing.T) {
	dir := t.TempDir()
	settingsFile := filepath.Join(dir, "pibot.json")
	seeded := []byte(`{"workingDir":"/tmp","stateFile":"` + filepath.Join(dir, "pibot-state.json") + `","telegramAllowedUserId":0}`)
	if err := os.WriteFile(settingsFile, seeded, 0o600); err != nil {
		t.Fatalf("seed the settings file: %v", err)
	}
	t.Setenv("PI_CONFIG_FILE", settingsFile)

	// The settings package fills unusable values from the deployment when it loads a file, so this test
	// does not claim the id starts at zero: it claims the id it is about to write is not in the file
	// first, and is in it afterwards.
	settings, store := settingsForConfig(config.Load())
	if settings.StateFile == "" {
		t.Fatal("the loaded settings name no state file, so the file under test is not the one they came from")
	}
	if err := store.KeepAllowedUser(4242); err != nil {
		t.Fatalf("the store refused to write settings that came from a file: %v", err)
	}

	got, err := os.ReadFile(settingsFile)
	if err != nil {
		t.Fatalf("read the settings file back: %v", err)
	}
	if bytes.Contains(seeded, []byte(`4242`)) {
		t.Fatalf("the seeded settings file already named the id this test writes:\n%s", seeded)
	}
	if bytes.Equal(got, seeded) {
		t.Fatalf("the store wrote nothing to the file the settings came from: %d bytes in, %d bytes out", len(seeded), len(got))
	}
	if !bytes.Contains(got, []byte(`"telegramAllowedUserId": 4242`)) {
		// The file is dumped in full only when this fails, and a written settings file carries
		// credentials: name the fact, not the contents.
		t.Fatalf("the written settings do not name the id the store was handed (the file is %d bytes)", len(got))
	}

	// Settings this process made up rather than loaded have no file, and the store says so in the
	// interface side's words so the bridge's own sentence still reaches the journal.
	_, handMade := settingsForConfig(&config.Config{WorkingDir: "/tmp"})
	if err := handMade.KeepAllowedUser(7); err != bridge.ErrNoSettingsFile {
		t.Fatalf("the store answered %v for settings never loaded from a file, want ErrNoSettingsFile", err)
	}
}
