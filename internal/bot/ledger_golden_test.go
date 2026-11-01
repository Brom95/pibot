package bot

// Task 1.2 of layered-module-architecture: the golden run-ledger document.
//
// The ledger is the bridge's own record, written next to the state file. It is the
// document reconcile.go reads after a restart to decide which run to resume, so a
// storage move that changes its bytes silently changes crash behaviour. These tests
// pin the document as it is written today, including the field names, the order of
// the sections, the way a run with a still-unknown session is written, and the file
// rules (temporary file plus rename, mode 0600, trailing newline).
//
// PIBOT_GOLDEN_UPDATE=1 prints what today's code writes with the time values
// replaced by <TIME>, which is the form compared below.

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// goldenLedgerDocument pins the document shape. Times are <TIME> because the ledger
// records when a run opened and when it was given up; the *format* of those values is
// pinned separately in TestLedgerTimestampFormat.
const goldenLedgerDocument = `{
  "open": {
    "123456789": {
      "session_ref": "/media/brom/storage/Projects/personal/pibot/2026-11-01T09-41-00-abcdef.jsonl",
      "chat_id": 123456789,
      "started_at": "<TIME>"
    },
    "999999": {
      "chat_id": 999999,
      "started_at": "<TIME>"
    }
  },
  "last": {
    "123456789": "14184"
  },
  "resumed": {
    "424242": {
      "attempts": 1,
      "next": "<TIME>"
    },
    "777777": {
      "attempts": 3,
      "next": "<TIME>"
    }
  },
  "notes": {
    "777777": {
      "reason": "the daemon restarted during the run",
      "at": "<TIME>"
    }
  }
}`

// timeValuePattern is the shape every timestamp in the ledger has today: RFC 3339 with
// nanoseconds and a numeric zone offset, as Go's time.Time marshals it.
var timeValuePattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d+[+-]\d{2}:\d{2}$`)

var timeFieldPattern = regexp.MustCompile(`"(started_at|at|next)": "([^"]*)"`)

// normalizeLedgerTimes replaces every timestamp value with <TIME> and returns the
// values that were replaced, so a test can still check the format.
func normalizeLedgerTimes(t *testing.T, data string) (string, []string) {
	t.Helper()
	var values []string
	out := timeFieldPattern.ReplaceAllStringFunc(data, func(match string) string {
		parts := timeFieldPattern.FindStringSubmatch(match)
		values = append(values, parts[2])
		return `"` + parts[1] + `": "<TIME>"`
	})
	return out, values
}

// writeLedgerDocument drives the real ledger writers through the same calls the
// bridge makes: a run that opened and delivered a message, a run whose session is not
// known yet, a run that was resumed once, and a run the bridge gave up on.
func writeLedgerDocument(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "pibot-runs.json")
	l := newRunLedger(path)
	l.openRun(123456789, "/media/brom/storage/Projects/personal/pibot/2026-11-01T09-41-00-abcdef.jsonl")
	l.sentMessage(123456789, "14184")
	l.openRun(999999, "")
	l.markResumed(424242)
	l.abandon(777777, "the daemon restarted during the run")
	return path
}

func TestLedgerDocumentGolden(t *testing.T) {
	path := writeLedgerDocument(t)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read ledger: %v", err)
	}
	got, times := normalizeLedgerTimes(t, string(data))
	// The document itself ends with a newline; TestLedgerFileRules pins that byte, so
	// the shape comparison below works on the document.
	got = strings.TrimSuffix(got, "\n")
	if os.Getenv("PIBOT_GOLDEN_UPDATE") == "1" {
		t.Logf("PIBOT_GOLDEN_UPDATE=1, today's code writes:\n%s", got)
		t.Skip("golden printed, not compared")
	}
	if got != goldenLedgerDocument {
		t.Fatalf("ledger document changed shape.\n--- want ---\n%s\n--- got ---\n%s", goldenLedgerDocument, got)
	}
	if len(times) != 5 {
		t.Fatalf("the document has %d time values, want 5", len(times))
	}
}

func TestLedgerTimestampFormat(t *testing.T) {
	path := writeLedgerDocument(t)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read ledger: %v", err)
	}
	matches := timeFieldPattern.FindAllStringSubmatch(string(data), -1)
	if len(matches) != 5 {
		t.Fatalf("ledger carries %d time values, want 5", len(matches))
	}
	for _, m := range matches {
		if !timeValuePattern.MatchString(m[2]) {
			t.Errorf("%s = %q is not RFC 3339 with nanoseconds and a zone offset", m[1], m[2])
		}
	}
}

func TestLedgerFileRules(t *testing.T) {
	path := writeLedgerDocument(t)
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("ledger mode = %o, want 600", perm)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !strings.HasSuffix(string(data), "\n") {
		t.Errorf("the ledger document ends with a newline today; a writer that drops it writes a different file")
	}
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Errorf("the ledger is written to %s.tmp and renamed today; the temporary file was left behind", path)
	}
}

// TestLedgerUnknownSessionOmitsTheKey pins that an open run whose session reference is
// not known yet is written without the session_ref key at all, not with an empty one:
// the tag on the field is omitempty. A resume path that assumed the key is always
// present would break on a crash that happened before the session existed.
func TestLedgerUnknownSessionOmitsTheKey(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pibot-runs.json")
	l := newRunLedger(path)
	l.openRun(999999, "")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if strings.Contains(string(data), "session_ref") {
		t.Errorf("a run with no session reference must be written without the session_ref key, got:\n%s", data)
	}
	if !strings.Contains(string(data), `"chat_id": 999999`) {
		t.Errorf("the chat id must still be written, got:\n%s", data)
	}
}

// TestLedgerReaderTakesWhatTheWriterWrote is the restart loop: reconcile reads the
// document a process that is already gone wrote.
func TestLedgerReaderTakesWhatTheWriterWrote(t *testing.T) {
	path := writeLedgerDocument(t)
	l := newRunLedger(path)
	l.load()

	opens := l.openRuns()
	if len(opens) != 2 {
		t.Fatalf("openRuns returned %d entries, want 2: %v", len(opens), opens)
	}
	if opens[0].Run.ChatID != 123456789 || opens[0].SessionRef == "" {
		t.Errorf("first open run = %+v, want the chat that had a session reference", opens[0])
	}
	if opens[1].Run.ChatID != 999999 || opens[1].SessionRef != "" {
		t.Errorf("second open run = %+v, want the chat whose session is still unknown", opens[1])
	}
	for _, entry := range opens {
		if entry.Run.StartedAt.IsZero() {
			t.Errorf("chat %d lost its started_at through the round trip", entry.Run.ChatID)
		}
		if entry.Run.StartedAt.After(time.Now()) {
			t.Errorf("chat %d started in the future: %v", entry.Run.ChatID, entry.Run.StartedAt)
		}
	}
	if got := l.lastMessage(123456789); got != "14184" {
		t.Errorf("lastMessage = %q, want the message identity that was recorded", got)
	}
	if got := l.lastMessage(999999); got != "" {
		t.Errorf("lastMessage for a chat that never delivered anything = %q, want empty", got)
	}
	if got := l.resumeAttempts(424242); got != 1 {
		t.Errorf("resumeAttempts = %d, want 1", got)
	}
	if got := l.resumeAttempts(777777); got != resumeBurst {
		t.Errorf("resumeAttempts after an abandon = %d, want the burst spent (%d)", got, resumeBurst)
	}
	if got := l.stopReason(777777); got != "the daemon restarted during the run" {
		t.Errorf("stopReason = %q", got)
	}
	if l.burstSpent(424242) {
		t.Errorf("a chat resumed once has not spent its burst")
	}
	if !l.burstSpent(777777) {
		t.Errorf("an abandoned chat must have spent its burst, or the supervisor would start it again")
	}
}
