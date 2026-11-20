// Row 1.2 of the-directory-picker-walks-deeper-and-names-where-it-is. The reader's word of 2026-11-20:
// «размер страницы в пагинации слишком маленький, можно ли увеличить?».
// Today a directory screen is measured against the same ten rows a menu is: the picker spends four of them on
// its own controls and paginates at 4 directories once the list runs over (bot.go's dirBrowserOwnRows against
// pagination.go's DirectoryPageSizes), the file listing paginates at 7 or 8, and the projects screen ignores the
// screen rule with GeneralPagination's hardcoded 5 (pagination.go). A directory like / - 18 entries - therefore
// never shows media on the page the reader is given.
//
// The row gives a screen that lists a directory tree its own, longer column: thirty rows. The numbers below are
// that budget spent by each screen's own controls first, and they are read off the keyboards the bridge draws.
package telegram

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The page sizes row 1.2 asks for: the thirty-row directory budget spent by each screen's own controls first.
// The picker carries choose, create, up and back; a file listing below its project root carries the row back to
// its parent and nothing else; the projects screen carries add-project, the way up and back.
const (
	pickerEntriesPaginated      = 24
	fileListingEntriesPaginated = 27
	projectsEntriesPaginated    = 25
	directoryRowsBudget         = 30
)

// projectControlCount answers how many registered projects one page of the projects screen carries: the controls
// whose press opens a project's session list.
func projectControlCount(rows [][]map[string]any) int {
	n := 0
	for _, row := range rows {
		for _, button := range row {
			if data, ok := button["callback_data"].(string); ok && strings.HasPrefix(data, "nav:forward:sessions:") {
				n++
			}
		}
	}
	return n
}

// TestThePickerCarriesTheLongerColumnOnOnePage is the reader's / case: a directory wider than one page has to be
// walked in few pages, and the entry he is looking for has to be on the page he is shown.
func TestThePickerCarriesTheLongerColumnOnOnePage(t *testing.T) {
	const total = 40
	root, dirNames, _ := directoryFixtureWith(t, total, 0)
	b, ft := listingBot(t, root)

	if err := b.SendDirBrowser(context.Background(), 42, root, nil); err != nil {
		t.Fatalf("the picker failed: %v", err)
	}
	rows := sentListingKeyboard(t, ft)
	first := directoryOrder(t, rows, b, "dir")
	if len(first) != pickerEntriesPaginated {
		t.Fatalf("the picker over %d directories carries %d of them on its first page, want %d (the %d-row directory budget less its own %d controls and the two paging controls)",
			total, len(first), pickerEntriesPaginated, directoryRowsBudget, dirBrowserOwnRows)
	}
	if len(rows) > directoryRowsBudget {
		t.Fatalf("the picker puts %d rows on a directory screen that carries %d", len(rows), directoryRowsBudget)
	}
	if !containsName(first, "d18") {
		t.Fatalf("the first page of a directory holding d01..d40 does not carry d18: the reader walking a wide root never sees the entry he is looking for. Page one: %q", strings.Join(first, ","))
	}
	seen := map[string]bool{}
	for _, name := range first {
		seen[name] = true
	}
	currentRows := rows
	for page := 2; page <= 6; page++ {
		next := ""
		for _, row := range currentRows {
			for _, button := range row {
				if button["text"] == "➡" {
					next, _ = button["callback_data"].(string)
				}
			}
		}
		if next == "" {
			break
		}
		if err := pressListing(b, next); err != nil {
			t.Fatalf("the press on the continuation control of page %d failed: %v", page-1, err)
		}
		currentRows = pressedListingKeyboard(t, ft)
		for _, name := range directoryOrder(t, currentRows, b, "dir") {
			seen[name] = true
		}
	}
	missing := []string{}
	for _, name := range dirNames {
		if !seen[name] {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		t.Fatalf("walking the picker across its own pages reaches %d of %d directories; never reached: %q", len(seen), total, strings.Join(missing, ","))
	}
}

// TestTheFileListingBelowItsProjectRootCarriesTheLongerColumn is the same budget on the other directory screen,
// paying for the one row it spends on the way back to its parent.
func TestTheFileListingBelowItsProjectRootCarriesTheLongerColumn(t *testing.T) {
	const total = 40
	projectRoot, _, _ := directoryFixtureWith(t, 1, 0)
	inner := filepath.Join(projectRoot, "d01")
	for i := 1; i <= total; i++ {
		if err := os.MkdirAll(filepath.Join(inner, fmt.Sprintf("d%02d", i)), 0o755); err != nil {
			t.Fatalf("cannot make the fixture: %v", err)
		}
	}
	b, ft := listingBot(t, projectRoot)

	if err := b.SendFileListing(context.Background(), 42, projectRoot, nil); err != nil {
		t.Fatalf("the file listing of the project root failed: %v", err)
	}
	into, ok := controlForEntry(t, sentListingKeyboard(t, ft), b, inner)
	if !ok {
		t.Fatalf("the listing of the project root offers no control for %q", inner)
	}
	if err := pressListing(b, into); err != nil {
		t.Fatalf("the press into the subdirectory failed: %v", err)
	}
	rows := pressedListingKeyboard(t, ft)
	// The way back to the parent is a directory control like the entries are, so the counting helper names it
	// with the entries. It is a row the screen spends on itself, not an entry of the directory: it is taken out
	// before the page is measured.
	entries := listingEntriesOfTheDirectory(t, rows, b)
	if len(entries) != fileListingEntriesPaginated {
		t.Fatalf("a file listing of %d entries below its project root carries %d of them on a page, want %d (the %d-row directory budget less the row back to its parent and the two paging controls)",
			total, len(entries), fileListingEntriesPaginated, directoryRowsBudget)
	}
	if len(rows) > directoryRowsBudget {
		t.Fatalf("that listing puts %d rows on a directory screen that carries %d", len(rows), directoryRowsBudget)
	}
}

// TestTheProjectsScreenPaginatesAtItsOwnRowBudget: the projects screen today takes its page size from a number
// written into the pagination code, while the requirement says the bound comes from the rows its own controls do
// not need.
func TestTheProjectsScreenPaginatesAtItsOwnRowBudget(t *testing.T) {
	const total = 40
	dirs := []string{}
	for i := 1; i <= total; i++ {
		dirs = append(dirs, filepath.Join("/projects", fmt.Sprintf("p%02d", i)))
	}
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp", TelegramAllowedUserID: 7}, tg: ft}
	wireAllPorts(b, &stubAgent{lastDir: "/projects", dirs: dirs})

	if err := b.SendProjectList(context.Background(), 42, "/projects", 1, nil); err != nil {
		t.Fatalf("the projects screen failed: %v", err)
	}
	rows := sentListingKeyboard(t, ft)
	carried := projectControlCount(rows)
	if carried != projectsEntriesPaginated {
		t.Fatalf("the projects screen carries %d of %d projects on a page, want %d (the %d-row directory budget less add-project, the way up, back and the two paging controls)",
			carried, total, projectsEntriesPaginated, directoryRowsBudget)
	}
	if len(rows) > directoryRowsBudget {
		t.Fatalf("the projects screen puts %d rows on a directory screen that carries %d", len(rows), directoryRowsBudget)
	}
}

// TestADirectoryKeyboardIsNotReportedOverItsOwnBudget is the half that must stay true once the column grows: the
// journal the reader reads for a dead button must not fill with a report about a picker that is simply longer than
// a menu. It passes before the change as well - no directory keyboard is longer than ten rows yet - and it is kept
// as the guard that the longer column is measured against its own budget and not against the menu's ten.
func TestADirectoryKeyboardIsNotReportedOverItsOwnBudget(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	root, _, _ := directoryFixtureWith(t, 40, 0)
	b, ft := listingBot(t, root)
	if err := b.SendDirBrowser(context.Background(), 42, root, nil); err != nil {
		t.Fatalf("the picker failed: %v", err)
	}
	rows := sentListingKeyboard(t, ft)
	if len(rows) < 20 {
		t.Fatalf("the keyboard this reading is about carries %d rows, too short to measure a directory budget at all: the row this change gives a directory screen is %d entries of %d", len(rows), pickerEntriesPaginated, 40)
	}
	if line := journalLine(buf.String(), "keyboard keyboard_shape"); line != "" {
		t.Fatalf("a directory keyboard of %d rows is reported against the wrong budget: %s", len(rows), line)
	}
}

// listingEntriesOfTheDirectory counts the controls of a file listing that name an entry of the directory. The
// way back to the parent is a directory control like the entries are, so it is named out: it is a row the screen
// spends on itself, not an entry of the directory.
func listingEntriesOfTheDirectory(t *testing.T, rows [][]map[string]any, b *Bot) []string {
	t.Helper()
	up := Sentence(DirUp)
	out := []string{}
	for _, row := range rows {
		for _, button := range row {
			if label, _ := button["text"].(string); label == up {
				continue
			}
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

// containsName answers whether a name list holds one name.
func containsName(names []string, want string) bool {
	for _, name := range names {
		if name == want {
			return true
		}
	}
	return false
}
