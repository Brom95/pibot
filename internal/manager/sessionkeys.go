package manager

import (
	"fmt"
	"sync"
)

// SessionKey is one session as a click refers to it: the short key the interface was
// given, the session file it names, and the project that session belongs to.
type SessionKey struct {
	Key  string
	Path string
	Dir  string
}

// SessionKeys is the centre's mapping between a session file and the short key a press
// carries.
//
// The mapping exists because the platform limits what a press can carry: a Telegram
// callback_data is at most 64 bytes, and a session file path is a long absolute path
// under a project directory. Putting the path in the press would not fit and would put a
// filesystem path in something a reader could edit in transit. So the interface is given a
// short key, and the key is resolved back to the session and its project when the press
// arrives.
//
// Keys are assigned in first-seen order and reused: a session that was listed as "s3"
// stays "s3" while the reader is looking at it, and a menu that re-renders the same list
// hands out the same keys. Two renderings of one list that name the same session
// differently is how a press lands on a session the reader did not mean.
//
// A path's project directory is the one the path was first seen with. A session file lives
// in one project, so a later call that names a different project for the same path does
// not move it; keeping the first answer is what stops a re-listing from reassigning a
// session to another project.
//
// It is safe for concurrent use: a menu is built for one chat while a run in another chat
// lists the same project's sessions.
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

// KeyFor returns the short key for a session path, assigning one the first time the path
// is seen and returning the same key afterwards.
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
	// First-seen order, and never a key that already names a different session: the
	// numbering is monotonic today, and this keeps it correct if a session is ever dropped
	// from the mapping and its slot becomes free.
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

// Resolve turns a press's short key back into the session it names and that session's
// project. The third result reports whether the key is one this mapping ever handed out:
// a key that is not known is a press the daemon should refuse, not a session lookup that
// returns something plausible.
func (r *SessionKeys) Resolve(key string) (path, dir string, ok bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	e, known := r.byKey[key]
	if !known {
		return "", "", false
	}
	return e.Path, e.Dir, true
}

// Lookup returns what the mapping knows about a session path, reporting whether it has
// ever been named.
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
