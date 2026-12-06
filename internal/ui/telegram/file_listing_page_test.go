// /files must not lose the tail of a directory. Row 2.2 of files-travel-between-the-chat-and-the-project: a
// listing wider than one keyboard is answered by further listings, and the entries the reader can reach add up
// to what the directory holds. The pattern is the sessions screen's (requirement 52, Render project list with
// pagination), keys included: the directory travels on a control as a key this bridge issued.
package telegram

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/telegram"
)

// listingPages is the fixture's file count, set two entries over the count of entries one page of a file
// listing carries (DirectoryMaxRows, layout.go - the column row 1.2 of
// the-directory-picker-walks-deeper-and-names-where-it-is gives a directory screen): past that number the
// listing has to continue, and the fixture is deliberately two entries over the limit so a listing that drops a
// tail drops a known count.
const listingPages = DirectoryMaxRows + 2

// writeListingFixture fills one directory with listingPages files named a01.txt ... a12.txt, and answers the
// names in the order the listing sorts them.
func writeListingFixture(t *testing.T) (string, []string) {
	t.Helper()
	dir := t.TempDir()
	names := []string{}
	for i := 1; i <= listingPages; i++ {
		name := fmt.Sprintf("a%02d.txt", i)
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
			t.Fatalf("cannot write the fixture: %v", err)
		}
		names = append(names, name)
	}
	return dir, names
}

// sentListingKeyboard answers the controls of the listing that went out as a message of its own.
func sentListingKeyboard(t *testing.T, ft *fakeTransport) [][]map[string]any {
	t.Helper()
	ft.mu.Lock()
	defer ft.mu.Unlock()
	if len(ft.finalizes) == 0 {
		t.Fatalf("the file listing reached the chat as no menu at all: %d sent message(s)", len(ft.sentTexts))
	}
	rows, ok := ft.finalizes[len(ft.finalizes)-1].markup["inline_keyboard"].([][]map[string]any)
	if !ok {
		t.Fatalf("the file listing sent a menu with no controls: %#v", ft.finalizes[len(ft.finalizes)-1].markup)
	}
	return rows
}

// pressedListingKeyboard answers the controls of the listing that redrew the message the reader pressed.
func pressedListingKeyboard(t *testing.T, ft *fakeTransport) [][]map[string]any {
	t.Helper()
	ft.mu.Lock()
	defer ft.mu.Unlock()
	if len(ft.editedRichMarkup) == 0 {
		t.Fatalf("the press redrew nothing: %d rich edit(s) recorded", len(ft.editedRich))
	}
	markup := ft.editedRichMarkup[len(ft.editedRichMarkup)-1]
	rows, ok := markup["inline_keyboard"].([][]map[string]any)
	if !ok {
		t.Fatalf("the redraw carried no controls: %#v", markup)
	}
	return rows
}

// listedEntries answers, one per control, the entry each file or directory control of the listing names: the
// key on the control resolved back through the mapping that issued it. A control that carries a key the
// mapping never handed out is counted as no entry at all, which is what makes a lost entry visible.
func listedEntries(t *testing.T, rows [][]map[string]any, b *Bot) []string {
	t.Helper()
	out := []string{}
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
				out = append(out, filepath.Base(path))
				continue
			}
			if path, ok := b.dirKeys().Resolve(key); ok {
				out = append(out, filepath.Base(path))
			}
		}
	}
	return out
}

// pageControlData answers the callback_data of every control that continues the listing, and the label each
// one carries.
func pageControlData(rows [][]map[string]any) ([]string, []string) {
	data := []string{}
	labels := []string{}
	for _, row := range rows {
		for _, button := range row {
			cb, ok := button["callback_data"].(string)
			if !ok || !strings.HasPrefix(cb, "nav:page:") {
				continue
			}
			data = append(data, cb)
			if label, ok := button["text"].(string); ok {
				labels = append(labels, label)
			}
		}
	}
	return data, labels
}

// pressListing hands the bridge a press on one of the reader's controls, the way HandleCallbackQuery receives
// it: a private chat, the message he pressed, the same user the bridge answers.
func pressListing(b *Bot, data string) error {
	cb := &telegram.TelegramCallbackQuery{
		ID:   "1",
		Data: data,
		From: &telegram.TelegramUser{ID: 7},
		Message: &telegram.TelegramMessage{
			ID:   9,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			Date: 9,
		},
	}
	return b.HandleCallbackQuery(context.Background(), cb)
}

// TestFileListingCarriesOneKeyboardWorthAtMost is the row's failure read at its source: a listing that puts
// more entries on one keyboard than the screen rule carries leaves the rest of the directory with no page to
// be shown on, whatever it looks like in the journal. It fails naming how many entries the first listing has
// no room for.
func TestFileListingCarriesOneKeyboardWorthAtMost(t *testing.T) {
	dir, _ := writeListingFixture(t)
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp", TelegramAllowedUserID: 7}, tg: ft}
	wireAllPorts(b, &stubAgent{})

	if err := b.SendFileListing(context.Background(), 42, dir, nil); err != nil {
		t.Fatalf("the file listing failed: %v", err)
	}
	rows := sentListingKeyboard(t, ft)
	if len(rows) > DirectoryMaxRows {
		t.Fatalf("the first listing carries %d controls on one keyboard, which carries %d: %d of the directory's %d entries have no page to be shown on",
			len(rows), DirectoryMaxRows, len(rows)-DirectoryMaxRows, listingPages)
	}
	// The listing that cannot fit one message has to say so with a control, not with a shorter answer.
	data, labels := pageControlData(rows)
	// The numbers this screen states, printed for the journal: the two page sizes the screen rule leaves
	// the listing, and what the first listing actually carried.
	t.Logf("the file listing's page sizes: %d on a screen that fits, %d once it paginates, row budget %d; the first listing carried %d entries and %d continuation control(s)",
		FilesPerPageUnpaginated, FilesPerPagePaginated, DirectoryMaxRows, len(listedEntries(t, rows, b)), len(data))
	if len(data) == 0 {
		t.Fatalf("the first listing carries %d of %d entries and offers no control to continue with: %d entries are out of the reader's reach, and the labels were %v",
			len(listedEntries(t, rows, b)), listingPages, listingPages-len(listedEntries(t, rows, b)), labels)
	}
	if len(data) != 1 {
		t.Fatalf("the first page of a listing carries %d controls that continue it (%v), want exactly one: a reader who has not seen page one is not offered a way back", len(data), labels)
	}
}

// TestFileListingPagesTogetherCoverTheDirectory follows the listing the way the reader does: the first
// listing, then the control that continues it, until no control continues further. The entries he was given
// have to add up to the directory, each named once.
func TestFileListingPagesTogetherCoverTheDirectory(t *testing.T) {
	dir, names := writeListingFixture(t)
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp", TelegramAllowedUserID: 7}, tg: ft}
	wireAllPorts(b, &stubAgent{})

	if err := b.SendFileListing(context.Background(), 42, dir, nil); err != nil {
		t.Fatalf("the file listing failed: %v", err)
	}
	rows := sentListingKeyboard(t, ft)
	seen := map[string]int{}
	walked := 0
	page := 1
	for {
		walked++
		if walked > listingPages {
			t.Fatalf("the listing never stopped: %d pages for %d entries, the reader is walking in a circle", walked, listingPages)
		}
		for _, name := range listedEntries(t, rows, b) {
			seen[name]++
		}
		data, labels := pageControlData(rows)
		// The reader walks forward. A listing also carries the way back, and pressing that would walk him over
		// the same entries twice and tell him nothing about what the directory holds.
		next, nextPage := "", page
		for _, d := range data {
			if p := ParseNavCallback(d).Page; p > nextPage {
				next, nextPage = d, p
			}
		}
		if next == "" {
			if len(data) > 0 && walked == 1 {
				t.Fatalf("the first listing carries %d control(s) that look like a continuation (%v), and none of them continues forward", len(data), labels)
			}
			break
		}
		if err := pressListing(b, next); err != nil {
			t.Fatalf("the press on %q failed: %v", next, err)
		}
		rows = pressedListingKeyboard(t, ft)
		if len(rows) > DirectoryMaxRows {
			t.Fatalf("page %d carries %d controls, past the %d the screen rule carries", walked, len(rows), DirectoryMaxRows)
		}
	}

	missing := []string{}
	for _, name := range names {
		if seen[name] == 0 {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		t.Fatalf("the listings the reader was given cover %d of %d entries; the directory holds these that no listing named: %v", len(seen), listingPages, missing)
	}
	twice := []string{}
	for name, n := range seen {
		if n > 1 {
			twice = append(twice, fmt.Sprintf("%s named %d times", name, n))
		}
	}
	if len(twice) > 0 {
		t.Fatalf("the listings name an entry more than once, so the reader cannot tell one page from the next: %v", twice)
	}
}

// TestTheSecondListingSaysWhichPartOfTheDirectoryItShows: a listing that names no position is a listing the
// reader cannot place. The heading of the second listing names the entries it carries and the total the
// directory holds.
func TestTheSecondListingSaysWhichPartOfTheDirectoryItShows(t *testing.T) {
	dir, _ := writeListingFixture(t)
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp", TelegramAllowedUserID: 7}, tg: ft}
	wireAllPorts(b, &stubAgent{})

	if err := b.SendFileListing(context.Background(), 42, dir, nil); err != nil {
		t.Fatalf("the file listing failed: %v", err)
	}
	sent := sentListingKeyboard(t, ft)
	data, _ := pageControlData(sent)
	if len(data) == 0 {
		t.Fatalf("no control continues the listing, so there is no second listing to read a position from")
	}
	// The position the second listing has to name is derived from what the first one showed, not from a page
	// size the test guesses at: the reader's place in the directory is the count of entries he already saw.
	shown := len(listedEntries(t, sent, b))
	if err := pressListing(b, data[0]); err != nil {
		t.Fatalf("the press on %q failed: %v", data[0], err)
	}
	ft.mu.Lock()
	defer ft.mu.Unlock()
	if len(ft.editedTexts) == 0 {
		t.Fatalf("the press redrew no text")
	}
	text := ft.editedTexts[len(ft.editedTexts)-1]
	want := fmt.Sprintf("%d-%d of %d", shown+1, listingPages, listingPages)
	if !strings.Contains(text, want) {
		t.Fatalf("the second listing says %q, which does not name the entries it shows out of the whole directory: it should carry %q, after the %d entries the first listing showed", text, want, shown)
	}
}
