package pi

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestASecondListingOfAnUnchangedStoreParsesNothing states the cache this change adds (row 1.1 of
// a-press-stops-reading-the-whole-session-store): a listing answers from the store's own parse of each
// record file, and a second listing of a store whose files have not changed parses nothing - the menu's
// redraw must not pay for the whole store again. The store is raised through NewSessionStore, the way the
// wiring at internal/app/app.go raises it, so the cache every copy of the store shares is the one this
// test reads.
func TestASecondListingOfAnUnchangedStoreParsesNothing(t *testing.T) {
	store := NewSessionStore(t.TempDir())
	writeStoreRecord(t, store.Dir, "--tmp-proj", "s.jsonl", "/tmp/proj", time.Time{})
	ctx := context.Background()

	first, err := store.RecordsIn(ctx, "/tmp/proj")
	if err != nil {
		t.Fatalf("first RecordsIn: %v", err)
	}
	if len(first) != 1 {
		t.Fatalf("the first listing holds %d records, want 1", len(first))
	}
	if got := store.cache.parses(); got != 1 {
		t.Fatalf("the first listing parsed %d files, want the one record parsed once", got)
	}

	second, err := store.RecordsIn(ctx, "/tmp/proj")
	if err != nil {
		t.Fatalf("second RecordsIn: %v", err)
	}
	if got := store.cache.parses(); got != 1 {
		t.Fatalf("the second listing parsed again (%d parses in total): an unchanged store was re-read whole", got)
	}
	if len(second) != len(first) || second[0].Ref != first[0].Ref || second[0].Name != first[0].Name {
		t.Fatalf("the second listing answered %v, want the records the first answered: %v", second, first)
	}
}

// TestAChangedOrRemovedRecordIsListedWithItsNewState states the cache's honesty (row 1.2 of
// a-press-stops-reading-the-whole-session-store): the cache answers a listing only while the record
// file stands as it was parsed. A record the agent appended to since the last listing is re-parsed and
// listed with its new name and last message time; a record removed from the store leaves the listing.
// A cache that never invalidates would fail this: the menu would go on naming a session the record file
// no longer holds.
func TestAChangedOrRemovedRecordIsListedWithItsNewState(t *testing.T) {
	store := NewSessionStore(t.TempDir())
	body := `{"type":"session","id":"s.jsonl","cwd":"/tmp/proj"}` + "\n" +
		`{"type":"message","timestamp":"2026-10-23T16:35:59.440Z","message":{"role":"user","content":[{"type":"text","text":"first question"}]}}` + "\n" +
		`{"type":"session_info","name":"first name"}` + "\n"
	path := writeStoreRecordBody(t, store.Dir, "--tmp-proj", "s.jsonl", body, time.Time{})
	ctx := context.Background()

	first, err := store.RecordsIn(ctx, "/tmp/proj")
	if err != nil {
		t.Fatalf("first RecordsIn: %v", err)
	}
	if len(first) != 1 || first[0].Name != "first name" {
		t.Fatalf("the first listing answered %v, want the record named %q", first, "first name")
	}

	// The agent appends a later message and a newer naming to the same record.
	appended := body +
		`{"type":"message","timestamp":"2026-10-24T09:00:00.000Z","message":{"role":"user","content":[{"type":"text","text":"later question"}]}}` + "\n" +
		`{"type":"session_info","name":"new name"}` + "\n"
	if err := os.WriteFile(path, []byte(appended), 0o644); err != nil {
		t.Fatalf("append to the record: %v", err)
	}
	later := time.Date(2026, 10, 24, 9, 0, 1, 0, time.UTC)
	if err := os.Chtimes(path, later, later); err != nil {
		t.Fatalf("chtimes the record: %v", err)
	}

	second, err := store.RecordsIn(ctx, "/tmp/proj")
	if err != nil {
		t.Fatalf("second RecordsIn: %v", err)
	}
	if len(second) != 1 || second[0].Name != "new name" {
		t.Fatalf("the listing after the append answered %v, want the record's new name %q", second, "new name")
	}
	if !second[0].LastActiveAt.Equal(later.Add(-time.Second)) {
		t.Fatalf("the record's last active time is %v, want the timestamp of the message it gained", second[0].LastActiveAt)
	}

	// The record is removed from the store; it leaves the listing.
	if err := os.Remove(path); err != nil {
		t.Fatalf("remove the record: %v", err)
	}
	third, err := store.RecordsIn(ctx, "/tmp/proj")
	if err != nil {
		t.Fatalf("third RecordsIn: %v", err)
	}
	if len(third) != 0 {
		t.Fatalf("the listing after the removal answered %v, want the record gone", third)
	}
}
