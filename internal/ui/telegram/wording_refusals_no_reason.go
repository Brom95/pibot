package telegram

// Two refusals name a failure this daemon could not put a reason behind: it could not work out where
// a directory sits. They carry no colon because there is nothing to append, and they are kept apart
// from the colon-carrying family in wording_refusals.go so that family stays checkable as one that
// always introduces a reason.
const (
	FailedHomeDirectoryNoReason   Code = "failed-to-determine-home-directory-no-reason"
	FailedParentDirectoryNoReason Code = "failed-to-determine-parent-directory-no-reason"
)

func init() {
	sentences[FailedHomeDirectoryNoReason] = "Failed to determine home directory."
	sentences[FailedParentDirectoryNoReason] = "Failed to determine parent directory."
}
