package telegram

import (
	"encoding/json"
	"os"
)

// PollOffsetStore keeps the position the poll loop reached in Telegram's update stream.
// The number is Telegram's own update id: the Bot API page documents getUpdates offset as
// "Lists updates with an update ID greater than <offset>", so the state that names it is
// transport state, not bridge state, and it lives here.
//
// The file is the one the daemon already writes today, {"offset":N}: moving the store must
// not move the file or change its shape, or a restart would start over from zero and re-
// deliver answers the chat has seen. A load never invents a position it cannot read: an
// absent or unreadable file yields 0, which is the position a fresh bot is told to start at.
type PollOffsetStore struct {
	path string
}

// NewPollOffsetStore names the file a store reads and writes. Choosing where the file
// lives stays with whoever owns the state directory; the store only owns its shape.
func NewPollOffsetStore(path string) *PollOffsetStore {
	return &PollOffsetStore{path: path}
}

// Load returns the stored update id, or 0 when there is nothing trustworthy to return.
func (s *PollOffsetStore) Load() int64 {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return 0
	}
	var state struct {
		Offset int64 `json:"offset"`
	}
	if err := json.Unmarshal(data, &state); err != nil {
		return 0
	}
	if state.Offset <= 0 {
		return 0
	}
	return state.Offset
}

// Save writes a position. A value that is not an advance is refused rather than written,
// because a zero in this file would tell the next process to re-read the whole stream.
func (s *PollOffsetStore) Save(offset int64) {
	if offset <= 0 {
		return
	}
	data, err := json.Marshal(struct{ Offset int64 }{Offset: offset})
	if err != nil {
		return
	}
	_ = os.WriteFile(s.path, data, 0600)
}
