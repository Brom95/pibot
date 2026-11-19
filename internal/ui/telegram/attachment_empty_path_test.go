// An empty file path is measured end to end: the real transport, the bridge, and the two places the fact has
// to land. Row 5.2 of files-travel-between-the-chat-and-the-project.
package telegram

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/telegram"
)

// TestAnEmptyFilePathReachesTheReaderAndNotTheAgent sends a document through the bridge with the real Bot API
// client pointed at a test server whose getFile answers ok with no file_path. Before this row the transport
// answered that with success, so the agent was handed a path to a file that does not exist and the reader heard
// nothing about it.
func TestAnEmptyFilePathReachesTheReaderAndNotTheAgent(t *testing.T) {
	var bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		bodies = append(bodies, r.URL.Path+" "+string(body))
		if strings.HasSuffix(r.URL.Path, "/getFile") {
			w.Write([]byte(`{"ok":true,"result":{"file_id":"DocEmptyPath"}}`))
			return
		}
		w.Write([]byte(`{"ok":true,"result":{"message_id":1}}`))
	}))
	defer srv.Close()

	client := telegram.NewWithBase("TESTTOKEN", srv.URL)
	stub := &stubAgent{lastDir: t.TempDir()}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp", TempDir: t.TempDir()}, tg: client}
	wireAllPorts(b, stub)

	if err := b.HandlePrompt(context.Background(), &telegram.TelegramMessage{
		ID:       13,
		Chat:     telegram.TelegramChat{ID: 42, Type: "private"},
		Date:     13,
		Text:     "what does this say?",
		Document: &telegram.TelegramDocument{FileID: "DocEmptyPath", FileName: "mystery.md", MimeType: "text/markdown"},
	}); err != nil {
		t.Fatalf("the bridge failed the message: %v", err)
	}

	if len(stub.promptCalls) != 1 {
		t.Fatalf("the agent was handed %d prompt(s), want exactly 1", len(stub.promptCalls))
	}
	if len(stub.promptCalls[0].attachments) != 0 {
		t.Fatalf("the agent was handed attachments %v: the transport had no file path, so no file was downloaded, and that path leads nowhere", stub.promptCalls[0].attachments)
	}

	var told string
	for _, entry := range bodies {
		if strings.Contains(entry, "sendMessage") {
			told += entry + "\n"
		}
	}
	if !strings.Contains(told, "mystery") || !strings.Contains(told, "no file path") {
		t.Fatalf("the chat was sent %q: the attachment with no path has to be named to the reader as lost, with the reason the transport gave", told)
	}
}
