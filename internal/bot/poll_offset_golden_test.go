package bot

// Task 1.2 of layered-module-architecture: the golden poll-offset document.
//
// The offset is the smallest piece of durable state the bot has, and it is the one
// that decides whether a restart re-consumes updates the user already saw. Today the
// writer and the reader do not agree on the spelling of the field name -- the writer
// emits "Offset", the reader asks for "offset" -- and the file works only because Go
// matches keys case-insensitively. That is pinned here, on purpose: the move must not
// "fix" one side and leave the live file unreadable.
//
// PIBOT_GOLDEN_UPDATE=1 prints what today's code writes.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/config"
)

// goldenPollDocument is the whole file the bot writes for the poll offset.
const goldenPollDocument = `{"Offset":1234567890123456789}`

func pollOffsetFixture(t *testing.T) (*Bot, string) {
	t.Helper()
	dir := t.TempDir()
	b := &Bot{cfg: &config.Config{StateFile: filepath.Join(dir, "pibot-state.json")}}
	return b, filepath.Join(dir, "pibot-poll.json")
}

func TestPollOffsetDocumentGolden(t *testing.T) {
	b, path := pollOffsetFixture(t)
	const offset int64 = 1234567890123456789

	if got := b.pollOffsetFile(); got != path {
		t.Fatalf("offset file path = %q, want it beside the state file as %q", got, path)
	}
	b.savePollOffset(offset)

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read offset file: %v", err)
	}
	if os.Getenv("PIBOT_GOLDEN_UPDATE") == "1" {
		t.Logf("PIBOT_GOLDEN_UPDATE=1, today's code writes: %s", data)
		t.Skip("golden printed, not compared")
	}
	if string(data) != goldenPollDocument {
		t.Fatalf("poll document changed shape.\nwant %s\ngot  %s", goldenPollDocument, data)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("offset file mode = %o, want 600", perm)
	}
	if strings.HasSuffix(string(data), "\n") {
		t.Errorf("the poll document has no trailing newline today")
	}
}

// TestPollOffsetSpellingMismatch pins the mismatch that exists today: the written key
// is "Offset" while the reader's tag says "offset". Both spellings are read, so a
// file written by either side of the move is readable by both.
func TestPollOffsetSpellingMismatch(t *testing.T) {
	b, path := pollOffsetFixture(t)

	b.savePollOffset(4242)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !strings.Contains(string(data), `"Offset"`) {
		t.Errorf("today the writer spells the key %q; it wrote %s instead", "Offset", data)
	}
	if got := b.loadPollOffset(); got != 4242 {
		t.Errorf("loadPollOffset after the bot's own write = %d, want 4242", got)
	}

	if err := os.WriteFile(path, []byte(`{"offset":999999}`), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	if got := b.loadPollOffset(); got != 999999 {
		t.Errorf("the reader must also take the lowercase spelling it asks for, got %d", got)
	}
}

// TestPollOffsetRefusesToRewindTheUpdate pins the rules that keep a restart from
// re-consuming updates: nothing is written for a non-positive offset, and a file that
// cannot be trusted reads as zero.
func TestPollOffsetRefusesToRewindTheUpdate(t *testing.T) {
	b, path := pollOffsetFixture(t)

	if got := b.loadPollOffset(); got != 0 {
		t.Errorf("a missing offset file reads as %d, want 0 (poll from the beginning)", got)
	}
	b.savePollOffset(0)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("saving offset 0 created %s; the bot must not write a rewind", path)
	}
	b.savePollOffset(-7)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("saving a negative offset created %s", path)
	}

	b.savePollOffset(5555)
	for _, broken := range []string{"", "{", `{"Offset":0}`, `{"Offset":-3}`, `not json`} {
		if err := os.WriteFile(path, []byte(broken), 0o600); err != nil {
			t.Fatalf("write: %v", err)
		}
		if got := b.loadPollOffset(); got != 0 {
			t.Errorf("a poll file containing %q reads as %d, want 0", broken, got)
		}
	}
}
