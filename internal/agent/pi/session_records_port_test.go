package pi

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/brom/pibot/internal/agent"
)

// Row 14.5 of layered-module-architecture moved the agent record reads out of the centre. These tests
// are the other half of that move: they say what the concrete agent side answers, in the shared words,
// for each of the five asks of agent.SessionRecords. Each one reads a real store directory written the
// way the agent writes one, so nothing here depends on how a centre lays an answer out.

// TestTheStoreAnswersTheRecordPort is the test-side statement of the compile-time assertion written in
// sessions.go: the concrete store is a value the centre can be handed as agent.SessionRecords, and an
// empty store answers rather than failing.
func TestTheStoreAnswersTheRecordPort(t *testing.T) {
	var records agent.SessionRecords = SessionStore{Dir: t.TempDir()}
	if got, err := records.ProjectsWithRecords(context.Background()); err != nil || len(got) != 0 {
		t.Fatalf("ProjectsWithRecords on an empty store = %+v, err %v; want no directories and no error", got, err)
	}
}

// TestProjectsWithRecordsOrdersTheDirectories: a project is known because a record says where it
// worked, and the answer carries a directory and nothing else. A reader-facing label and a session
// count are answers of other layers.
func TestProjectsWithRecordsOrdersTheDirectories(t *testing.T) {
	store := SessionStore{Dir: t.TempDir()}
	writeStoreRecord(t, store.Dir, "--z", "z.jsonl", "/tmp/zeta", time.Time{})
	writeStoreRecord(t, store.Dir, "--a", "a.jsonl", "/tmp/alpha", time.Time{})

	got, err := store.ProjectsWithRecords(context.Background())
	if err != nil {
		t.Fatalf("ProjectsWithRecords: %v", err)
	}
	if len(got) != 2 || got[0].Dir != "/tmp/alpha" || got[1].Dir != "/tmp/zeta" {
		t.Fatalf("ProjectsWithRecords = %+v, want the two directories in one stated order", got)
	}
}

// TestRecordsInDescribesEachRecordInThePortsWords is the half that made the centre move legal: the
// record type this package keeps stays here, and what leaves is agent.SessionMeta.
func TestRecordsInDescribesEachRecordInThePortsWords(t *testing.T) {
	store := SessionStore{Dir: t.TempDir()}
	body := `{"type":"session_info","cwd":"/tmp/proj","name":"restart screen work"}` + "\n" +
		`{"type":"message","timestamp":"2026-10-23T16:35:59.440Z","message":{"role":"user","content":[{"type":"text","text":"first question"}]}}` + "\n" +
		`{"type":"message","timestamp":"2026-10-23T16:36:10.100Z","message":{"role":"assistant","content":[{"type":"text","text":"first answer"}]}}` + "\n"
	older := writeStoreRecordBody(t, store.Dir, "--proj", "one.jsonl", body, time.Now().Add(-time.Hour))
	newer := writeStoreRecord(t, store.Dir, "--proj", "two.jsonl", "/tmp/proj", time.Now())

	got, err := store.RecordsIn(context.Background(), "/tmp/proj")
	if err != nil {
		t.Fatalf("RecordsIn: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("RecordsIn returned %d records, want the two this project holds: %+v", len(got), got)
	}
	if got[0].Ref != agent.SessionRef(newer) || got[1].Ref != agent.SessionRef(older) {
		t.Fatalf("RecordsIn order = %v, %v, want most recent first: %v, %v", got[0].Ref, got[1].Ref, newer, older)
	}
	meta := got[1]
	if meta.Name != "restart screen work" {
		t.Errorf("Name = %q, want the name the agent recorded", meta.Name)
	}
	if meta.Dir != "/tmp/proj" {
		t.Errorf("Dir = %q, want the directory the record says it worked in", meta.Dir)
	}
	if meta.FirstPrompt != "first question" {
		t.Errorf("FirstPrompt = %q, want the first thing a user said in it", meta.FirstPrompt)
	}
	if meta.LastActiveAt.IsZero() {
		t.Errorf("LastActiveAt is zero, want the time the record says it last moved")
	}
	for _, m := range got {
		if m.Current {
			t.Errorf("record %v reports Current=true, and this side holds no conversations to know that from", m.Ref)
		}
	}
}

// TestARecordThisStoreDoesNotHoldIsRefusedRatherThanAnsweredEmpty: an empty SessionMeta would read as
// a session that exists and has nothing to say, so the refusal carries a second answer.
func TestARecordThisStoreDoesNotHoldIsRefusedRatherThanAnsweredEmpty(t *testing.T) {
	store := SessionStore{Dir: t.TempDir()}
	path := storeRecordPath(t, store, "--proj", "one.jsonl")
	writeStoreRecord(t, store.Dir, "--proj", "one.jsonl", "/tmp/proj", time.Time{})

	meta, held, err := store.RecordByRef(context.Background(), agent.SessionRef(filepath.Join(store.Dir, "nope", "missing.jsonl")))
	if err != nil {
		t.Fatalf("RecordByRef: %v", err)
	}
	if held {
		t.Fatalf("held = true for a record this store does not hold: %+v", meta)
	}
	if meta != (agent.SessionMeta{}) {
		t.Fatalf("meta = %+v, want no description beside a refusal", meta)
	}

	meta, held, err = store.RecordByRef(context.Background(), agent.SessionRef(path))
	if err != nil || !held {
		t.Fatalf("RecordByRef on the record this store holds: held=%v err=%v", held, err)
	}
	if meta.Ref != agent.SessionRef(path) {
		t.Fatalf("Ref = %v, want the identity the store gives this record", meta.Ref)
	}
}

// TestRecordExchangesCarriesEachPairAsTwoValues keeps the layout decision out of this package.
func TestRecordExchangesCarriesEachPairAsTwoValues(t *testing.T) {
	store := SessionStore{Dir: t.TempDir()}
	path := storeRecordPath(t, store, "--proj", "one.jsonl")
	writeStoreRecord(t, store.Dir, "--proj", "one.jsonl", "/tmp/proj", time.Time{})

	got, err := store.RecordExchanges(context.Background(), agent.SessionRef(path), 5)
	if err != nil {
		t.Fatalf("RecordExchanges: %v", err)
	}
	if len(got) != 1 || got[0].Question != "first question" || got[0].Answer != "first answer" {
		t.Fatalf("RecordExchanges = %+v, want the one pair the record holds as two values", got)
	}
}

// TestClearUnheldRemovesOnlyWhatTheCentreDoesNotHoldAndCountsIt: which records a conversation still
// uses is the centre's knowledge, and this side knows how to remove one and what it means for a record
// to belong to a project. A record of another project is never touched.
func TestClearUnheldRemovesOnlyWhatTheCentreDoesNotHoldAndCountsIt(t *testing.T) {
	store := SessionStore{Dir: t.TempDir()}
	kept := storeRecordPath(t, store, "--proj", "kept.jsonl")
	settled := storeRecordPath(t, store, "--proj", "settled.jsonl")
	writeStoreRecord(t, store.Dir, "--proj", "kept.jsonl", "/tmp/proj", time.Time{})
	writeStoreRecord(t, store.Dir, "--proj", "settled.jsonl", "/tmp/proj", time.Time{})
	otherProject := writeStoreRecord(t, store.Dir, "--elsewhere", "other.jsonl", "/tmp/other", time.Time{})

	count, err := store.ClearUnheld(context.Background(), "/tmp/proj", []agent.SessionRef{agent.SessionRef(kept)})
	if err != nil {
		t.Fatalf("ClearUnheld: %v", err)
	}
	if count != 1 {
		t.Fatalf("ClearUnheld removed %d records, want the one of this project that no conversation holds", count)
	}
	if _, err := os.Stat(kept); err != nil {
		t.Errorf("the record the centre holds was removed: %v", err)
	}
	if _, err := os.Stat(settled); !os.IsNotExist(err) {
		t.Errorf("the settled record is still reachable (err=%v), want it removed", err)
	}
	if _, err := os.Stat(otherProject); err != nil {
		t.Errorf("a record of another project was removed: %v", err)
	}
}

// storeRecordPath names the path one record of this store lives at, so a test never rebuilds a path by
// hand and cannot mistake the identity the store gives a record.
func storeRecordPath(t *testing.T, store SessionStore, group, name string) string {
	t.Helper()
	return filepath.Join(store.Dir, group, name)
}
