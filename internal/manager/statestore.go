package manager

import (
	"encoding/json"
	"fmt"
	"os"
)

// StateStore owns the one document the daemon keeps about its chats: the bound project
// directory, the session file a conversation is on, and what that chat's status line
// looks like. It is the only place in this tree that decides the document's shape.
//
// The shape is a contract, not an implementation detail. The file is read by a restarted
// daemon, and it is also the artifact an operator opens when they want to know what the
// daemon remembers, so it is written as an indented object with one key per chat, sorted
// as text, and it keeps every field of a record even when that field is empty — a document
// that omits what is unset is a document where "unset" and "turned off on purpose" look
// the same. ChatState is what travels in it, so the record and the document are the same
// definition once, not three copies kept in step by hand.
//
// The order the keys come out in is not chosen here: it is what encoding/json does with
// integer map keys, which is to sort them as the text of the key ("10" before "2"). That
// is pinned by a test rather than trusted, because it is the property that makes the
// document diffable between two runs of the daemon.
type StateStore struct {
	path string
}

// NewStateStore points the store at a file. An empty path means no file, and a store with
// no file does nothing rather than failing: a daemon started without a state file still
// runs, it just remembers nothing across a restart.
func NewStateStore(path string) *StateStore {
	return &StateStore{path: path}
}

// Path is the file this store reads and writes, or "" when it has none.
func (s *StateStore) Path() string { return s.path }

// stateDocument is the envelope the file has today: one "chats" object and nothing else.
// It is a separate type because the envelope is not a record: adding a section to the
// document later (a daemon-wide setting, for example) must not change ChatState.
type stateDocument struct {
	Chats map[int64]*ChatState `json:"chats"`
}

// Load reads the stored records.
//
// Two different things are answered apart, because they mean different things to whoever
// is reading: there is no document yet (no error, nothing to remember), and there is a
// document that cannot be understood (an error, because a daemon that quietly starts with
// no bindings after a damaged file is a daemon that loses chats without saying so).
// Today the harness treats both as "no state"; surfacing the second is what lets it say
// so instead.
func (s *StateStore) Load() (map[int64]*ChatState, error) {
	if s.path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return nil, nil
	}
	var doc stateDocument
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("state document at %s: %w", s.path, err)
	}
	if doc.Chats == nil {
		return nil, nil
	}
	// A document written before an element existed holds no field for it. The chat gains that element at its
	// default here, at the moment it is read, so the next write of the document carries one shape and the
	// reader sees the same status line on the restart as they saw before it: an absent field is not a choice.
	for _, chat := range doc.Chats {
		if chat == nil {
			continue
		}
		chat.SettleElementDefaults()
	}
	return doc.Chats, nil
}

// Save writes the whole document. It writes the whole map every time rather than editing
// one chat's entry in place: a document half-written by a crash is the failure this shape
// is meant to avoid, and the map is small enough that replacing it is cheaper than
// reasoning about a partial update.
//
// A nil chat set is written as an empty object, not as null, because the document is read
// back by the same rules and "null" is not something the reader has to have a meaning for.
func (s *StateStore) Save(chats map[int64]*ChatState) error {
	if s.path == "" {
		return nil
	}
	doc := stateDocument{Chats: chats}
	if doc.Chats == nil {
		doc.Chats = map[int64]*ChatState{}
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(s.path, data, 0600); err != nil {
		return err
	}
	return nil
}
