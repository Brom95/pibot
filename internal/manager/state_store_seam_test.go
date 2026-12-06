package manager

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// captureLog points the standard log at a sink for the length of one test, so a harness-side report can
// be counted rather than trusted. The sink is the one a daemon writing from a timer cannot race with -
// see lockedBuffer in log_capture_test.go for why that is not a detail.
func captureLog(t *testing.T) *lockedBuffer {
	t.Helper()
	buf := &lockedBuffer{}
	previous := log.Writer()
	log.SetOutput(buf)
	t.Cleanup(func() { log.SetOutput(previous) })
	return buf
}

func countLines(buf *lockedBuffer, phrase string) int {
	n := 0
	for _, line := range strings.Split(buf.String(), "\n") {
		if strings.Contains(line, phrase) {
			n++
		}
	}
	return n
}

// TestAStateFileThatCannotBeWrittenIsSaidOnceAndTheChatKeepsWorking covers the behaviour
// the harness used to drop: a write failure was ignored, so a daemon that cannot store
// anything looked exactly like a daemon with nothing to store. The chat must keep working
// in memory, and the reader must be told once, not per prompt.
func TestAStateFileThatCannotBeWrittenIsSaidOnceAndTheChatKeepsWorking(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })

	buf := captureLog(t)
	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetStateFile(filepath.Join(dir, "pibot-state.json"))

	dirs := []string{"/srv/one", "/srv/two", "/srv/three"}
	for i, dir := range dirs {
		if err := m.SetRegistered(int64(4242+i), dir); err != nil {
			t.Fatalf("SetRegistered %d: %v", i, err)
		}
	}

	if got := m.LastDir(4242); got != "/srv/one" {
		t.Fatalf("LastDir = %q after a failed write; the chat must keep working in memory", got)
	}
	if got := m.ProjectDirs(); len(got) != len(dirs) {
		t.Fatalf("ProjectDirs = %v, want the %d chats that were bound", got, len(dirs))
	}
	const phrase = "chat state could not be written"
	if n := countLines(buf, phrase); n != 1 {
		t.Fatalf("the write failure was reported %d times, want exactly 1:\n%s", n, buf.String())
	}
	if !strings.Contains(buf.String(), "pibot-state.json") {
		t.Fatalf("the report does not name the file the reader would have to fix:\n%s", buf.String())
	}
}

// TestADamagedStateDocumentIsSaidOutLoudAndRestoresNothing is the other half: a file that
// cannot be understood must not become a half-restored state, and must not pass as "this
// daemon has no chats".
func TestADamagedStateDocumentIsSaidOutLoudAndRestoresNothing(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pibot-state.json")
	if err := os.WriteFile(path, []byte("{\"chats\": oops}"), 0o600); err != nil {
		t.Fatalf("write the damaged document: %v", err)
	}

	buf := captureLog(t)
	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetStateFile(path)
	m.stateMu.Lock()
	m.loadOverlayLocked()
	m.stateMu.Unlock()

	if got := m.ProjectDirs(); len(got) != 0 {
		t.Fatalf("a damaged document restored %d chat bindings: %v", len(got), got)
	}
	if countLines(buf, "state document could not be read") != 1 {
		t.Fatalf("a damaged state document was not said out loud exactly once:\n%s", buf.String())
	}
	if !strings.Contains(buf.String(), path) {
		t.Fatalf("the report does not name the damaged file:\n%s", buf.String())
	}
}

// TestTheDocumentTheCentreWritesIsTheDocumentTheHarnessRestores closes the seam in one
// test at the harness level: a chat's binding and its status line go out through the
// centre and come back, with the choices kept.
func TestTheDocumentTheCentreWritesIsTheDocumentTheHarnessRestores(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pibot-state.json")

	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetStateFile(path)
	if err := m.SetRegistered(123456789, "/srv/kept"); err != nil {
		t.Fatalf("SetRegistered: %v", err)
	}
	if err := m.SetStatusLineVisibility(123456789, "tokens", false); err != nil {
		t.Fatalf("SetStatusLineVisibility: %v", err)
	}
	if err := m.SetStatusLinePosition(123456789, "state", "header"); err != nil {
		t.Fatalf("SetStatusLinePosition: %v", err)
	}

	back := NewManager("/bin/false", nil, "/tmp", 2)
	back.SetStateFile(path)
	back.stateMu.Lock()
	back.loadOverlayLocked()
	back.stateMu.Unlock()

	if got := back.LastDir(123456789); got != "/srv/kept" {
		t.Fatalf("dir restored as %q", got)
	}
	if back.StatusLineVisibility(123456789, "tokens") {
		t.Fatal("a hidden element came back visible")
	}
	if !back.StatusLineVisibility(123456789, "project") {
		t.Fatal("an element nobody hid came back hidden")
	}
	if got := back.StatusLinePosition(123456789, "state"); got != "header" {
		t.Fatalf("position restored as %q, want header", got)
	}
	if got := back.StatusLinePosition(123456789, "project"); got != "footer" {
		t.Fatalf("a position nobody moved restored as %q, want the footer it was written as", got)
	}
}
