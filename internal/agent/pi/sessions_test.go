package pi

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// writeStoreRecord writes one session record into a store directory, in the shape the
// agent's own store uses: a per-project group directory holding .jsonl records.
func writeStoreRecord(t *testing.T, storeDir, group, name, cwd string, modTime time.Time) string {
	t.Helper()
	body := `{"type":"session","id":"` + name + `","cwd":"` + cwd + `"}` + "\n" +
		`{"type":"message","timestamp":"2026-10-23T16:35:59.440Z","message":{"role":"user","content":[{"type":"text","text":"first question"}]}}` + "\n" +
		`{"type":"message","timestamp":"2026-10-23T16:36:10.100Z","message":{"role":"assistant","content":[{"type":"text","text":"first answer"}]}}` + "\n"
	return writeStoreRecordBody(t, storeDir, group, name, body, modTime)
}

// writeStoreRecordBody writes one record with an exact body, for a test that has to say
// what the agent wrote in it rather than what a fixture wrote for it.
func writeStoreRecordBody(t *testing.T, storeDir, group, name, body string, modTime time.Time) string {
	t.Helper()
	dir := filepath.Join(storeDir, group)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", group, err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	if !modTime.IsZero() {
		if err := os.Chtimes(path, modTime, modTime); err != nil {
			t.Fatalf("chtimes %s: %v", name, err)
		}
	}
	return path
}

// TestProjectDirsReadsCwdFromStore is the store's own version of what the agent records:
// a project is known because a record says where it worked, not because of the group
// directory named after it.
func TestProjectDirsReadsCwdFromStore(t *testing.T) {
	store := SessionStore{Dir: t.TempDir()}
	writeStoreRecord(t, store.Dir, "--media-x-project", "2026-10-23.jsonl", "/tmp/proj", time.Time{})
	dirs, err := store.ProjectDirs()
	if err != nil {
		t.Fatalf("ProjectDirs: %v", err)
	}
	if _, ok := dirs["/tmp/proj"]; !ok {
		t.Fatalf("expected /tmp/proj in store dirs, got %v", dirs)
	}
}

func TestHasProjectDir(t *testing.T) {
	store := SessionStore{Dir: t.TempDir()}
	writeStoreRecord(t, store.Dir, "--a", "s.jsonl", "/tmp/has", time.Time{})
	has, err := store.HasProjectDir("/tmp/has")
	if err != nil {
		t.Fatalf("HasProjectDir: %v", err)
	}
	if !has {
		t.Fatal("expected HasProjectDir(/tmp/has) = true")
	}
	has, err = store.HasProjectDir("/tmp/missing")
	if err != nil {
		t.Fatalf("HasProjectDir: %v", err)
	}
	if has {
		t.Fatal("expected HasProjectDir(/tmp/missing) = false")
	}
}

// TestSessionsAreOrderedByWhenTheyLastMovedAndCarryOnlyTheirOwnProject pins the two rules
// a session listing rests on: the reader sees the session the agent last used first, and
// a project's listing holds only that project's sessions.
func TestSessionsAreOrderedByWhenTheyLastMovedAndCarryOnlyTheirOwnProject(t *testing.T) {
	store := SessionStore{Dir: t.TempDir()}
	base := time.Date(2026, 10, 23, 12, 0, 0, 0, time.UTC)
	old := writeStoreRecord(t, store.Dir, "--proj-a", "old.jsonl", "/tmp/proj-a", base)
	newer := writeStoreRecord(t, store.Dir, "--proj-a", "new.jsonl", "/tmp/proj-a", base.Add(2*time.Hour))
	other := writeStoreRecord(t, store.Dir, "--proj-b", "elsewhere.jsonl", "/tmp/proj-b", base.Add(5*time.Hour))

	entries, err := store.Sessions("/tmp/proj-a")
	if err != nil {
		t.Fatalf("Sessions: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("len(entries) = %d, want only this project's two sessions, got %+v", len(entries), entries)
	}
	if entries[0].Path != newer || entries[1].Path != old {
		t.Fatalf("order = %v, want most recent first", []string{entries[0].Path, entries[1].Path})
	}
	for _, e := range entries {
		if e.Path == other {
			t.Fatalf("listing of /tmp/proj-a carries %s, which belongs to another project", other)
		}
		if e.ID != filepath.Base(e.Path)[:len(filepath.Base(e.Path))-len(".jsonl")] {
			t.Fatalf("ID = %q, want the record's own name without the store's extension", e.ID)
		}
		if e.FirstMsg != "first question" {
			t.Fatalf("FirstMsg = %q, want the first thing said in the record", e.FirstMsg)
		}
		if e.LastMsgTime.IsZero() {
			t.Fatalf("LastMsgTime is zero, want when the record last moved")
		}
	}
}

// TestSessionRecordCarriesOnlyWhatTheStoreCanKnow pins that a record reports what a
// finished record can actually say — where it is, what it is named, what opened it, when
// it last moved — because whether a session is in use belongs to whoever holds the
// conversation, and this side must not invent an answer to that.
func TestSessionRecordCarriesOnlyWhatTheStoreCanKnow(t *testing.T) {
	store := SessionStore{Dir: t.TempDir()}
	path := writeStoreRecord(t, store.Dir, "--proj-a", "s.jsonl", "/tmp/proj-a", time.Time{})
	records, err := store.Sessions("/tmp/proj-a")
	if err != nil {
		t.Fatalf("Sessions: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("len(records) = %d, want the one record the store holds", len(records))
	}
	rec := records[0]
	if rec.Path != path || rec.ID != "s" {
		t.Fatalf("record = %+v, want the record's path and its name inside the store", rec)
	}
	if rec.FirstMsg != "first question" || rec.LastMsgTime.IsZero() {
		t.Fatalf("record = %+v, want the first thing said and when it last moved", rec)
	}
}

// TestSessionByPathFoundAndAbsent pins that a record is found by its path, and that an
// unknown path is reported as nothing rather than as an error the caller must guess at.
func TestSessionByPathFoundAndAbsent(t *testing.T) {
	store := SessionStore{Dir: t.TempDir()}
	path := writeStoreRecord(t, store.Dir, "--proj-a", "s.jsonl", "/tmp/proj-a", time.Time{})

	entry, err := store.SessionByPath(path)
	if err != nil {
		t.Fatalf("SessionByPath: %v", err)
	}
	if entry == nil || entry.Path != path {
		t.Fatalf("entry = %+v, want the record that exists", entry)
	}

	missing, err := store.SessionByPath(filepath.Join(store.Dir, "--proj-a", "does-not-exist.jsonl"))
	if err != nil {
		t.Fatalf("SessionByPath: %v", err)
	}
	if missing != nil {
		t.Fatalf("entry for an absent record = %+v, want nothing", missing)
	}
}

// TestDeleteFinishedKeepsWhatItIsToldToKeep pins the boundary this side of the deletion
// owns: it removes a project's records and never reaches into another project's, while
// whichever records the caller says are in use are left alone.
func TestDeleteFinishedKeepsWhatItIsToldToKeep(t *testing.T) {
	store := SessionStore{Dir: t.TempDir()}
	base := time.Date(2026, 10, 23, 12, 0, 0, 0, time.UTC)
	keep := writeStoreRecord(t, store.Dir, "--proj-a", "keep.jsonl", "/tmp/proj-a", base)
	gone := writeStoreRecord(t, store.Dir, "--proj-a", "gone.jsonl", "/tmp/proj-a", base)
	otherProject := writeStoreRecord(t, store.Dir, "--proj-b", "other.jsonl", "/tmp/proj-b", base)

	if err := store.DeleteFinished("/tmp/proj-a", map[string]struct{}{keep: {}}); err != nil {
		t.Fatalf("DeleteFinished: %v", err)
	}
	if _, err := os.Stat(keep); err != nil {
		t.Fatalf("the record that was kept is gone: %v", err)
	}
	if _, err := os.Stat(gone); !os.IsNotExist(err) {
		t.Fatalf("the finished record survived deletion (err = %v)", err)
	}
	if _, err := os.Stat(otherProject); err != nil {
		t.Fatalf("another project's session was touched: %v", err)
	}
}

// TestHistoryReturnsTheLastExchangesOldestFirst pins what a recorded session hands back
// when it is resumed or listed: the tail of it, in the order it happened, with the
// question and the answer kept apart so whoever shows them decides how they look.
func TestHistoryReturnsTheLastExchangesOldestFirst(t *testing.T) {
	store := SessionStore{Dir: t.TempDir()}
	path := filepath.Join(store.Dir, "--proj-a", "session.jsonl")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	body := "" +
		`{"type":"message","message":{"role":"user","content":[{"type":"text","text":"hi"}]}}` + "\n" +
		`{"type":"message","message":{"role":"assistant","content":[{"type":"text","text":"First answer."}]}}` + "\n" +
		`{"type":"message","message":{"role":"user","content":[{"type":"text","text":"second question"}]}}` + "\n" +
		`{"type":"message","message":{"role":"assistant","content":[{"type":"text","text":"Second answer."}]}}` + "\n" +
		`{"type":"message","message":{"role":"user","content":[{"type":"text","text":"third question"}]}}` + "\n" +
		`{"type":"message","message":{"role":"assistant","content":[{"type":"text","text":"Third answer."}]}}` + "\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write session: %v", err)
	}

	got, err := store.History(path, 2)
	if err != nil {
		t.Fatalf("History: %v", err)
	}
	want := []SessionExchange{
		{Question: "second question", Answer: "Second answer."},
		{Question: "third question", Answer: "Third answer."},
	}
	if len(got) != len(want) {
		t.Fatalf("History = %+v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("History[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}

	// A limit that is not a positive number is the store's own default, not an error and
	// not "everything".
	all, err := store.History(path, 0)
	if err != nil {
		t.Fatalf("History(0): %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("History with no limit = %d exchanges, want the store's default of 2", len(all))
	}
}

// TestAStoreThatIsNotThereReportsNothing keeps the empty case quiet: a centre that asks
// about sessions before the agent's state location is configured gets nothing, not a
// failure it has to interpret.
func TestAStoreThatIsNotThereReportsNothing(t *testing.T) {
	empty := SessionStore{}
	if dirs, err := empty.ProjectDirs(); err != nil || len(dirs) != 0 {
		t.Fatalf("ProjectDirs with no store = %v, %v, want nothing and no error", dirs, err)
	}
	missing := SessionStore{Dir: filepath.Join(t.TempDir(), "not-created")}
	if entries, err := missing.Sessions("/tmp/any"); err != nil || len(entries) != 0 {
		t.Fatalf("Sessions with no store directory = %v, %v, want nothing and no error", entries, err)
	}
}

// TestSessionRecordReportsTheAgentsOwnName pins what the agent calls a session when the
// person named it: pi records a name as a session_info entry, and shows that name in its
// own session picker instead of the first message. Reading a session is the adapter's
// business, so the name has to arrive here rather than be reconstructed from a first line.
func TestSessionRecordReportsTheAgentsOwnName(t *testing.T) {
	store := SessionStore{Dir: t.TempDir()}
	body := `{"type":"session","id":"named","cwd":"/tmp/proj-a"}` + "\n" +
		`{"type":"session_info","id":"k1l2m3n4","parentId":"abc","timestamp":"2026-10-23T17:00:00.000Z","name":"Refactor auth module"}` + "\n" +
		`{"type":"message","timestamp":"2026-10-23T17:01:00.000Z","message":{"role":"user","content":[{"type":"text","text":"first question"}]}}` + "\n"
	path := writeStoreRecordBody(t, store.Dir, "--proj-a", "named.jsonl", body, time.Time{})

	records, err := store.Sessions("/tmp/proj-a")
	if err != nil {
		t.Fatalf("Sessions: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("len(records) = %d, want the one record", len(records))
	}
	if records[0].Name != "Refactor auth module" {
		t.Fatalf("Name = %q, want the name the agent recorded for this session", records[0].Name)
	}
	if byPath, err := store.SessionByPath(path); err != nil || byPath == nil || byPath.Name != "Refactor auth module" {
		t.Fatalf("SessionByPath = %+v, %v, want the same name found by path", byPath, err)
	}
}

// TestTheLatestSessionNameEntryWins pins pi's own rule about its name entries: a rename
// appends another session_info entry, so the name in force is the last one written, and a
// later entry without a name is a *cleared* name — not an absence to be papered over with
// an older one.
func TestTheLatestSessionNameEntryWins(t *testing.T) {
	store := SessionStore{Dir: t.TempDir()}
	renamed := writeStoreRecordBody(t, store.Dir, "--proj-a", "renamed.jsonl",
		`{"type":"session","id":"r","cwd":"/tmp/proj-a"}`+"\n"+
			`{"type":"session_info","id":"n1","timestamp":"2026-10-23T10:00:00.000Z","name":"First name"}`+"\n"+
			`{"type":"session_info","id":"n2","timestamp":"2026-10-23T11:00:00.000Z","name":"Second name"}`+"\n",
		time.Time{})
	cleared := writeStoreRecordBody(t, store.Dir, "--proj-a", "cleared.jsonl",
		`{"type":"session","id":"c","cwd":"/tmp/proj-a"}`+"\n"+
			`{"type":"session_info","id":"n1","timestamp":"2026-10-23T10:00:00.000Z","name":"Was named"}`+"\n"+
			`{"type":"session_info","id":"n2","timestamp":"2026-10-23T11:00:00.000Z"}`+"\n",
		time.Time{})

	records, err := store.Sessions("/tmp/proj-a")
	if err != nil {
		t.Fatalf("Sessions: %v", err)
	}
	got := map[string]SessionRecord{}
	for _, r := range records {
		got[filepath.Base(r.Path)] = r
	}
	if r := got["renamed.jsonl"]; r.Name != "Second name" {
		t.Fatalf("renamed record Name = %q, want the last name entry the agent wrote (%s)", r.Name, renamed)
	}
	if r := got[filepath.Base(cleared)]; r.Name != "" {
		t.Fatalf("cleared record %s Name = %q, want no name: the agent recorded a clearing, not a gap", cleared, r.Name)
	}
}
