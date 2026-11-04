package pi

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// sampleSession builds a line-delimited JSON session store (one record per
// physical line), matching real pi session stores.
func sampleSession(t *testing.T) string {
	t.Helper()
	records := []string{
		`{"type":"session","cwd":"/tmp/proj","ts":"2026-10-23T16:35:59.000Z"}`,
		`{"type":"model_change","model":"unsloth/x"}`,
		`{"type":"message","id":"a1","timestamp":"2026-10-23T16:35:59.440Z","message":{"role":"user","content":[{"type":"text","text":"[reader] Тестовое сообщение"}]}}`,
		`{"type":"message","id":"a2","timestamp":"2026-10-23T17:12:04.000Z","message":{"role":"assistant","content":[{"type":"text","text":"Привет!"}]}}`,
	}
	return strings.Join(records, "\n") + "\n"
}

// TestARecordWrittenUnderTheOldMarkerKeepsItsText records the consequence of row 14.6 instead of
// smoothing it over: session stores written while the marker named Telegram hold that text as stored
// data, and the strip in this package removes only the marker this adapter writes today. A label
// built from such a record keeps the old tag until the record ages out of the store - this adapter
// does not rewrite records it does not own, and it may not grow a second transport word just to tidy
// an old label, which is the rule the row closed on.
func TestARecordWrittenUnderTheOldMarkerKeepsItsText(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "2026-11-04T19-20-00-000Z_legacy.jsonl")
	records := []string{
		`{"type":"session","cwd":"/tmp/proj","ts":"2026-11-04T19:20:00.000Z"}`,
		`{"type":"message","id":"a1","timestamp":"2026-11-04T19:20:01.000Z","message":{"role":"user","content":[{"type":"text","text":"[telegram] legacy prompt"}]}}`,
	}
	if err := os.WriteFile(p, []byte(strings.Join(records, "\n")+"\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	meta, err := parseSessionMeta(p)
	if err != nil {
		t.Fatalf("parseSessionMeta: %v", err)
	}
	if meta.firstUserMsg != "[telegram] legacy prompt" {
		t.Errorf("firstUserMsg = %q, want the stored text left as it was written", meta.firstUserMsg)
	}
}

func TestParseSessionMeta(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "2026-10-23T16-35-59-046Z_01a1699e-abc.jsonl")
	if err := os.WriteFile(p, []byte(sampleSession(t)), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	meta, err := parseSessionMeta(p)
	cwd, firstUserMsg, lastMsgTime := meta.cwd, meta.firstUserMsg, meta.lastMsgTime
	if err != nil {
		t.Fatalf("parseSessionMeta: %v", err)
	}
	if cwd != "/tmp/proj" {
		t.Errorf("cwd = %q, want /tmp/proj", cwd)
	}
	if firstUserMsg != "Тестовое сообщение" {
		t.Errorf("firstUserMsg = %q, want first user text without the reader marker", firstUserMsg)
	}
	want := time.Date(2026, 10, 23, 17, 12, 4, 0, time.UTC)
	if !lastMsgTime.Equal(want) {
		t.Errorf("lastMsgTime = %v, want %v", lastMsgTime, want)
	}
}

func TestParseSessionMetaFirstUserMessageSkipsSystem(t *testing.T) {
	records := []string{
		`{"type":"message","timestamp":"2026-01-01T00:00:00Z","message":{"role":"system","content":[{"type":"text","text":"sys"}]}}`,
		`{"type":"message","timestamp":"2026-01-01T00:00:01Z","message":{"role":"user","content":[{"type":"text","text":"второй вопрос"}]}}`,
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "s.jsonl")
	_ = os.WriteFile(p, []byte(strings.Join(records, "\n")+"\n"), 0o644)
	meta, err := parseSessionMeta(p)
	firstUserMsg := meta.firstUserMsg
	if err != nil {
		t.Fatalf("parseSessionMeta: %v", err)
	}
	if firstUserMsg != "второй вопрос" {
		t.Errorf("firstUserMsg = %q, want the first *user* message", firstUserMsg)
	}
}

func TestParseSessionMetaNoUserMessage(t *testing.T) {
	records := []string{
		`{"type":"message","timestamp":"2026-01-01T00:00:00Z","message":{"role":"system","content":[{"type":"text","text":"sys"}]}}`,
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "s.jsonl")
	_ = os.WriteFile(p, []byte(strings.Join(records, "\n")+"\n"), 0o644)
	meta, err := parseSessionMeta(p)
	firstUserMsg, lastMsgTime := meta.firstUserMsg, meta.lastMsgTime
	if err != nil {
		t.Fatalf("parseSessionMeta: %v", err)
	}
	if firstUserMsg != "" {
		t.Errorf("firstUserMsg = %q, want empty", firstUserMsg)
	}
	if lastMsgTime.IsZero() {
		t.Error("lastMsgTime = zero, want parsed system-message time")
	}
}
