package tune

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// WriteAct states what a write act did to the configuration file: the keys it installed, the hand-edited keys
// it carried over untouched, the derived keys whose value the measurement left where they were, and the keys a
// candidate named that the derivation table gives the tuner no permission to write.
type WriteAct struct {
	Written   []string
	Preserved []string
	Kept      []string
	Refused   []string
}

func (a WriteAct) PreservedJoined() string { return strings.Join(a.Preserved, ", ") }

// WriteResult names the file, the backup taken before anything changed, the temporary file the content moved
// through, and what the act did.
type WriteResult struct {
	Path   string
	Backup string
	Temp   string
	Act    WriteAct
}

// jsonNumber turns a literal the tuner read out of a file back into the value the reader holds, so a test can
// name a live value exactly as the file carries it.
func jsonNumber(text string) json.Number { return json.Number(text) }

// sameValue compares two values by what the file would carry for each of them, so an int and the number the
// reader parsed from the file count as the same value.
func sameValue(a, b any) bool {
	left, err := json.Marshal(a)
	if err != nil {
		return false
	}
	right, err := json.Marshal(b)
	if err != nil {
		return false
	}
	return string(left) == string(right)
}

func tableKeys() map[string]bool {
	keys := map[string]bool{}
	for _, row := range DerivationTable() {
		keys[row.Key] = true
	}
	return keys
}

// PlanWrite turns the derivation output into the file content a write act would install. It keeps the order of
// keys the live file carries, keeps every value of a key the table does not name, and installs only a value the
// table gives the tuner permission to write. A nested value is written on one line: the values are carried over
// as written, the inner layout of a nested object is not.
func PlanWrite(cfg EngineConfig, cands []Candidate) ([]byte, WriteAct, error) {
	act := WriteAct{}
	known := tableKeys()
	values := map[string]any{}
	for key, value := range cfg.Values {
		values[key] = value
	}
	for _, cand := range cands {
		known[cand.Key] = true
		live := cfg.Values[cand.Key]
		if !cand.Writable {
			if !sameValue(cand.Value, live) {
				act.Refused = append(act.Refused, cand.Key)
			}
			continue
		}
		if sameValue(cand.Value, live) {
			act.Kept = append(act.Kept, cand.Key)
			continue
		}
		values[cand.Key] = cand.Value
		act.Written = append(act.Written, cand.Key)
	}
	for _, key := range cfg.Order {
		if !known[key] {
			act.Preserved = append(act.Preserved, key)
		}
	}
	content, err := emitJSON(cfg.Order, values)
	if err != nil {
		return nil, act, err
	}
	return content, act, nil
}

// emitJSON writes the map back in the order the file carried it, two-space indented like the file the vendor
// loader writes.
func emitJSON(order []string, values map[string]any) ([]byte, error) {
	var out strings.Builder
	out.WriteString("{\n")
	for index, key := range order {
		name, err := json.Marshal(key)
		if err != nil {
			return nil, fmt.Errorf("the key %q cannot be written: %w", key, err)
		}
		value, err := json.Marshal(values[key])
		if err != nil {
			return nil, fmt.Errorf("the value of %s cannot be written: %w", key, err)
		}
		out.WriteString("  ")
		out.Write(name)
		out.WriteString(": ")
		out.Write(value)
		if index < len(order)-1 {
			out.WriteString(",")
		}
		out.WriteString("\n")
	}
	out.WriteString("}\n")
	return []byte(out.String()), nil
}

// parseFault says whether a candidate file would survive the engine own reader, and names the position a broken
// document breaks at. The engine treats an unreadable configuration as no configuration at all and falls back to
// its defaults, so a file that does not parse is a file whose values never existed.
func parseFault(data []byte) error {
	decoder := json.NewDecoder(bytesReader(data))
	decoder.UseNumber()
	var probe any
	if err := decoder.Decode(&probe); err != nil {
		var syntax *json.SyntaxError
		where := ""
		if errors.As(err, &syntax) {
			where = fmt.Sprintf(" at position %d", syntax.Offset)
		}
		return fmt.Errorf("the candidate file does not parse%s: %v", where, err)
	}
	if err := decoder.Decode(new(any)); err == nil {
		return fmt.Errorf("the candidate file carries more than one JSON document")
	}
	return nil
}

func tempName(path, stamp string) string {
	return filepath.Join(filepath.Dir(path), "."+filepath.Base(path)+".tmp-"+stamp)
}

// installFile writes the candidate content to a temporary file in the same directory, re-parses what is on disk,
// and only then moves it into place. A file that does not parse is removed and the live file keeps its bytes.
func installFile(path string, data []byte, stamp string) error {
	temp := tempName(path, stamp)
	if err := os.WriteFile(temp, data, 0o600); err != nil {
		return fmt.Errorf("the write refused before anything changed: cannot write the temporary file %s: %w", temp, err)
	}
	onDisk, err := os.ReadFile(temp)
	if err != nil {
		_ = os.Remove(temp)
		return fmt.Errorf("the temporary file cannot be read back for the check: %w", err)
	}
	if err := parseFault(onDisk); err != nil {
		_ = os.Remove(temp)
		return fmt.Errorf("the temporary file does not parse the way the candidate did: %v", err)
	}
	if err := os.Rename(temp, path); err != nil {
		_ = os.Remove(temp)
		return fmt.Errorf("the temporary file could not be moved into place at %s: %w", path, err)
	}
	return nil
}

func copyFile(from, to string) error {
	data, err := os.ReadFile(from)
	if err != nil {
		return fmt.Errorf("cannot read the live configuration at %s: %w", from, err)
	}
	if err := os.WriteFile(to, data, 0o600); err != nil {
		return fmt.Errorf("cannot write the backup at %s: %w", to, err)
	}
	return nil
}

// InstallWrite carries the four guards the write act is signed for: a stamped backup of the live file, content
// that moves through a temporary file in the same directory, every key the tuner does not derive carried over
// untouched, and the refusal of a candidate that does not parse. The backup is taken before the first byte of
// the live file can change, so a refusal leaves the reader holding the copy of what the file carried.
func InstallWrite(cfg EngineConfig, cands []Candidate, stamp string) (WriteResult, error) {
	content, act, err := PlanWrite(cfg, cands)
	if err != nil {
		return WriteResult{}, err
	}
	if len(act.Written) == 0 {
		return WriteResult{}, fmt.Errorf("the derivation named no key the tuner may write, so nothing was installed: it refused %d keys and kept %d keys where the measurement left them", len(act.Refused), len(act.Kept))
	}
	backup := cfg.Path + ".bak-" + stamp
	if err := copyFile(cfg.Path, backup); err != nil {
		return WriteResult{}, fmt.Errorf("the write refused before anything changed: %w", err)
	}
	temp := tempName(cfg.Path, stamp)
	if err := installFile(cfg.Path, content, stamp); err != nil {
		return WriteResult{Path: cfg.Path, Backup: backup, Temp: temp, Act: act}, err
	}
	installed, err := ReadEngineConfig(cfg.Path)
	if err != nil {
		return WriteResult{Path: cfg.Path, Backup: backup, Temp: temp, Act: act}, fmt.Errorf("the installed file does not read back through the tuner own reader: %w, and the copy of what the file carried before sits at %s", err, backup)
	}
	if strings.Join(installed.Order, ",") != strings.Join(cfg.Order, ",") {
		return WriteResult{Path: cfg.Path, Backup: backup, Temp: temp, Act: act}, fmt.Errorf("the installed file changed the order of keys the file carried: %v against %v, and the copy of what the file carried before sits at %s", installed.Order, cfg.Order, backup)
	}
	return WriteResult{Path: cfg.Path, Backup: backup, Temp: temp, Act: act}, nil
}

// InstallReport is the reader-facing text of a write act: the file, the backup that carries what the file
// carried before, the keys installed, the keys kept where the measurement left them, the keys the tuner has no
// permission to write, and the hand-edited keys it carried over. The formatting limit is stated because a nested
// value arrives on one line.
func InstallReport(result WriteResult) string {
	lines := []string{
		"write act: " + result.Path,
		"  backup of what the file carried before: " + result.Backup,
		"  content moved through: " + result.Temp + ", and nothing of it is left behind",
	}
	lines = append(lines, fmt.Sprintf("  keys installed: %s", namedOrNone(result.Act.Written)))
	lines = append(lines, fmt.Sprintf("  keys kept at the value the file carries: %s", namedOrNone(result.Act.Kept)))
	lines = append(lines, fmt.Sprintf("  keys the derivation table gives the tuner no permission to write: %s", namedOrNone(result.Act.Refused)))
	lines = append(lines, fmt.Sprintf("  keys the file carries that no row of the table names, carried over untouched: %s", namedOrNone(result.Act.Preserved)))
	lines = append(lines, "  a nested value is written on one line: the value is carried over, the inner layout of the object is not")
	return strings.Join(lines, "\n")
}

func namedOrNone(names []string) string {
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ", ")
}
