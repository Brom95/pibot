package telegram

import (
	"fmt"
	"sync"
)

// DirKeys is the mapping between a directory and the short key a press carries. It is row 12.5 of
// layered-module-architecture, and the reason it exists is a transport fact, which is why it sits in
// this module next to SessionKeys rather than behind the agent seam: core.telegram.org/bots/api states
// of InlineKeyboardButton.callback_data that it is "Data to be sent in a callback query to the bot when
// the button is pressed, 1-64 bytes", and the directory controls this interface builds used to glue the
// whole path onto that key - nav:action:new:<dir>, nav:action:dir:<abs>, nav:action:choose:<root>,
// nav:action:up:<parent>, nav:action:newfolder:<parent>, nav:action:create-newdir:<parent>,
// nav:action:add:<root>.
//
// The live measurement of that shape is the journal of 2026-11-03 20:24:40: a directory browser opened
// over a deep project rendered "nav:action:choose:/media/brom/storage/Projects/very/deep/nested/
// 2026-11-03-layered-module-architecture" - 95 bytes - and Telegram answered the send with 400 Bad
// Request: Bad URL. The reader saw a menu, pressed a button, and nothing answered; internal/telegram
// refuses an over-long key only at send time, so the failure surfaced as a dead button rather than as a
// menu the bridge knew it could not deliver.
//
// A key is assigned in first-seen order and reused: a directory offered as "d3" keeps "d3" across
// re-renderings, because two renderings naming one directory differently is how a press lands on a
// directory nobody chose. Keys stay short by construction (a counter with a letter in front), so the
// longest prefix this package builds - "nav:action:create-newdir:" at 23 bytes - leaves the key far
// inside the 64 bytes a button can carry, whatever the project directory is called.
//
// Resolve reports whether a key is one this mapping ever handed out. That third answer is the point of
// row 12.5's second clause: while the argument of a directory control was a path, a press could name a
// directory this interface never rendered and have it registered as the chat project. A key this mapping
// never gave is refused by the bridge, not looked up.
//
// It is safe for concurrent use: a menu is built for one chat while a run in another chat lists the same
// project.
type DirKeys struct {
	mu     sync.Mutex
	byPath map[string]string
	byKey  map[string]string
	next   int
}

// NewDirKeys returns a mapping that has not named any directory yet.
func NewDirKeys() *DirKeys {
	return &DirKeys{byPath: map[string]string{}, byKey: map[string]string{}}
}

// KeyFor returns the short key for a directory, assigning one the first time the directory is seen and
// returning the same key afterwards.
func (r *DirKeys) KeyFor(path string) string {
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
		candidate := fmt.Sprintf("d%d", r.next)
		if _, occupied := r.byKey[candidate]; !occupied {
			key = candidate
			break
		}
	}
	r.byPath[path] = key
	r.byKey[key] = path
	return key
}

// Resolve turns a press key back into the directory it names. The second result reports whether the key
// is one this mapping ever handed out: an unknown key is a press to refuse, not a lookup that returns
// something plausible.
func (r *DirKeys) Resolve(key string) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	path, known := r.byKey[key]
	if !known {
		return "", false
	}
	return path, true
}

// Count is how many directories have been named.
func (r *DirKeys) Count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.byPath)
}
