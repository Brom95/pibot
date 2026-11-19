package telegram

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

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
	entries, err := os.ReadDir(dir)
	if err != nil {
		return b.Send(ctx, chatID, Failure(FailedReadDirectory, err.Error()))
	}

	dirs := []string{}
	files := []string{}
	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())
		if entry.IsDir() {
			dirs = append(dirs, path)
			continue
		}
		files = append(files, path)
	}
	sortDirs(dirs)
	sortDirs(files)

	rows := []Row{}
	for _, d := range dirs {
		rows = append(rows, Row{Button{
			Text:         Folder(filepath.Base(d)),
			CallbackData: FileDirActionCallback(b.dirKeys().KeyFor(d)),
			StylePrimary: false,
		}})
	}
	for _, f := range files {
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
	return b.drawMenuScreen(ctx, cb, chatID, Sentence(FileListing), rows)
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
