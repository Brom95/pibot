package telegram

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/brom/pibot/internal/telegram"
)

// directoryEntry is one entry of a directory screen: the path as the walk met it, the path its link resolves to,
// and the kind the resolved target has. The kind comes from where the entry resolves and not from the entry
// itself: entry.IsDir() is false for every symlink, which is why a link to a directory used to arrive among the
// files and could never be navigated (the-directory-screens-sort-alphabetically-and-follow-symlinks).
type directoryEntry struct {
	path     string
	resolved string
	isDir    bool
}

// SendFileListing answers the bridge's own file command, and a press on a directory control of an earlier
// listing, with the entries of one project directory. The entries come in one alphabetical list, directories and
// files together, and each file names its own size - the reader chooses with the size in front of him, because the
// transport's send budget (telegram.DocumentSendMaxBytes) is what decides whether a press can bring the file at
// all, and row 3.2 refuses a file above it before any byte is uploaded.
//
// Every entry is carried by a key this interface issued, the rule row 12.5 set for a directory control and
// requirement 125 of this spec states. A directory entry carries a DirKeys key and opens that directory
// (HandleNavAction case "files"); a file entry carries a FileKeys key, and the send that key resolves back to
// arrives in row 3.1. No path rides on a button: one button carries telegram.CallbackDataMaxBytes bytes.
func (b *Bot) SendFileListing(ctx context.Context, chatID int64, dir string, cb *telegram.TelegramCallbackQuery) error {
	return b.SendFileListingPage(ctx, chatID, dir, 1, cb)
}

// SendFileListingPage answers the same listing at a chosen page. A directory wider than the screen's row budget
// is not cut short: the reader is shown a page and given a control that continues the listing (row 2.2 of
// files-travel-between-the-chat-and-the-project), and the page control names its directory by the key this
// bridge issued for it, the way a directory control does - so a press lands on the directory whose listing the
// reader is walking, and a directory no listing ever showed is refused rather than read.
//
// The screen offers what its press will honour (the reader's tap «through any links», 2026-12-09): offeredEntry
// states the rule each kind is held to, and every entry the screen skips is named in the journal.
func (b *Bot) SendFileListingPage(ctx context.Context, chatID int64, dir string, page int, cb *telegram.TelegramCallbackQuery) error {
	// A directory this chat never had is not a directory that failed to read. Row 2.3 of
	// files-travel-between-the-chat-and-the-project: the answer names the absent project, and it carries no
	// controls, because a listing of nothing is a screen of dead buttons.
	if dir == "" {
		return b.Send(ctx, chatID, Sentence(FileNoProject))
	}
	// The one walk both directory screens go through, in the one alphabetical order (row 1.1 of
	// the-directory-screens-sort-alphabetically-and-follow-symlinks).
	entries, err := directoryEntries(dir)
	if err != nil {
		return b.Send(ctx, chatID, Failure(FailedReadDirectory, err.Error()))
	}

	// What the screen offers is what its press will honour, so each entry of the walk is kept by the rule its kind
	// is held to (offeredEntry). Every entry the screen skips is named in the journal inside that rule.
	root := b.CurrentProject(chatID)
	resolvedRoot := ""
	if root != "" {
		resolvedRoot = resolvedOf(root)
	}
	all := []directoryEntry{}
	for _, e := range entries {
		if offeredEntry(dir, root, resolvedRoot, e) {
			all = append(all, e)
		}
	}

	// What the screen spends on itself, counted before the page is cut: a listing below the project this chat
	// works in pays one row for the way back to the parent, a listing at that root pays none. The page is then cut
	// at what the rows leave over, so the screen never puts more on a keyboard than the transport carries (row 1.2).
	parent, showUp := b.parentOfListing(chatID, dir)
	ownRows := 0
	if showUp {
		ownRows = 1
	}
	p, perPage := DirectoryPagination(len(all), page, ownRows)
	start := min((p.Page-1)*perPage, len(all))
	end := min(start+perPage, len(all))

	rows := []Row{}
	for _, e := range all[start:end] {
		if e.isDir {
			rows = append(rows, Row{Button{
				Text:         Folder(filepath.Base(e.path)),
				CallbackData: FileDirActionCallback(b.dirKeys().KeyFor(e.path)),
				StylePrimary: false,
			}})
			continue
		}
		size := int64(-1)
		if info, statErr := os.Stat(e.path); statErr == nil {
			size = info.Size()
		}
		rows = append(rows, Row{Button{
			Text:         fmt.Sprintf("%s %s", filepath.Base(e.path), fileSizeWords(size)),
			CallbackData: FileSendActionCallback(b.fileKeys().KeyFor(e.path)),
			StylePrimary: false,
		}})
	}
	// The way back out. A listing the reader walked into answers with the control that goes to its parent - the
	// control the project browser has carried all along and this screen never did (row 1.1 of
	// one-directory-screen-for-files-and-projects, the reader's dead end of 2026-11-19). The row is offered only
	// below the project this chat works in, which is the boundary row 3.3 set for sending a file out of a project.
	if showUp {
		rows = append(rows, Row{Button{
			Text:         Sentence(DirUp),
			CallbackData: FileDirActionCallback(b.dirKeys().KeyFor(parent)),
			StylePrimary: true,
		}})
	}

	text := Sentence(FileListing)
	if p.HasPagination() {
		// The heading names which entries of the directory this listing carries and how many it holds in all. A
		// listing that names no total cannot be told apart from one that lost a tail.
		text = fmt.Sprintf("%s %d-%d of %d", text, start+1, end, len(all))
		rows = append(rows, PaginationRows(p, func(pg int) string {
			return PageCallback(ScreenFileListing, b.dirKeys().KeyFor(dir), pg)
		}, nil)...)
	}
	// Row 1.3 of the-directory-picker-walks-deeper-and-names-where-it-is: the listing names the directory it
	// lists, not only that it lists something.
	text = text + "\n" + directoryHereLine(dir)
	// The file listing is drawn on the directory column too (layout.go's DirectoryMaxRows), the budget its page
	// size was cut from.
	return b.drawMenuScreen(ctx, cb, chatID, text, rows, DirectoryMaxRows)
}

// offeredEntry answers whether the file screen offers this entry as a control - what its press will honour, the
// reader's tap «through any links» of 2026-12-09. A directory entry is offered unless pressing it would be
// refused: a link that leads above the project the chat works in is refused on press (HandleNavAction case
// "files"), so it is not offered. A file entry is offered only where the send will be honoured, the file standing
// inside the project the pressing chat works in - the same predicate the send itself checks - so a file the send
// would refuse carries no control that would be dead. Every entry the screen skips is named in the journal,
// because an entry the reader expected and was given no control for is a fact worth reading back.
func offeredEntry(dir, root, resolvedRoot string, e directoryEntry) bool {
	if e.isDir {
		if root != "" && liesAbove(resolvedRoot, e.resolved) {
			log.Printf("pibot: file listing of %q named the entry %q but offered no control: it leads to %q, which is above the project %q the chat works in", dir, filepath.Base(e.path), e.resolved, root)
			return false
		}
		return true
	}
	// A chat that works in no project is refused before the file is read, and the file command itself answers that
	// such a chat has no files to show, so a listing drawn for it is a degenerate screen the reader never reaches
	// through the command - it offers the entries the walk met.
	if root == "" {
		return true
	}
	if !staysInside(root, e.resolved) {
		log.Printf("pibot: file listing of %q named the entry %q but offered no control: it leads to %q, which is outside the project %q the chat works in", dir, filepath.Base(e.path), e.resolved, root)
		return false
	}
	return true
}

// directoryEntries answers the entries of one directory in the one order every directory screen of the bridge
// uses: one alphabetical list by base name, case not counted (row 1.1 of
// the-directory-screens-sort-alphabetically-and-follow-symlinks). It is the one walk both screens go through: the
// file listing takes the entries as they come, the project-choice browser takes the directories and leaves the
// files out of its answer, which is the reader's own description of the merge - one functionality, with the
// separate files simply not shown in the project mode (his word of 2026-11-19).
//
// A link is classified by where it resolves: a directory target is a directory entry and a file target is a file
// entry, because entry.IsDir() is false for every symlink - a link to a directory used to arrive among the files
// and could never be navigated. The walk carries no containment; each screen offers what its press will honour
// (SendFileListingPage and SendDirBrowserPage), and the reader's tap «through any links» of 2026-12-09 lets a link
// lead outside the project and be navigated. A link that resolves to nothing is skipped and named in the journal,
// because no control can honour it.
func directoryEntries(dir string) ([]directoryEntry, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := []directoryEntry{}
	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())
		// The kind comes from where the entry resolves: os.Stat follows a link, so a link to a directory is a
		// directory and a link to a file is a file. An entry that no longer stands - a broken link - is skipped and
		// named, because no control can honour it.
		info, statErr := os.Stat(path)
		if statErr != nil {
			log.Printf("pibot: file listing of %q named the entry %q but offered no control: the entry could not be read (stat error: %v)", dir, entry.Name(), statErr)
			continue
		}
		resolved := path
		if entry.Type()&os.ModeSymlink != 0 {
			if target, linkErr := filepath.EvalSymlinks(path); linkErr == nil {
				resolved = target
			}
		}
		out = append(out, directoryEntry{path: path, resolved: resolved, isDir: info.IsDir()})
	}
	sort.SliceStable(out, func(i, j int) bool {
		return strings.ToLower(filepath.Base(out[i].path)) < strings.ToLower(filepath.Base(out[j].path))
	})
	return out, nil
}

// resolvedOf answers the path a link chain resolves to, falling back to the cleaned path when the links cannot be
// resolved. The screens compare resolved paths against a resolved project root, so both sides are resolved the
// same way before they are compared.
func resolvedOf(path string) string {
	if resolved, err := filepath.EvalSymlinks(filepath.Clean(path)); err == nil {
		return resolved
	}
	return filepath.Clean(path)
}

// liesAbove answers whether a resolved path is a proper ancestor of a resolved directory - the directory a press
// names lies above the project the chat works in. The project root itself is not above it: a link that leads to
// the project root is the project, and stays inside. This is the one directory boundary the file screen holds on
// press (HandleNavAction case "files"): a directory above the project is refused, and the listing does not offer a
// control that would be refused.
func liesAbove(resolvedRoot, resolvedPath string) bool {
	return resolvedPath != resolvedRoot && strings.HasPrefix(resolvedRoot, resolvedPath+string(os.PathSeparator))
}

// parentOfListing answers the directory a file listing goes back to, and whether that row is offered at all. The
// file mode walks inside the project this chat works in and no further - the boundary row 3.3 set for sending a
// file out of a project - so at the project root there is no row, and the reader is never offered a directory he
// did not choose. The paths are resolved through their links first, the way a send resolves before it checks.
func (b *Bot) parentOfListing(chatID int64, dir string) (string, bool) {
	root := b.CurrentProject(chatID)
	if root == "" {
		return "", false
	}
	resolvedRoot := resolvedOf(root)
	resolvedDir := resolvedOf(dir)
	if !staysInside(resolvedRoot, resolvedDir) || resolvedDir == resolvedRoot {
		return "", false
	}
	return filepath.Dir(resolvedDir), true
}

// staysInside answers whether a resolved path sits at or below a resolved directory. The directory itself is
// resolved first: a project reached through a link is still that directory, and comparing an unresolved prefix
// against a resolved target would refuse files that genuinely belong there.
func staysInside(dir, resolvedPath string) bool {
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		root = filepath.Clean(dir)
	}
	clean := filepath.Clean(resolvedPath)
	if clean == root {
		return true
	}
	return strings.HasPrefix(clean, root+string(os.PathSeparator))
}

// sizeInBytesWords states a size twice: in the units a file listing quotes, and in bytes. The bytes are there
// because a reader comparing two rounded numbers cannot see how far apart they are, and the refusal of a file
// over the send budget quotes both.
func sizeInBytesWords(n int64) string {
	return fmt.Sprintf("%s (%d B)", fileSizeWords(n), n)
}

// fileSizeWords names a size the way the reader reads it in a listing: bytes under one kibibyte, one decimal
// above it. The units are 1024-based, which is the reading this machine's transport budgets take as well
// (the note at internal/telegram/limits.go says why that reading is stated rather than measured), so a
// listing and a refusal about the same file quote sizes that can be compared. A size the bridge could not
// read - the file went away between the listing and the stat - arrives as unknown rather than as zero,
// because a zero in a listing is a claim about the file that the bridge does not know.
func fileSizeWords(n int64) string {
	if n < 0 {
		return "size unknown"
	}
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(1024), 0
	for m := n / 1024; m >= 1024; m /= 1024 {
		div *= 1024
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}
