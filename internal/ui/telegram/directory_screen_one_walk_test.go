// Row 1.2 of one-directory-screen-for-files-and-projects. The file listing and the project-choice browser walk the same
// directory twice today: file_listing.go reads the entries, skips a link that leaves, splits dirs and files, sorts both
// and pages them; bot.go's SendDirBrowser reads the entries again, keeps only the directories, sorts them and pages
// nothing. The reader's framing of the merge (2026-11-19): one functionality, with the separate files simply not shown
// in the project mode. What has to agree after the merge is the order of entries, the key each entry travels on, and one
// arithmetic for what a keyboard carries; what stays per screen is which rows it spends on its own controls.
package telegram

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// directoryFixtureWith makes a directory holding dirs subdirectories named d01... and files named f01..., and answers
// the names in alphabetical order - the one order both directory screens now answer in (row 1.1 of
// the-directory-screens-sort-alphabetically-and-follow-symlinks).
func directoryFixtureWith(t *testing.T, dirs, files int) (string, []string, []string) {
	t.Helper()
	root := t.TempDir()
	dirNames := []string{}
	for i := 1; i <= dirs; i++ {
		name := fmt.Sprintf("d%02d", i)
		if err := os.Mkdir(filepath.Join(root, name), 0o755); err != nil {
			t.Fatalf("cannot make the fixture: %v", err)
		}
		dirNames = append(dirNames, name)
	}
	fileNames := []string{}
	for i := 1; i <= files; i++ {
		name := fmt.Sprintf("f%02d.txt", i)
		if err := os.WriteFile(filepath.Join(root, name), []byte("x"), 0o644); err != nil {
			t.Fatalf("cannot write the fixture: %v", err)
		}
		fileNames = append(fileNames, name)
	}
	return root, dirNames, fileNames
}

// directoryOrder answers, in draw order, the directories a keyboard names as entries of its own listing. The
// action prefix is the screen's own: "files" for the file screen, "dir" for the project-choice screen, so a control
// the screen spends on something else (the row back to the parent, the row that makes a project of a directory) is
// not counted as an entry.
func directoryOrder(t *testing.T, rows [][]map[string]any, b *Bot, action string) []string {
	t.Helper()
	out := []string{}
	for _, row := range rows {
		for _, button := range row {
			data, ok := button["callback_data"].(string)
			if !ok || !strings.HasPrefix(data, "nav:action:"+action+":") {
				continue
			}
			key := callbackKey(data)
			if key == "" {
				continue
			}
			if path, ok := b.dirKeys().Resolve(key); ok {
				out = append(out, filepath.Base(path))
			}
		}
	}
	return out
}

// directoryKeys answers the key each directory travels on, as the bridge issued it.
func directoryKeys(t *testing.T, rows [][]map[string]any, b *Bot, action string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, row := range rows {
		for _, button := range row {
			data, ok := button["callback_data"].(string)
			if !ok || !strings.HasPrefix(data, "nav:action:"+action+":") {
				continue
			}
			key := callbackKey(data)
			if key == "" {
				continue
			}
			if path, ok := b.dirKeys().Resolve(key); ok {
				out[filepath.Base(path)] = key
			}
		}
	}
	return out
}

// fileRowLabels answers the labels of the controls that name a file by the key the bridge issued for it.
func fileRowLabels(t *testing.T, rows [][]map[string]any, b *Bot) []string {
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
			if _, ok := b.fileKeys().Resolve(key); ok {
				if label, ok := button["text"].(string); ok {
					out = append(out, label)
				}
			}
		}
	}
	return out
}

// TestBothDirectoryScreensWalkTheSameDirectoryTheSameWay is the merge stated as an answer: one directory, answered
// through the file screen and through the project-choice screen, comes back with the same directories in the same order
// and carried by the same keys. It also names what each screen keeps to itself: the project screen shows no files and
// keeps its choose and create controls, the file screen shows files and names their sizes.
func TestBothDirectoryScreensWalkTheSameDirectoryTheSameWay(t *testing.T) {
	root, dirNames, fileNames := directoryFixtureWith(t, 3, 2)
	b, ft := listingBot(t, root)

	if err := b.SendFileListing(context.Background(), 42, root, nil); err != nil {
		t.Fatalf("the file listing failed: %v", err)
	}
	fileRows := sentListingKeyboard(t, ft)
	fileOrder := directoryOrder(t, fileRows, b, "files")
	fileKeys := directoryKeys(t, fileRows, b, "files")

	if err := b.SendDirBrowser(context.Background(), 42, root, nil); err != nil {
		t.Fatalf("the project browser failed: %v", err)
	}
	browserRows := sentListingKeyboard(t, ft)
	browserOrder := directoryOrder(t, browserRows, b, "dir")
	browserKeys := directoryKeys(t, browserRows, b, "dir")

	if strings.Join(fileOrder, ",") != strings.Join(dirNames, ",") {
		t.Fatalf("the file screen does not answer the fixture's directories in the order the bridge sorts them: wanted %q, got %q", strings.Join(dirNames, ","), strings.Join(fileOrder, ","))
	}
	if strings.Join(browserOrder, ",") != strings.Join(dirNames, ",") {
		t.Fatalf("the project browser does not answer the fixture's directories in the order the bridge sorts them: wanted %q, got %q", strings.Join(dirNames, ","), strings.Join(browserOrder, ","))
	}
	if strings.Join(browserOrder, ",") != strings.Join(fileOrder, ",") {
		t.Fatalf("the two screens answer the same directory in different orders: the file screen %q, the project screen %q", strings.Join(fileOrder, ","), strings.Join(browserOrder, ","))
	}
	for _, name := range dirNames {
		if fileKeys[name] == "" || fileKeys[name] != browserKeys[name] {
			t.Fatalf("the directory %q travels on different keys in the two screens: file screen %q, project screen %q", name, fileKeys[name], browserKeys[name])
		}
	}

	if labels := fileRowLabels(t, browserRows, b); len(labels) > 0 {
		t.Fatalf("the project-choice screen shows files, which the reader asked it not to: %q", strings.Join(labels, ", "))
	}
	browserLabels := strings.Join(buttonLabels(browserRows), " | ")
	if !strings.Contains(browserLabels, Sentence(DirChoose)) || !strings.Contains(browserLabels, Sentence(DirCreate)) {
		t.Fatalf("the project-choice screen lost the controls that make a project of a directory: labels %q", browserLabels)
	}
	fileLabels := fileRowLabels(t, fileRows, b)
	if len(fileLabels) != len(fileNames) {
		t.Fatalf("the file screen names %d file controls where the fixture holds %d files: %q", len(fileLabels), len(fileNames), strings.Join(fileLabels, ", "))
	}
	for _, label := range fileLabels {
		if !strings.Contains(label, " B") {
			t.Fatalf("a file control names no size for the reader to choose with: %q", label)
		}
	}
}

// TestProjectBrowserPagesAWideDirectoryAtTheScreenRule is the second half of one walk: a directory wider than one
// keyboard has to be answered by a page, with the same screen rule the file listing already obeys. Today the browser
// puts every directory on one keyboard and offers no way to continue, which is both over the screen's budget and short
// of the reader's reach.
func TestProjectBrowserPagesAWideDirectoryAtTheScreenRule(t *testing.T) {
	// Two directories over what one page of the picker carries (DirectoryMaxRows less its own controls).
	wide := DirectoryMaxRows + 2
	root, dirNames, _ := directoryFixtureWith(t, wide, 0)
	b, ft := listingBot(t, root)

	if err := b.SendDirBrowser(context.Background(), 42, root, nil); err != nil {
		t.Fatalf("the project browser failed: %v", err)
	}
	rows := sentListingKeyboard(t, ft)
	first := directoryOrder(t, rows, b, "dir")
	data, labels := pageControlData(rows)
	t.Logf("the project browser carried %d keyboard rows on a screen of %d, %d directory control(s), %d continuation control(s); directories in the fixture: %d",
		len(rows), DirectoryMaxRows, len(first), len(data), wide)
	if len(rows) > DirectoryMaxRows {
		t.Fatalf("the project browser puts %d rows on a keyboard that carries %d: the tail of the directory has no room and no page to be shown on", len(rows), DirectoryMaxRows)
	}
	if len(data) == 0 {
		t.Fatalf("the project browser carries %d of %d directories and offers no control to continue with: %d directories are out of the reader's reach (labels %v)",
			len(first), wide, wide-len(first), labels)
	}
	seen := map[string]bool{}
	addNames := func(names []string) {
		for _, name := range names {
			seen[name] = true
		}
	}
	addNames(first)
	// Walking the browser means following its own Next control until it stops bringing new directories: a page
	// that repeats what the reader already saw is the end of the walk, and a walk that stops short leaves
	// directories out of his reach.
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
		before := len(seen)
		addNames(directoryOrder(t, currentRows, b, "dir"))
		if len(seen) == before {
			break
		}
	}
	missing := []string{}
	for _, name := range dirNames {
		if !seen[name] {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		t.Fatalf("walking the project browser across its pages reaches %d of %d directories; never reached: %q", len(seen), wide, strings.Join(missing, ", "))
	}
}

// TestFileScreenBelowItsProjectRootPaysForItsOwnRow keeps the merged screen inside the keyboard the transport carries.
// A listing below the project root spends one row on the way back to the parent (row 1.1), and a listing that paginates
// spends two more on Prev and Next: the entries it shows has to shrink by what the screen spends on itself.
func TestFileScreenBelowItsProjectRootPaysForItsOwnRow(t *testing.T) {
	wide := 2*DirectoryMaxRows - 2
	root, _, _ := directoryFixtureWith(t, 1, 0)
	walked := filepath.Join(root, "d01")
	for i := 1; i <= wide; i++ {
		if err := os.Mkdir(filepath.Join(walked, fmt.Sprintf("d%02d", i)), 0o755); err != nil {
			t.Fatalf("cannot make the fixture: %v", err)
		}
	}
	b, ft := listingBot(t, root)

	if err := b.SendFileListing(context.Background(), 42, root, nil); err != nil {
		t.Fatalf("the file listing of the project root failed: %v", err)
	}
	into, ok := controlForEntry(t, sentListingKeyboard(t, ft), b, walked)
	if !ok {
		t.Fatalf("the listing of the project root offers no control for %q", walked)
	}
	if err := pressListing(b, into); err != nil {
		t.Fatalf("the press into the subdirectory failed: %v", err)
	}
	rows := pressedListingKeyboard(t, ft)
	entries := listedEntries(t, rows, b)
	nextControls, _ := pageControlData(rows)
	t.Logf("a file listing below its project root carried %d keyboard rows on a screen of %d: %d entries, %d continuation control(s), plus the row back to the parent",
		len(rows), DirectoryMaxRows, len(entries), len(nextControls))
	if len(rows) > DirectoryMaxRows {
		t.Fatalf("a file listing below its project root puts %d rows on a keyboard that carries %d: the row it spends on the way back to the parent was not paid for by fewer entries", len(rows), DirectoryMaxRows)
	}
	// The second page is where the row shows its price: a full page of entries plus Prev, Next and the row back
	// to the parent is one row over the keyboard when the page was cut without counting that row.
	next := ""
	for _, row := range rows {
		for _, button := range row {
			if button["text"] == "➡" {
				next, _ = button["callback_data"].(string)
			}
		}
	}
	if next == "" {
		t.Fatalf("a file listing of %d entries below its project root offers no control to continue with: %d entries are out of the reader's reach", wide, wide-len(listedEntries(t, rows, b)))
	}
	if err := pressListing(b, next); err != nil {
		t.Fatalf("the press on the continuation control failed: %v", err)
	}
	secondRows := pressedListingKeyboard(t, ft)
	t.Logf("the second page of that listing carried %d keyboard rows on a screen of %d: %d entries plus the row back to the parent and both paging controls",
		len(secondRows), DirectoryMaxRows, len(listedEntries(t, secondRows, b)))
	if len(secondRows) > DirectoryMaxRows {
		t.Fatalf("the second page of a file listing below its project root puts %d rows on a keyboard that carries %d: the row for the parent was counted only after the page was cut", len(secondRows), DirectoryMaxRows)
	}
}

// TestDirectoryScreensAnswerOneAlphabeticalList is the order the reader asked for on 2026-12-09: «В списке выбора файла/директории они должны
// быть отсортированы по алфавиту». The entries of one directory come in one alphabetical list, directories and files together, and the order
// reads names the way a reader reads them - without case counting, because byte order puts every uppercase name before every lowercase one.
// The project-choice screen answers the same directories in the same order.
func TestDirectoryScreensAnswerOneAlphabeticalList(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"Beta-dir", "gamma-dir"} {
		if err := os.Mkdir(filepath.Join(root, name), 0o755); err != nil {
			t.Fatalf("cannot make the fixture directory %q: %v", name, err)
		}
	}
	for _, name := range []string{"alpha.txt", "zeta.txt"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("x"), 0o644); err != nil {
			t.Fatalf("cannot write the fixture file %q: %v", name, err)
		}
	}
	b, ft := listingBot(t, root)

	if err := b.SendFileListing(context.Background(), 42, root, nil); err != nil {
		t.Fatalf("the file listing failed: %v", err)
	}
	got := strings.Join(listedEntries(t, sentListingKeyboard(t, ft), b), ",")
	want := "alpha.txt,Beta-dir,gamma-dir,zeta.txt"
	if got != want {
		t.Fatalf("the file screen does not answer the fixture in one alphabetical order: wanted %q, got %q", want, got)
	}

	if err := b.SendDirBrowser(context.Background(), 42, root, nil); err != nil {
		t.Fatalf("the project browser failed: %v", err)
	}
	dirs := strings.Join(directoryOrder(t, sentListingKeyboard(t, ft), b, "dir"), ",")
	if dirs != "Beta-dir,gamma-dir" {
		t.Fatalf("the project browser does not answer the fixture's directories in the same order: wanted %q, got %q", "Beta-dir,gamma-dir", dirs)
	}
}
