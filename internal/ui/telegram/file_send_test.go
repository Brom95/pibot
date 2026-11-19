// A pressed file control brings the file. Row 3.1 of files-travel-between-the-chat-and-the-project: the
// document the chat receives carries the file's own name, the journal names the file with its size, and a key
// this bridge never handed out is refused rather than sent. The third case belongs to the same requirement: a
// file that went away after the listing was drawn is named as gone, not uploaded from memory.
package telegram

import (
	"bytes"
	"context"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/telegram"
)

// sentFileListing draws the listing of dir for a chat working in it and answers the chat's transport, the bot,
// and the callback_data of the control naming the file called name.
func sentFileListing(t *testing.T, dir, name string) (*fakeTransport, *Bot, string) {
	t.Helper()
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, &stubAgent{lastDir: dir})

	b.handleUpdate(context.Background(), &telegram.TelegramUpdate{
		UpdateID: 1,
		Message:  &telegram.TelegramMessage{ID: 7, Chat: telegram.TelegramChat{ID: 42, Type: "private"}, Date: 7, Text: "/files"},
	})
	for _, row := range sentListingKeyboard(t, ft) {
		for _, button := range row {
			data, ok := button["callback_data"].(string)
			if !ok || !strings.HasPrefix(data, "nav:action:file:") {
				continue
			}
			key := callbackKey(data)
			if path, resolved := b.fileKeys().Resolve(key); resolved && filepath.Base(path) == name {
				return ft, b, data
			}
		}
	}
	t.Fatalf("the listing of %q carried no control naming the file %q", dir, name)
	return nil, nil, ""
}

// pressFileControl drives one callback into the bridge, the way Telegram delivers a press on a control of the
// listing message.
func pressFileControl(t *testing.T, b *Bot, data string) {
	t.Helper()
	cb := &telegram.TelegramCallbackQuery{
		ID:      "11",
		Data:    data,
		From:    &telegram.TelegramUser{ID: 7},
		Message: &telegram.TelegramMessage{ID: 9, Chat: telegram.TelegramChat{ID: 42, Type: "private"}, Date: 9},
	}
	if err := b.HandleCallbackQuery(context.Background(), cb); err != nil {
		t.Fatalf("the press on %q failed: %v", data, err)
	}
}

// TestAPressedFileControlSendsThatFileByName: the chat holds one document, and its name on the transport is the
// name the file has on disk.
func TestAPressedFileControlSendsThatFileByName(t *testing.T) {
	dir := t.TempDir()
	body := strings.Repeat("x", 1234)
	if err := os.WriteFile(filepath.Join(dir, "alpha.txt"), []byte(body), 0o644); err != nil {
		t.Fatalf("cannot write the fixture: %v", err)
	}
	ft, b, data := sentFileListing(t, dir, "alpha.txt")

	var buf bytes.Buffer
	log.SetOutput(&buf)
	pressFileControl(t, b, data)
	log.SetOutput(os.Stderr)

	ft.mu.Lock()
	sent := append([]documentCapture{}, ft.sentDocuments...)
	ft.mu.Unlock()
	if len(sent) != 1 {
		t.Fatalf("a press on a file control left %d document(s) on the transport, want exactly 1: the reader asked for a file and got nothing of it. The journal said: %s", len(sent), buf.String())
	}
	if sent[0].filename != "alpha.txt" {
		t.Errorf("the document arrived named %q, want the file's own name %q: a document named after anything else cannot be put back where it came from", sent[0].filename, "alpha.txt")
	}
	if sent[0].path != filepath.Join(dir, "alpha.txt") {
		t.Errorf("the document was uploaded from %q, want the file the listing named (%q)", sent[0].path, filepath.Join(dir, "alpha.txt"))
	}
}

// TestTheJournalNamesTheSentFileAndItsSize: the journal is where a later reading of the chat answers what left
// the machine, so it carries the file's name and its size.
func TestTheJournalNamesTheSentFileAndItsSize(t *testing.T) {
	dir := t.TempDir()
	body := strings.Repeat("y", 4321)
	if err := os.WriteFile(filepath.Join(dir, "beta.log"), []byte(body), 0o644); err != nil {
		t.Fatalf("cannot write the fixture: %v", err)
	}
	_, b, data := sentFileListing(t, dir, "beta.log")

	var buf bytes.Buffer
	log.SetOutput(&buf)
	pressFileControl(t, b, data)
	log.SetOutput(os.Stderr)

	recorded := buf.String()
	if !strings.Contains(recorded, "beta.log") {
		t.Fatalf("the journal of a sent file does not name the file: %q", recorded)
	}
	if !strings.Contains(recorded, strconv.Itoa(len(body))) {
		t.Fatalf("the journal of a sent file does not name its size (%d bytes): %q", len(body), recorded)
	}
}

// TestAFileKeyNeverIssuedIsRefusedByName: a control carrying a key this bridge never handed out names no file
// the reader was shown, so it is refused, nothing is uploaded, and the journal names the key.
func TestAFileKeyNeverIssuedIsRefusedByName(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "alpha.txt"), []byte("abc"), 0o644); err != nil {
		t.Fatalf("cannot write the fixture: %v", err)
	}
	ft, b, _ := sentFileListing(t, dir, "alpha.txt")

	var buf bytes.Buffer
	log.SetOutput(&buf)
	pressFileControl(t, b, "nav:action:file:f900")
	log.SetOutput(os.Stderr)

	ft.mu.Lock()
	sent := append([]documentCapture{}, ft.sentDocuments...)
	edits := append([]string{}, ft.editedTexts...)
	ft.mu.Unlock()
	if len(sent) != 0 {
		t.Fatalf("a file key this bridge never issued uploaded %d document(s): a crafted callback_data reaches any file on this machine", len(sent))
	}
	joined := strings.Join(edits, "\n")
	if !strings.Contains(joined, Sentence(FailedUnofferedFileKey)) {
		t.Fatalf("the press on a key never issued was answered with %q, not with the refusal that it names no file this bridge offered: the reader is left holding a control that does nothing", joined)
	}
	if !strings.Contains(buf.String(), "f900") {
		t.Fatalf("the journal of the refused press does not name the key it refused: %q", buf.String())
	}
}

// TestAFileThatWentAwayAfterTheListingIsNamedAsGone: the listing is a moment old, and a press on a file that no
// longer stands where it was seen is told so, with the key in the journal and no upload. A document made of
// whatever the bridge remembered would be a lie about the project.
func TestAFileThatWentAwayAfterTheListingIsNamedAsGone(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gamma.md"), []byte("# gone"), 0o644); err != nil {
		t.Fatalf("cannot write the fixture: %v", err)
	}
	ft, b, data := sentFileListing(t, dir, "gamma.md")
	if err := os.Remove(filepath.Join(dir, "gamma.md")); err != nil {
		t.Fatalf("cannot take the fixture away: %v", err)
	}

	var buf bytes.Buffer
	log.SetOutput(&buf)
	pressFileControl(t, b, data)
	log.SetOutput(os.Stderr)

	ft.mu.Lock()
	sent := append([]documentCapture{}, ft.sentDocuments...)
	edits := append([]string{}, ft.editedTexts...)
	ft.mu.Unlock()
	if len(sent) != 0 {
		t.Fatalf("a file that went away after the listing was uploaded anyway (%d document(s)): the chat is handed bytes of a file the project no longer holds", len(sent))
	}
	joined := strings.Join(edits, "\n")
	if !strings.Contains(joined, Sentence(FileGoneSinceListing)) {
		t.Fatalf("a press on a file that went away was answered with %q, not with the sentence naming that fact", joined)
	}
	key := callbackKey(data)
	if !strings.Contains(buf.String(), key) {
		t.Fatalf("the journal of the gone-file refusal does not name the key %q it was pressed with: %q", key, buf.String())
	}
}
