// Row 1.4 of the-directory-picker-walks-deeper-and-names-where-it-is. The reader's word of 2026-11-20:
// «не везде есть кнопка возврата на директорию выше».
// The picker carries the way up today, including at the filesystem root, where filepath.Dir("/") is "/": the
// control answers the directory the reader is already on. The projects screen carries no way up at all, so a
// reader who reached it from a deeper directory has no row to walk back with.
package telegram

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// upControlFor answers the control of a directory screen whose press draws the screen over parent: the way-up
// control carrying the key this bridge issued for that directory.
func upControlFor(t *testing.T, rows [][]map[string]any, b *Bot, parent string) (string, bool) {
	t.Helper()
	for _, row := range rows {
		for _, button := range row {
			data, ok := button["callback_data"].(string)
			if !ok || !strings.HasPrefix(data, UpDirActionCallback("")) {
				continue
			}
			key := callbackKey(data)
			if key == "" {
				continue
			}
			if got, ok := b.dirKeys().Resolve(key); ok && filepath.Clean(got) == filepath.Clean(parent) {
				return data, true
			}
		}
	}
	return "", false
}

// TestThePickerCarriesTheWayUpAtEveryDirectoryAndRefusesItAtTheFilesystemRoot: the row is there at the directory
// the picker opened on and after a press walks it down, and it is nowhere a parent does not exist.
func TestThePickerCarriesTheWayUpAtEveryDirectoryAndRefusesItAtTheFilesystemRoot(t *testing.T) {
	root, inner, _ := pickerNestedFixture(t)
	b, ft := listingBot(t, root)

	if err := b.SendDirBrowser(context.Background(), 42, root, nil); err != nil {
		t.Fatalf("the picker failed: %v", err)
	}
	data, ok := upControlFor(t, sentListingKeyboard(t, ft), b, filepath.Dir(root))
	if !ok {
		t.Fatalf("the picker over %q carries no control that goes to its parent %q", root, filepath.Dir(root))
	}
	if err := pressListing(b, data); err != nil {
		t.Fatalf("the press on the way-up control failed: %v", err)
	}
	body := lastRichEditBody(t, ft)
	if !strings.Contains(body, filepath.Dir(root)) {
		t.Fatalf("the way-up control from %q drew a screen that does not name the directory it went to (%q): %q", root, filepath.Dir(root), body)
	}

	into, ok := controlForEntry(t, pressedListingKeyboard(t, ft), b, root)
	if !ok {
		t.Fatalf("the picker over %q offers no control for the directory the reader came from: %q", filepath.Dir(root), directoryOrder(t, pressedListingKeyboard(t, ft), b, "dir"))
	}
	if err := pressListing(b, into); err != nil {
		t.Fatalf("the press back into %q failed: %v", root, err)
	}
	// The picker is over root again: its way up has to answer the parent of root, not a directory deeper in the walk.
	if _, ok := upControlFor(t, pressedListingKeyboard(t, ft), b, filepath.Dir(root)); !ok {
		t.Fatalf("after walking the picker into %q and back, its way-up control no longer answers %q", inner, filepath.Dir(root))
	}

	if err := b.SendDirBrowser(context.Background(), 42, "/", nil); err != nil {
		t.Fatalf("the picker over the filesystem root failed: %v", err)
	}
	// The picker over the filesystem root is drawn in a message of its own (the reader typed his way there or the
	// bridge sent it), so its controls are on the send channel, not on the redraw channel.
	atRoot := sentListingKeyboard(t, ft)
	if data, ok := upControlFor(t, atRoot, b, "/"); ok {
		t.Fatalf("the picker over the filesystem root offers %q as a way up, and filepath.Dir(\"/\") is \"/\": the press answers the directory the reader is already on", data)
	}
	for _, row := range atRoot {
		for _, button := range row {
			if data, _ := button["callback_data"].(string); strings.HasPrefix(data, UpDirActionCallback("")) {
				t.Fatalf("the picker over the filesystem root carries a way-up control (%q) although no parent directory exists", data)
			}
		}
	}
}

// TestTheProjectsScreenCarriesTheWayUpToTheParentOfTheRootItBrowsesFrom: the projects screen browses a directory
// and offers no way out of it today. Its way up draws the picker over the parent of the root it browses from,
// which is the screen that can walk further.
func TestTheProjectsScreenCarriesTheWayUpToTheParentOfTheRootItBrowsesFrom(t *testing.T) {
	root, _, _ := directoryFixtureWith(t, 1, 0)
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{WorkingDir: root, TelegramProjectRoot: root}, tg: ft}
	wireAllPorts(b, &stubAgent{lastDir: root, dirs: []string{root}})

	if err := b.SendProjectList(context.Background(), 42, root, 1, nil); err != nil {
		t.Fatalf("the projects screen failed: %v", err)
	}
	data, ok := upControlFor(t, sentListingKeyboard(t, ft), b, filepath.Dir(root))
	if !ok {
		t.Fatalf("the projects screen browsing from %q carries no control that goes to its parent %q: labels %q", root, filepath.Dir(root), strings.Join(buttonLabels(sentListingKeyboard(t, ft)), " | "))
	}
	if err := pressListing(b, data); err != nil {
		t.Fatalf("the press on the projects screen's way-up control failed: %v", err)
	}
	body := lastRichEditBody(t, ft)
	if !strings.Contains(body, filepath.Dir(root)) {
		t.Fatalf("the way-up control of the projects screen drew a screen that does not name %q: %q", filepath.Dir(root), body)
	}
	if missing := pickerOwnRows(t, buttonLabels(pressedListingKeyboard(t, ft))); len(missing) > 0 {
		t.Fatalf("the projects screen's way-up control drew a screen that is not the picker over %q: it carries none of the picker's own controls, missing %q", filepath.Dir(root), strings.Join(missing, ", "))
	}
}
