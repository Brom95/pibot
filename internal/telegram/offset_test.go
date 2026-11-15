package telegram

import (
	"os"
	"path/filepath"
	"testing"
)

// TestPollOffsetSurvivesARestart is the evidence the plan asks for: an offset written by
// one process is read back by a different store instance pointing at the same file, which
// is what a restart of the daemon is. The offset is Telegram's update id, so the store that
// carries it belongs to the transport.
func TestPollOffsetSurvivesARestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pibot-poll.json")
	first := NewPollOffsetStore(path)
	first.Save(987654321)

	second := NewPollOffsetStore(path)
	if got := second.Load(); got != 987654321 {
		t.Fatalf("restart Load = %d, want 987654321", got)
	}
}

// TestPollOffsetFileKeepsTheShapeTheDaemonAlreadyWrote guards the live state file. What
// the running daemon actually has is /home/brom/.pi/agent/pibot-poll.json, read today as
// {"Offset":988561728}: the writer spells the key with a capital and the reader asks for a
// lowercase one, and the file works only because Go matches JSON keys case-insensitively.
// The store in the transport inherits that hazard instead of "fixing" one side, which is
// what poll_offset_golden_test.go in the interface side's package pinned on purpose.
func TestPollOffsetFileKeepsTheShapeTheDaemonAlreadyWrote(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pibot-poll.json")
	if err := os.WriteFile(path, []byte("{\"Offset\":4242}"), 0600); err != nil {
		t.Fatalf("seed write: %v", err)
	}
	if got := NewPollOffsetStore(path).Load(); got != 4242 {
		t.Fatalf("Load on the live shape = %d, want 4242", got)
	}
	if err := os.WriteFile(path, []byte("{\"offset\":4244}"), 0600); err != nil {
		t.Fatalf("lowercase seed: %v", err)
	}
	if got := NewPollOffsetStore(path).Load(); got != 4244 {
		t.Fatalf("Load on the lowercase spelling = %d, want 4244", got)
	}
	NewPollOffsetStore(path).Save(4243)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if string(data) != "{\"Offset\":4243}" {
		t.Errorf("file shape = %s, want it byte-for-byte as the live file has it: {\"Offset\":N}", data)
	}
}

// TestPollOffsetStartsAtZeroWithoutAFile and TestPollOffsetRefusesToEraseAPinnedOffset
// cover the two ways the store could lose the position it was holding: a missing or broken
// file, and a save of a value that is not an advance.
func TestPollOffsetStartsAtZeroWithoutAFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pibot-poll.json")
	if got := NewPollOffsetStore(path).Load(); got != 0 {
		t.Fatalf("Load with no file = %d, want 0", got)
	}
	_ = os.WriteFile(path, []byte("not json at all"), 0600)
	if got := NewPollOffsetStore(path).Load(); got != 0 {
		t.Fatalf("Load on a broken file = %d, want 0", got)
	}
}

func TestPollOffsetRefusesToEraseAPinnedOffset(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pibot-poll.json")
	store := NewPollOffsetStore(path)
	store.Save(777)
	store.Save(0)
	if got := store.Load(); got != 777 {
		t.Fatalf("Load after Save(0) = %d, want 777: a zero never replaces a real offset", got)
	}
}
