// The name the sender wrote survives the download. Row 4.1 of files-travel-between-the-chat-and-the-project:
// a document the reader sends arrives with a name he chose, and the temporary file the bridge hands the agent
// has to carry it at its end - the fileID and the mime type name a file nobody recognises. The fileID moves to
// the directory above it, so two messages carrying the same name do not overwrite one another.
package telegram

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/telegram"
)

// attachmentNamingBot wires a bridge whose temporary directory is a fresh one, and hands it one document
// message. The answer is the attachment path the bridge produced, which is the path it downloads to.
func attachmentForDocument(t *testing.T, fileID, fileName, mimeType string) string {
	t.Helper()
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{WorkingDir: t.TempDir(), TempDir: t.TempDir()}, tg: ft}
	wireAllPorts(b, &stubAgent{lastDir: t.TempDir()})

	msg := &telegram.TelegramMessage{
		ID:       5,
		Chat:     telegram.TelegramChat{ID: 42, Type: "private"},
		Date:     5,
		Caption:  "read this",
		Document: &telegram.TelegramDocument{FileID: fileID, FileName: fileName, MimeType: mimeType},
	}
	_, attachments := b.Extract(context.Background(), msg)
	if len(attachments) != 1 {
		t.Fatalf("a document message produced %d attachment path(s), want exactly 1: %v", len(attachments), attachments)
	}
	return attachments[0]
}

// TestADocumentKeepsTheNameTheSenderWrote: the last element of the temporary path is the sender's name, not a
// name the bridge built out of the fileID and the mime type.
func TestADocumentKeepsTheNameTheSenderWrote(t *testing.T) {
	path := attachmentForDocument(t, "DocABC123", "report.pdf", "application/pdf")

	if got := filepath.Base(path); got != "report.pdf" {
		t.Fatalf("the downloaded document sits at %q: its last element is %q, want the sender's own name %q. The agent is handed that path and the reader is told the file went with his prompt; a name made of the fileID and the mime type is a name neither of them wrote.", path, got, "report.pdf")
	}
	if !strings.Contains(path, "DocABC123") {
		t.Errorf("the temporary path %q does not carry the fileID it was downloaded from, so two messages naming the same file would land on one path", path)
	}
}

// TestTwoMessagesNamingTheSameFileDoNotOverwriteEachOther: the fileID is in the directory, so two documents
// that the sender both called notes.txt keep two paths.
func TestTwoMessagesNamingTheSameFileDoNotOverwriteEachOther(t *testing.T) {
	first := attachmentForDocument(t, "DocOne111", "notes.txt", "text/plain")
	second := attachmentForDocument(t, "DocTwo222", "notes.txt", "text/plain")
	if first == second {
		t.Fatalf("two documents with different fileIDs downloaded to the same path %q: the second message's bytes replaced the first's, and the agent is handed one of them twice", first)
	}
	for _, path := range []string{first, second} {
		if got := filepath.Base(path); got != "notes.txt" {
			t.Errorf("the path %q ends in %q, want the sender's name notes.txt", path, got)
		}
	}
}

// TestANameWrittenWithAPathKeepsOnlyItsLastElement: the sender's name is not trusted as written, and the
// bridge writes it into its own temporary tree. Only its last element is taken; the full question of what a
// usable name is arrives in row 4.3.
func TestANameWrittenWithAPathKeepsOnlyItsLastElement(t *testing.T) {
	path := attachmentForDocument(t, "DocThree333", "../x/secret.txt", "text/plain")
	if got := filepath.Base(path); got != "secret.txt" {
		t.Fatalf("the path %q ends in %q, want the last element of the name the sender wrote", path, got)
	}
	if strings.Contains(strings.TrimSuffix(path, filepath.Base(path)), "/x/") && strings.HasSuffix(strings.TrimSuffix(path, filepath.Base(path)), "/x") {
		t.Errorf("the path %q kept a directory the sender wrote into his file name", path)
	}
}

// TestADocumentWithoutANameStillGetsAPath: a document with no file_name (a photo the Telegram client sends as
// a document, for instance) has to reach the agent somewhere, so the bridge keeps naming it after the
// fileID it came from.
func TestADocumentWithoutANameStillGetsAPath(t *testing.T) {
	path := attachmentForDocument(t, "DocFour444", "", "image/png")
	if filepath.Base(path) == "" || filepath.Base(path) == "." {
		t.Fatalf("a document with no name landed at %q, which names nothing to download into", path)
	}
	if !strings.Contains(filepath.Base(path), "DocFour444") {
		t.Errorf("a document with no sender name landed at %q; the name should say which fileID it came from", path)
	}
}
