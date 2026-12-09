// /files opens the project directory the chat works in as a listing the reader can press. Row 2.1 of
// files-travel-between-the-chat-and-the-project: the entry names itself, a file names its size, and every
// entry is carried by a key this interface issued. The send that a file control asks for is row 3.1, the
// listing that does not fit one message is row 2.2, and the chat working in no project is row 2.3.
package telegram

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/telegram"
)

// filesListing sends /files for a chat whose session works in dir and answers the controls the chat was
// given, in the order they arrived. The listing goes out as a menu screen, so it is the rich send that
// carries it and the markup that carries its controls.
func filesListing(t *testing.T, dir string) ([][]map[string]any, *Bot) {
	t.Helper()
	ft := &fakeTransport{}
	h := &stubAgent{lastDir: dir}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, h)

	b.handleUpdate(context.Background(), &telegram.TelegramUpdate{
		UpdateID: 1,
		Message:  &telegram.TelegramMessage{ID: 7, Chat: telegram.TelegramChat{ID: 42, Type: "private"}, Date: 7, Text: "/files"},
	})

	ft.mu.Lock()
	defer ft.mu.Unlock()
	if len(ft.finalizes) == 0 {
		t.Fatalf("/files reached the chat as no menu at all: the chat holds %d sent message(s) and no listing. The command is not the bridge's own, so a run is answering it.", len(ft.sentTexts))
	}
	rows, ok := ft.finalizes[len(ft.finalizes)-1].markup["inline_keyboard"].([][]map[string]any)
	if !ok {
		t.Fatalf("/files sent a menu with no controls: %#v", ft.finalizes[len(ft.finalizes)-1].markup)
	}
	return rows, b
}

// buttonLabels answers one string per control the listing carried, in the order they were drawn.
func buttonLabels(rows [][]map[string]any) []string {
	out := []string{}
	for _, row := range rows {
		for _, button := range row {
			if text, ok := button["text"].(string); ok {
				out = append(out, text)
			}
		}
	}
	return out
}

// TestFileListingNamesEveryEntryAndCarriesItsSize: a directory of two files with known sizes and one
// subdirectory is answered by three controls, and a file's control says how big that file is.
func TestFileListingNamesEveryEntryAndCarriesItsSize(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "alpha.txt"), []byte("abc"), 0o644); err != nil {
		t.Fatalf("cannot write the fixture: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "zero.bin"), nil, 0o644); err != nil {
		t.Fatalf("cannot write the fixture: %v", err)
	}
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatalf("cannot make the fixture: %v", err)
	}

	rows, _ := filesListing(t, dir)
	labels := buttonLabels(rows)
	// One alphabetical list, directories and files together (row 1.1 of
	// the-directory-screens-sort-alphabetically-and-follow-symlinks): alpha.txt, sub, zero.bin - the subdirectory
	// stands where its name falls, not before the files.
	wanted := []string{"alpha.txt 3 B", Folder("sub"), "zero.bin 0 B"}
	if len(labels) < len(wanted) {
		t.Fatalf("the listing carried %d control(s) %v, want at least the three entries %v", len(labels), labels, wanted)
	}
	for i, want := range wanted {
		if labels[i] != want {
			t.Errorf("control %d reads %q, want %q", i, labels[i], want)
		}
	}
}

// callbackKey answers the key a control carries: the last field of this interface's nav:action:<word>:<key>
// grammar, which is what both key maps resolve a press against.
func callbackKey(data string) string {
	if !strings.HasPrefix(data, "nav:action:") {
		return ""
	}
	parts := strings.Split(data, ":")
	if len(parts) < 3 {
		return ""
	}
	return parts[len(parts)-1]
}

// TestFileListingKeysResolveBack: every control carries a key this bridge issued, and that key resolves
// back to the entry the listing showed - the same rule row 12.5 set for a directory control, now holding
// for a file. A key the bridge never handed out is a press to refuse, so Resolve answers the third way too.
func TestFileListingKeysResolveBack(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "alpha.txt"), []byte("abc"), 0o644); err != nil {
		t.Fatalf("cannot write the fixture: %v", err)
	}
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatalf("cannot make the fixture: %v", err)
	}

	rows, b := filesListing(t, dir)
	seen := map[string]string{}
	for _, row := range rows {
		for _, button := range row {
			data, ok := button["callback_data"].(string)
			if !ok {
				continue
			}
			key := callbackKey(data)
			if key == "" {
				continue
			}
			if path, ok := b.fileKeys().Resolve(key); ok {
				seen[path] = key
				continue
			}
			if path, ok := b.dirKeys().Resolve(key); ok {
				seen[path] = key
			}
		}
	}
	for _, want := range []string{filepath.Join(dir, "alpha.txt"), filepath.Join(dir, "sub")} {
		if _, ok := seen[want]; !ok {
			t.Errorf("no control of the listing resolves back to %q; the keys resolved to %v", want, seen)
		}
	}
	// A key the bridge never handed out is refused by the same mapping that answers a key it did.
	if _, ok := b.fileKeys().Resolve("f404"); ok {
		t.Errorf("a file key this bridge never handed out resolved to a path")
	}
}

// TestFileListingKeysFitTheTransport: a button carries 1-64 bytes of callback_data (declared once as
// telegram.CallbackDataMaxBytes), so a control whose key does not fit is a button that answers nothing.
func TestFileListingKeysFitTheTransport(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"alpha.txt", "bravo.txt", "charlie.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
			t.Fatalf("cannot write the fixture: %v", err)
		}
	}
	rows, _ := filesListing(t, dir)
	for _, row := range rows {
		for _, button := range row {
			data, ok := button["callback_data"].(string)
			if !ok {
				continue
			}
			if len(data) > telegram.CallbackDataMaxBytes {
				t.Errorf("control %q carries %d bytes of callback_data, past Telegram's %d: the menu is refused at send time", button["text"], len(data), telegram.CallbackDataMaxBytes)
			}
		}
	}
}
