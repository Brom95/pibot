package pi

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestASessionPathTravelsAsAShortKeyAndBack is the bridge-side cover for the centre
// mapping: a session file path is long, a Telegram callback_data holds at most 64 bytes,
// and what the press carries must come back as the same session and the same project when
// the click is handled. A key the bridge never handed out resolves to nothing, which is
// what makes an unknown press refusible rather than a lookup that returns something close.
func TestASessionPathTravelsAsAShortKeyAndBack(t *testing.T) {
	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetStateFile(filepath.Join(t.TempDir(), "pibot-state.json"))

	dir := "/media/brom/storage/Projects/personal/pibot"
	path := dir + "/2026-11-01T09-41-00-abcdef.jsonl"

	key := m.SessionKey(path, dir)
	if key == "" || strings.Contains(key, "/") {
		t.Fatalf("the key for %q is %q: a path cannot travel in a callback", path, key)
	}
	if len(key) > 8 {
		t.Fatalf("key %q is %d bytes and the callback limit is 64", key, len(key))
	}
	if again := m.SessionKey(path, dir); again != key {
		t.Fatalf("the same session was listed as %q and then as %q", key, again)
	}
	gotPath, gotDir, ok := m.SessionFromKey(key)
	if !ok || gotPath != path || gotDir != dir {
		t.Fatalf("key %q resolves to (%q, %q, %v)", key, gotPath, gotDir, ok)
	}

	other := m.SessionKey(dir+"/2026-10-31T22-05-11-fedcba.jsonl", dir)
	if other == key {
		t.Fatalf("two sessions share the key %q", key)
	}
	if _, _, ok := m.SessionFromKey("s404"); ok {
		t.Fatal("a key the bridge never handed out resolved to a session")
	}
}
