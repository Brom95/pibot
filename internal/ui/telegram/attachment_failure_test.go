// An attachment the transport cannot bring is named, and the rest of the message still arrives. Row 5.1 of
// files-travel-between-the-chat-and-the-project: the bridge answered a failed download by dropping everything
// the message carried and saying nothing, so a reader who sent a photo and a document got a run holding neither
// and no word about why.
package telegram

import (
	"bytes"
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/telegram"
)

// oneFailingTransport writes bytes for the fileIDs it holds bodies for and refuses the ones it holds errors
// for. The shared fakeTransport answers success without touching the disk, and the bridge reads a downloaded
// photo from that disk before it hands the image on, so a fake that never writes cannot be read back as a photo
// that arrived.
type oneFailingTransport struct {
	*fakeTransport
	bodies     map[string]string
	refusals   map[string]error
	downloaded []string
}

func (t *oneFailingTransport) DownloadFile(ctx context.Context, fileID string, destPath string) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if err, refused := t.refusals[fileID]; refused {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return err
	}
	t.downloaded = append(t.downloaded, fileID)
	return os.WriteFile(destPath, []byte(t.bodies[fileID]), 0o644)
}

// lossHarness hands the bridge one message carrying a photo and a document, with the transport refusing one of
// the two fileIDs. It answers what the agent was handed, what the chat was told and what the journal holds.
func lossHarness(t *testing.T, failFileID string) (attachments []string, images int, chatSays string, journal string) {
	t.Helper()
	inner := &fakeTransport{}
	ft := &oneFailingTransport{
		fakeTransport: inner,
		bodies:        map[string]string{"PhotoArrive1": "the bytes of a photo", "DocArrive2": "the bytes of a document"},
		refusals:      map[string]error{failFileID: errors.New("over its download budget")},
	}
	stub := &stubAgent{lastDir: t.TempDir()}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp", TempDir: t.TempDir()}, tg: ft}
	wireAllPorts(b, stub)

	msg := &telegram.TelegramMessage{
		ID:       11,
		Chat:     telegram.TelegramChat{ID: 42, Type: "private"},
		Date:     11,
		Text:     "look at both of these",
		Photo:    []telegram.TelegramPhotoSize{{FileID: "PhotoArrive1", Width: 800, Height: 600}},
		Document: &telegram.TelegramDocument{FileID: "DocArrive2", FileName: "notes.txt", MimeType: "text/plain", FileSize: 8192},
	}

	var buf bytes.Buffer
	log.SetOutput(&buf)
	if err := b.HandlePrompt(context.Background(), msg); err != nil {
		t.Fatalf("a message with two attachments failed in the bridge: %v", err)
	}
	log.SetOutput(os.Stderr)

	if len(stub.promptCalls) != 1 {
		t.Fatalf("the agent was handed %d prompt(s), want exactly 1", len(stub.promptCalls))
	}
	call := stub.promptCalls[0]
	ft.mu.Lock()
	defer ft.mu.Unlock()
	return call.attachments, call.images, strings.Join(ft.sentTexts, " | "), buf.String()
}

// TestALostPhotoDoesNotTakeTheDocumentWithIt: the attachment that downloaded reaches the agent, and the one
// that did not is named to the chat with the reason the transport gave.
func TestALostPhotoDoesNotTakeTheDocumentWithIt(t *testing.T) {
	attachments, images, chatSays, journal := lossHarness(t, "PhotoArrive1")

	if len(attachments) != 1 || !strings.HasSuffix(attachments[0], "notes.txt") {
		t.Fatalf("the agent was handed attachments %v, want the document that downloaded and nothing else. The chat was told: %q. The journal: %q", attachments, chatSays, journal)
	}
	if images != 0 {
		t.Fatalf("the agent was handed %d image(s) for a photo the transport refused", images)
	}
	if !strings.Contains(strings.ReplaceAll(chatSays, "\\", ""), "The photo did not arrive") || !strings.Contains(chatSays, "over its download budget") {
		t.Fatalf("the chat was told %q: the lost photo has to be named as lost, with the reason the transport gave", chatSays)
	}
	if !strings.Contains(journal, "PhotoArrive1") || !strings.Contains(journal, "over its download budget") {
		t.Fatalf("the journal holds %q, which does not name the lost photo and its reason", journal)
	}
}

// TestALostDocumentDoesNotTakeThePhotoWithIt: the same rule read from the other side of the message.
//
// The names are read out of the text with MarkdownV2 backslashes removed: the bridge escapes a dot in a file
// name on the way to Telegram, so "notes.txt" reaches the chat as notes\.txt, and a test that compared raw bytes
// would be measuring the escaping rather than the naming.
func TestALostDocumentDoesNotTakeThePhotoWithIt(t *testing.T) {
	attachments, images, chatSays, journal := lossHarness(t, "DocArrive2")

	if images != 1 {
		t.Fatalf("the agent was handed %d image(s), want the photo that downloaded", images)
	}
	if len(attachments) != 1 || !strings.HasSuffix(attachments[0], ".jpg") {
		t.Fatalf("the agent was handed attachments %v, want the photo path only", attachments)
	}
	if !strings.Contains(strings.ReplaceAll(chatSays, "\\", ""), "notes.txt") || !strings.Contains(chatSays, "over its download budget") {
		t.Fatalf("the chat was told %q: the lost document has to be named by the name its sender wrote, with the reason", chatSays)
	}
	if !strings.Contains(journal, "DocArrive2") {
		t.Fatalf("the journal holds %q, which does not name the lost document", journal)
	}
}
