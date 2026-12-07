// The file the agent asked for travels to its chat. Row 3.2 of agent-sends-a-file-to-the-chat: the ask the
// agent's session wrote (the pibot:send-file entry) arrives on the output bus as a contract.FileSend event, and
// this bridge delivers the file as a document under the name it has on disk. The guards a send owes its reader
// stand here too - a file that went away between the ask and the delivery is named as gone at the chat, never
// sent from memory - because the ask is a request, not a claim: the delivery re-stats the file before anything
// is uploaded.
package telegram

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/brom/pibot/internal/telegram"
)

// deliverAgentFile carries one file-send ask to the chat it belongs to: the file the agent's session asked for
// is delivered as a document under the name it has on disk, with the caption the ask named.
//
// The ask is re-checked against the disk here rather than trusted from the agent's session: a file can move,
// be renamed or be removed between the ask and the delivery, and the reader hears the fact at the chat - the
// file is gone - rather than receiving a stale copy of something they cannot find. What may leave the machine,
// and under which name, is decided here and nowhere in the agent: the tool that appended the ask decided only
// to ask.
func (b *Bot) deliverAgentFile(ctx context.Context, chatID int64, path, caption string) {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		// A name that is gone or a directory is one fact to the reader: nothing was sent, because there is
		// no file here to send. The journal carries which of the two it was.
		log.Printf("pibot: agent file send refused chat=%d path=%q: no file stands where the ask named it: %v", chatID, path, err)
		b.tellChatOfRefusal(ctx, chatID, Sentence(FileAgentSendGone))
		return
	}
	// The ask is re-checked against the chat's own project here: the delivery walks inside the directory this
	// chat works in and no further (row 3.5 of agent-sends-a-file-to-the-chat), and the check is the bridge's
	// even though the ask is the agent's - a path that resolves outside the project is refused with the two
	// facts the reader acts on, rather than sent because a session asked for it. A chat with no project at all
	// has nothing to contain a file against, and is told the missing fact instead.
	root := b.CurrentProject(chatID)
	if root == "" {
		log.Printf("pibot: agent file send refused chat=%d path=%q: the chat works in no project, so there is no boundary the file could stay inside", chatID, path)
		b.tellChatOfRefusal(ctx, chatID, Sentence(FileAgentSendNoProject))
		return
	}
	resolved, linkErr := filepath.EvalSymlinks(path)
	if linkErr != nil {
		// A link the bridge cannot resolve is a file the bridge cannot place: the same fact the reader hears
		// for a file that went away, journalled with why the link itself failed.
		log.Printf("pibot: agent file send refused chat=%d path=%q, whose link cannot be resolved: no document sent: %v", chatID, path, linkErr)
		b.tellChatOfRefusal(ctx, chatID, Sentence(FileAgentSendGone))
		return
	}
	if !staysInside(root, resolved) {
		log.Printf("pibot: agent file send refused chat=%d path=%q, which resolves to %q outside the project %q that chat %d works in: no document sent", chatID, path, resolved, root, chatID)
		b.tellChatOfRefusal(ctx, chatID, fmt.Sprintf(Sentence(FileSendOutsideProject), filepath.Base(path), root))
		return
	}
	// The budget is the transport's, stated where the transport speaks for the Bot API. A file over it is
	// refused before any byte is uploaded: the reader hears the two numbers that explain the refusal, the
	// file's size and the ceiling, rather than learning the size from whatever the Bot API answers to an upload
	// it will reject. A file exactly at the ceiling goes: the budget is the limit the transport carries, not a
	// margin kept under it.
	if size := info.Size(); size > int64(telegram.DocumentSendMaxBytes) {
		log.Printf("pibot: agent file send refused chat=%d path=%q size=%d budget=%d: above the send budget the transport declares, no document uploaded", chatID, path, size, telegram.DocumentSendMaxBytes)
		b.tellChatOfRefusal(ctx, chatID, fmt.Sprintf(Sentence(FileOverSendBudget), filepath.Base(path), sizeInBytesWords(size),
			sizeInBytesWords(int64(telegram.DocumentSendMaxBytes)), path))
		return
	}
	// The caption is the transport's, stated where the transport speaks for the Bot API: a caption over its
	// ceiling is refused before any byte is uploaded, with the two numbers that explain the refusal - the
	// caption's own length and the ceiling - in front of the reader, rather than a status read back from an
	// upload that would be refused anyway. A caption exactly at the ceiling goes: the budget is the limit the
	// transport carries, not a margin kept under it. The count is of characters, the unit the Bot API counts.
	if chars := telegram.Characters(caption); chars > telegram.DocumentCaptionMaxLen {
		log.Printf("pibot: agent file send refused chat=%d path=%q caption_chars=%d budget=%d: the caption is over the ceiling the transport declares, no document uploaded", chatID, path, chars, telegram.DocumentCaptionMaxLen)
		b.tellChatOfRefusal(ctx, chatID, fmt.Sprintf(Sentence(FileAgentCaptionOverBudget), filepath.Base(path), chars, telegram.DocumentCaptionMaxLen))
		return
	}
	// The name the document carries is the name the file has on disk, for the reason the listing's own sends
	// carry it: a document named after anything else cannot be put back where it came from, which is what
	// the reader does with it next. The type is stated as a stream of bytes, the way the listing's sends state
	// it: the bridge has not looked inside a project file to guess one.
	if sendErr := b.tg.SendDocumentFromPath(ctx, chatID, path, filepath.Base(path), "application/octet-stream", caption); sendErr != nil {
		log.Printf("pibot: agent document send of %q (%d bytes) to chat %d refused: %v", path, info.Size(), chatID, sendErr)
		b.tellChatOfRefusal(ctx, chatID, Failure(FailedSendDocument, sendErr.Error()))
		return
	}
	log.Printf("pibot: agent file sent chat=%d name=%q path=%q size=%d", chatID, filepath.Base(path), path, info.Size())
}

// tellChatOfRefusal puts one refusal at the chat the delivery was for. A refusal the chat cannot receive is
// journalled: the reader who never sees it still has the journal to read afterwards.
func (b *Bot) tellChatOfRefusal(ctx context.Context, chatID int64, words string) {
	if _, sendErr := b.tg.SendMessage(ctx, chatID, words, "", true, 0); sendErr != nil {
		log.Printf("pibot: the refusal %q could not be sent to chat %d: %v", words, chatID, sendErr)
	}
}
