package telegram

import (
	"fmt"
	"testing"
)

// TestDirKeysCarriesAKeyNotTheDirectoryItNames is row 12.5 measured at the point a key is built: the key
// a directory control carries has to fit what a button can carry no matter how deep the project directory
// is, and the number is checked rather than assumed because this test is about that length.
func TestDirKeysCarriesAKeyNotTheDirectoryItNames(t *testing.T) {
	r := NewDirKeys()
	deep := "/media/brom/storage/Projects/very/deep/nested/2026-11-03-layered-module-architecture"
	key := r.KeyFor(deep)
	// "nav:action:create-newdir:" is the longest prefix this package glues a directory key onto.
	cb := "nav:action:create-newdir:" + key
	if len([]byte(cb)) > 64 {
		t.Fatalf("the callback %q is %d bytes; a Telegram button carries 1-64, and this is the row that says so", cb, len([]byte(cb)))
	}
	if key == deep {
		t.Fatalf("the key is the directory itself (%q): the whole point of this mapping is that it is not", key)
	}
	if got := r.KeyFor(deep); got != key {
		t.Fatalf("the same directory was named %q and then %q; a re-rendered menu that renames a directory is how a press lands on the wrong one", got, key)
	}
	other := r.KeyFor("/media/brom/storage/Projects/other")
	if other == key {
		t.Fatalf("two directories share the key %q", key)
	}
}

// TestDirKeysRefusesAKeyItNeverHandedOut is the refusal half: a press naming a key this mapping never
// gave has to be answerable as unknown, because a lookup that guesses is what let a reader register a
// directory the interface never offered.
func TestDirKeysRefusesAKeyItNeverHandedOut(t *testing.T) {
	r := NewDirKeys()
	given := r.KeyFor("/media/brom/p/projects/foo")
	if _, ok := r.Resolve(given); !ok {
		t.Fatalf("the key %q this mapping handed out is not known to it", given)
	}
	for _, forged := range []string{"d99", "/etc", "", "1"} {
		if path, ok := r.Resolve(forged); ok {
			t.Fatalf("a key this mapping never handed out (%q) resolved to %q", forged, path)
		}
	}
}

// TestDirKeysNamesDirectoriesInFirstSeenOrder keeps the identity the mapping promises: the counter, not
// the directory, decides the key, and it is the same key the next rendering of the same list will use.
func TestDirKeysNamesDirectoriesInFirstSeenOrder(t *testing.T) {
	r := NewDirKeys()
	var keys []string
	for i := 0; i < 12; i++ {
		keys = append(keys, r.KeyFor(fmt.Sprintf("/media/brom/p/projects/%02d", i)))
	}
	if keys[0] != "d1" || keys[11] != "d12" {
		t.Fatalf("the keys read %v; first-seen order is what keeps a re-rendered menu stable", keys)
	}
	if r.Count() != 12 {
		t.Fatalf("the mapping counted %d directories for 12 named", r.Count())
	}
}
