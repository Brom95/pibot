// A file the transport cannot carry is refused before any byte is uploaded. Row 3.2 of
// files-travel-between-the-chat-and-the-project: the bridge holds the named file against the budget the
// transport declares (telegram.DocumentSendMaxBytes), answers with both numbers, and records the refusal.
// Sending it anyway costs the chat a round trip to the Bot API and a status the reader cannot read as a size.
package telegram

import (
	"bytes"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/telegram"
)

// truncateFixture puts a file of exactly size bytes in dir without writing that many bytes: the row is about
// the number the listing quoted and the number the budget states, and a sparse file carries both honestly.
func truncateFixture(t *testing.T, dir, name string, size int64) string {
	t.Helper()
	path := filepath.Join(dir, name)
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("cannot create the fixture: %v", err)
	}
	if err := f.Truncate(size); err != nil {
		t.Fatalf("cannot set the fixture to %d bytes: %v", size, err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("cannot close the fixture: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Size() != size {
		t.Fatalf("the fixture does not hold %d bytes: %v %v", size, info, err)
	}
	return path
}

// TestAFileOneByteOverTheSendBudgetLeavesNoSendAtAll: the refusal comes before the upload, it carries both
// numbers, and the journal records it.
func TestAFileOneByteOverTheSendBudgetLeavesNoSendAtAll(t *testing.T) {
	dir := t.TempDir()
	over := int64(telegram.DocumentSendMaxBytes) + 1
	truncateFixture(t, dir, "big.bin", over)
	ft, b, data := sentFileListing(t, dir, "big.bin")

	var buf bytes.Buffer
	log.SetOutput(&buf)
	pressFileControl(t, b, data)
	log.SetOutput(os.Stderr)

	ft.mu.Lock()
	sent := append([]documentCapture{}, ft.sentDocuments...)
	edits := append([]string{}, ft.editedTexts...)
	ft.mu.Unlock()
	if len(sent) != 0 {
		t.Fatalf("a file %d bytes over the transport's budget of %d bytes left %d attempted send(s) on the transport: the upload was tried, and the reader learns the size only from whatever the Bot API answers back",
			over-int64(telegram.DocumentSendMaxBytes), telegram.DocumentSendMaxBytes, len(sent))
	}
	answered := strings.Join(edits, "\n")
	// What the reader was actually told, printed for the journal.
	t.Logf("the refusal the reader was given: %s", answered)
	if !strings.Contains(answered, strconv.FormatInt(over, 10)) {
		t.Fatalf("the refusal does not name the file's own size in bytes (%d), it reads %q: a reader told only that a file was refused cannot tell how far off it is", over, answered)
	}
	if !strings.Contains(answered, strconv.FormatInt(int64(telegram.DocumentSendMaxBytes), 10)) {
		t.Fatalf("the refusal does not name the budget the transport declares (%d), it reads %q", telegram.DocumentSendMaxBytes, answered)
	}
	recorded := buf.String()
	if !strings.Contains(recorded, "budget") || !strings.Contains(recorded, strconv.FormatInt(over, 10)) {
		t.Fatalf("the journal does not record the refusal with the size that caused it: %q", recorded)
	}
}

// TestAFileFillingTheSendBudgetExactlyStillGoes: the budget is the limit the transport carries, not a margin
// kept under it, so a file of exactly that size is sent.
func TestAFileFillingTheSendBudgetExactlyStillGoes(t *testing.T) {
	dir := t.TempDir()
	exact := int64(telegram.DocumentSendMaxBytes)
	truncateFixture(t, dir, "exact.bin", exact)
	ft, b, data := sentFileListing(t, dir, "exact.bin")

	pressFileControl(t, b, data)

	ft.mu.Lock()
	sent := append([]documentCapture{}, ft.sentDocuments...)
	ft.mu.Unlock()
	if len(sent) != 1 {
		t.Fatalf("a file of exactly the declared budget (%d bytes) left %d document(s) on the transport, want 1: a budget read as a margin under the limit refuses a file the transport would carry", exact, len(sent))
	}
	if sent[0].filename != "exact.bin" {
		t.Errorf("the file at the budget arrived named %q, want exact.bin", sent[0].filename)
	}
}

// TestTheSendBudgetRefusalNamesTheFileAndWhatTheReaderCanDoWithIt covers the half row 3.2 of
// files-travel-between-the-chat-and-the-project left out: the answer carried two numbers, no file, and no way
// forward. A chat whose listing holds several files cannot act on "the file you pressed is too big" - it needs
// the name the listing showed, the limit that bit, and the one thing the bridge can still offer for that file:
// the path a session working in the same project reads.
func TestTheSendBudgetRefusalNamesTheFileAndWhatTheReaderCanDoWithIt(t *testing.T) {
	dir := t.TempDir()
	over := int64(telegram.DocumentSendMaxBytes) + 1
	path := truncateFixture(t, dir, "big.bin", over)
	ft, b, data := sentFileListing(t, dir, "big.bin")

	var buf bytes.Buffer
	log.SetOutput(&buf)
	pressFileControl(t, b, data)
	log.SetOutput(os.Stderr)

	ft.mu.Lock()
	sent := append([]documentCapture{}, ft.sentDocuments...)
	edits := append([]string{}, ft.editedTexts...)
	ft.mu.Unlock()
	if len(sent) != 0 {
		t.Fatalf("the refusal attempted %d upload(s) for a file over the budget: the answer is owed before any byte leaves", len(sent))
	}
	answered := strings.Join(edits, "\n")
	// The words the reader actually gets, printed so the row can quote them.
	t.Logf("the refusal the reader was given: %s", answered)
	if !strings.Contains(answered, "big.bin") {
		t.Fatalf("the refusal does not name the file it refused: it reads %q, and a listing that holds several files cannot tell which one the bridge turned down", answered)
	}
	if !strings.Contains(answered, strconv.FormatInt(int64(telegram.DocumentSendMaxBytes), 10)) {
		t.Fatalf("the refusal does not name the limit that bit (%d bytes), it reads %q", telegram.DocumentSendMaxBytes, answered)
	}
	if !strings.Contains(answered, path) {
		t.Fatalf("the refusal does not carry the path the file stays at (%q), so it offers the reader nothing to do with it: it reads %q", path, answered)
	}
	recorded := buf.String()
	if !strings.Contains(recorded, "big.bin") || !strings.Contains(recorded, path) {
		t.Fatalf("the journal records a refusal the reader cannot trace to a file: %q", recorded)
	}
}
