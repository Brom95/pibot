package telegram

import (
	"strconv"
	"strings"
	"sync"
	"testing"

	telegram "github.com/brom/pibot/internal/telegram"
)

const projectSession = "/srv/work/2026-11-01T09-41-00-abcdef.jsonl"
const otherSession = "/home/reader/notes/2026-10-31T22-05-11-fedcba.jsonl"

// TestASessionKeepsTheKeyTheMenuFirstGaveIt is the property a reader depends on: the same
// session is named the same way in every rendering of the list, in first-seen order. Two
// renderings that name one session differently is how a press lands on a session nobody
// chose.
func TestASessionKeepsTheKeyTheMenuFirstGaveIt(t *testing.T) {
	r := NewSessionKeys()
	first := r.KeyFor(projectSession, "/srv/work")
	second := r.KeyFor(otherSession, "/home/reader/notes")
	if first != "s1" || second != "s2" {
		t.Fatalf("the keys handed out are %q and %q; first-seen order wants s1, s2", first, second)
	}
	if again := r.KeyFor(projectSession, "/srv/work"); again != first {
		t.Fatalf("the same session got a second key: %q then %q", first, again)
	}
	if r.Count() != 2 {
		t.Fatalf("the mapping counts %d sessions after naming two", r.Count())
	}
}

// TestAKeyCarriesTheSessionAndItsProjectAndAnUnknownKeyCarriesNothing is what a press
// needs: the session it names and the project that session lives in. A key the mapping
// never handed out resolves to nothing rather than to a plausible session.
func TestAKeyCarriesTheSessionAndItsProjectAndAnUnknownKeyCarriesNothing(t *testing.T) {
	r := NewSessionKeys()
	key := r.KeyFor(projectSession, "/srv/work")
	path, dir, ok := r.Resolve(key)
	if !ok || path != projectSession || dir != "/srv/work" {
		t.Fatalf("key %q resolves to (%q, %q, %v)", key, path, dir, ok)
	}
	path, dir, ok = r.Resolve("s9")
	if ok || path != "" || dir != "" {
		t.Fatalf("a key the mapping never handed out resolved to (%q, %q, %v)", path, dir, ok)
	}
	if _, known := r.Lookup(otherSession); known {
		t.Fatal("a session that was never named is known")
	}
}

// TestASessionStaysWithTheProjectItWasFirstSeenIn pins that a re-listing naming a
// different project for the same session file does not move the session: the file lives in
// one project.
func TestASessionStaysWithTheProjectItWasFirstSeenIn(t *testing.T) {
	r := NewSessionKeys()
	key := r.KeyFor(projectSession, "/srv/work")
	if again := r.KeyFor(projectSession, "/somewhere/else"); again != key {
		t.Fatalf("the session was renamed %q when a listing named another project for it", again)
	}
	_, dir, ok := r.Resolve(key)
	if !ok || dir != "/srv/work" {
		t.Fatalf("the session resolved into project %q (known: %v); it stayed where it was first seen", dir, ok)
	}
}

// TestEveryNamedSessionGetsItsOwnShortKey keeps the reason the mapping exists intact: a
// Telegram callback_data holds at most 64 bytes, so the path cannot travel in the press,
// and no session may share another session's key.
func TestEveryNamedSessionGetsItsOwnShortKey(t *testing.T) {
	r := NewSessionKeys()
	seen := map[string]string{}
	for i := 1; i <= 40; i++ {
		path := "/srv/work/session-" + strings.Repeat("x", 80) + "-" + strconv.Itoa(i) + ".jsonl"
		key := r.KeyFor(path, "/srv/work")
		if len(key) > 8 {
			t.Fatalf("key %q is not short enough to travel in a callback", key)
		}
		if strings.Contains(key, "/") {
			t.Fatalf("key %q carries a path", key)
		}
		if owner, taken := seen[key]; taken && owner != path {
			t.Fatalf("key %q names two sessions: %q and %q", key, owner, path)
		}
		seen[key] = path
		if got, _, ok := r.Resolve(key); !ok || got != path {
			t.Fatalf("key %q does not resolve back to the session it was given for", key)
		}
	}
	if r.Count() != 40 {
		t.Fatalf("the mapping counts %d sessions after naming 40", r.Count())
	}
}

// TestAMappingSlotIsNeverReusedForADifferentSession is the guard against a numbering
// scheme that restarts: if a session ever leaves the mapping and its slot becomes free, a
// new session must not land on a key another session still resolves to. Tested against a
// mapping whose counter was wound back on purpose, which is the shape a reused slot takes.
func TestAMappingSlotIsNeverReusedForADifferentSession(t *testing.T) {
	r := NewSessionKeys()
	first := r.KeyFor(projectSession, "/srv/work")
	taken, occupied := r.byKey[first]
	if !occupied || taken.Path != projectSession {
		t.Fatalf("the mapping does not hold the key it handed out: %+v", taken)
	}
	r.next = 0 // the counter restarts; the key it would produce is already spoken for
	second := r.KeyFor(otherSession, "/home/reader/notes")
	if second == first {
		t.Fatalf("session %q was given the key %q that already names %q", otherSession, second, projectSession)
	}
	if path, _, ok := r.Resolve(first); !ok || path != projectSession {
		t.Fatalf("the first session lost its key: %q resolves to %q", first, path)
	}
	if path, _, ok := r.Resolve(second); !ok || path != otherSession {
		t.Fatalf("the new session's key %q does not resolve to it", second)
	}
}

// TestTheKeyMappingSurvivesConcurrentMenusAndPresses is the live shape: a menu is built
// for one chat while a run in another chat names the same project's sessions, and presses
// resolve while that happens.
func TestTheKeyMappingSurvivesConcurrentMenusAndPresses(t *testing.T) {
	r := NewSessionKeys()
	var wg sync.WaitGroup
	for i := 0; i < 400; i++ {
		wg.Add(2)
		go func(i int) {
			defer wg.Done()
			r.KeyFor("/srv/work/session-"+string(rune('a'+i%7))+".jsonl", "/srv/work")
		}(i)
		go func(i int) {
			defer wg.Done()
			_, _, _ = r.Resolve("s" + string(rune('1'+i%4)))
			_ = r.Count()
		}(i)
	}
	wg.Wait()
	for _, path := range []string{"/srv/work/session-a.jsonl", "/srv/work/session-g.jsonl"} {
		entry, known := r.Lookup(path)
		if !known {
			t.Fatalf("%q was named and is not in the mapping", path)
		}
		if back, _, ok := r.Resolve(entry.Key); !ok || back != path {
			t.Fatalf("%q maps to %q, which resolves elsewhere: %q", path, entry.Key, back)
		}
	}
}

// TestASessionKeyTravelsInsideWhatAButtonCanCarry is the reason the mapping exists, stated
// against the transport own rule rather than against arithmetic I did by hand: the session menu
// builds nav:action:sessions:<key>, so the mapping key plus that prefix must pass the protocol
// package CheckCallbackKey even when the session file path it names is far longer than a button
// can carry. Pinned here, in the module that owns the mapping, because a ceiling the owner of a
// shape does not check is a ceiling that gets broken by the next shape.
func TestASessionKeyTravelsInsideWhatAButtonCanCarry(t *testing.T) {
	r := NewSessionKeys()
	deepDir := "/media/brom/storage/Projects/personal/" + strings.Repeat("deep-project-", 6)
	longPath := deepDir + "/2026-11-03T10-00-00-abcdef0123456789.jsonl"
	if len(longPath) <= telegram.CallbackDataMaxBytes {
		t.Fatalf("the fixture path is only %d bytes; this test needs one a button cannot carry", len(longPath))
	}
	key := r.KeyFor(longPath, deepDir)
	callback := SessionActionCallback(deepDir, key)
	if err := telegram.CheckCallbackKey(callback); err != nil {
		t.Fatalf("the session menu own callback does not fit what a button can carry: %v", err)
	}
	// The path itself, had anyone tried to put it in the button, is what the mapping exists to avoid.
	if err := telegram.CheckCallbackKey("nav:action:sessions:" + longPath); err == nil {
		t.Fatalf("the record path was claimed to fit a button callback: %v", err)
	}
	if _, dir, ok := r.Resolve(key); !ok || dir != deepDir {
		t.Fatalf("key %q resolves to project %q (known: %v) instead of the project it was named in", key, dir, ok)
	}
}
