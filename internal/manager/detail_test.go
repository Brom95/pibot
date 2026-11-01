package manager

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

// TestDefaultDetailLevelsShowNothing pins the starting point a reader gets before
// they ask for anything: a run's reasoning and tool calls stay out of the chat.
func TestDefaultDetailLevelsShowNothing(t *testing.T) {
	d := DefaultDetailLevels()
	if d.Thinking != DetailOff || d.ToolAction != DetailOff {
		t.Fatalf("the default levels are %+v, want both off", *d)
	}
}

// TestDetailLevelFromStringReportsAnUnknownNameInsteadOfChoosingOne is the honest
// half of parsing. A settings file or a callback that says "verbose" is a mistake
// someone made, and the answer has to be that the name is unknown — not a level
// handed back as though it were what was asked for.
func TestDetailLevelFromStringReportsAnUnknownNameInsteadOfChoosingOne(t *testing.T) {
	for _, name := range []string{"off", "summary", "full"} {
		got, ok := DetailLevelFromString(name)
		if !ok || string(got) != name {
			t.Fatalf("%q parsed as %q ok=%v", name, got, ok)
		}
	}
	for _, name := range []string{"verbose", "", "Off", "thinking"} {
		got, ok := DetailLevelFromString(name)
		if ok {
			t.Fatalf("%q was accepted as the level %q", name, got)
		}
		if got != DetailOff {
			t.Fatalf("%q returned %q with ok=false; an unknown name should return the off default alongside the refusal", name, got)
		}
	}
}

// TestNormaliseRepairsWhatACallerLoaded checks the repair step a loaded store goes
// through: an empty or invalid level becomes the off default, and a valid level is
// left exactly as loaded.
func TestNormaliseRepairsWhatACallerLoaded(t *testing.T) {
	d := DetailLevels{Thinking: "nonsense", ToolAction: DetailFull}
	d.Normalise()
	if d.Thinking != DetailOff {
		t.Fatalf("an invalid thinking level survived normalisation as %q", d.Thinking)
	}
	if d.ToolAction != DetailFull {
		t.Fatalf("normalisation changed a valid level: %q", d.ToolAction)
	}
	var empty DetailLevels
	empty.Normalise()
	if empty.Thinking != DetailOff || empty.ToolAction != DetailOff {
		t.Fatalf("an empty pair normalised to %+v", empty)
	}
}

// TestDetailStoreRoundTripsThroughItsFile is the reason the store exists: a reader
// who chose a level keeps it across a restart. The file is written by the centre,
// so the shape it writes is pinned here rather than inferred from a debug session.
func TestDetailStoreRoundTripsThroughItsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pibot-detail-levels.json")
	ds, err := LoadDetailStore(path)
	if err != nil {
		t.Fatalf("open an empty store: %v", err)
	}
	ds.SetLevel(StreamThinking, DetailSummary)
	ds.SetLevel(StreamToolAction, DetailFull)

	reopened, err := LoadDetailStore(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	got := reopened.Levels()
	if got.Thinking != DetailSummary || got.ToolAction != DetailFull {
		t.Fatalf("the levels the reader chose came back as %+v", got)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read the store file: %v", err)
	}
	want := "{\n  \"thinking\": \"summary\",\n  \"toolAction\": \"full\"\n}"
	if string(raw) != want {
		t.Fatalf("the store file is written as %s, want %s", raw, want)
	}
}

// TestDetailStoreIgnoresANameItDoesNotKnow keeps a menu bug from becoming a setting:
// an unknown stream, and an invalid level on a known stream, both change nothing.
func TestDetailStoreIgnoresANameItDoesNotKnow(t *testing.T) {
	ds, err := LoadDetailStore("")
	if err != nil {
		t.Fatalf("open an in-memory store: %v", err)
	}
	ds.SetLevel(StreamThinking, DetailFull)
	ds.SetLevel("reasoning", DetailSummary)
	ds.SetLevel(StreamToolAction, "shout")
	got := ds.Levels()
	if got.Thinking != DetailFull {
		t.Fatalf("an unknown stream changed the thinking level: %+v", got)
	}
	if got.ToolAction != DetailOff {
		t.Fatalf("the level name %q changed toolAction to %q", "shout", got.ToolAction)
	}
}

// TestDetailStoreReadsTheOldPerChatShape is the migration kept honest: the file was
// once a map of per-chat levels, and a reader's chosen level must survive that
// change of shape rather than be reset to the default.
func TestDetailStoreReadsTheOldPerChatShape(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pibot-detail-levels.json")
	old := `{"123456789":{"thinking":"full","toolAction":"summary"}}`
	if err := os.WriteFile(path, []byte(old), 0600); err != nil {
		t.Fatalf("write the old-shape file: %v", err)
	}
	ds, err := LoadDetailStore(path)
	if err != nil {
		t.Fatalf("load the old shape: %v", err)
	}
	got := ds.Levels()
	if got.Thinking != DetailFull || got.ToolAction != DetailSummary {
		t.Fatalf("the old per-chat shape came back as %+v", got)
	}
	ds.SetLevel(StreamThinking, DetailOff)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read the rewritten file: %v", err)
	}
	if len(raw) > 0 && raw[0] == '[' || len(raw) > 0 && raw[0] == '"' {
		t.Fatalf("the store was rewritten in a map shape instead of the single-object shape: %s", raw)
	}
}

// TestDetailStoreRejectsBytesItCannotRead is the failure a reader should hear about:
// a store file that is neither shape is reported, not quietly replaced by defaults.
func TestDetailStoreRejectsBytesItCannotRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pibot-detail-levels.json")
	if err := os.WriteFile(path, []byte("not json at all"), 0600); err != nil {
		t.Fatalf("write the unreadable file: %v", err)
	}
	ds, err := LoadDetailStore(path)
	if err == nil {
		t.Fatalf("an unreadable store loaded as %+v with no error", ds.Levels())
	}
	if ds != nil {
		t.Fatalf("a failed load also returned a store: %+v", ds.Levels())
	}
}

// TestDetailStoreHandlesConcurrentSets is why the mutex is there, and it is the
// test -race is actually for: two menu presses landing at once must not lose one of
// them or write a torn file.
func TestDetailStoreHandlesConcurrentSets(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pibot-detail-levels.json")
	ds, err := LoadDetailStore(path)
	if err != nil {
		t.Fatalf("open the store: %v", err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if i%2 == 0 {
				ds.SetLevel(StreamThinking, DetailFull)
			} else {
				ds.SetLevel(StreamToolAction, DetailSummary)
			}
			_ = ds.Levels()
		}(i)
	}
	wg.Wait()
	got := ds.Levels()
	if got.Thinking != DetailFull || got.ToolAction != DetailSummary {
		t.Fatalf("after 20 concurrent sets the levels are %+v", got)
	}
	reopened, err := LoadDetailStore(path)
	if err != nil {
		t.Fatalf("reopen after the concurrent sets: %v", err)
	}
	if again := reopened.Levels(); again != got {
		t.Fatalf("the file says %+v while the store says %+v", again, got)
	}
}

// TestLoadDetailStoreOnAMissingFileGivesTheDefault separates "nobody changed the
// levels" from "the settings are broken", which is the difference between a first
// run and a damaged file.
func TestLoadDetailStoreOnAMissingFileGivesTheDefault(t *testing.T) {
	path := filepath.Join(t.TempDir(), "not-there-yet.json")
	ds, err := LoadDetailStore(path)
	if err != nil {
		t.Fatalf("a missing store file is not an error: %v", err)
	}
	got := ds.Levels()
	if got.Thinking != DetailOff || got.ToolAction != DetailOff {
		t.Fatalf("a missing store produced %+v instead of the defaults", got)
	}
}
