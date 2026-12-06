package telegram

import (
	"context"
	"testing"

	"github.com/brom/pibot/internal/telegram"
)

// TestTheTransportSeamCarriesTheDocumentSend pins row 1.2 of
// files-travel-between-the-chat-and-the-project. The chat's file controls ask for a document
// send, and they ask for it through the seam, not through the concrete client: internal/telegram
// is the only package that speaks to the Bot API (the note at limits.go records that rule, and
// decision 3 of this change's design refuses a second sender). The send already exists on the
// client (SendDocumentFromPath) with no caller anywhere, so this test pins the one thing row 1.2
// changes - that the seam carries it - and says nothing about a chat press, which rows 3.1 to 3.3
// bring.
func TestTheTransportSeamCarriesTheDocumentSend(t *testing.T) {
	ft := &fakeTransport{}

	var tr telegram.Transport = ft
	if err := tr.SendDocumentFromPath(context.Background(), 7, "/tmp/wherever/report.txt", "report.txt", "text/plain", "the log the reader asked for"); err != nil {
		t.Fatalf("the seam refused the document send: %v", err)
	}

	if len(ft.sentDocuments) != 1 {
		t.Fatalf("the seam took %d document sends, want 1", len(ft.sentDocuments))
	}
	doc := ft.sentDocuments[0]
	if doc.path != "/tmp/wherever/report.txt" || doc.filename != "report.txt" {
		t.Fatalf("the seam took path %q under filename %q, want the file it was shown and that file's own name", doc.path, doc.filename)
	}
	if doc.caption != "the log the reader asked for" {
		t.Fatalf("the seam took caption %q, want the caption it was given", doc.caption)
	}
}
