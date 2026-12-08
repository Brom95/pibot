package telegram

// Refusal wording lives in its own file because it is a different kind of sentence from a menu label:
// a menu label names something a reader can press, a refusal names something this daemon tried and
// could not do. Every phrase here carries the colon that introduces the reason, because a reader who
// is told only that something failed cannot act on it - the reason is appended by the caller through
// Failure, and only the phrase belongs to this table. The two refusals that have no reason to name
// live apart, in wording_refusals_no_reason.go, so that this family stays checkable as one that
// always introduces a reason.
const (
	FailedRegisterProject     Code = "failed-to-register-project"
	FailedStartSession        Code = "failed-to-start-session"
	FailedLoadSessions        Code = "failed-to-load-sessions"
	FailedParentDirectory     Code = "failed-to-determine-parent-directory"
	FailedCreateSession       Code = "failed-to-create-session"
	FailedSendPrompt          Code = "failed-to-send-prompt"
	FailedReattach            Code = "failed-to-reattach"
	FailedReadLogFile         Code = "failed-to-read-log-file"
	FailedReadDirectory       Code = "failed-to-read-directory"
	FailedReadNamedFile       Code = "failed-to-read-the-named-file"
	FailedSendDocument        Code = "failed-to-send-document"
	FailedOpenSession         Code = "failed-to-open-session"
	FailedLoadSessionAnswers  Code = "failed-to-load-session-answers"
	FailedDeleteSessions      Code = "failed-to-delete-sessions"
	FailedDeleteProject       Code = "failed-to-delete-project"
	FailedCreateProjectFolder Code = "failed-to-create-project-folder"
	FailedCreateNewSession    Code = "failed-to-create-new-session"
	FailedCreateDirectory     Code = "failed-to-create-directory"
	FailedAttachToProject     Code = "failed-to-attach-to-project"
	// FailedSessionCapabilityAbsent is row 5.5's refusal: an ask a reader made through a capability this
	// daemon was never wired with. The phrase is here; the reason it introduces is the bridge's, because
	// only the bridge knows which capability it was left without.
	FailedSessionCapabilityAbsent Code = "failed-because-the-session-capability-is-absent"
	// FailedReadDetailLevels and FailedSetDetailLevel are the two refusals of the seam's detail asks: the
	// bridge asks the centre what a conversation can be made to show, and the centre says it cannot - or
	// answers with something this layer cannot read as a level. The phrase is the interface's, the reason
	// is the centre's, and a menu of defaults a reader cannot change is worse than being told so.
	FailedReadDetailLevels Code = "failed-to-read-what-this-chat-can-show"
	FailedSetDetailLevel   Code = "failed-to-change-what-this-chat-shows"
	// FailedSetThinkingLevel is the refusal of the reasoning-level asks: the centre or the agent said the
	// level cannot be read or put on, and the reason arrives in the centre's or the agent's own words.
	FailedSetThinkingLevel Code = "failed-to-change-the-reasoning-level"
	// FailedLandingDownload and FailedWriteIntoProject are the two ways the control under a document can come
	// back empty-handed (row 4.2 of files-travel-between-the-chat-and-the-project): the transport gives no bytes
	// to write from, or the project refuses the new file. Both name a reason through Failure, because a reader
	// who is told only that nothing was written cannot tell which side refused.
	FailedLandingDownload  Code = "failed-to-download-that-document-again"
	FailedWriteIntoProject Code = "failed-to-write-the-file-into-the-project"
)

var refusalSentences = map[Code]string{
	FailedRegisterProject: "Failed to register project: ",
	FailedStartSession:    "Failed to start session: ",
	FailedLoadSessions:    "Failed to load sessions: ",
	FailedParentDirectory: "Failed to determine parent directory: ",
	FailedCreateSession:   "Failed to create session: ",
	FailedSendPrompt:      "Failed to send prompt: ",
	FailedReattach:        "Failed to reattach: ",
	FailedReadLogFile:     "Failed to read log file: ",
	FailedReadDirectory:   "Failed to read directory: ",
	// FailedReadNamedFile and FailedSendDocument are the two ways a press on a file control of a file listing
	// can fail after the key resolved: the bridge cannot read what it named, or the transport refused the upload
	// (row 3.1 of files-travel-between-the-chat-and-the-project). Both carry the colon because the reason is what
	// the reader acts on.
	FailedReadNamedFile:           "Failed to read the named file: ",
	FailedSendDocument:            "Failed to send the file: ",
	FailedOpenSession:             "Failed to open session: ",
	FailedLoadSessionAnswers:      "Failed to load session answers: ",
	FailedDeleteSessions:          "Failed to delete sessions: ",
	FailedDeleteProject:           "Failed to delete the project: ",
	FailedCreateProjectFolder:     "Failed to create project folder: ",
	FailedCreateNewSession:        "Failed to create new session: ",
	FailedCreateDirectory:         "Failed to create directory: ",
	FailedAttachToProject:         "Failed to attach to project: ",
	FailedSessionCapabilityAbsent: "Sessions are not available here: ",
	FailedReadDetailLevels:        "Could not read what this chat shows: ",
	FailedSetDetailLevel:          "Could not change what this chat shows: ",
	FailedSetThinkingLevel:        "Could not change the reasoning level: ",
}

func init() {
	for code, sentence := range refusalSentences {
		sentences[code] = sentence
	}
}
