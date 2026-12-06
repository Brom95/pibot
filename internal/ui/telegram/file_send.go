// A press on a file control of a file listing brings the file itself. Row 3.1 of
// files-travel-between-the-chat-and-the-project: the key the control carries resolves through the mapping that
// issued it, the file is uploaded under the name it has on disk, and the journal records what left the machine,
// with its size. The send budget is row 3.2's, and holding the send inside the project the chat works in is row
// 3.3's; this file is the path a press takes, not the guards around it.
package telegram

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/brom/pibot/internal/telegram"
)

// sendFileFromKey answers the press. The key is resolved through the file-key mapping, which is the mapping the
// listing drew its controls from: a key it never handed out names no file the reader was shown, so the press is
// refused and nothing is uploaded. That is also the shape that keeps a crafted callback_data from reaching a
// file the reader never asked for.
func (b *Bot) sendFileFromKey(ctx context.Context, cb *telegram.TelegramCallbackQuery, key string) error {
	path, ok := b.fileKeys().Resolve(key)
	if !ok {
		log.Printf("pibot: file key %q is not one this bridge handed out: press refused chat=%d data=%q", key, cb.Message.Chat.ID, cb.Data)
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Sentence(FailedUnofferedFileKey), "", nil)
	}

	// The listing is a moment old. A file that no longer stands where it was seen is named as gone rather than
	// uploaded from what the bridge remembers: a document made of remembered bytes would be a claim about the
	// project that the project does not back.
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf("pibot: file key %q names %q, which is no longer in the project: no document sent chat=%d", key, path, cb.Message.Chat.ID)
			return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Sentence(FileGoneSinceListing), "", nil)
		}
		log.Printf("pibot: file key %q names %q, which the bridge cannot stat: no document sent chat=%d: %v", key, path, cb.Message.Chat.ID, err)
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Failure(FailedReadNamedFile, err.Error()), "", nil)
	}

	// The send is held inside the project the pressing chat works in (row 3.3 of
	// files-travel-between-the-chat-and-the-project). Two things follow. A key issued while listing one
	// project, replayed by a chat that works in another, names a file that chat never chose: it is refused. And
	// the path is resolved through its links before the check, so a link inside the project that leads out of
	// it cannot be sent either - which is also why the listing does not offer such a link in the first place.
	root := b.CurrentProject(cb.Message.Chat.ID)
	if root == "" {
		log.Printf("pibot: file key %q pressed by chat %d that works in no project: no document sent", key, cb.Message.Chat.ID)
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Sentence(FileNoProject), "", nil)
	}
	resolved, linkErr := filepath.EvalSymlinks(path)
	if linkErr != nil {
		log.Printf("pibot: file key %q names %q, whose link cannot be resolved: no document sent chat=%d: %v", key, path, cb.Message.Chat.ID, linkErr)
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Sentence(FileGoneSinceListing), "", nil)
	}
	if !staysInside(root, resolved) {
		log.Printf("pibot: file key %q names %q, which lies outside the project %q that chat %d works in: no document sent", key, resolved, root, cb.Message.Chat.ID)
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID,
			fmt.Sprintf(Sentence(FileSendOutsideProject), filepath.Base(path), root), "", nil)
	}

	// The budget is the transport's, stated where the transport speaks for the Bot API. A file over it is refused
	// before any byte is uploaded: the reader hears the two numbers that explain the refusal, the file's size and
	// the ceiling, rather than learning the size from whatever the Bot API answers to an upload it will reject. A
	// file exactly at the ceiling goes: the budget is the limit the transport carries, not a margin kept under it.
	if size := info.Size(); size > int64(telegram.DocumentSendMaxBytes) {
		log.Printf("pibot: file send refused chat=%d key=%q name=%q path=%q size=%d budget=%d: above the send budget the transport declares", cb.Message.Chat.ID, key, filepath.Base(path), path, size, telegram.DocumentSendMaxBytes)
		answer := fmt.Sprintf(Sentence(FileOverSendBudget), filepath.Base(path), sizeInBytesWords(size),
			sizeInBytesWords(int64(telegram.DocumentSendMaxBytes)), path)
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, answer, "", nil)
	}

	// The name the document carries is the name the file has on disk. A document named after anything else
	// cannot be put back where it came from, which is what the reader does with it next. The type is stated as
	// a stream of bytes because the bridge has not looked inside a project file to guess one, and the transport
	// writes the type it is handed into the multipart part: an empty type would be a part header with no value.
	if sendErr := b.tg.SendDocumentFromPath(ctx, cb.Message.Chat.ID, path, filepath.Base(path), "application/octet-stream", ""); sendErr != nil {
		log.Printf("pibot: document send of %q (%d bytes) to chat %d refused: %v", path, info.Size(), cb.Message.Chat.ID, sendErr)
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Failure(FailedSendDocument, sendErr.Error()), "", nil)
	}
	// The journal line is where a later reading of the chat answers what left the machine: the file, its size,
	// and the key the reader pressed for it.
	log.Printf("pibot: file sent chat=%d key=%q name=%q path=%q size=%d", cb.Message.Chat.ID, key, filepath.Base(path), path, info.Size())
	return nil
}
