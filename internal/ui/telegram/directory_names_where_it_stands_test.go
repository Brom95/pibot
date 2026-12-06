// Row 1.3 of the-directory-picker-walks-deeper-and-names-where-it-is. The reader's word of 2026-11-20:
// «нигде не видно текущую директорию».
// The body of a directory screen today says what the screen is for and nothing about where it stands:
// selectDirText is "Select or create project directory:" (bot.go), Sentence(FileListing) is "Files in this
// project:" (wording.go), and the projects screen says "Select project:" (bot.go). The page range a paginated
// screen names - "1-24 of 40" - counts entries of a directory the body never names.
package telegram

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// richBodyText answers the words of a rich message payload the transport was asked to send or to edit with,
// through the same reading the fake transport keeps for its own records.
func richBodyText(payload map[string]any) string {
	return richMessageText(payload)
}

// lastRichSendBody answers the words of the last screen that went out in a message of its own.
func lastRichSendBody(t *testing.T, ft *fakeTransport) string {
	t.Helper()
	ft.mu.Lock()
	defer ft.mu.Unlock()
	if len(ft.finalizes) == 0 {
		t.Fatalf("no rich message reached the chat, so there is no screen body to read")
	}
	return richBodyText(ft.finalizes[len(ft.finalizes)-1].rm)
}

// lastRichEditBody answers the words of the last screen the bridge rewrote on the message the reader pressed.
func lastRichEditBody(t *testing.T, ft *fakeTransport) string {
	t.Helper()
	ft.mu.Lock()
	defer ft.mu.Unlock()
	if len(ft.editedRich) == 0 {
		t.Fatalf("no rich edit reached the chat, so there is no redrawn screen body to read")
	}
	return richBodyText(ft.editedRich[len(ft.editedRich)-1])
}

// TestThePickerNamesTheDirectoryItLists is the walk the reader could not place: the screen he is shown has to
// say the directory it lists, at the level he opened on and after every press that walks him down.
func TestThePickerNamesTheDirectoryItLists(t *testing.T) {
	root, inner, _ := pickerNestedFixture(t)
	b, ft := listingBot(t, root)

	if err := b.SendDirBrowser(context.Background(), 42, root, nil); err != nil {
		t.Fatalf("the picker failed: %v", err)
	}
	body := lastRichSendBody(t, ft)
	if !strings.Contains(body, root) {
		t.Fatalf("the picker over %q says %q, which does not name the directory it lists", root, body)
	}
	data, ok := controlForEntry(t, sentListingKeyboard(t, ft), b, inner)
	if !ok {
		t.Fatalf("the picker offered no control for %q", inner)
	}
	if err := pressListing(b, data); err != nil {
		t.Fatalf("the press into the directory failed: %v", err)
	}
	body = lastRichEditBody(t, ft)
	if !strings.Contains(body, inner) {
		t.Fatalf("the picker drawn over %q says %q, which does not name the directory it lists", inner, body)
	}
}

// TestTheFileListingNamesTheDirectoryItLists is the other directory screen, on both sides of the boundary the
// listing walks inside: at the root of the project this chat works in, and below it.
func TestTheFileListingNamesTheDirectoryItLists(t *testing.T) {
	projectRoot, _, _ := directoryFixtureWith(t, 1, 0)
	inner := filepath.Join(projectRoot, "d01")
	if err := os.MkdirAll(inner, 0o755); err != nil {
		t.Fatalf("cannot make the fixture: %v", err)
	}
	b, ft := listingBot(t, projectRoot)

	if err := b.SendFileListing(context.Background(), 42, projectRoot, nil); err != nil {
		t.Fatalf("the file listing failed: %v", err)
	}
	body := lastRichSendBody(t, ft)
	if !strings.Contains(body, projectRoot) {
		t.Fatalf("the file listing of %q says %q, which does not name the directory it lists", projectRoot, body)
	}
	into, ok := controlForEntry(t, sentListingKeyboard(t, ft), b, inner)
	if !ok {
		t.Fatalf("the listing offers no control for %q", inner)
	}
	if err := pressListing(b, into); err != nil {
		t.Fatalf("the press into the subdirectory failed: %v", err)
	}
	body = lastRichEditBody(t, ft)
	if !strings.Contains(body, inner) {
		t.Fatalf("the file listing of %q says %q, which does not name the directory it lists", inner, body)
	}
}

// TestTheProjectsScreenNamesTheRootItBrowsesFrom: the projects screen is a browser over a directory too, and the
// root it browses from is what its add-project and its way-up controls act on.
func TestTheProjectsScreenNamesTheRootItBrowsesFrom(t *testing.T) {
	root, _, _ := directoryFixtureWith(t, 1, 0)
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{WorkingDir: root, TelegramProjectRoot: root}, tg: ft}
	wireAllPorts(b, &stubAgent{lastDir: root, dirs: []string{filepath.Join(root, "projects", "one")}})

	if err := b.SendProjectList(context.Background(), 42, root, 1, nil); err != nil {
		t.Fatalf("the projects screen failed: %v", err)
	}
	body := lastRichSendBody(t, ft)
	if !strings.Contains(body, root) {
		t.Fatalf("the projects screen browsing from %q says %q, which does not name the root it browses from", root, body)
	}
}
