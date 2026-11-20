package telegram

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/brom/pibot/internal/telegram"
)

// SendFileListing answers the bridge's own file command, and a press on a directory control of an earlier
// listing, with the entries of one project directory. Directories go first and in name order, then files,
// and each file names its own size - the reader chooses with the size in front of him, because the transport's
// send budget (telegram.DocumentSendMaxBytes) is what decides whether a press can bring the file at all, and
// row 3.2 refuses a file above it before any byte is uploaded.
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
func (b *Bot) SendFileListingPage(ctx context.Context, chatID int64, dir string, page int, cb *telegram.TelegramCallbackQuery) error {
	// A directory this chat never had is not a directory that failed to read. Row 2.3 of
	// files-travel-between-the-chat-and-the-project: the answer names the absent project, and it carries no
	// controls, because a listing of nothing is a screen of dead buttons.
	if dir == "" {
		return b.Send(ctx, chatID, Sentence(FileNoProject))
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return b.Send(ctx, chatID, Failure(FailedReadDirectory, err.Error()))
	}

	dirs := []string{}
	files := []string{}
	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())
		// A link is offered only when where it leads stays inside the directory being listed. A control is a
		// request the bridge will honour, so a link out of the project would be a control asking for a file the
		// reader never chose by opening that project (row 3.3 of files-travel-between-the-chat-and-the-project).
		// The entry is named in the journal, because a file the reader expected and was not given a control for
		// is a fact worth reading back.
		if entry.Type()&os.ModeSymlink != 0 {
			target, linkErr := filepath.EvalSymlinks(path)
			if linkErr != nil || !staysInside(dir, target) {
				log.Printf("pibot: file listing of %q named the entry %q but offered no control: it links to %q, which is outside the listed directory (link error: %v)", dir, entry.Name(), target, linkErr)
				continue
			}
		}
		if entry.IsDir() {
			dirs = append(dirs, path)
			continue
		}
		files = append(files, path)
	}
	sortDirs(dirs)
	sortDirs(files)

	// The two halves of a directory are one list before any page is cut: directories in name order, then
	// files. The page size is the screen rule's (pagination.go), not a number invented here, and the page break
	// falls between entries rather than through a category, so what the reader walks is the directory in one
	// order across its listings.
	all := []string{}
	all = append(all, dirs...)
	all = append(all, files...)
	p, perPage := FileListingPagination(len(all), page)
	start := min((p.Page-1)*perPage, len(all))
	end := min(start+perPage, len(all))
	onPage := map[string]bool{}
	for _, entry := range all[start:end] {
		onPage[entry] = true
	}

	rows := []Row{}
	for _, d := range dirs {
		if !onPage[d] {
			continue
		}
		rows = append(rows, Row{Button{
			Text:         Folder(filepath.Base(d)),
			CallbackData: FileDirActionCallback(b.dirKeys().KeyFor(d)),
			StylePrimary: false,
		}})
	}
	for _, f := range files {
		if !onPage[f] {
			continue
		}
		size := int64(-1)
		if info, statErr := os.Stat(f); statErr == nil {
			size = info.Size()
		}
		rows = append(rows, Row{Button{
			Text:         fmt.Sprintf("%s %s", filepath.Base(f), fileSizeWords(size)),
			CallbackData: FileSendActionCallback(b.fileKeys().KeyFor(f)),
			StylePrimary: false,
		}})
	}
	// The way back out. A listing the reader walked into answers with the control that goes to its parent - the
	// control the project browser has carried all along and this screen never did (row 1.1 of
	// one-directory-screen-for-files-and-projects, the reader's dead end of 2026-11-19). The file mode keeps the
	// boundary row 3.3 set for sending a file: the walk stops at the project this chat works in, so at that root no
	// control names its parent and the reader is never offered a directory he did not choose.
	if root := b.CurrentProject(chatID); root != "" {
		resolvedRoot, rootErr := filepath.EvalSymlinks(filepath.Clean(root))
		if rootErr != nil {
			resolvedRoot = filepath.Clean(root)
		}
		resolvedDir, dirErr := filepath.EvalSymlinks(filepath.Clean(dir))
		if dirErr != nil {
			resolvedDir = filepath.Clean(dir)
		}
		if staysInside(resolvedRoot, resolvedDir) && resolvedDir != resolvedRoot {
			rows = append(rows, Row{Button{
				Text:         Sentence(DirUp),
				CallbackData: FileDirActionCallback(b.dirKeys().KeyFor(filepath.Dir(resolvedDir))),
				StylePrimary: true,
			}})
		}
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
	return b.drawMenuScreen(ctx, cb, chatID, text, rows)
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
