// A download the transport refuses for being past its read limit is named as an incomplete file, not kept as a
// whole one. Row 5.3 of files-travel-between-the-chat-and-the-project.
package telegram

import (
	"bytes"
	"context"
	"errors"
	"log"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/telegram"
)

// TestAReadRefusedForBeingOverTheReadLimitIsNamedIncompleteToTheReader quotes the transport refusal in the shape
// internal/telegram/client.go writes it, without the byte count which is a value rather than the fact. That
// refusal is measured against a real Bot API test server in internal/telegram/client_download_test.go; what this
// test measures is the other half: the bridge hands the agent nothing, and tells the reader which file did not
// arrive and why.
func TestAReadRefusedForBeingOverTheReadLimitIsNamedIncompleteToTheReader(t *testing.T) {
	transport := &oneFailingTransport{
		fakeTransport: &fakeTransport{},
		bodies:        map[string]string{},
		refusals:      map[string]error{"DocBig": errors.New("telegram file download for file_id DocBig gave a body longer than the read limit: what was read is not the whole file and is not written")},
	}
	stub := &stubAgent{lastDir: t.TempDir()}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp", TempDir: t.TempDir()}, tg: transport}
	wireAllPorts(b, stub)

	var journal bytes.Buffer
	out := log.Writer()
	log.SetOutput(&journal)
	t.Cleanup(func() { log.SetOutput(out) })

	if err := b.HandlePrompt(context.Background(), &telegram.TelegramMessage{
		ID:       15,
		Chat:     telegram.TelegramChat{ID: 42, Type: "private"},
		Date:     15,
		Text:     "read the big file",
		Document: &telegram.TelegramDocument{FileID: "DocBig", FileName: "huge.log", MimeType: "text/plain", FileSize: 26214400},
	}); err != nil {
		t.Fatalf("the bridge failed the message: %v", err)
	}

	if len(stub.promptCalls) != 1 {
		t.Fatalf("the agent was handed %d prompt(s), want exactly 1", len(stub.promptCalls))
	}
	if len(stub.promptCalls[0].attachments) != 0 {
		t.Fatalf("the agent was handed attachments %v: a body past the read limit has to be refused, not offered to the agent as a whole document", stub.promptCalls[0].attachments)
	}

	var chatSays string
	for _, sent := range transport.sentTexts {
		chatSays += sent + " | "
	}
	chatSays = strings.ReplaceAll(chatSays, "\\", "")
	if !strings.Contains(chatSays, "huge.log") || !strings.Contains(chatSays, "read limit") {
		t.Fatalf("the chat was told %q: a file whose body ran past the read limit has to be named as not arrived, with the reason in the words the transport gave", chatSays)
	}
	if !strings.Contains(journal.String(), "DocBig") || !strings.Contains(journal.String(), "read limit") {
		t.Fatalf("the journal holds %q: a reader of the log has to tell which attachment was refused and why", journal.String())
	}
}
