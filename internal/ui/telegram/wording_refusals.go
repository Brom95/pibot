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
	FailedOpenSession         Code = "failed-to-open-session"
	FailedLoadSessionAnswers  Code = "failed-to-load-session-answers"
	FailedDeleteSessions      Code = "failed-to-delete-sessions"
	FailedCreateProjectFolder Code = "failed-to-create-project-folder"
	FailedCreateNewSession    Code = "failed-to-create-new-session"
	FailedCreateDirectory     Code = "failed-to-create-directory"
	FailedAttachToProject     Code = "failed-to-attach-to-project"
	// FailedSessionCapabilityAbsent is row 5.5's refusal: an ask a reader made through a capability this
	// daemon was never wired with. The phrase is here; the reason it introduces is the bridge's, because
	// only the bridge knows which capability it was left without.
	FailedSessionCapabilityAbsent Code = "failed-because-the-session-capability-is-absent"
)

var refusalSentences = map[Code]string{
	FailedRegisterProject:         "Failed to register project: ",
	FailedStartSession:            "Failed to start session: ",
	FailedLoadSessions:            "Failed to load sessions: ",
	FailedParentDirectory:         "Failed to determine parent directory: ",
	FailedCreateSession:           "Failed to create session: ",
	FailedSendPrompt:              "Failed to send prompt: ",
	FailedReattach:                "Failed to reattach: ",
	FailedReadLogFile:             "Failed to read log file: ",
	FailedReadDirectory:           "Failed to read directory: ",
	FailedOpenSession:             "Failed to open session: ",
	FailedLoadSessionAnswers:      "Failed to load session answers: ",
	FailedDeleteSessions:          "Failed to delete sessions: ",
	FailedCreateProjectFolder:     "Failed to create project folder: ",
	FailedCreateNewSession:        "Failed to create new session: ",
	FailedCreateDirectory:         "Failed to create directory: ",
	FailedAttachToProject:         "Failed to attach to project: ",
	FailedSessionCapabilityAbsent: "Sessions are not available here: ",
}

func init() {
	for code, sentence := range refusalSentences {
		sentences[code] = sentence
	}
}
