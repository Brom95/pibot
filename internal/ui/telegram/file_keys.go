package telegram

import (
	"fmt"
	"sync"
)

// FileKeys is the mapping between a file path and the short key a file control carries. It is the shape
// DirKeys set (row 12.5) applied to the file listing of files-travel-between-the-chat-and-the-project, for
// the same Telegram fact: core.telegram.org/bots/api states of InlineKeyboardButton.callback_data that it is
// "Data to be sent in a callback query to the bot when the button is pressed, 1-64 bytes", and a file path
// inside a project is far longer than that. A control carries the key; the press resolves back through this
// mapping to the file the listing showed.
//
// Resolve answers the third way on purpose: a key this mapping never handed out is a press to refuse, not a
// path to look up. Without that answer, a callback payload could name any file on the machine - which is why
// row 3.3 of this change holds a send inside the project directory the chat works in.
//
// Keys are assigned in first-seen order and reused, so re-drawing the same listing hands out the same keys
// and a press lands on the file the reader was shown. It is safe for concurrent use: two chats can be shown
// listings of the same project at once.
type FileKeys struct {
	mu     sync.Mutex
	byPath map[string]string
	byKey  map[string]string
	next   int
}

// NewFileKeys returns a mapping that has not named any file yet.
func NewFileKeys() *FileKeys {
	return &FileKeys{byPath: map[string]string{}, byKey: map[string]string{}}
}

// KeyFor returns the short key for a file, assigning one the first time the file is seen and returning the
// same key afterwards. The key stays short by construction - a counter with a letter in front - so the
// longest prefix this package builds leaves it far inside the 64 bytes a button can carry.
func (r *FileKeys) KeyFor(path string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.byPath == nil {
		r.byPath = map[string]string{}
	}
	if r.byKey == nil {
		r.byKey = map[string]string{}
	}
	if k, ok := r.byPath[path]; ok {
		return k
	}
	var key string
	for {
		r.next++
		candidate := fmt.Sprintf("f%d", r.next)
		if _, occupied := r.byKey[candidate]; !occupied {
			key = candidate
			break
		}
	}
	r.byPath[path] = key
	r.byKey[key] = path
	return key
}

// Resolve turns a press key back into the file it names. The second result reports whether the key is one
// this mapping ever handed out.
func (r *FileKeys) Resolve(key string) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	path, known := r.byKey[key]
	if !known {
		return "", false
	}
	return path, true
}

// Count is how many files have been named.
func (r *FileKeys) Count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.byPath)
}
