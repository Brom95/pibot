package tune

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func hashOf(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot read %s: %v", path, err)
	}
	sum := sha256.Sum256(data)
	return fmt.Sprintf("%x", sum)
}

func writeTextFixture(t *testing.T, name string, lines []string) EngineConfig {
	t.Helper()
	body := strings.Join(lines, "\n") + "\n"
	sub := t.TempDir() + "/pi-blackhole"
	if err := os.MkdirAll(sub, 0o700); err != nil {
		t.Fatalf("cannot make the fixture directory: %v", err)
	}
	path := sub + "/pi-blackhole-config.json"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("cannot write the fixture configuration: %v", err)
	}
	cfg, err := ReadEngineConfig(path)
	if err != nil {
		t.Fatalf("the fixture configuration does not read: %v", err)
	}
	return cfg
}

// handTunedFixture is the shape this machine carries, in the order the real file carries it, with two keys no
// row of the derivation table names: a hand-edited mark and a hand-written preset curve.
func handTunedFixture(t *testing.T, name string) EngineConfig {
	t.Helper()
	return writeTextFixture(t, name, []string{
		"{",
		"  \"workerAttemptTimeoutMs\": 300000,",
		"  \"handEditedMark\": {\"note\": \"kept by hand\"},",
		"  \"observerChunkMaxTokens\": 40000,",
		"  \"statusBar\": true,",
		"  \"showWorkerNotifications\": false,",
		"  \"compactAfterPreset\": \"default\",",
		"  \"compactAfterPresets\": {\"mine\": [{\"window\": 131072, \"ratio\": 0.75}]},",
		"  \"dropperModel\": {\"thinking\": \"off\"}",
		"}",
	})
}

// Row 6.1, the report-only default: the target file hash is the same before and after the report act.
func TestTheReportOnlyActLeavesTheTargetFileHashUnchanged(t *testing.T) {
	cands, _ := deriveFixture(t)
	cfg := measuredLiveConfig(t)
	before := hashOf(t, cfg.Path)
	_, act, err := PlanWrite(cfg, cands)
	if err != nil {
		t.Fatalf("the plan refused a derivation the measurements reach: %v", err)
	}
	_ = DerivationReport(cands)
	after := hashOf(t, cfg.Path)
	if before != after {
		t.Fatalf("the report-only act changed the configuration file: hash %s became %s", before, after)
	}
	entries, err := os.ReadDir(filepath.Dir(cfg.Path))
	if err != nil {
		t.Fatalf("cannot read the configuration directory: %v", err)
	}
	for _, entry := range entries {
		if strings.Contains(entry.Name(), ".bak") || strings.Contains(entry.Name(), ".tmp") {
			t.Fatalf("the report-only act left a file it should not create: %s", entry.Name())
		}
	}
	for _, key := range act.Written {
		if key != "" {
			continue
		}
		t.Fatalf("the plan named an empty key as written")
	}
}

// Row 6.2 guard one: a write copies the live file to a stamped backup before it changes anything.
func TestAWriteTakesAStampedBackupOfTheLiveFileFirst(t *testing.T) {
	cfg := handTunedFixture(t, "backup")
	before := hashOf(t, cfg.Path)
	cands := []Candidate{{Key: "workerAttemptTimeoutMs", Kind: KindDerived, Value: 340000, Live: jsonNumber("300000"), Writable: true, Rule: "measured worker cost times the contention factor"}}
	result, err := InstallWrite(cfg, cands, "20261105T1457")
	if err != nil {
		t.Fatalf("the write refused a candidate the table marks writable: %v", err)
	}
	if !strings.HasSuffix(result.Backup, "pi-blackhole-config.json.bak-20261105T1457") {
		t.Fatalf("the backup is not the stamped name the hand practice uses: %s", result.Backup)
	}
	if hashOf(t, result.Backup) != before {
		t.Fatalf("the backup does not carry the bytes the live file carried before the write")
	}
	info, err := os.Stat(result.Backup)
	if err != nil {
		t.Fatalf("the backup is not on disk: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("the backup is at mode %o, want 0600", info.Mode().Perm())
	}
	if hashOf(t, cfg.Path) == before {
		t.Fatalf("the live file did not change even though the write reported no refusal")
	}
}

// Row 6.2 guard two: the content moves through a temporary file in the same directory and nothing is left
// behind.
func TestTheContentMovesThroughATemporaryFileInTheSameDirectory(t *testing.T) {
	cfg := handTunedFixture(t, "temp")
	cands := []Candidate{{Key: "workerAttemptTimeoutMs", Kind: KindDerived, Value: 340000, Live: jsonNumber("300000"), Writable: true}}
	result, err := InstallWrite(cfg, cands, "20261105T1500")
	if err != nil {
		t.Fatalf("the write refused a candidate the table marks writable: %v", err)
	}
	if filepath.Dir(result.Temp) != filepath.Dir(cfg.Path) {
		t.Fatalf("the temporary file sat in %s, not in the configuration directory %s", filepath.Dir(result.Temp), filepath.Dir(cfg.Path))
	}
	if !strings.Contains(filepath.Base(result.Temp), ".tmp-") {
		t.Fatalf("the temporary file is not named as a temporary file: %s", result.Temp)
	}
	entries, err := os.ReadDir(filepath.Dir(cfg.Path))
	if err != nil {
		t.Fatalf("cannot read the configuration directory: %v", err)
	}
	for _, entry := range entries {
		if strings.Contains(entry.Name(), ".tmp") {
			t.Fatalf("the write left the temporary file behind: %s", entry.Name())
		}
	}
	live, err := os.ReadFile(cfg.Path)
	if err != nil {
		t.Fatalf("cannot read the live file: %v", err)
	}
	if !strings.Contains(string(live), "\"workerAttemptTimeoutMs\": 340000") {
		t.Fatalf("the installed file does not carry the derived value: %s", live)
	}
}

// Row 6.2 guard three: a hand-edited key survives the write, and the report names what it preserved.
func TestAHandEditedKeySurvivesTheWriteAndIsNamedInTheReport(t *testing.T) {
	cfg := handTunedFixture(t, "preserve")
	cands := []Candidate{{Key: "observerChunkMaxTokens", Kind: KindDerived, Value: 20000, Live: jsonNumber("40000"), Writable: true}}
	result, err := InstallWrite(cfg, cands, "20261105T1502")
	if err != nil {
		t.Fatalf("the write refused a candidate the table marks writable: %v", err)
	}
	if !strings.Contains(result.Act.PreservedJoined(), "handEditedMark") {
		t.Fatalf("the report does not name the hand-edited key it preserved: %v", result.Act.Preserved)
	}
	if !strings.Contains(result.Act.PreservedJoined(), "compactAfterPresets") {
		t.Fatalf("the report does not name the hand-written preset curve it preserved: %v", result.Act.Preserved)
	}
	written, err := ReadEngineConfig(cfg.Path)
	if err != nil {
		t.Fatalf("the installed file does not read back: %v", err)
	}
	mark, ok := written.Values["handEditedMark"]
	if !ok {
		t.Fatalf("the installed file dropped the hand-edited key")
	}
	text, err := json.Marshal(mark)
	if err != nil {
		t.Fatalf("cannot read the preserved value: %v", err)
	}
	if string(text) != "{\"note\":\"kept by hand\"}" {
		t.Fatalf("the preserved value changed: %s", text)
	}
	curve, ok := written.Values["compactAfterPresets"]
	if !ok {
		t.Fatalf("the installed file dropped the hand-written preset curve, which design D6 forbids")
	}
	if curve == nil {
		t.Fatalf("the preset curve arrived as nothing")
	}
}

// Row 6.2 guard four: a candidate that does not parse is refused, the live file stays byte-identical, and the
// fault position is named.
func TestACandidateThatDoesNotParseIsRefusedAndNamesTheFaultPosition(t *testing.T) {
	cfg := handTunedFixture(t, "broken")
	before := hashOf(t, cfg.Path)
	broken := "{\n  \"workerAttemptTimeoutMs\": 340000,\n  \"statusBar\": tru,\n}\n"
	err := installFile(cfg.Path, []byte(broken), "20261105T1504")
	if err == nil {
		t.Fatalf("the write accepted a file that does not parse")
	}
	if !strings.Contains(err.Error(), "position") {
		t.Fatalf("the refusal does not name the fault position: %v", err)
	}
	if hashOf(t, cfg.Path) != before {
		t.Fatalf("a refused candidate changed the live file")
	}
	entries, err := os.ReadDir(filepath.Dir(cfg.Path))
	if err != nil {
		t.Fatalf("cannot read the configuration directory: %v", err)
	}
	for _, entry := range entries {
		if strings.Contains(entry.Name(), ".tmp") {
			t.Fatalf("the refused write left a temporary file behind: %s", entry.Name())
		}
	}
}

// A key the table does not give the tuner permission to write is never written, whatever its candidate value.
func TestAKeyTheTunerMayNotWriteIsNeverWritten(t *testing.T) {
	cfg := handTunedFixture(t, "reader")
	cands := []Candidate{
		{Key: "statusBar", Kind: KindReaderFacing, Value: false, Live: true, Writable: false},
		{Key: "showWorkerNotifications", Kind: KindReaderFacing, Value: true, Live: false, Writable: false},
		{Key: "observerChunkMaxTokens", Kind: KindDerived, Value: 20000, Live: jsonNumber("40000"), Writable: true},
	}
	content, act, err := PlanWrite(cfg, cands)
	if err != nil {
		t.Fatalf("the plan refused a derivation the measurements reach: %v", err)
	}
	if strings.Contains(string(content), "\"statusBar\": false") {
		t.Fatalf("the plan wrote a reader-facing switch the tuner may not write")
	}
	if strings.Contains(string(content), "\"showWorkerNotifications\": true") {
		t.Fatalf("the plan wrote a reader-facing switch the tuner may not write")
	}
	for _, key := range act.Written {
		if key == "statusBar" || key == "showWorkerNotifications" {
			t.Fatalf("the report named a reader-facing key as written: %s", key)
		}
	}
	if len(act.Refused) != 2 {
		t.Fatalf("the report names %d refused keys, want the two reader-facing switches: %v", len(act.Refused), act.Refused)
	}
}

// The installed file keeps the order of keys the live file carries, and a key the tuner does not derive keeps
// its place.
func TestTheWrittenFileKeepsTheOrderOfKeysTheLiveFileCarries(t *testing.T) {
	cfg := handTunedFixture(t, "order")
	cands := []Candidate{{Key: "observerChunkMaxTokens", Kind: KindDerived, Value: 20000, Live: jsonNumber("40000"), Writable: true}}
	content, _, err := PlanWrite(cfg, cands)
	if err != nil {
		t.Fatalf("the plan refused a derivation the measurements reach: %v", err)
	}
	var doc map[string]any
	decoder := json.NewDecoder(bytesReader(content))
	decoder.UseNumber()
	if err := decoder.Decode(&doc); err != nil {
		t.Fatalf("the plan emitted a file that does not parse: %v", err)
	}
	written := keysInFileOrder(content, doc)
	if strings.Join(written, ",") != strings.Join(cfg.Order, ",") {
		t.Fatalf("the key order changed: the file carried %v and the plan emitted %v", cfg.Order, written)
	}
}

// The write report names the backup, the keys it installed, the keys it has no permission to write, and the
// hand-edited keys it carried over.
func TestTheWriteReportNamesTheBackupAndTheKeysItInstalled(t *testing.T) {
	cfg := handTunedFixture(t, "report")
	cands := []Candidate{
		{Key: "workerAttemptTimeoutMs", Kind: KindDerived, Value: 340000, Live: jsonNumber("300000"), Writable: true},
		{Key: "observerChunkMaxTokens", Kind: KindDerived, Value: 40000, Live: jsonNumber("40000"), Writable: true},
		{Key: "statusBar", Kind: KindReaderFacing, Value: false, Live: true, Writable: false},
	}
	result, err := InstallWrite(cfg, cands, "20261105T1511")
	if err != nil {
		t.Fatalf("the write refused a candidate the table marks writable: %v", err)
	}
	text := InstallReport(result)
	for _, want := range []string{"backup of what the file carried before", "keys installed: workerAttemptTimeoutMs", "keys kept at the value the file carries: observerChunkMaxTokens", "no permission to write: statusBar", "carried over untouched: handEditedMark, compactAfterPresets"} {
		if !strings.Contains(text, want) {
			t.Fatalf("the write report does not name %q:\n%s", want, text)
		}
	}
	if !strings.Contains(text, "inner layout") {
		t.Fatalf("the write report hides the formatting limit of a nested value:\n%s", text)
	}
}
