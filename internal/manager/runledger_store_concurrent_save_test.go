package manager

import (
	"bytes"
	"log"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// openspec/changes/the-given-up-ask-still-owns-the-session.
//
// Measured 2026-11-08 22:09:45 in pid 1665839, twice within one second: 'run-ledger: cannot replace
// /home/brom/.pi/agent/state/runs.json.tmp: no such file or directory'. Every saver of this document
// writes the same temp name, so a rename that lands second has no file left to move, and the record that
// saver meant to write is not written.
func TestTwoSaversOfTheRunRecordDoNotStealEachOthersTempFile(t *testing.T) {
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(prev)

	st := NewRunLedgerStore(filepath.Join(t.TempDir(), "runs.json"))
	second := make(chan struct{})
	visits := 0
	st.saveWindow = func(tmp string) {
		visits++
		if visits > 1 {
			// The second saver has its own window; letting it spawn a third would turn this test into
			// a chain of goroutines instead of a collision of two.
			return
		}
		go func() {
			st.Save()
			close(second)
		}()
		// Milliseconds, to let the second saver reach the same file - never to outlast a bound.
		time.Sleep(5 * time.Millisecond)
	}
	st.Save()
	<-second

	if strings.Contains(buf.String(), "cannot replace") {
		t.Fatalf("a second saver stole the first one's temp file:\n%s", buf.String())
	}
}

// TestEachSaveOfTheRunRecordWritesItsOwnTempFile is the second half of the same rule: the temp name belongs
// to the write, not to the document, so two savers cannot even reach for the same file and leave one of
// their records unwritten.
func TestEachSaveOfTheRunRecordWritesItsOwnTempFile(t *testing.T) {
	seen := []string{}
	st := NewRunLedgerStore(filepath.Join(t.TempDir(), "runs.json"))
	st.saveWindow = func(tmp string) {
		seen = append(seen, tmp)
	}
	st.Save()
	st.Save()
	if len(seen) != 2 {
		t.Fatalf("the window saw %d saves, wanted 2", len(seen))
	}
	if seen[0] == seen[1] {
		t.Fatalf("both savers reached for the same temp file: %s", seen[0])
	}
}
