package manager

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The tests here are about the document an operator opens and a restarted daemon reads.

func writeChats(t *testing.T) *StateStore {
	t.Helper()
	path := filepath.Join(t.TempDir(), "pibot-state.json")
	s := NewStateStore(path)
	chats := map[int64]*ChatState{
		123456789: NewChatState(),
		999999:   NewChatState(),
	}
	chats[123456789].Dir = "/srv/a"
	chats[123456789].StatusLineEnabled = false
	chats[999999].Dir = "/srv/b"
	chats[999999].SetPosition(ElementState, PositionHeader)
	if err := s.Save(chats); err != nil {
		t.Fatalf("save: %v", err)
	}
	return s
}

// TestTheDocumentIsOneObjectOfChatsWithEveryFieldWritten pins the shape an operator reads:
// one "chats" object, two-space indentation, every field of a record present even when it
// holds nothing.
func TestTheDocumentIsOneObjectOfChatsWithEveryFieldWritten(t *testing.T) {
	s := writeChats(t)
	raw, err := os.ReadFile(s.Path())
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	text := string(raw)
	if !strings.HasPrefix(text, "{\n  \"chats\": {\n") {
		t.Fatalf("the document does not start as the documented envelope:\n%s", text)
	}
	for _, field := range []string{"dir", "session", "statusLineEnabled", "statusLineShowState",
		"statusLineShowProject", "statusLineShowContext", "statusLineShowTokens",
		"statusLineShowSession", "statusLinePositionState", "statusLinePositionProject",
		"statusLinePositionContext", "statusLinePositionTokens", "statusLinePositionSession"} {
		if got := strings.Count(text, "\""+field+"\""); got != 2 {
			t.Fatalf("field %q appears %d times in a document with two chats; every record must carry every field", field, got)
		}
	}
	if strings.Contains(text, "null") {
		t.Fatalf("the document writes null where a record should be:\n%s", text)
	}
}

// TestChatIDsComeOutInTheOrderTheReaderExpects pins the ordering property the golden
// documents depend on: integer keys are written sorted as their text, which is what makes
// two runs of the daemon produce a document that diffs line by line.
func TestChatIDsComeOutInTheOrderTheReaderExpects(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pibot-state.json")
	s := NewStateStore(path)
	chats := map[int64]*ChatState{9: NewChatState(), 10: NewChatState(), 100: NewChatState(), 2: NewChatState()}
	if err := s.Save(chats); err != nil {
		t.Fatalf("save: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	text := string(raw)
	at := func(id string) int { return strings.Index(text, "\""+id+"\":") }
	for _, pair := range [][2]string{{"10", "100"}, {"100", "2"}, {"2", "9"}} {
		first, second := at(pair[0]), at(pair[1])
		if first < 0 || second < 0 {
			t.Fatalf("chat %q or %q missing from the document:\n%s", pair[0], pair[1], text)
		}
		if first > second {
			t.Fatalf("chat %q is written after %q; the order is the text of the key:\n%s", pair[0], pair[1], text)
		}
	}
}

// TestWhatIsStoredIsWhatIsReadBack is the restart rule: a record that says the status line
// is off, or that an element sits in the header, or that a chat has no session, reads back
// the same. Nothing here fills in a default.
func TestWhatIsStoredIsWhatIsReadBack(t *testing.T) {
	s := writeChats(t)
	back, err := s.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(back) != 2 {
		t.Fatalf("chats read back = %d, want 2", len(back))
	}
	if back[123456789].IsEnabled() {
		t.Fatal("a chat stored with the status line off read back on")
	}
	if back[123456789].Dir != "/srv/a" {
		t.Fatalf("dir read back as %q", back[123456789].Dir)
	}
	if back[123456789].Session != "" {
		t.Fatalf("an empty session read back as %q", back[123456789].Session)
	}
	if got := back[999999].Position(ElementState); got != PositionHeader {
		t.Fatalf("position read back as %q, want header", got)
	}
	if !back[999999].Visible(ElementProject) {
		t.Fatal("an element nobody hid read back hidden")
	}
}

// TestAChatSetWithNothingInItIsWrittenAsAnEmptyObject keeps the document one shape: a
// daemon with no bound chats writes an empty object, not null, and reads it back as no
// chats rather than a damaged file.
func TestAChatSetWithNothingInItIsWrittenAsAnEmptyObject(t *testing.T) {
	for name, chats := range map[string]map[int64]*ChatState{"nil": nil, "empty": {}} {
		path := filepath.Join(t.TempDir(), "pibot-state.json")
		s := NewStateStore(path)
		if err := s.Save(chats); err != nil {
			t.Fatalf("%s: save: %v", name, err)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s: read: %v", name, err)
		}
		if got := strings.TrimSpace(string(raw)); got != "{\n  \"chats\": {}\n}" {
			t.Fatalf("%s: the empty document is %q", name, got)
		}
		back, err := s.Load()
		if err != nil {
			t.Fatalf("%s: load of the empty document: %v", name, err)
		}
		if len(back) != 0 {
			t.Fatalf("%s: chats read back = %d, want 0", name, len(back))
		}
	}
}

// TestADocumentThatCannotBeUnderstoodIsReportedAsOne is the reason the store returns an
// error at all: a daemon that starts with no bindings after a damaged file has lost its
// chats, and the reader deserves to hear that rather than infer it.
func TestADocumentThatCannotBeUnderstoodIsReportedAsOne(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pibot-state.json")
	if err := os.WriteFile(path, []byte("{\"chats\": }"), 0600); err != nil {
		t.Fatalf("write the damaged document: %v", err)
	}
	back, err := NewStateStore(path).Load()
	if err == nil {
		t.Fatal("a damaged document was read as if it were fine")
	}
	if back != nil {
		t.Fatalf("a damaged document returned %d chats; a half-read set must not be offered as state", len(back))
	}
	if !strings.Contains(err.Error(), path) {
		t.Fatalf("the error does not name the file the reader would have to fix: %v", err)
	}
}

// TestAFileThatIsNotThereYetIsNotAnError keeps the first run of the daemon ordinary: no
// state file is damage, it is a daemon that has not remembered anything yet.
func TestAFileThatIsNotThereYetIsNotAnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "not-written-yet.json")
	back, err := NewStateStore(path).Load()
	if err != nil {
		t.Fatalf("a missing file was reported as damage: %v", err)
	}
	if back != nil {
		t.Fatalf("a missing file returned %d chats, want none", len(back))
	}
	if _, err := NewStateStore("").Load(); err != nil {
		t.Fatalf("a store with no file failed instead of doing nothing: %v", err)
	}
}

// TestAWriteThatCannotHappenIsSaidOutLoud is what the harness used to drop: today the
// harness ignores the write error, so a daemon whose state file cannot be written forgets
// every binding between restarts and says nothing about it.
func TestAWriteThatCannotHappenIsSaidOutLoud(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	s := NewStateStore(filepath.Join(dir, "pibot-state.json"))
	if err := s.Save(map[int64]*ChatState{1: NewChatState()}); err == nil {
		t.Fatal("a write into a directory that cannot hold a file reported success")
	}
}

// TestAFileWrittenByTheStoreIsNotWorldReadable is the mode a new state file gets: the
// document carries absolute paths on a shared machine, so it is not opened to everyone.
// What this does NOT cover is recorded honestly: os.WriteFile applies a mode only when it
// creates the file, so a state file that already exists keeps the mode it has.
func TestAFileWrittenByTheStoreIsNotWorldReadable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pibot-state.json")
	if err := NewStateStore(path).Save(map[int64]*ChatState{1: NewChatState()}); err != nil {
		t.Fatalf("save: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("a new state file has mode %v, want 0600", info.Mode().Perm())
	}
}
