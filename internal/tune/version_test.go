package tune

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Row 2.2, and the source half of row 3.2. The installed package carries the version a result set has
// to be keyed on; the settings install record carries only what the installer wrote down at install
// time. This machine has both numbers and they disagree (installed 0.5.17, record 0.5.16, measured
// 2026-11-05), so the disagreement has to reach the report instead of being smoothed into one value.

func writeVersionFixture(t *testing.T, installed, record string) string {
	t.Helper()
	agentHome := t.TempDir()
	mod := filepath.Join(agentHome, "npm", "node_modules", "pi-blackhole")
	if err := os.MkdirAll(mod, 0o700); err != nil {
		t.Fatalf("cannot create the package fixture: %v", err)
	}
	if installed != "" {
		body := `{"name":"pi-blackhole","version":"` + installed + `"}`
		if err := os.WriteFile(filepath.Join(mod, "package.json"), []byte(body), 0o600); err != nil {
			t.Fatalf("cannot write the package fixture: %v", err)
		}
	}
	if record != "" {
		// The fixture is written by encoding/json so the key keeps the exact shape the live file
		// carries, and nobody hand-escapes a quoted key.
		body, err := json.Marshal(map[string]any{
			"packages":                   []string{engineSourceName},
			"extensionChangelogVersions": map[string]string{changelogKey(engineSourceName): record},
		})
		if err != nil {
			t.Fatalf("cannot build the settings fixture: %v", err)
		}
		if err := os.WriteFile(filepath.Join(agentHome, "settings.json"), body, 0o600); err != nil {
			t.Fatalf("cannot write the settings fixture: %v", err)
		}
	}
	return agentHome
}

func TestDisagreementNamesBothNumbersAndBothSources(t *testing.T) {
	agentHome := writeVersionFixture(t, "0.5.17", "0.5.16")
	got, err := ReadEngineVersions(agentHome)
	if err != nil {
		t.Fatalf("read refused: %v", err)
	}
	if got.Installed != "0.5.17" {
		t.Errorf("installed version: got %q", got.Installed)
	}
	if got.Declared != "0.5.16" {
		t.Errorf("declared version: got %q", got.Declared)
	}
	if !strings.Contains(got.InstalledFrom, filepath.Join("npm", "node_modules", "pi-blackhole", "package.json")) {
		t.Errorf("the installed version does not name its file: %q", got.InstalledFrom)
	}
	if !strings.Contains(got.DeclaredFrom, "settings.json") || !strings.Contains(got.DeclaredFrom, "extensionChangelogVersions") {
		t.Errorf("the declared version does not name its source: %q", got.DeclaredFrom)
	}
	finding := got.Disagreement()
	if finding == "" {
		t.Fatal("a disagreement between 0.5.17 and 0.5.16 was reported as no finding")
	}
	for _, want := range []string{"0.5.17", "0.5.16"} {
		if !strings.Contains(finding, want) {
			t.Errorf("the finding does not carry %q: %s", want, finding)
		}
	}
	if !strings.Contains(finding, "package.json") || !strings.Contains(finding, "settings.json") {
		t.Errorf("the finding does not name both source files: %s", finding)
	}
}

func TestAgreementReportsNoFinding(t *testing.T) {
	agentHome := writeVersionFixture(t, "0.5.17", "0.5.17")
	got, err := ReadEngineVersions(agentHome)
	if err != nil {
		t.Fatalf("read refused: %v", err)
	}
	if got.Disagreement() != "" {
		t.Errorf("equal versions produced a finding: %s", got.Disagreement())
	}
}

func TestMissingInstallRecordIsNamedNotAssumed(t *testing.T) {
	agentHome := writeVersionFixture(t, "0.5.17", "")
	got, err := ReadEngineVersions(agentHome)
	if err != nil {
		t.Fatalf("read refused: %v", err)
	}
	if got.Declared != "" {
		t.Errorf("a missing install record produced a value: %q", got.Declared)
	}
	if !strings.Contains(got.Disagreement(), "no install record") {
		t.Errorf("the missing record is not named as missing: %s", got.Disagreement())
	}
}

func TestMissingInstalledPackageRefusesWithThePath(t *testing.T) {
	agentHome := writeVersionFixture(t, "", "0.5.16")
	_, err := ReadEngineVersions(agentHome)
	if err == nil {
		t.Fatal("a missing installed package was accepted")
	}
	if !strings.Contains(err.Error(), filepath.Join("npm", "node_modules", "pi-blackhole", "package.json")) {
		t.Errorf("the refusal does not name the file it could not read: %v", err)
	}
}

func TestChangelogKeyIsTheShapeSettingsJsonCarries(t *testing.T) {
	// The live file keys the record by a JSON-encoded object string, measured 13:01 UTC on
	// ~/.pi/agent/settings.json: the key is {"source":"npm:pi-blackhole","scope":"user"}. A reader that
	// guessed a plain package name would report "no install record" against the real file.
	key := changelogKey("npm:pi-blackhole")
	if !strings.Contains(key, "\"source\":\"npm:pi-blackhole\"") {
		t.Errorf("the key does not carry the source field the live file carries: %s", key)
	}
	if !strings.Contains(key, "\"scope\":\"user\"") {
		t.Errorf("the key does not carry the scope field the live file carries: %s", key)
	}
}

func TestStaleKeyUsesTheInstalledNumberNotTheRecord(t *testing.T) {
	// Two fixture trees that disagree with their own settings record, the way this machine does.
	live := writeVersionFixture(t, "0.5.17", "0.5.16")
	got, err := ReadEngineVersions(live)
	if err != nil {
		t.Fatalf("read refused: %v", err)
	}
	if got.Disagreement() == "" {
		t.Fatal("the fixture does not reproduce the disagreement this row exists for")
	}
	// A result set keyed on the settings record number is stale even though that number is real.
	reason := got.StaleKeyReason("0.5.16")
	if reason == "" {
		t.Fatal("a result set keyed on the settings record was accepted as current")
	}
	if !strings.Contains(reason, "measured on engine 0.5.16") || !strings.Contains(reason, "this engine is 0.5.17") {
		t.Errorf("the stale-key finding does not name both numbers: %s", reason)
	}
	// The same tree with the record number carried as the key: the installed number is what counts.
	if current := got.StaleKeyReason("0.5.17"); current != "" {
		t.Errorf("a result set measured on the installed number was called stale: %s", current)
	}
	other := writeVersionFixture(t, "0.6.1", "0.6.1")
	otherVersions, err := ReadEngineVersions(other)
	if err != nil {
		t.Fatalf("read refused: %v", err)
	}
	if otherVersions.Disagreement() != "" {
		t.Fatalf("the second fixture was expected to agree: %s", otherVersions.Disagreement())
	}
	if reason := otherVersions.StaleKeyReason("0.5.17"); !strings.Contains(reason, "0.6.1") {
		t.Errorf("the second tree did not make the stored key stale in its own terms: %s", reason)
	}
}
