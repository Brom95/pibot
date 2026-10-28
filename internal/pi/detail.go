package pi

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
)

// DetailLevel controls how much of an agent's intermediate output is surfaced to
// the chat. The zero value is not usable, so callers must go through
// DefaultDetailLevels / Normalise.
type DetailLevel string

const (
	// DetailOff suppresses the stream entirely.
	DetailOff DetailLevel = "off"
	// DetailSummary collapses the stream into a single short status.
	DetailSummary DetailLevel = "summary"
	// DetailFull surfaces every intermediate item verbatim.
	DetailFull DetailLevel = "full"
)

// DetailLevelFromString parses a level name ("off", "summary", "full"). It
// returns false for unknown names.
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

// Normalise replaces empty or invalid levels with the off default.
func (d *DetailLevels) Normalise() {
	if !d.Thinking.valid() {
		d.Thinking = DetailOff
	}
	if !d.ToolAction.valid() {
		d.ToolAction = DetailOff
	}
}

// DetailLevels holds the detail levels for the two intermediate streams that
// flow out of a pi session: the agent's own reasoning (thinking) and the tools
// it calls (tool actions). These are global for the whole process, not per-chat.
type DetailLevels struct {
	Thinking   DetailLevel `json:"thinking"`
	ToolAction DetailLevel `json:"toolAction"`
}

// DefaultDetailLevels returns the off/off default.
func DefaultDetailLevels() *DetailLevels {
	return &DetailLevels{Thinking: DetailOff, ToolAction: DetailOff}
}

// Stream names for the two detail levels. Used by the settings menu and by
// callers that toggle a single stream.
const (
	streamThinking   = "thinking"
	streamToolAction = "toolAction"
)

// Stream block tags carried by a stream update so the bridge can render each
// interim block with the right Telegram style. A block is only surfaced when its
// stream is at DetailFull (tool actions) or allows thinking (see below).
const (
	// streamBlockPreformatted is a tool action (rendered as code).
	streamBlockPreformatted = "preformatted"
	// streamBlockBlockquote is the agent's reasoning (rendered as a quote).
	streamBlockBlockquote = "blockquote"
	// streamBlockParagraph is the agent's answer (rendered as a paragraph).
	streamBlockParagraph = "paragraph"
	// streamBlockHeading is a section heading within the run's stream.
	streamBlockHeading = "heading"
)

// ToolAction describes a single tool invocation the agent performed during a
// turn. It is delivered through the manager's stream callback so the bot can
// surface it as a Preformatted block in the streamed message.
type ToolAction struct {
	// Name is the tool name, e.g. "read", "edit", "bash".
	Name string
	// Summary is a short human-readable hint about what was acted on, when
	// available (for example a file path or command). It may be empty.
	Summary string
	// Raw carries the full raw tool-call payload (JSON) for the tool action,
	// when the arguments are known. It is surfaced verbatim in the stream so the
	// chat sees the complete tool call, not just a human-friendly hint.
	Raw string
}

// DetailStore loads and persists the global detail levels as JSON on disk so
// they survive restarts. It is safe for concurrent use.
type DetailStore struct {
	path   string
	mu     sync.Mutex
	levels DetailLevels
}

// LoadDetailStore opens the store at path, creating an empty one when the file
// does not exist yet. It migrates the previous per-chat map shape to the single
// object shape used now.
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

// migrateFrom loads the stored bytes into ds.levels, accepting either the new
// single-object shape ({"thinking":..., "toolAction":...}) or the old per-chat
// map shape ("[chatID]": {"thinking":..., "toolAction":...}). The old shape
// yields the first chat's levels; a subsequent save rewrites the file in the
// new shape.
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

// Levels returns the global detail levels.
func (ds *DetailStore) Levels() DetailLevels {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	return ds.levels
}

// SetLevel sets a single stream's global level and persists the store. Unknown
// streams or invalid levels are ignored (the level stays unchanged).
func (ds *DetailStore) SetLevel(stream string, level DetailLevel) {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	if !level.valid() {
		return
	}
	switch stream {
	case streamThinking:
		ds.levels.Thinking = level
	case streamToolAction:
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

// conciseArgValue renders a tool argument value as a short string. Strings are
// truncated to maxLen runes; scalars are formatted directly; complex values are
// JSON-encoded and then truncated. Empty results collapse to "".
func conciseArgValue(v any, maxLen int) string {
	var s string
	switch t := v.(type) {
	case string:
		s = t
	case bool:
		s = strconv.FormatBool(t)
	case float64:
		s = strconv.FormatFloat(t, 'f', -1, 64)
	case int:
		s = strconv.Itoa(t)
	case nil:
		return ""
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return ""
		}
		s = string(b)
	}
	s = strings.TrimSpace(s)
	if maxLen > 0 && len([]rune(s)) > maxLen {
		r := []rune(s)
		s = string(r[:maxLen])
	}
	return s
}
