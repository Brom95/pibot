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
)

func init() {
	sentences[FailedHomeDirectoryNoReason] = "Failed to determine home directory."
	sentences[FailedParentDirectoryNoReason] = "Failed to determine parent directory."
	sentences[FailedUnofferedDirectoryKey] = "That button does not name a directory this menu offered."
}
