package manager

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
)

// DetailLevel controls how much of an agent's intermediate output reaches the
// reader. The zero value is not one of the levels a reader can choose, so a
// caller that has a value from a settings file or a callback goes through
// DetailLevelFromString or Normalise rather than using it directly.
type DetailLevel string

const (
	// DetailOff suppresses the stream entirely.
	DetailOff DetailLevel = "off"
	// DetailSummary collapses the stream into one short status line.
	DetailSummary DetailLevel = "summary"
	// DetailFull surfaces every intermediate item as it arrived.
	DetailFull DetailLevel = "full"
)

// StreamThinking and StreamToolAction name the two intermediate streams a session
// produces: the agent's own reasoning, and the tools it calls. They are the
// settings-menu names, the keys the store writes, and the names a level is asked
// for, so they live beside the policy they belong to rather than in the package
// that happens to read them.
const (
	StreamThinking   = "thinking"
	StreamToolAction = "toolAction"
)

// DetailLevelFromString parses a level name. An unknown name is reported rather
// than silently turned into a level: a settings file that says "verbose" means
// something a reader wrote, and answering it with "off" without saying so is how a
// configuration quietly stops meaning what it says.
func DetailLevelFromString(s string) (DetailLevel, bool) {
	switch DetailLevel(s) {
	case DetailOff:
		return DetailOff, true
	case DetailSummary:
		return DetailSummary, true
	case DetailFull:
		return DetailFull, true
	default:
		return DetailOff, false
	}
}

func (l DetailLevel) valid() bool {
	switch l {
	case DetailOff, DetailSummary, DetailFull:
		return true
	default:
		return false
	}
}

// DetailLevels is the pair of levels in effect for the two streams. They are
// global for the process, not per-chat: the reader who changes them is changing
// what the reader sees, and one reader's menu is the same menu in every chat.
type DetailLevels struct {
	Thinking   DetailLevel `json:"thinking"`
	ToolAction DetailLevel `json:"toolAction"`
}

// Normalise replaces empty or invalid levels with the off default. It is the
// repair step a loaded store goes through, and it is deliberately not a parse:
// it says nothing about what it repaired, so it runs after the values have been
// read, not instead of reading them.
func (d *DetailLevels) Normalise() {
	if !d.Thinking.valid() {
		d.Thinking = DetailOff
	}
	if !d.ToolAction.valid() {
		d.ToolAction = DetailOff
	}
}

// DefaultDetailLevels is the quiet default: neither stream surfaces anything.
func DefaultDetailLevels() *DetailLevels {
	return &DetailLevels{Thinking: DetailOff, ToolAction: DetailOff}
}

// DetailStore keeps the levels on disk so a restart does not quietly return them
// to the default. It is safe for concurrent use.
type DetailStore struct {
	path   string
	mu     sync.Mutex
	levels DetailLevels
}

// LoadDetailStore opens the store at path. An empty path is an in-memory store,
// which is what a test asks for. A missing file is not an error: it means nobody
// has changed the levels yet, and the defaults answer.
//
// The old on-disk shape — one pair of levels per chat — is still read, because a
// reader's chosen levels are the point of the file and losing them to a refactor
// would be a change to their settings.
func LoadDetailStore(path string) (*DetailStore, error) {
	ds := &DetailStore{path: path, levels: *DefaultDetailLevels()}
	if path == "" {
		return ds, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			return nil, err
		}
		return ds, nil
	}
	if err := ds.migrateFrom(data); err != nil {
		return nil, err
	}
	ds.mu.Lock()
	ds.levels.Normalise()
	ds.mu.Unlock()
	return ds, nil
}

// migrateFrom loads stored bytes, accepting the current single-object shape or the
// older per-chat map shape. The old shape yields the first chat's levels, and the
// next save rewrites the file in the current shape.
func (ds *DetailStore) migrateFrom(data []byte) error {
	var single struct {
		Thinking   *string `json:"thinking"`
		ToolAction *string `json:"toolAction"`
	}
	if err := json.Unmarshal(data, &single); err == nil && single.Thinking != nil && single.ToolAction != nil {
		if l, ok := DetailLevelFromString(*single.Thinking); ok {
			ds.levels.Thinking = l
		}
		if l, ok := DetailLevelFromString(*single.ToolAction); ok {
			ds.levels.ToolAction = l
		}
		return nil
	}
	var byChat map[string]struct {
		Thinking   string `json:"thinking"`
		ToolAction string `json:"toolAction"`
	}
	if err := json.Unmarshal(data, &byChat); err == nil {
		for _, dl := range byChat {
			if l, ok := DetailLevelFromString(dl.Thinking); ok {
				ds.levels.Thinking = l
			}
			if l, ok := DetailLevelFromString(dl.ToolAction); ok {
				ds.levels.ToolAction = l
			}
			break
		}
		return nil
	}
	return fmt.Errorf("unrecognized detail store format at %s", ds.path)
}

// Levels returns the levels in effect.
func (ds *DetailStore) Levels() DetailLevels {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	return ds.levels
}

// SetLevel sets one stream's level and writes the store. An unknown stream or an
// invalid level changes nothing, including the file: a menu that sends a stream
// name the store does not know is a menu bug, and the answer to it is not to
// invent a setting.
func (ds *DetailStore) SetLevel(stream string, level DetailLevel) {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	if !level.valid() {
		return
	}
	switch stream {
	case StreamThinking:
		ds.levels.Thinking = level
	case StreamToolAction:
		ds.levels.ToolAction = level
	default:
		return
	}
	ds.persistLocked()
}

func (ds *DetailStore) persistLocked() {
	if ds.path == "" {
		return
	}
	data, err := json.MarshalIndent(ds.levels, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(ds.path, data, 0600)
}
