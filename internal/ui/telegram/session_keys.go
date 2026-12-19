package telegram

import (
	"fmt"
	"sync"
)

// SessionKey is one session as a click refers to it: the short key the interface was given,
// the session file it names, and the project that session belongs to.
type SessionKey struct {
	Key  string
	Path string
	Dir  string
}

// SessionKeys is the mapping between a session file and the short key a press carries. It
// lives in the transport module because the reason it exists is a transport fact, the Master
// ruled it so on 2026-11-03: «aren't short/long keys a feature of
// the transport level specifically and of telegram in particular? Then in its module this functionality must
// live». A Telegram callback_data holds at most CallbackDataMaxBytes, a session file path is
// a long absolute path, and putting the path in the press would neither fit nor be safe: a
// reader could edit a filesystem path in transit. So the interface is given a short key and
// the press resolves back to the session and its project.
//
// Keys are assigned in first-seen order and reused: a session listed as "s3" stays "s3"
// while the reader is looking at it, and re-rendering the same list hands out the same keys.
// Two renderings naming one session differently is how a press lands on a session nobody
// chose.
//
// A path keeps the project directory it was first seen with. A session file lives in one
// project, so a later call naming a different project for the same path does not move it;
// keeping the first answer is what stops a re-listing from reassigning a session.
//
// It is safe for concurrent use: a menu is built for one chat while a run in another chat
// lists the same project.
type SessionKeys struct {
	mu     sync.Mutex
	byPath map[string]SessionKey
	byKey  map[string]SessionKey
	next   int
}

// NewSessionKeys returns a mapping that has not named any session yet.
func NewSessionKeys() *SessionKeys {
	return &SessionKeys{byPath: map[string]SessionKey{}, byKey: map[string]SessionKey{}}
}

// KeyFor returns the short key for a session path, assigning one the first time the path is
// seen and returning the same key afterwards.
func (r *SessionKeys) KeyFor(path, dir string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.byPath == nil {
		r.byPath = map[string]SessionKey{}
	}
	if r.byKey == nil {
		r.byKey = map[string]SessionKey{}
	}
	if e, ok := r.byPath[path]; ok {
		return e.Key
	}
	var key string
	for {
		r.next++
		candidate := fmt.Sprintf("s%d", r.next)
		if taken, occupied := r.byKey[candidate]; !occupied || taken.Path == path {
			key = candidate
			break
		}
	}
	e := SessionKey{Key: key, Path: path, Dir: dir}
	r.byPath[path] = e
	r.byKey[key] = e
	return key
}

// Resolve turns a press short key back into the session it names and that session project.
// The third result reports whether the key is one this mapping ever handed out: an unknown
// key is a press to refuse, not a lookup that returns something plausible.
func (r *SessionKeys) Resolve(key string) (path, dir string, ok bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	e, known := r.byKey[key]
	if !known {
		return "", "", false
	}
	return e.Path, e.Dir, true
}

// Lookup returns what the mapping knows about a session path, reporting whether it has ever
// been named.
func (r *SessionKeys) Lookup(path string) (SessionKey, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	e, ok := r.byPath[path]
	return e, ok
}

// Count is how many sessions have been named.
func (r *SessionKeys) Count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.byPath)
}
