// A document the reader sends comes with one control under it, and that control writes the bytes of the
// document into the project directory the chat works in. Row 4.2 of files-travel-between-the-chat-and-the-
// project: the download of his prompt lands those bytes in the temporary tree of the bridge, where an agent
// working in the project cannot read them, and only the reader decides whether a file he sent becomes part of
// that project.
//
// The press asks the transport for the document again rather than copying from the temporary file. That is not
// a wasted call: the download that carried the document into the prompt is a moment old, and the temporary tree
// is not a place a project file should later be read out of - a press arriving after a restart would answer for
// bytes the bridge no longer holds. Asking again also gives a failed download a reason the reader can hear, in
// the words the transport gave, which is what the third answer of this row asks for.
package telegram

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sync"

	"github.com/brom/pibot/internal/telegram"
)

// LandingDoc is one document a chat sent, kept so that the control offered under it can be pressed later: the
// fileID it came with, the name its sender wrote, and the chat that was shown the control.
type LandingDoc struct {
	chatID  int64
	fileID  string
	written string
}

// LandingDocs is that memory, addressed by the short key the control carries. It is the rule row 12.5 set for a
// directory control applied to a document: core.telegram.org/bots/api states of
// InlineKeyboardButton.callback_data that it is "Data to be sent in a callback query to the bot when the button
// is pressed, 1-64 bytes", and the name a sender writes for a file is bounded by nothing.
//
// Resolve answers the third way on purpose: a key this memory never handed out, or one it handed out to another
// chat, is a press to refuse. A document one chat sent is not a file another chat can place in its own project,
// and a payload a client makes up names nothing the reader was ever shown.
type LandingDocs struct {
	mu    sync.Mutex
	byKey map[string]LandingDoc
	next  int
}

// NewLandingDocs returns a memory that has seen no document yet.
func NewLandingDocs() *LandingDocs {
	return &LandingDocs{byKey: map[string]LandingDoc{}}
}

// KeyFor hands out the key of one document as a counter with a letter in front: short by construction, so the
// prefix this package glues it onto leaves the button far inside the 64 bytes it can carry.
func (r *LandingDocs) KeyFor(doc LandingDoc) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.byKey == nil {
		r.byKey = map[string]LandingDoc{}
	}
	for {
		r.next++
		candidate := fmt.Sprintf("d%d", r.next)
		if _, occupied := r.byKey[candidate]; !occupied {
			r.byKey[candidate] = doc
			return candidate
		}
	}
}

// Resolve turns a pressed key back into the document it names. The second result reports whether the key is one
// this memory handed out at all.
func (r *LandingDocs) Resolve(key string) (LandingDoc, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	doc, known := r.byKey[key]
	if !known {
		return LandingDoc{}, false
	}
	return doc, true
}

// Count is how many documents this memory holds a control for.
func (r *LandingDocs) Count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.byKey)
}

// landingDocs is this bridge's memory of the documents its chats sent. It is minted on the first document
// rather than at startup, the way fileKeys is: most chats send none, and its only job is to remember the ones
// this bridge actually offered a control for.
func (b *Bot) landingDocs() *LandingDocs {
	b.landingMu.Lock()
	defer b.landingMu.Unlock()
	if b.landingMap == nil {
		b.landingMap = NewLandingDocs()
	}
	return b.landingMap
}

// offerDocumentLanding puts one control under a document the chat sent. The control travels in a plain
// message of the bridge's own, which lands in the chat immediately under that document: the transport seam
// carries no send that both names the message it answers and wears a keyboard, and a plain send keeps this offer
// outside the rich-draft machinery that redraws the bridge's own screens.
func (b *Bot) offerDocumentLanding(ctx context.Context, msg *telegram.TelegramMessage, key, name string) {
	rows := []Row{{Button{Text: Sentence(FileLandingPut), CallbackData: FilePutActionCallback(key)}}}
	if err := b.SendMarkup(ctx, msg.Chat.ID, fmt.Sprintf(Sentence(FileLandingOffer), name), b.replyMarkup(rows)); err != nil {
		log.Printf("pibot: the control to put %q into the project was never offered to chat %d: %v", name, msg.Chat.ID, err)
	}
}

// landDocumentFromKey answers the press. The key is resolved through the memory that issued it, so a key never
// handed out, or handed out to another chat, is refused before any file is read or written.
func (b *Bot) landDocumentFromKey(ctx context.Context, cb *telegram.TelegramCallbackQuery, key string) error {
	chatID := cb.Message.Chat.ID
	doc, ok := b.landingDocs().Resolve(key)
	if !ok || doc.chatID != chatID {
		log.Printf("pibot: document key %q is not one this bridge handed out to chat %d: press refused data=%q", key, chatID, cb.Data)
		return b.tg.EditMessageTextWithMarkup(ctx, chatID, cb.Message.ID, Sentence(FailedUnofferedFileKey), "", nil)
	}

	root := b.CurrentProject(chatID)
	if root == "" {
		log.Printf("pibot: document key %q pressed by chat %d that works in no project: nothing written", key, chatID)
		return b.tg.EditMessageTextWithMarkup(ctx, chatID, cb.Message.ID, Sentence(FileNoProject), "", nil)
	}

	// The name the file lands under is the name its sender wrote, and only its last element: a sender can write a
	// path into a file_name, and this name is joined onto the project directory. Row 4.3 of
	// files-travel-between-the-chat-and-the-project settled the rest of that question: the four spellings that
	// describe no file - empty, this directory, the directory above, a bare separator - are refused by their own
	// spelling, because the parent joined onto a project is a directory the reader never chose and os.Stat on it
	// answers as a taken name it is not.
	name := filepath.Base(doc.written)
	if name == "" || name == "." || name == ".." || name == "/" {
		log.Printf("pibot: document key %q carries the name %q, which resolves to nothing usable: nothing written into %q", key, doc.written, root)
		return b.tg.EditMessageTextWithMarkup(ctx, chatID, cb.Message.ID, fmt.Sprintf(Sentence(FileLandingNoUsableName), doc.written), "", nil)
	}
	target := filepath.Join(root, name)

	// Belt beside the spelling: the landing directory is the project of the pressing chat, and no name taken from
	// a callback is allowed to land outside it. filepath.Base leaves no separator to travel with, so this check
	// answers the same question twice rather than catching what the spelling missed - and it is stated here
	// because the path the write goes to should be visibly constrained where it is built, not only two lines
	// above it.
	if !staysInside(root, target) {
		log.Printf("pibot: document key %q names %q, which would land outside the project %q that chat %d works in: nothing written", key, target, root, chatID)
		return b.tg.EditMessageTextWithMarkup(ctx, chatID, cb.Message.ID,
			fmt.Sprintf(Sentence(FileSendOutsideProject), name, root), "", nil)
	}

	// A name the project already holds is not replaced. The reader sent a document; the file standing in the
	// project is a fact of the project, and the answer names the name that stands in the way.
	if _, statErr := os.Stat(target); statErr == nil {
		log.Printf("pibot: document landing refused chat=%d key=%q name=%q: %q is already taken in %q", chatID, key, name, name, root)
		return b.tg.EditMessageTextWithMarkup(ctx, chatID, cb.Message.ID, fmt.Sprintf(Sentence(FileLandingTaken), name, root), "", nil)
	} else if !os.IsNotExist(statErr) {
		log.Printf("pibot: document landing refused chat=%d key=%q name=%q: the project cannot be read for that name: %v", chatID, key, name, statErr)
		return b.tg.EditMessageTextWithMarkup(ctx, chatID, cb.Message.ID, Failure(FailedReadNamedFile, statErr.Error()), "", nil)
	}

	// Fresh bytes, staged in a temporary file named after the key rather than after the document: two presses of
	// two documents that carry the same name then download to two places.
	staging := filepath.Join(b.cfg.TempDir, "landing", key)
	if err := os.MkdirAll(filepath.Dir(staging), 0o755); err != nil {
		log.Printf("pibot: document landing refused chat=%d key=%q: the staging directory cannot be made: %v", chatID, key, err)
		return b.tg.EditMessageTextWithMarkup(ctx, chatID, cb.Message.ID, Failure(FailedCreateDirectory, err.Error()), "", nil)
	}
	if err := b.tg.DownloadFile(ctx, doc.fileID, staging); err != nil {
		log.Printf("pibot: document landing refused chat=%d key=%q name=%q: the transport gave no bytes: %v", chatID, key, name, err)
		return b.tg.EditMessageTextWithMarkup(ctx, chatID, cb.Message.ID, Failure(FailedLandingDownload, err.Error()), "", nil)
	}
	staged, err := os.Open(staging)
	if err != nil {
		log.Printf("pibot: document landing refused chat=%d key=%q name=%q: the download answered success and left no file: %v", chatID, key, name, err)
		return b.tg.EditMessageTextWithMarkup(ctx, chatID, cb.Message.ID, Failure(FailedLandingDownload, "the download left no file to write from"), "", nil)
	}
	defer staged.Close()

	// O_EXCL is the second look at the taken name: a file that appeared between that look and this one is a file
	// the bridge did not put there, and overwriting it is not what a press asked for.
	written, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			log.Printf("pibot: document landing refused chat=%d key=%q name=%q: %q was taken between the look and the write", chatID, key, name, name)
			return b.tg.EditMessageTextWithMarkup(ctx, chatID, cb.Message.ID, fmt.Sprintf(Sentence(FileLandingTaken), name, root), "", nil)
		}
		log.Printf("pibot: document landing refused chat=%d key=%q name=%q: the project refused the new file: %v", chatID, key, name, err)
		return b.tg.EditMessageTextWithMarkup(ctx, chatID, cb.Message.ID, Failure(FailedWriteIntoProject, err.Error()), "", nil)
	}
	copied, copyErr := io.Copy(written, staged)
	closeErr := written.Close()
	if copyErr != nil {
		// Half a file in the project is worse than no file: the part that arrived is removed, and the reader is
		// told the write stopped short.
		if removeErr := os.Remove(target); removeErr != nil {
			log.Printf("pibot: the part-written file %q could not be removed after the copy failed: %v", target, removeErr)
		}
		log.Printf("pibot: document landing stopped short chat=%d key=%q name=%q after %d bytes: %v", chatID, key, name, copied, copyErr)
		return b.tg.EditMessageTextWithMarkup(ctx, chatID, cb.Message.ID, Failure(FailedWriteIntoProject, copyErr.Error()), "", nil)
	}
	if closeErr != nil {
		log.Printf("pibot: document landing stopped short chat=%d key=%q name=%q: the file could not be closed after %d bytes: %v", chatID, key, name, copied, closeErr)
		return b.tg.EditMessageTextWithMarkup(ctx, chatID, cb.Message.ID, Failure(FailedWriteIntoProject, closeErr.Error()), "", nil)
	}
	if removeErr := os.Remove(staging); removeErr != nil {
		log.Printf("pibot: the staged copy of %q was left behind at %q: %v", name, staging, removeErr)
	}

	// The answer names the directory that took the file, because where the reader's file ended up is the fact he
	// acts on next, and the journal line answers the same question later.
	log.Printf("pibot: document landed chat=%d key=%q name=%q path=%q size=%d", chatID, key, name, target, copied)
	return b.tg.EditMessageTextWithMarkup(ctx, chatID, cb.Message.ID, fmt.Sprintf(Sentence(FileLanded), name, fileSizeWords(copied), root), "", nil)
}
