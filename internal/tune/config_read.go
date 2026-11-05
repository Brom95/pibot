package tune

import (
	"encoding/json"
	"fmt"
	"os"
)

// EngineConfig is the engine configuration file as it stands: every key it carries, including the keys
// this tuner does not know. Preserving them is not politeness - the vendor does the same on its own saves
// ("unknown keys outside the schema (hand-edited extras) are preserved", vendor docs/CONFIG.md:12), and a
// writer that drops them silently would destroy a hand edit it never measured.
type EngineConfig struct {
	Path   string
	Values map[string]any
	Order  []string
}

// ReadEngineConfig reads the engine configuration and keeps the key order the file carries, so a write can
// reproduce the file it came from. A missing file is a refusal with the path named: the engine treats an
// unreadable configuration as no configuration at all and falls back to defaults (vendor docs/CONFIG.md:7-15),
// so a tuner must never treat a missing file as an empty one it may fill in.
func ReadEngineConfig(path string) (EngineConfig, error) {
	out := EngineConfig{Path: path, Values: map[string]any{}}
	raw, err := os.ReadFile(path)
	if err != nil {
		return out, fmt.Errorf("cannot read the engine configuration at %s: %w", path, err)
	}
	decoder := json.NewDecoder(bytesReader(raw))
	decoder.UseNumber()
	var doc map[string]any
	if err := decoder.Decode(&doc); err != nil {
		return out, fmt.Errorf("the engine configuration at %s does not parse: %w (the engine falls back to its defaults when this file is unreadable, so a value written into a file that does not parse is a value that never existed)", path, err)
	}
	if err := decoder.Decode(new(any)); err == nil {
		return out, fmt.Errorf("the engine configuration at %s carries more than one JSON document", path)
	}
	out.Values = doc
	out.Order = keysInFileOrder(raw, doc)
	return out, nil
}

// Number reads a config value as an integer. A value stored as a JSON number is a json.Number after
// UseNumber, and a value stored as a string is refused rather than coerced: a tuner that writes a string
// where the engine expects a number produces the unreadable file the requirement exists to prevent.
func Number(value any, key string) (int64, error) {
	switch typed := value.(type) {
	case json.Number:
		return typed.Int64()
	case float64:
		return int64(typed), nil
	case int:
		return int64(typed), nil
	case int64:
		return typed, nil
	case bool:
		return 0, fmt.Errorf("the key %q carries a boolean %v where a number is expected", key, typed)
	case string:
		return 0, fmt.Errorf("the key %q carries the string %q where a number is expected", key, typed)
	case nil:
		return 0, fmt.Errorf("the key %q carries no value", key)
	}
	return 0, fmt.Errorf("the key %q carries a value this tuner cannot read as a number: %T", key, value)
}

// Bool reads a reader-facing switch. A missing key is reported as missing, not as false.
func Bool(value any, key string) (bool, bool, error) {
	if value == nil {
		return false, false, nil
	}
	typed, ok := value.(bool)
	if !ok {
		return false, true, fmt.Errorf("the key %q carries a value this tuner cannot read as a switch: %T", key, value)
	}
	return typed, true, nil
}
