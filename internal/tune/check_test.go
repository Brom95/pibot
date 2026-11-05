package tune

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// checkHomeFixture is a pi agent home the engine load check can be pointed at: the two files pi reads at
// start-up and the npm tree the engine extension lives in.
func checkHomeFixture(t *testing.T, name string) AgentHome {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte("{\n  \"packages\": [\"npm:pi-blackhole\"]\n}\n"), 0o600); err != nil {
		t.Fatalf("cannot write the fixture settings: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "models.json"), []byte("{\n  \"providers\": {}\n}\n"), 0o600); err != nil {
		t.Fatalf("cannot write the fixture models: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "npm", "node_modules"), 0o700); err != nil {
		t.Fatalf("cannot write the fixture npm tree: %v", err)
	}
	return AgentHome{Dir: dir, Kind: "fixture", Source: "the test fixture named " + name}
}

// The scratch home the check runs pi against has to carry the candidate file, the two start-up files of the
// home it came from, and the npm tree the engine extension sits in. Without the last one the extension never
// loads and the check reports a clean file it never read.
func TestTheScratchHomeCarriesTheCandidateAndTheTreeTheEngineNeeds(t *testing.T) {
	home := checkHomeFixture(t, "scratch")
	candidate := []byte("{\n  \"workerAttemptTimeoutMs\": 340000\n}\n")
	scratch, err := buildScratchHome(home, candidate)
	defer os.RemoveAll(scratch)
	if err != nil {
		t.Fatalf("the scratch home refused to build: %v", err)
	}
	carried, err := os.ReadFile(filepath.Join(scratch, "pi-blackhole", "pi-blackhole-config.json"))
	if err != nil {
		t.Fatalf("the scratch home does not carry the candidate file: %v", err)
	}
	if string(carried) != string(candidate) {
		t.Fatalf("the scratch home wrote a different candidate than the one it was handed")
	}
	for _, name := range []string{"settings.json", "models.json"} {
		if _, err := os.Stat(filepath.Join(scratch, name)); err != nil {
			t.Fatalf("the scratch home does not carry %s, so the extension would not load the way it loads in the real home", name)
		}
	}
	link, err := os.Readlink(filepath.Join(scratch, "npm"))
	if err != nil {
		t.Fatalf("the scratch home does not link the npm tree: %v", err)
	}
	if link != filepath.Join(home.Dir, "npm") {
		t.Fatalf("the npm link points at %s, not at the tree of the home it came from", link)
	}
	info, err := os.Stat(filepath.Join(scratch, "pi-blackhole", "pi-blackhole-config.json"))
	if err != nil {
		t.Fatalf("cannot stat the candidate file: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("the candidate file sits at mode %o, want 0600", info.Mode().Perm())
	}
}

// Only a warning the candidate added is a reason to stop a write. A warning the live file already causes is
// the reader own problem and is reported instead of blamed on the tuner.
func TestOnlyAWarningTheCandidateAddedStopsTheWrite(t *testing.T) {
	baseline := []string{"blackhole: compactAfterPresets[\"mine\"] is not an array; dropping preset"}
	candidate := []string{
		"blackhole: compactAfterPresets[\"mine\"] is not an array; dropping preset",
		"blackhole: unknown compaction preset \"no-such-name\" — falling back to the built-in \"default\" curve",
	}
	added := NewWarnings(baseline, candidate)
	if len(added) != 1 {
		t.Fatalf("the check named %d new warnings, want the one the candidate added: %v", len(added), added)
	}
	if !strings.Contains(added[0], "no-such-name") {
		t.Fatalf("the new warning named is not the one the candidate added: %s", added[0])
	}
	if len(NewWarnings(baseline, baseline)) != 0 {
		t.Fatalf("the same warnings were named as new")
	}
}

func TestTheCheckRefusesWhenItHasNoBinaryToRun(t *testing.T) {
	home := checkHomeFixture(t, "nobinary")
	_, err := LoadCheck{PiBinary: "", Timeout: time.Second}.Run(home, []byte("{}"))
	if err == nil || !strings.Contains(err.Error(), "no pi binary") {
		t.Fatalf("the check did not name the missing binary: %v", err)
	}
	_, err = LoadCheck{PiBinary: filepath.Join(home.Dir, "no-such-pi"), Timeout: time.Second}.Run(home, []byte("{}"))
	if err == nil || !strings.Contains(err.Error(), "no-such-pi") {
		t.Fatalf("the check did not name the binary it could not run: %v", err)
	}
}

// resolvePiBinary names which input produced the path it chose, the way every other resolution in this tuner
// does, and a refusal names every candidate it tried.
func TestThePiBinaryIsResolvedAndItsSourceIsNamed(t *testing.T) {
	home := checkHomeFixture(t, "binary")
	flagged := filepath.Join(home.Dir, "flagged-pi")
	if err := os.WriteFile(flagged, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatalf("cannot write the flagged binary: %v", err)
	}
	path, source, err := ResolvePiBinary(flagged, home)
	if err != nil {
		t.Fatalf("the flag named a binary the tuner refused: %v", err)
	}
	if path != flagged || !strings.Contains(source, "-pi flag") {
		t.Fatalf("the flag path was not carried with its source: %s from %s", path, source)
	}
	_, _, err = ResolvePiBinary(filepath.Join(home.Dir, "absent-pi"), home)
	if err == nil || !strings.Contains(err.Error(), "absent-pi") {
		t.Fatalf("the refusal did not name the path the reader handed over: %v", err)
	}
}

// The live half of row 6.3: the engine own verdict on a candidate file reaches the report as text, and the
// same run against a candidate the engine accepts adds no warning.
func TestTheEngineOwnVerdictOnACandidateReachesTheReport(t *testing.T) {
	home := checkHomeFixture(t, "live")
	binary, source, err := ResolvePiBinary("", AgentHome{Dir: realAgentHomeDir(t), Kind: "default", Source: "HOME"})
	if err != nil {
		t.Skipf("no pi binary on this machine to run the engine load check: %v", err)
	}
	check := LoadCheck{PiBinary: binary, Timeout: 60 * time.Second}
	_ = source
	clean, err := check.Run(home, []byte("{\n  \"statusBar\": true\n}\n"))
	if err != nil {
		t.Fatalf("the check refused to run a candidate that parses: %v", err)
	}
	broken, err := check.Run(home, []byte("{ this is not json\n"))
	if err != nil {
		t.Fatalf("the check refused to report a candidate that does not parse: %v", err)
	}
	added := NewWarnings(clean.Warnings, broken.Warnings)
	if len(added) == 0 {
		t.Fatalf("the engine said nothing about a configuration file that does not parse: clean run said %q", strings.Join(clean.Warnings, " / "))
	}
	joined := strings.Join(added, " | ")
	if !strings.Contains(joined, "invalid JSON") {
		t.Fatalf("the engine verdict text carried is not the config fault the engine reports: %s", joined)
	}
	if !strings.Contains(joined, "pi-blackhole-config.json") {
		t.Fatalf("the engine verdict does not name the file it refused to read: %s", joined)
	}
	if len(clean.Warnings) != 0 {
		t.Fatalf("the clean candidate produced warnings and the baseline is not clean: %v", clean.Warnings)
	}
}

// realAgentHomeDir is the home the daemon uses today, needed only to find the pi binary the same way the
// daemon does. It is read from HOME and never written.
func realAgentHomeDir(t *testing.T) string {
	t.Helper()
	return filepath.Join(os.Getenv("HOME"), ".pi", "agent")
}
