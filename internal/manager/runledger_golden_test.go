package manager

// The golden run record document.
//
// Task 1.2 of layered-module-architecture captured this document from the daemon that was
// running then -- real ids, real message ids, real timestamps -- and task 5.4 moved the writer of
// that document from internal/bot into this package. The point of keeping the capture is the byte
// comparison below: a restarted daemon reads a document a process that is already gone wrote, so
// a storage move that changed the bytes would silently change crash behaviour, and it would
// change it only on the next crash.
//
// The document pins the field names, the order of the sections, the way a run whose session is
// still unknown is written, and the file rules (temporary file plus rename, mode 0600, trailing
// newline).
//
// PIBOT_GOLDEN_UPDATE=1 prints what today's code writes with the time values replaced by <TIME>,
// which is the form compared below.

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// goldenRunRecordDocument is the document shape 8.3 pinned, as the centre's writer writes it.
const goldenRunRecordDocument = `{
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
  },
  "owed": {}
}`

// timeValuePattern is the shape every timestamp in the record has: RFC 3339 with nanoseconds and a
// numeric zone offset, as Go's time.Time marshals it.
var timeValuePattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d+[+-]\d{2}:\d{2}`)

var timeFieldPattern = regexp.MustCompile(`"(started_at|at|next)": "([^"]*)"`)

// normalizeRunRecordTimes replaces every timestamp value with <TIME> and returns the values that
// were replaced, so a test can still check the format.
func normalizeRunRecordTimes(t *testing.T, data string) (string, []string) {
	t.Helper()
	var values []string
	out := timeFieldPattern.ReplaceAllStringFunc(data, func(match string) string {
		parts := timeFieldPattern.FindStringSubmatch(match)
		values = append(values, parts[2])
		return `"` + parts[1] + `": "<TIME>"`
	})
	return out, values
}

// writeRunRecordDocument drives the real record writers through the calls an interface layer makes:
// a run that opened and delivered a message, a run whose session is not known yet, a run that was
// continued once, and a run the centre gave up on.
func writeRunRecordDocument(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "pibot-runs.json")
	s := NewRunLedgerStore(path)
	s.OpenRun(chatConv(123456789), "/media/brom/storage/Projects/personal/pibot/2026-11-01T09-41-00-abcdef.jsonl")
	s.RecordDelivery(chatConv(123456789), "14184")
	s.OpenRun(chatConv(999999), "")
	s.ChargeResume(chatConv(424242))
	s.Abandon(chatConv(777777), "the daemon restarted during the run", s.now())
	return path
}

func TestRunRecordDocumentGolden(t *testing.T) {
	path := writeRunRecordDocument(t)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read run record: %v", err)
	}
	got, times := normalizeRunRecordTimes(t, string(data))
	// The document itself ends with a newline; TestRunRecordFileRules pins that byte, so the shape
	// comparison below works on the document.
	got = strings.TrimSuffix(got, "\n")
	if os.Getenv("PIBOT_GOLDEN_UPDATE") == "1" {
		t.Logf("PIBOT_GOLDEN_UPDATE=1, today's code writes:\n%s", got)
		t.Skip("golden printed, not compared")
	}
	if got != goldenRunRecordDocument {
		t.Fatalf("run record document changed shape.\n--- want ---\n%s\n--- got ---\n%s", goldenRunRecordDocument, got)
	}
	if len(times) != 5 {
		t.Fatalf("the document has %d time values, want 5", len(times))
	}
}

func TestRunRecordTimestampFormat(t *testing.T) {
	path := writeRunRecordDocument(t)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read run record: %v", err)
	}
	matches := timeFieldPattern.FindAllStringSubmatch(string(data), -1)
	if len(matches) != 5 {
		t.Fatalf("the record carries %d time values, want 5", len(matches))
	}
	for _, m := range matches {
		if !timeValuePattern.MatchString(m[2]) {
			t.Errorf("%s = %q is not RFC 3339 with nanoseconds and a zone offset", m[1], m[2])
		}
	}
}

func TestRunRecordFileRules(t *testing.T) {
	path := writeRunRecordDocument(t)
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("run record mode = %o, want 600", perm)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !strings.HasSuffix(string(data), "\n") {
		t.Errorf("the record ends with a newline today; a writer that drops it writes a different file")
	}
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Errorf("the record is written to %s.tmp and renamed today; the temporary file was left behind", path)
	}
}

// TestRunRecordUnknownSessionOmitsTheKey pins that a run whose session reference is not known yet
// is written without the session_ref key at all, not with an empty one: the tag on the field is
// omitempty. A resume path that assumed the key is always present would break on a crash that
// happened before the session existed.
func TestRunRecordUnknownSessionOmitsTheKey(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pibot-runs.json")
	s := NewRunLedgerStore(path)
	s.OpenRun(chatConv(999999), "")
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

// TestRunRecordReaderTakesWhatTheWriterWrote is the restart loop: a starting daemon reads the
// document a process that is already gone wrote.
func TestRunRecordReaderTakesWhatTheWriterWrote(t *testing.T) {
	path := writeRunRecordDocument(t)
	s := NewRunLedgerStore(path)
	s.Load()

	opens := s.OpenRuns()
	if len(opens) != 2 {
		t.Fatalf("OpenRuns returned %d entries, want 2: %+v", len(opens), opens)
	}
	if opens[0].Chat != chatConv(123456789) || opens[0].SessionRef == "" {
		t.Errorf("first open run = %+v, want the chat that had a session reference", opens[0])
	}
	if opens[1].Chat != chatConv(999999) || opens[1].SessionRef != "" {
		t.Errorf("second open run = %+v, want the chat whose session is still unknown", opens[1])
	}
	for _, entry := range opens {
		if entry.StartedAt.IsZero() {
			t.Errorf("%s lost its started_at through the round trip", entry.Chat)
		}
		if entry.StartedAt.After(time.Now()) {
			t.Errorf("%s started in the future: %v", entry.Chat, entry.StartedAt)
		}
	}
	if got := s.LastDelivery(chatConv(123456789)); got != "14184" {
		t.Errorf("LastDelivery = %q, want the message identity that was recorded", got)
	}
	if got := s.LastDelivery(chatConv(999999)); got != "" {
		t.Errorf("LastDelivery for a chat that never delivered anything = %q, want empty", got)
	}
	if got := s.ResumeAttempts(chatConv(424242)); got != 1 {
		t.Errorf("ResumeAttempts = %d, want 1", got)
	}
	if got := s.ResumeAttempts(chatConv(777777)); got != DefaultResumeBurst {
		t.Errorf("ResumeAttempts after an abandon = %d, want the burst spent (%d)", got, DefaultResumeBurst)
	}
	if got := s.StopReason(chatConv(777777)); got != "the daemon restarted during the run" {
		t.Errorf("StopReason = %q", got)
	}
	if s.BurstSpent(chatConv(424242)) {
		t.Errorf("a chat continued once has not spent its burst")
	}
	if !s.BurstSpent(chatConv(777777)) {
		t.Errorf("an abandoned chat must have spent its burst, or the centre would start it again")
	}
}
