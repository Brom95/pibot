// Row 1.1 of one-directory-screen-for-files-and-projects. The reader walked /files into a subdirectory and had no way
// back (his word of 2026-11-19): SendFileListingPage appends rows for the entries it lists and one continuation
// control when the directory is wide, and nothing that names the parent. These tests ask for the control that goes out
// of a directory, and for the boundary the file mode keeps: the listing walks inside the project the chat works in and
// no further, the same boundary row 3.3 of files-travel-between-the-chat-and-the-project set for sending a file.
package telegram

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// listingProjectWithSub makes the fixture one directory deep: a project with a file at its root and a subdirectory
// holding a file of its own. The parent of the project gets a marker file of its own, so a listing that walked above
// the project is visible by name instead of by what the bridge was made to say.
func listingProjectWithSub(t *testing.T) (root, sub, marker string) {
	t.Helper()
	parent := t.TempDir()
	root = filepath.Join(parent, "proj")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatalf("cannot make the project fixture: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "alpha.txt"), []byte("abc"), 0o644); err != nil {
		t.Fatalf("cannot write the fixture: %v", err)
	}
	sub = filepath.Join(root, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatalf("cannot make the subdirectory: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sub, "inner.txt"), []byte("x"), 0o644); err != nil {
		t.Fatalf("cannot write the fixture: %v", err)
	}
	marker = filepath.Join(parent, "outside-marker.txt")
	if err := os.WriteFile(marker, []byte("y"), 0o644); err != nil {
		t.Fatalf("cannot write the fixture: %v", err)
	}
	return root, sub, marker
}

// listingBot wires a chat that works in root, the way /files finds it: the project is the chat's own.
func listingBot(t *testing.T, root string) (*Bot, *fakeTransport) {
	t.Helper()
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp", TelegramAllowedUserID: 7}, tg: ft}
	wireAllPorts(b, &stubAgent{lastDir: root})
	return b, ft
}

// controlForEntry answers the callback_data of the control whose key resolves back to path. A control that names a
// path by a key the bridge issued is what the reader pressed, whatever its label says.
func controlForEntry(t *testing.T, rows [][]map[string]any, b *Bot, path string) (string, bool) {
	t.Helper()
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
			if got, ok := b.dirKeys().Resolve(key); ok && filepath.Clean(got) == filepath.Clean(path) {
				return data, true
			}
			if got, ok := b.fileKeys().Resolve(key); ok && filepath.Clean(got) == filepath.Clean(path) {
				return data, true
			}
		}
	}
	return "", false
}

// entryNames answers the entries a keyboard lists, by the keys its controls carry.
func entryNames(t *testing.T, rows [][]map[string]any, b *Bot) string {
	t.Helper()
	return strings.Join(listedEntries(t, rows, b), ",")
}

// TestFileListingWalkedIntoASubdirectoryOffersTheParent is the reader's dead end. The press on a subdirectory draws
// its listing; that listing has to carry a control whose press lands back on the parent, one level up, naming the
// file at the project root again.
func TestFileListingWalkedIntoASubdirectoryOffersTheParent(t *testing.T) {
	root, sub, _ := listingProjectWithSub(t)
	b, ft := listingBot(t, root)

	if err := b.SendFileListing(context.Background(), 42, root, nil); err != nil {
		t.Fatalf("the file listing of the project root failed: %v", err)
	}
	rows := sentListingKeyboard(t, ft)
	intoSub, ok := controlForEntry(t, rows, b, sub)
	if !ok {
		t.Fatalf("the listing of %q offers no control for its subdirectory %q: labels %v", root, sub, buttonLabels(rows))
	}
	if err := pressListing(b, intoSub); err != nil {
		t.Fatalf("the press on the subdirectory failed: %v", err)
	}
	down := pressedListingKeyboard(t, ft)
	if names := entryNames(t, down, b); !strings.Contains(names, "inner.txt") {
		t.Fatalf("the press on the subdirectory drew no listing of it: entries were %q", names)
	}
	back, ok := controlForEntry(t, down, b, root)
	if !ok {
		t.Fatalf("a listing walked into %q carries no control that goes back to %q, so the reader is one press deep with no way out: labels %v, entries %q", sub, root, buttonLabels(down), entryNames(t, down, b))
	}
	if err := pressListing(b, back); err != nil {
		t.Fatalf("the press meant to go back failed: %v", err)
	}
	up := pressedListingKeyboard(t, ft)
	if names := entryNames(t, up, b); !strings.Contains(names, "alpha.txt") {
		t.Fatalf("the control meant to go back drew a listing that does not name the file at the project root: entries were %q", names)
	}
}

// TestFileListingAtTheProjectRootOffersNothingAboveIt keeps the file mode inside the chat's project: a listing of the
// project root offers no control for a directory above it, which is the same boundary the send of a file keeps.
func TestFileListingAtTheProjectRootOffersNothingAboveIt(t *testing.T) {
	root, _, _ := listingProjectWithSub(t)
	b, ft := listingBot(t, root)

	if err := b.SendFileListing(context.Background(), 42, root, nil); err != nil {
		t.Fatalf("the file listing of the project root failed: %v", err)
	}
	rows := sentListingKeyboard(t, ft)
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
			if got, issued := b.dirKeys().Resolve(key); issued && !staysInside(root, filepath.Clean(got)) {
				t.Fatalf("the listing at the project root %q carries a control for %q, which lies above the project the chat works in: labels %v", root, got, buttonLabels(rows))
			}
		}
	}
}

// TestAPressNamingADirectoryAboveTheChatProjectIsRefused takes a key the bridge did issue - the project's own parent,
// handed out by another screen - and presses it in the chat that works in the project. It is refused, not listed: the
// parent's own file never reaches a keyboard of this chat.
func TestAPressNamingADirectoryAboveTheChatProjectIsRefused(t *testing.T) {
	root, _, marker := listingProjectWithSub(t)
	b, ft := listingBot(t, root)

	parentKey := b.dirKeys().KeyFor(filepath.Dir(root))
	if err := pressListing(b, FileDirActionCallback(parentKey)); err != nil {
		t.Fatalf("the press naming the project's parent failed: %v", err)
	}
	seen := []string{}
	if len(ft.editedRichMarkup) > 0 {
		if rows, ok := ft.editedRichMarkup[len(ft.editedRichMarkup)-1]["inline_keyboard"].([][]map[string]any); ok {
			seen = append(seen, entryNames(t, rows, b))
		}
	}
	if len(ft.finalizes) > 0 {
		if rows, ok := ft.finalizes[len(ft.finalizes)-1].markup["inline_keyboard"].([][]map[string]any); ok {
			seen = append(seen, entryNames(t, rows, b))
		}
	}
	joined := strings.Join(seen, " | ")
	if strings.Contains(joined, filepath.Base(marker)) {
		t.Fatalf("a press naming %q listed that directory for a chat working in %q: entries were %q", filepath.Dir(root), root, joined)
	}
}
