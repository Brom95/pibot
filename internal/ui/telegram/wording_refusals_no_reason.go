package telegram

// Two refusals name a failure this daemon could not put a reason behind: it could not work out where
// a directory sits. They carry no colon because there is nothing to append, and they are kept apart
// from the colon-carrying family in wording_refusals.go so that family stays checkable as one that
// always introduces a reason.
const (
	FailedHomeDirectoryNoReason   Code = "failed-to-determine-home-directory-no-reason"
	FailedParentDirectoryNoReason Code = "failed-to-determine-parent-directory-no-reason"
	// FailedUnofferedDirectoryKey is row 12.5's refusal, and it belongs here rather than in the
	// colon-carrying family because the sentence is the whole answer: the press names a directory this
	// interface never offered. The key the client sent is not repeated back to the reader, because a key
	// they never chose is not something they can act on.
	FailedUnofferedDirectoryKey Code = "failed-to-press-a-directory-key-never-offered"
	// FailedUnofferedFileKey is the file listing's answer to a press naming a key this interface never handed
	// out (row 3.1 of files-travel-between-the-chat-and-the-project). It sits beside the directory refusal for the
	// same reason: the sentence is the whole answer, and the key a client sent is not repeated back to a reader
	// who never chose it - the journal names it instead.
	FailedUnofferedFileKey Code = "failed-to-press-a-file-key-never-offered"
	// FileGoneSinceListing answers a press on a file that no longer stands where the listing saw it. It names no
	// reason beyond the fact, because the fact is the reason: the file is not there to send.
	FileGoneSinceListing Code = "file-no-longer-in-the-project"
	// FileSendOutsideProject answers a press whose file resolves outside the project directory the pressing
	// chat works in: a key issued while listing one project, replayed in another chat (row 3.3 of
	// files-travel-between-the-chat-and-the-project), and a landing name that would leave the project (row 4.3 of
	// the same change). Row 2.3 of files-names-the-limit-that-bites put the two facts the reader acts on into the
	// sentence: the %s values are the file's own name and the project it lies outside of, and the sentence states
	// that the bridge has no other way to offer - the limit is named by what it is, not by a shrug.
	FileSendOutsideProject Code = "file-outside-the-chats-project"
	// FileListingOutsideProject answers a press that names a directory above the project the pressing chat
	// works in: the file listing walks inside the reader's own project and no further (row 1.1 of
	// one-directory-screen-for-files-and-projects). As with the file send, the sentence is the whole answer.
	FileListingOutsideProject Code = "listing-outside-the-chats-project"
	// FileAgentSendGone answers the delivery of a file the agent asked for that no longer stands where the
	// ask named it (row 3.2 of agent-sends-a-file-to-the-chat). The ask was written when the agent asked, and
	// a file can move or go away between the ask and the delivery; the fact is the reason, so the sentence
	// names it and stops there - the reader acts on nothing but the loss.
	FileAgentSendGone Code = "file-the-agent-asked-for-is-gone"
	// FileAgentCaptionOverBudget answers the delivery of a file whose caption is longer than the 1024
	// characters Telegram carries on one document caption (row 3.3 of agent-sends-a-file-to-the-chat). The
	// %d values are the file's name, the caption's own length and the ceiling: the reader sees the two numbers
	// that explain the refusal rather than a status read back from an upload that would be refused anyway.
	FileAgentCaptionOverBudget Code = "file-caption-over-the-transport-ceiling"
	// FileAgentSendNoProject answers the delivery of a file the agent asked for in a chat that works in no
	// project directory (row 3.5 of agent-sends-a-file-to-the-chat). Containment has nothing to contain a file
	// against without a project: the ask is refused with the missing fact named, rather than sent or dressed
	// up as a refusal for a different limit.
	FileAgentSendNoProject Code = "file-agent-send-without-a-project"
)

func init() {
	sentences[FailedHomeDirectoryNoReason] = "Failed to determine home directory."
	sentences[FailedParentDirectoryNoReason] = "Failed to determine parent directory."
	sentences[FailedUnofferedDirectoryKey] = "That button does not name a directory this menu offered."
	sentences[FailedUnofferedFileKey] = "That button does not name a file this menu offered."
	sentences[FileGoneSinceListing] = "That file is no longer in the project. Open the list again for the files it holds now."
	sentences[FileSendOutsideProject] = "That file %s lies outside the project this chat works in (%s): the bridge cannot bring it into this chat, and it has no other way to offer for it."
	sentences[FileListingOutsideProject] = "That directory is outside the project this chat works in."
	sentences[FileAgentSendGone] = "The file the agent asked to send is no longer in the project: nothing was sent."
	sentences[FileAgentCaptionOverBudget] = "The caption the agent asked to send with %s is %d characters, over the %d Telegram carries for one document caption: the file was not sent."
	sentences[FileAgentSendNoProject] = "The file the agent asked to send was not sent: this chat works in no project directory, and the delivery only reaches files inside one."
}
