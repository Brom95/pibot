package app

import (
	"path/filepath"
	"testing"

	"github.com/brom/pibot/internal/config"
)

// TestTheRunRecordDocumentSitsBesideTheStateFile guards the one fact the run-ownership slice of row
// 5.2 must not disturb: building the run store in this root may not move the document it writes. The
// interface side used to raise the store from exactly this spelling, and the resume rules of rows 11.x
// read the runs a previous process left open - so a renamed or relocated document is not a tidy-up, it
// is a daemon that forgets what it was doing.
//
// Fails when: the file stops being named pibot-runs.json, or leaves the state file's directory, or
// follows something other than the configured state file.
func TestTheRunRecordDocumentSitsBesideTheStateFile(t *testing.T) {
	cfg := &config.Config{StateFile: "/var/lib/pibot/state.json"}

	got := runRecordFileFor(cfg)
	want := "/var/lib/pibot/pibot-runs.json"
	if got != want {
		t.Fatalf("run record document = %q, want %q", got, want)
	}
	if filepath.Dir(got) != filepath.Dir(cfg.StateFile) {
		t.Errorf("run record directory = %q, want the state file's own directory %q", filepath.Dir(got), filepath.Dir(cfg.StateFile))
	}

	// The state file the bridge is handed is the configured one, unchanged: the bridge's own tests
	// restart a run record from its state file, and if this root renamed or repointed it on the way
	// through, the two sides would be reading two documents.
	settings, _ := settingsForConfig(cfg)
	if settings.StateFile != cfg.StateFile {
		t.Errorf("the state file handed to the interface side = %q, want the configured %q", settings.StateFile, cfg.StateFile)
	}
}
