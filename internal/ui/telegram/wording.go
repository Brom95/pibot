package telegram

import (
	"fmt"
	"strings"
	"time"

	"github.com/brom/pibot/internal/contract"
)

// Code names a sentence the bridge shows a reader of Telegram. The centre carries the code;
// this package carries the words. A wording change is then an edit in one table instead of a
// hunt through the code that decides what happens, and a test can assert what a user is told
// without running a daemon.
type Code string

const (
	// RunInterrupted is the outcome line when the stream ended before the answer did.
	RunInterrupted Code = "run-interrupted"
	// RunDiedWithoutStatement is the outcome line of a run whose agent process died without the agent side
	// ever saying how the run ended. It is not RunInterrupted: that one says the stream ended before its answer
	// did, and what the reader has to know here is that the process itself went away mid-run and left no word
	// about its end. The line is written in the reader language, as the other sentences this interface added are.
	// (Row 4.1 of run-ending-policy-belongs-to-the-extension; the shape measured 2026-11-14 19:27:54, where the
	// draft of a gone process replayed every 30 s for 4 min 3 s, and 2026-11-17 13:26:06, where the closing
	// carried stop="" kind="" over a run that had written 2 410 runes a second earlier.)
	RunDiedWithoutStatement Code = "run-died-without-statement"

	// RunClosedWithoutAnswer is the outcome line of a run that ended the way a finished run
	// ends and carried no answer text at all. Without it the last thing a reader sees is the
	// leftover window dump of working blocks, and a tool action gets read as the run's
	// finale - the defect the Master reported on 2026-11-03.
	RunClosedWithoutAnswer Code = "run-closed-without-answer"
	// RunClosedCallNotExecuted is the outcome line of a run that wrote its request to the reader as
	// text, so the bridge executed nothing and no answer was ever awaited. It is not the line above:
	// that one says the run ended with no answer, and this ending had something to answer (row 3.4 of
	// openspec/changes/carry-agent-questions-to-the-interface; the defect the Master reported
	// 2026-11-05 at 08:15:11, Telegram message 18822).
	RunClosedCallNotExecuted Code = "run-closed-call-not-executed"
	// AnswerCarriedCallAsText is the line of a run that delivered its answer and wrote a tool
	// request into that same answer as text. Unlike the code above, this ending did leave an answer
	// to read, so it is not told that no answer came: only the request is named as never executed
	// (openspec/changes/a-tool-call-written-as-text-is-stripped-at-finalise, measured 2026-11-10
	// 04:51:03 in chat 123456789, where the reader received the block itself).
	AnswerCarriedCallAsText Code = "answer-carried-call-as-text"
	// LostOneDelivery and LostSeveralDeliveries are the line a run's own last message carries when its
	// transport refused a message of that run twice: the chat is owed to know what it never got. Two rows
	// because the sentence agrees with one thing in one number, and the number arrives as a number rather
	// than as a word spelled where the loss was noticed. Neither row carries an emoji: this line rides
	// inside the run's own message, it does not stand beside it as a notice of its own.
	LostOneDelivery       Code = "lost-one-delivery"
	LostSeveralDeliveries Code = "lost-several-deliveries"
	// LostDeliveryKindsLabel names what the refused messages held, read out of the payload the bridge sent.
	LostDeliveryKindsLabel Code = "lost-delivery-kinds-label"
	// DaemonRestarted is the outcome line of a run the drain ended by asking the manager to
	// finish it. It names the daemon restart: a chat watching a reinstall is not served by an
	// unexplained interruption.
	DaemonRestarted Code = "daemon-restarted"
	// GenerationStopped is the system line the agent harness writes into the streamed text when
	// it cut a run. It is harness bookkeeping, not answer text, and it never reaches a reader as
	// part of an answer - the centre strips it, and it is named here because it is still wording.
	GenerationStopped Code = "generation-stopped"
	// The report codes word the universal report concept: the agent is narrowing the context it is
	// answering from, it has narrowed it, that narrowing was interrupted or did not happen, it is
	// retrying the step it failed, it is retrying the step that shortens its context. The agent
	// adapter names which one happened; these are this interface's words for it. A long operation is
	// worded in the tense of the stage it is at: a reader told "Context compacted" while the summarization
	// is still running is told something that has not happened yet, which is the incident the
	// change this row comes from is named for.
	// so a second interface is free to word the same concept differently instead of inheriting these
	// sentences. Values - the attempt number, the agent's own reason or error text - are not stored in
	// the table: ReportLine adds them, because a table keyed by code carries words and never a value.
	// The codes of a finished tool call. The step either finished or it did not, and a reader of a
	// collapsed block has to be able to tell which without opening it - the defect openspec
	// change show-tool-calls-whole-while-they-run is written against, where a reader could not tell a
	// call that worked from one that did not without opening each block in turn. Each outcome has a
	// timed and an untimed form, because a step the agent gave no duration for must not be shown a
	// sentence with an empty place in it.
	ToolStepDone           Code = "tool-step-done"
	ToolStepDoneNoTiming   Code = "tool-step-done-no-timing"
	ToolStepFailed         Code = "tool-step-failed"
	ToolStepFailedNoTiming Code = "tool-step-failed-no-timing"
	// ToolCallRunning is what an open call says: the work is going on and the result has not come. It
	// is the reader's request of 2026-11-10 to see work in progress rather than wait for it, and it is
	// a sentence of this table because what an unfinished step is called is this interface's word.
	ToolCallRunning Code = "tool-call-running"
	// ToolStepCut is the clause a finished call carries when the result itself says the text it
	// reported is a window onto a longer one. It is short on purpose: where the whole text lives is a
	// path, and a path is too long for the one line read without opening anything - so the clause says
	// the cut happened on the agent's side, and ToolStepWholeOutput names the file inside the block.
	ToolStepCut Code = "tool-step-cut"
	// ToolStepWholeOutput names the file holding the whole text when what the block shows is a window.
	// The requirement this serves refuses a shortened block that reads as the whole result.
	ToolStepWholeOutput Code = "tool-step-whole-output"
	// ToolStepNoOutput is what a step that reported nothing says, so that an empty step is never read
	// as an output this interface failed to recognise.
	ToolStepNoOutput Code = "tool-step-no-output"
	// ToolTextCut and ToolTextCutNoCall are said when a tool block carries less of the call than the
	// call is: a chat message holds a bounded amount of text, and a call whose arguments or result run
	// past that bound is shown with the numbers of what was left out and where the whole text is kept.
	// The reader chose this on 2026-11-10 over carrying one call across several messages; the second
	// form is for the call whose handle this bridge never saw, where there is nothing to point at.
	// A cut this block does not state is the one thing this interface may not do.
	ToolTextCut       Code = "tool-text-cut"
	ToolTextCutNoCall Code = "tool-text-cut-no-call"

	ReportContextCompacted Code = "report-context-compacted"
	// The five codes of one compaction: the wait that is still going, the same wait past the point
	// where silence stops being normal, the completion, and the two ways a completion does not
	// happen. The elapsed forms are separate codes rather than a tail glued onto one sentence because
	// a sentence that says how long something took is a different sentence, not the same one with a
	// number inserted, and what this table owns is sentences.
	ReportContextCompacting        Code = "report-context-compacting"
	ReportContextCompactingOngoing Code = "report-context-compacting-ongoing"
	ReportContextCompactedTimed    Code = "report-context-compacted-timed"
	ReportContextCompactionCut     Code = "report-context-compaction-cut"
	ReportContextCompactionFailed  Code = "report-context-compaction-failed"
	ReportStepRetryStarted         Code = "report-step-retry-started"
	ReportStepRetryFinished        Code = "report-step-retry-finished"
	ReportSummaryScheduled         Code = "report-summary-retry-scheduled"
	ReportSummaryStarted           Code = "report-summary-retry-started"
	ReportSummaryFinished          Code = "report-summary-retry-finished"
	// The two codes for what the agent side asked a host to show without waiting for an answer. A notice is
	// content the agent produced, so its own text travels through ReportLine unchanged: rewording it here
	// would be this daemon editing what its agent said to its reader.
	ReportAgentNotice Code = "report-agent-notice"
	// The two lines of one act the reader asked for with a tap: the host of his session ended, and the fresh
	// process was woken by the ask the marker carried. The second exists in a timed and an untimed form for
	// the reason every other timed sentence exists here - a sentence that says how long ago the ask was
	// accepted is a different sentence, and the age of the window is what tells them apart.
	ReportSelfRestartEnded     Code = "report-self-restart-ended"
	ReportSelfRestartWakeUp    Code = "report-self-restart-wakeup"
	ReportSelfRestartWakeUpAgo Code = "report-self-restart-wakeup-ago"
	// ReportSelfRestartWakeOwed words the opposite fact: a wake-up is owed and no run has brought it. The age of
	// the ask rides the same interval slot the delivered wake-up uses.
	ReportSelfRestartWakeOwed Code = "report-self-restart-wake-owed"
	// ReportSelfRestartWakeBlocked words the harder fact of the same act: the wake-up never reached a
	// session, because the raise gave up. The control the reader can pull rides its own slot, and the
	// reason the harness gave arrives through the values ReportLine already passes through.
	ReportSelfRestartWakeBlocked Code = "report-self-restart-wake-blocked"
	// The two halves of what the centre did with the order one run placed for its own next session: the session it
	// opened, and the order it refused because another such act still stands inside the window. The refused line
	// exists in a timed form only - a bound with no age in it is not a bound the reader can act on.
	ReportSessionHandoffOpened  Code = "report-session-handoff-opened"
	ReportSessionHandoffRefused Code = "report-session-handoff-refused"
	// ReportSessionHandoffContinued words the other answer to the same order: the fresh process is up, and
	// it reads the record that carried the order. The two sentences exist apart because they are different
	// facts, and the machine was measured producing this one while the reader was told the other (row 2.4
	// of the-self-restart-wake-up-opens-its-session).
	ReportSessionHandoffContinued Code = "report-session-handoff-continued"
	// RebootBinaryNotRebuilt words what the emergency restart will not do, with the door own reason in the slot.
	RebootBinaryNotRebuilt Code = "reboot-binary-not-rebuilt"
	// The four codes of one stop request, added by emergency-stop-for-runs row 5. A stop is a request the
	// reader makes and an answer the bridge gets back, and the four answers are different facts: the
	// agent took the cut, the agent never answered it, there was nothing of ours to cut, the agent said
	// no. This change exists because one line covered all four by saying the work had stopped, so the
	// codes are kept apart even where they would be convenient to merge.
	StopRunAcknowledged    Code = "stop-run-acknowledged"
	StopRunUnacknowledged  Code = "stop-run-unacknowledged"
	StopRunNothingInFlight Code = "stop-run-nothing-in-flight"
	StopRunRefused         Code = "stop-run-refused"
	// The two clauses a stop notice can carry alongside its outcome: what happened to a draft that was
	// mid-delivery, and the question of the agent's the stop closed with no answer given. They are
	// separate codes because a stop that found no draft has no business saying anything about one.
	StopRunAnswerKept        Code = "stop-run-draft-kept"
	StopRunQuestionsReleased Code = "stop-run-questions-released"
	// DetailLevelsHeader opens the menu that shows how much of each stream a chat sees.
	DetailLevelsHeader Code = "detail-levels-header"
	// DetailStreamThinking and DetailStreamToolActions name the two streams whose detail level a
	// chat chooses. DetailStreamToolsShort is the same stream where a button has less room than a
	// sentence has.
	DetailStreamThinking    Code = "detail-stream-thinking"
	DetailStreamToolActions Code = "detail-stream-tool-actions"
	DetailStreamToolsShort  Code = "detail-stream-tools-short"
	// DetailLevelOff, DetailLevelSummary and DetailLevelFull are the words a reader sees for the
	// three levels. The value a callback carries is the centre's; the word a button carries is this
	// table's, and that difference is the reason both exist.
	DetailLevelOff     Code = "detail-level-off"
	DetailLevelSummary Code = "detail-level-summary"
	DetailLevelFull    Code = "detail-level-full"
	// DetailLevelMark is what marks the level a chat is already on.
	DetailLevelMark Code = "detail-level-mark"
	// StatusLineOn and StatusLineOff state the setting in one line, StatusLineSubmenu is the button
	// that opens it, StatusLineLabel names it without stating a state.
	StatusLineOn      Code = "status-line-on"
	StatusLineOff     Code = "status-line-off"
	StatusLineSubmenu Code = "status-line-submenu"
	StatusLineLabel   Code = "status-line-label"
	// CadenceSubmenu is the detail-menu button that opens the delivery settings, CadenceLabel names the
	// setting without stating a choice, CadenceMenuHeader opens the submenu, and the last three name the
	// choices themselves. The value a callback carries is the centre's; the word a button carries is
	// this table's - the same difference the detail levels keep between the two. Each window's sentence
	// spells the length that window gathers with, because the reader is the one picking it.
	CadenceSubmenu    Code = "delivery-submenu"
	CadenceLabel      Code = "delivery-label"
	CadenceMenuHeader Code = "delivery-header"
	CadenceEachBlock  Code = "delivery-each-block"
	CadenceWindows15  Code = "delivery-windows-15"
	CadenceWindows    Code = "delivery-windows"
	// HarnessSubmenu is the settings-menu button that opens the harness choice, HarnessLabel names the
	// setting without stating a choice, HarnessMenuHeader opens the submenu, and HarnessRestartNote says
	// the fact the tap alone cannot: the daemon starts its CLI at launch, so a new harness applies on the
	// next start. The options are the harness names a machine carries (pi, omp), so they are not table
	// sentences the way the cadence windows are.
	HarnessSubmenu Code = "harness-submenu"
	HarnessLabel   Code = "harness-label"
	// ThinkingMenuHeader opens the reasoning-level screen the /thinking command draws.
	ThinkingMenuHeader Code = "thinking-header"
	HarnessMenuHeader  Code = "harness-header"
	HarnessRestartNote Code = "harness-restart-note"
	// BackToMenu returns to the menu a reader came from; BackShort returns one screen back. They are
	// different buttons, so they get different words.
	BackToMenu Code = "back-to-menu"
	BackShort  Code = "back-short"
	// StatusLineMenuHeader opens the statusline submenu, and the five element codes name the
	// entries it offers. They are written here as a list because the list is this package's menu,
	// not something the centre computes.
	StatusLineMenuHeader     Code = "status-line-menu-header"
	StatusLineElementState   Code = "status-line-element-state"
	StatusLineElementProject Code = "status-line-element-project"
	StatusLineElementContext Code = "status-line-element-context"
	StatusLineElementTokens  Code = "status-line-element-tokens"
	StatusLineElementSession Code = "status-line-element-session"
	// The two parts a project's planning state adds to a status line: the change its work stands on, and the
	// share of that change's tasks that are closed. Both are named here because a settings row is wording,
	// and both are offered in the settings menu exactly as the five that came before them.
	StatusLineElementChange   Code = "status-line-element-change"
	StatusLineElementProgress Code = "status-line-element-progress"
	// StatusLineElementPublished is the row of the settings menu that switches the part an extension publishes.
	// The name is the bridge's, not the publisher's: a reader looking for his own status line should not have to
	// learn which extension wrote the text he reads.
	StatusLineElementPublished Code = "status-line-element-published"
	// StatusLineTasksProgress is the share of a change's tasks that are closed: the closed count, the
	// total, and the word that says what the two numbers count. A bare "12/40" in a line that already carries
	// token counts and a context percentage would read as one more number of an unknown kind.
	StatusLineTasksProgress Code = "status-line-tasks-progress"
	// The /status answer about a project's work: the change the work stands on, the share of its tasks
	// closed, what its goal says and on whose hands, who holds the change, and the two cases where the answer
	// says it cannot name one change - several open with nothing naming one, and a planning state that could
	// not be read. Every one of these is a sentence, so every one is a code.
	StatusWorkChangeLine      Code = "status-work-change-line"
	StatusWorkStoreLine       Code = "status-work-store-line"
	StatusWorkTasksLine       Code = "status-work-tasks-line"
	StatusWorkNoChecklistLine Code = "status-work-no-checklist-line"
	StatusGoalLine            Code = "status-goal-line"
	StatusGoalHandsLine       Code = "status-goal-hands-line"
	StatusGoalTaskLine        Code = "status-goal-task-line"
	// Whose hands the goal state is in. The state alone cannot say it: the same "blocked" is an agent giving up
	// and a reader holding the work, and a reader who is shown one sentence for both cannot tell whether he is
	// being asked for something (row 4.1 of work-resumes-on-the-readers-word).
	StatusGoalAgentCarriesLine Code = "status-goal-agent-carries-line"
	StatusGoalAgentBlockLine   Code = "status-goal-agent-block-line"
	StatusGoalAgentRestLine    Code = "status-goal-agent-rest-line"
	StatusGoalReaderStopLine   Code = "status-goal-reader-stop-line"
	StatusGoalReaderBlockLine  Code = "status-goal-reader-block-line"
	// How long the goal state has been standing, and which row of the checklist the work stands on (row 6.4 of
	// work-resumes-on-the-readers-word). A goal that has stood a week must not read like one set a minute ago.
	StatusGoalAgeLine      Code = "status-goal-age-line"
	StatusGoalRestAgeLine  Code = "status-goal-rest-age-line"
	StatusGoalStandingLine Code = "status-goal-standing-line"
	// The interruption, read apart from a pause and from a block (row 7.4 of work-resumes-on-the-readers-word): the
	// agent stopped working in order to answer, and the row he stopped on is where the work resumes.
	StatusGoalInterruptionLine Code = "status-goal-interruption-line"
	StatusGoalLeftRowLine      Code = "status-goal-left-row-line"
	StatusHolderOtherLine      Code = "status-holder-other-line"
	StatusHolderHereLine       Code = "status-holder-here-line"
	StatusWorkSeveralLine      Code = "status-work-several-line"
	StatusWorkUnreadableLine   Code = "status-work-unreadable-line"
	// StatusLineEnabled and StatusLineVisibility label the two toggles the statusline submenu
	// offers; ToggleOn and ToggleOff are the words those toggles carry. They are separate from the
	// detail levels' off word because a setting's state and a level's name are different things that
	// happen to share a word today.
	StatusLineEnabled    Code = "status-line-enabled"
	StatusLineVisibility Code = "status-line-visibility"
	ToggleOn             Code = "toggle-on"
	ToggleOff            Code = "toggle-off"
	// FailedStatuslineOption, FailedStatuslinePosition and FailedStatuslineVisibility are refusals:
	// what this daemon could not do, each carrying the colon that introduces the reason the caller
	// appends. The phrase is this table's; the reason belongs to the layer that answered.
	FailedStatuslineOption     Code = "failed-statusline-option"
	FailedStatuslinePosition   Code = "failed-statusline-position"
	FailedStatuslineVisibility Code = "failed-statusline-visibility"
	// The restart outcomes a chat is told about. Naming which one happened is the centre's decision
	// (manager.RestartIssued and its siblings); saying it in words a reader acts on is this table's.
	// RestartFailed carries the colon that introduces the reason the centre gave, like the refusals
	// above; RestartUnreportable is the refusal for an outcome the centre named that this table has no
	// sentence for, which the bridge reports as a refusal rather than guessing at it.
	RestartIssued          Code = "restart-issued"
	RestartScheduled       Code = "restart-scheduled"
	RestartAlreadyUnderway Code = "restart-already-underway"
	RestartDuringShutdown  Code = "restart-during-shutdown"
	RestartNoDoor          Code = "restart-no-door"
	RestartUnreportable    Code = "restart-unreportable"
	RestartFailed          Code = "restart-failed"
	// RebootIssued and RebootAlreadyUnderway word the two outcomes a reboot request can answer with that
	// a held restart cannot: the request went out now, and it did not because one was already going. The
	// refusals a reboot shares with a restart — no door, a shutdown underway, a door that said no — are
	// not repeated here: the reason a process cannot be brought back up is the same reason whoever started
	// it did not declare it restartable, and one sentence serves both requests.
	RebootIssued          Code = "reboot-issued"
	RebootAlreadyUnderway Code = "reboot-already-underway"
	// PositionLabel names the setting; PositionHeader and PositionFooter are the two positions an
	// element sits in, and the words are the same ones a callback carries because this daemon has
	// never translated between the two.
	PositionLabel  Code = "position-label"
	PositionHeader Code = "position-header"
	PositionFooter Code = "position-footer"
	// PositionButtonHeader and PositionButtonFooter are the same positions as they appear on a
	// button, where this daemon capitalises the word it offers. They stay separate codes for the same
	// reason Tools and Tool actions do: a label and a sentence are different things, and writing one
	// word for both would quietly change what a reader sees.
	PositionButtonHeader Code = "position-button-header"
	PositionButtonFooter Code = "position-button-footer"
	// The navigation labels of the start, project and session menus. Each is a button a reader
	// presses, so each is a sentence this table owns even though the action behind it is the centre's.
	MenuNewSession Code = "menu-new-session"
	MenuProjects   Code = "menu-projects"
	MenuSettings   Code = "menu-settings"
	// MenuManagement is the control the start screen carries in place of the Last working session
	// button and the two emergency controls (the-start-menu-points-at-the-project-and-hides-management,
	// the reader's word of 2026-12-09): it opens the management submenu, which carries the two doors.
	MenuManagement Code = "menu-management"
	// The two emergency controls of the start screen, added by emergency-stop-for-runs row 8. They are
	// words for the same two requests the reader can type as /stop and /reboot, and they are kept as
	// codes of their own because the button has less room than a sentence does: "Stop the run" on a
	// control the reader hunts for in a hurry is a longer button than "🛑 Stop", and the shorter one is
	// the one that gets pressed in time.
	MenuStopRun   Code = "menu-stop-run"
	MenuRebootNow Code = "menu-reboot-now"
	// MenuUpdate is the management submenu's control for checking GitHub for the latest release and
	// installing it when fresher (the-update-button-installs-the-latest-release-from-github).
	MenuUpdate Code = "menu-update"
	// The update button's answers, added by the-update-button-installs-the-latest-release-from-github.
	UpdateAlreadyLatest   Code = "update-already-latest"
	UpdateInstalled       Code = "update-installed"
	UpdateInstalledNoDoor Code = "update-installed-no-door"
	UpdateCheckFailed     Code = "update-check-failed"
	UpdateInstallFailed   Code = "update-install-failed"
	ProjectAdd            Code = "project-add"
	DirChoose             Code = "dir-choose"
	DirCreate             Code = "dir-create"
	DirUp                 Code = "dir-up"
	FileListing           Code = "file-listing"
	// FileNoProject is the answer to the file command from a chat that works in no project (row 2.3 of
	// files-travel-between-the-chat-and-the-project). It is a sentence about the chat's own state, not a
	// complaint about a directory: the bridge never had a directory to read.
	FileNoProject Code = "file-no-project"
	// FileOverSendBudget answers a press on a file the transport cannot carry (row 3.2 of
	// files-travel-between-the-chat-and-the-project). Row 2.2 of files-names-the-limit-that-bites added the other
	// half of the answer: the four %s values are the name the listing showed, the file's size, the budget the
	// transport declares - each in the units a listing quotes and in bytes - and the path the file stays at, which
	// is the alternative the bridge can honestly offer for a file it cannot carry.
	FileOverSendBudget Code = "file-above-the-send-budget"
	// FileLandingOffer is the line the bridge puts under a document the reader sent (row 4.2 of
	// files-travel-between-the-chat-and-the-project). Its %s is the name the sender wrote: the bytes of that
	// document sit in the temporary catalogue of the bridge, and the reader is the one who decides whether they
	// join his project.
	FileLandingOffer Code = "document-offered-for-the-project"
	// FileLandingPut is the control under that document. It asks for the bytes to be written into the project
	// directory this chat works in, under the name their sender gave them.
	FileLandingPut Code = "document-put-into-project"
	// FileLanded answers a landing that worked, and names the directory that took the file: where the reader's
	// file ended up is the fact he acts on next. The three %s are the name, its size in the units a listing
	// quotes, and that directory; the journal carries the size again in bytes.
	FileLanded Code = "document-written-into-the-project"
	// FileLandingTaken answers a press whose name already stands in the project. Nothing is replaced, and the two
	// %s are the standing name and the directory it stands in.
	FileLandingTaken Code = "document-name-already-taken-in-the-project"
	// FileLandingNoUsableName answers a press whose sender wrote a name with nothing usable in it (the question
	// row 4.3 takes in full). The %s is the name as it was written, shown back because it is his own text.
	FileLandingNoUsableName Code = "document-name-is-no-file-name"
	// FilePhotoLost and FileDocumentLost name an attachment the transport could not bring (row 5.1 of
	// files-travel-between-the-chat-and-the-project). The reader is told which one is missing and why, in the words
	// the transport gave, because the rest of his message does reach the agent and he has to be able to tell what
	// the run he started is missing. The %s is that reason, and for a document the name its sender wrote comes
	// first; the journal carries the fileID and the size of the path beside them.
	FilePhotoLost     Code = "photo-did-not-arrive"
	FileDocumentLost  Code = "document-did-not-arrive"
	SessionNew        Code = "session-new"
	PagerPrev         Code = "pager-prev"
	PagerManage       Code = "pager-manage"
	PagerNext         Code = "pager-next"
	SessionsDeleteAll Code = "sessions-delete-all"
	// DeleteProject, ConfirmDeleteProject, ConfirmDeleteProjectText and ProjectDeleted are the words the
	// whole deletion speaks (row 3.1 of delete-a-project-with-its-sessions): the control that starts it on
	// the manage submenu, the button that confirms, the question that names both losses, and the word the
	// confirmed press answers with.
	DeleteProject            Code = "delete-project"
	ConfirmDeleteProject     Code = "confirm-delete-project"
	ConfirmDeleteProjectText Code = "confirm-delete-project-text"
	ProjectDeleted           Code = "project-deleted"
	ConfirmDelete            Code = "confirm-delete"
	// ConfirmDeleteSessions is the question the chat is shown before its settled sessions are removed.
	// It stood as a sentence written at the door that draws the dialog; row 6.13 brought it into the table
	// with the rest of what a reader reads.
	ConfirmDeleteSessions Code = "confirm-delete-sessions"
	Cancel                Code = "cancel"
	// QuestionHeader heads the message a question is delivered in: the words of the question
	// itself belong to whoever asked it, and what this daemon says around them is wording of its own.
	QuestionHeader Code = "question-header"
	// QuestionClosed is what the chat is told when a tap arrives for a question that is no longer open:
	// the reason is stated, because a silent dead button teaches the reader nothing.
	QuestionClosed Code = "question-closed"
	// QuestionAnswered tells the chat that its own message was taken as the answer to the one open text
	// question, and names the question it was taken for: an answer that vanishes into a run without a word
	// looks like a message the daemon threw away.
	QuestionAnswered Code = "question-answered"
	// QuestionAnsweredByTypedWords is the confirmation a chat gets when its own typed words closed a
	// question that offered options: the words decided the answer, the press the reader could have made
	// instead is superseded, and nothing was guessed (row 6.1 of
	// carry-agent-questions-to-the-interface, the Master decision of 2026-11-05).
	QuestionAnsweredByTypedWords Code = "question-answered-by-typed-words"
	// QuestionUncarried tells the chat that a question was asked which this interface cannot answer. It
	// is said out loud because the alternative is a run that stopped with no explanation, and an answer
	// invented here would be the daemon choosing what the reader meant.
	QuestionUncarried Code = "question-uncarried"
	// QuestionAmbiguous is what the chat is told when several text questions are open: the daemon says it
	// did not take the message as an answer and lists what is open, instead of picking a question for the
	// reader.
	QuestionAmbiguous Code = "question-ambiguous"
	// QuestionTaken names the choice a tap took, on the question message itself: a control that vanishes
	// into a run without a word leaves the reader wondering whether the answer was counted at all.
	QuestionTaken Code = "question-taken"
	// QuestionTakenUnnamed is the same word when the message no longer carries the numbered line the tap
	// was resolved by: the answer was taken, and the daemon says that much rather than guess the choice.
	QuestionTakenUnnamed Code = "question-taken-unnamed"
	// QuestionRefusalTaken tells the chat that its refusal was taken as its answer, which is a decision the
	// reader made and not a failure of the dialog.
	QuestionRefusalTaken Code = "question-refusal-taken"
	// The two footer words of reader-text-steers-the-run say what became of the reader's last message while
	// his chat had a run going: it joined that run, or it waits for one. They are two codes because they are
	// two different facts, and the second must never be softened into the first: the kernel's own answer about
	// a steer says the text was taken into a queue, not that a model read it (docs/rpc-commands.md:66).
	StatuslineArrivalJoined  Code = "statusline-arrival-joined"
	StatuslineArrivalWaiting Code = "statusline-arrival-waiting"
	FolderMarker             Code = "folder-marker"
	// The three sentences about a run this bridge cut or carried (openspec/changes/a-cut-run-comes-back-on-its-own,
	// row 3.1). Three codes because they are three different facts, and none of them asks the reader to send
	// anything again: the bridge cut the run or owes it a continuation, so the resend is the bridge's errand,
	// not his.
	CutRunResumed         Code = "cut-run-resumed"
	CutRunStoppedByReader Code = "cut-run-stopped-by-reader"
	CutRunUnknownCause    Code = "cut-run-cause-unknown"
)

var sentences = map[Code]string{
	// None of the three cut-run sentences asks for a resend: the attempts left is stated because the reader
	// is owed to know how long the bridge will keep working at this, and the cause clause is stated because
	// an unnamed stop is the one thing an interruption line must not be.
	CutRunResumed:         "🔁 The restart cut this run short. The bridge took the same conversation back to its session and is carrying it on; attempts left on this chat: %d.",
	CutRunStoppedByReader: "⏹ You stopped this run, so the bridge drops the continuation it owed the earlier cut. Nothing is being carried on in this chat.",
	CutRunUnknownCause:    "⚠️ The bridge stopped trying to continue this run on its own. The reason it can name: %s.",
	RunInterrupted:        "⚠️ The run was interrupted before its answer finished. Send your message again to continue.",
	// Both halves are said: what went away, and what it never said. The old empty cause read to the reader as an
	// ordinary finish, and at 10:58:44 on 2026-11-17 he wrote «закрывайся» instead of sending his message
	// again. The sentence names the host he can ask for, because that is the thing he can act on.
	RunDiedWithoutStatement: "⚠️ The agent process died without saying how its run ended. This run has no final message: send another message and the bridge raises a fresh process.",
	// No count of asks, and no claim that one was made: measured 2026-11-09, the sentence landed on a run that had
	// never been asked at all (18:56:56), and the chain that refills itself makes any fixed number wrong.
	RunClosedWithoutAnswer:   "🏁 The agent finished its work without writing you an answer. What it did is in the messages above.",
	RunClosedCallNotExecuted: "🛁 The run wrote its request to you as text and the bridge never sent it, so nothing was asked and no answer came. What it thought and did is in the messages above; send your message again to get the answer.",
	AnswerCarriedCallAsText:  "🛁 The agent wrote a tool call into its answer text, and the bridge did not run it. If it was a question to you, it never reached you: ask the agent to ask again.",
	// A delivery the transport refused twice is stated plainly and without decoration: the line arrives
	// inside a message the reader is already reading, and a decoration would read as a new notice.
	LostOneDelivery:            "One message of this run was refused by the transport twice and never reached this chat",
	LostSeveralDeliveries:      "%d messages of this run were refused by the transport twice and never reached this chat",
	LostDeliveryKindsLabel:     "what they held",
	DaemonRestarted:            "⚠️ The daemon restarted while this run was working, so its turn was ended. What the run had already written is above; the rest of that answer is not coming. Send your message again to continue.",
	GenerationStopped:          "Generation stopped",
	DetailLevelsHeader:         "Detail levels:",
	DetailStreamThinking:       "Thinking",
	DetailStreamToolActions:    "Tool actions",
	DetailStreamToolsShort:     "Tools",
	DetailLevelOff:             "off",
	DetailLevelSummary:         "summary",
	DetailLevelFull:            "full",
	DetailLevelMark:            "✓",
	StatusLineOn:               "Status line: on",
	StatusLineOff:              "Status line: off",
	StatusLineSubmenu:          "Status line ▸",
	StatusLineLabel:            "Status line",
	CadenceSubmenu:             "Delivery ▸",
	CadenceLabel:               "Delivery",
	CadenceMenuHeader:          "Delivery of a run's stream:",
	CadenceEachBlock:           "each block as its own message",
	CadenceWindows15:           "blocks gathered into 15-second windows",
	CadenceWindows:             "blocks gathered into 30-second windows",
	HarnessSubmenu:             "Agent harness ▸",
	HarnessLabel:               "Agent harness",
	HarnessMenuHeader:          "Agent harness the daemon starts:",
	HarnessRestartNote:         "Applies after the daemon restarts",
	ThinkingMenuHeader:         "Reasoning level of the current model:",
	BackToMenu:                 "◀ Back",
	BackShort:                  "◀ Back",
	StatusLineMenuHeader:       "Status line:",
	StatusLineElementState:     "State ▸",
	StatusLineElementProject:   "Project ▸",
	StatusLineElementContext:   "Context ▸",
	StatusLineElementTokens:    "Tokens ▸",
	StatusLineElementSession:   "Session ▸",
	StatusLineElementChange:    "Change ▸",
	StatusLineElementProgress:  "Progress ▸",
	StatusLineElementPublished: "Published status ▸",
	StatusLineTasksProgress:    "%d/%d tasks",
	StatusWorkChangeLine:       "Work stands on: %s",
	StatusWorkStoreLine:        "It stands in the OpenSpec store %s.",
	StatusWorkTasksLine:        "%d of %d tasks closed (%d%%)",
	StatusWorkNoChecklistLine:  "No tasks written yet.",
	StatusGoalLine:             "Goal: %s",
	StatusGoalHandsLine:        "It waits in the hands of: %s",
	StatusGoalTaskLine:         "The task it waits on: %s",
	StatusGoalAgentCarriesLine: "The agent is carrying it.",
	StatusGoalAgentBlockLine:   "The agent stopped it and says the work waits on something it cannot settle alone.",
	StatusGoalAgentRestLine:    "The agent chose to rest it.",
	StatusGoalReaderStopLine:   "You stopped it.",
	StatusGoalReaderBlockLine:  "You stopped it and named what it waits on.",
	StatusGoalAgeLine:          "It has stood there for %s.",
	StatusGoalRestAgeLine:      "It has rested there for %s.",
	StatusGoalStandingLine:     "The work stands on row %s.",
	StatusGoalInterruptionLine: "The agent stopped the work in order to answer you.",
	StatusGoalLeftRowLine:      "It left row %s open, and that is where the work resumes.",
	StatusHolderOtherLine:      "Held by another session: %s, not this chat's",
	StatusHolderHereLine:       "Held by this chat's session",
	StatusWorkSeveralLine:      "Several changes are open and nothing names which one: %s",
	StatusWorkUnreadableLine:   "The project's planning state could not be read: %s",
	StatusLineEnabled:          "Enabled",
	StatusLineVisibility:       "Visibility",
	ToggleOn:                   "on",
	ToggleOff:                  "off",
	FailedStatuslineOption:     "Failed to update statusline option: ",
	FailedStatuslinePosition:   "Failed to update statusline position: ",
	FailedStatuslineVisibility: "Failed to update statusline visibility: ",
	RestartIssued:              "Restarting: rebuilding the service and bringing it back up on the current code.",
	RestartScheduled:           "Restart scheduled: the answer you are waiting for is delivered first, then the service is rebuilt and brought back up.",
	RestartAlreadyUnderway:     "Restart already underway: the service will be brought back up on the current code.",
	RestartDuringShutdown:      "Restart not issued: the service is already shutting down. Ask again once it is up.",
	RestartNoDoor:              "Restart not issued: this bridge cannot reach a service restart.",
	RestartUnreportable:        "Restart not issued: this bridge cannot report how the restart request ended.",
	RestartFailed:              "Restart not issued: ",
	// Row 6.10, measured over the journal of the runs these lines were said in (2026-11-01 to 2026-12-04):
	// the promise that whatever the run had already written would arrive stood over runs whose journal
	// answered 400 RICH_MESSAGE_TEXT_TOO_LONG, a payload split into parts and closings with
	// outcome=nothing-to-send, so the promise left and the reader's own controls came in its place.
	RebootIssued:          "♻️ Rebooting right away; the run that was going is cut. /reboot repeats this ask, /restart brings the service back up on a rebuilt binary.",
	RebootAlreadyUnderway: "♻️ A restart is already underway - I am not starting a second one. /reboot repeats it once the service is back.",
	PositionLabel:         "Position",
	PositionHeader:        "header",
	PositionFooter:        "footer",
	PositionButtonHeader:  "Header", PositionButtonFooter: "Footer",
	MenuNewSession:               "🚀 New session",
	MenuProjects:                 "🗂 Projects",
	MenuSettings:                 "⚙️ Settings",
	MenuManagement:               "🛠 Management",
	MenuStopRun:                  "🛑 Stop",
	MenuRebootNow:                "♻️ Reboot now",
	MenuUpdate:                   "⬆️ Update",
	UpdateAlreadyLatest:          "The latest release is %s; this service is already on it or newer.",
	UpdateInstalled:              "Installed the latest release %s; the service is coming back up on it.",
	UpdateInstalledNoDoor:        "The latest release %s is in place; this bridge holds no door a restart can be issued through, so the service runs the fresh release only after a restart.",
	UpdateCheckFailed:            "Could not check GitHub for the latest release: ",
	UpdateInstallFailed:          "Could not install the fresh release: ",
	ProjectAdd:                   "🆕 Add project",
	DirChoose:                    "Choose current directory",
	DirCreate:                    "🆕 Create new dir",
	DirUp:                        "⬀ ../",
	FileListing:                  "Files in this project:",
	FileNoProject:                "This chat works in no project, so there are no files to show.",
	FileOverSendBudget:           "File %s was not sent: it weighs %s, and the transport carries files of no more than %s; its path in the project: %s - a session working in this project can read it.",
	FileLandingOffer:             "📥 %s was downloaded by the bridge into its temporary directory; the project does not hold this file yet.",
	FileLandingPut:               "💾 Put in project",
	FileLanded:                   "File %s (%s) written into the project directory %s.",
	FileLandingTaken:             "The name %s is already taken in the project directory %s; nothing was written and nothing replaced.",
	FileLandingNoUsableName:      "The name %q you sent is not a file name; there is nowhere to write it.",
	FilePhotoLost:                "📥 The photo did not arrive: %s",
	FileDocumentLost:             "📥 The file %s did not arrive: %s",
	SessionNew:                   "➕ New session",
	PagerPrev:                    "⬅ Prev",
	PagerManage:                  "⚙ Manage",
	PagerNext:                    "➡ Next",
	SessionsDeleteAll:            "🗑 Delete all sessions",
	DeleteProject:                "🗑 Delete project",
	ConfirmDeleteProject:         "▸ Delete project and all its sessions",
	ConfirmDeleteProjectText:     "Delete this project with every one of its sessions? The chats working in it are unbound, and the folder on disk is kept.",
	ProjectDeleted:               "Project deleted.",
	ConfirmDelete:                "▸ Delete",
	ConfirmDeleteSessions:        "Delete the finished sessions of this project? The sessions that are still working are kept.",
	Cancel:                       "Cancel",
	QuestionAnswered:             "✅ Your answer was carried to the question:",
	QuestionAnsweredByTypedWords: "✅ Your words were carried to the question that offered choices. Tapping a choice no longer works:",
	QuestionUncarried:            "🚫 This question was asked in the agent own interface, and it cannot be answered from the chat. I will not answer it in your place.",
	QuestionAmbiguous:            "This chat has several questions open, and I do not guess which one your message answers. It went as an ordinary message. Answer through the controls of the question you meant:",
	QuestionTaken:                "✅ The choice taken:",
	QuestionTakenUnnamed:         "✅ Answer accepted.",
	QuestionRefusalTaken:         "✅ Refusal accepted.",
	// Short words, because a statusline footer is a strip of small text between two of the reader's own
	// messages, and "the run has not read it yet" is what the second word promises and the first one must not
	// claim. The run is named where it cannot be misread: "carried into the run" names the run, and
	// "waiting for its turn" says whose turn the message waits for without promising the wait is over.
	StatuslineArrivalJoined:        "carried into the run",
	StatuslineArrivalWaiting:       "waiting for its turn",
	ReportContextCompacted:         "⏳ Context compacted",
	ReportContextCompacting:        "⏳ Preparing to compact the context - this takes minutes",
	ReportContextCompactingOngoing: "⏳ The context has been compacting for " + IntervalSlot + ", the agent keeps working. /stop - interrupt",
	ReportContextCompactedTimed:    "⏳ Context compacted in " + IntervalSlot, ReportContextCompactionCut: "⏳ Context compaction interrupted",
	ReportContextCompactionFailed: "⏳ Context compaction failed",
	ReportStepRetryStarted:        "↻ Step retry",
	ReportStepRetryFinished:       "↻ Step retry finished",
	ReportSummaryScheduled:        "↻ Compaction retry postponed",
	ReportSummaryStarted:          "↻ Compaction retry started",
	ReportSummaryFinished:         "↻ Compaction retry finished",
	ReportAgentNotice:             "ℹ️ The agent reported",
	// The two lines of a restart the reader asked for with a tap. The first is said by the bridge at the
	// moment the host ends, so the chat is not left holding nothing while its agent process is gone; the
	// second is said at the wake-up, and names who woke the agent and whose ask it was - a run that starts
	// with no reader message has to say why it exists.
	//
	// Row 6.10 took out of these three lines everything the journal of the same runs did not show kept: the
	// owed line sent the reader to the journal for two facts the message could carry itself (the journal line
	// beside it names them literally), so the control now rides the value the centre hands this line; and the
	// claim that the agent goes on working without waiting for a message was answered by the reader's own two
	// messages of 2026-11-20 - «ты перезапустился, но не запустил себя сам» -
	// so each line states the fact it was emitted for and names the control this bridge really answers.
	ReportSelfRestartEnded:        "🔁 The host of this session ended at your ask. Your next message is read by the fresh process; if it did not come up, /reboot brings the service back.",
	ReportSelfRestartWakeUp:       "🔁 I came back up by myself: the bridge woke me with your ask. /stop - interrupt this run.",
	ReportSelfRestartWakeUpAgo:    "🔁 I came back up by myself - your ask was accepted " + IntervalSlot + " ago. The bridge woke me with that same ask. /stop - interrupt this run.",
	ReportSelfRestartWakeOwed:     "🔁 The wake-up your ask asked for is still not delivered: your ask was accepted " + IntervalSlot + " ago. No run has brought it. Bring the service back: " + ControlSlot,
	ReportSelfRestartWakeBlocked:  "🔁 The wake-up your ask asked for did not open its session. The control that brings the service back: " + ControlSlot + ".",
	ReportSessionHandoffOpened:    "🔁 The run ordered this work to go on in a new session: I closed this host, raised a fresh process, and handed it what was ordered.",
	ReportSessionHandoffContinued: "🔁 The run ordered this work to go on: the fresh process reads the same session record that ordered the change.",
	ReportSessionHandoffRefused:   "🔁 The order to open the next session was not carried out: the last such change happened " + IntervalSlot + " ago. The chain of orders stands under this window; the unit name and the control that brings the service back are in the journal.",
	// Failure() puts the door reason behind the sentence with its own colon, so no slot belongs in this line.
	// The line ends where a value begins: Failure() concatenates without a separator of its own, and the
	// reading of 2026-12-04 showed the reader one word made of two sentences - the table label run
	// straight into the door reason, with no separator of its own.
	RebootBinaryNotRebuilt:   "🔁 The binary was not rebuilt: ",
	StopRunAcknowledged:      "🛑 Stopping. The agent accepted the stop.",
	StopRunUnacknowledged:    "🛑 The agent did not confirm the stop - the run may still be going. /stop repeats the attempt.",
	StopRunNothingInFlight:   "🛑 There is nothing to stop: this chat holds no run of mine.",
	StopRunRefused:           "🛑 The agent refused to stop: " + ReasonSlot,
	StopRunAnswerKept:        "What you already saw in the draft has become a message.",
	StopRunQuestionsReleased: "The agent was waiting for your answer to " + CountSlot + "; it is not waiting for it now.",
	// The line of a finished tool call is its icon and the time the agent measured - no word of either,
	// at the reader's word on 2026-11-10 («убери ... словесный статус. Иконки и времени вполне
	// достаточно»). Two forms each, because a step the agent gave no timing for must not be shown an icon
	// with an empty place after it.
	ToolStepDone:           "✅ " + IntervalSlot,
	ToolStepDoneNoTiming:   "✅",
	ToolStepFailed:         "❌ " + IntervalSlot,
	ToolStepFailedNoTiming: "❌",
	ToolCallRunning:        "⏳",
	ToolStepCut:            "output cut",
	ToolStepNoOutput:       "output empty",
	// The whole text of a result the agent side itself cut lives in a file the result names; the whole
	// text of a call this interface cut lives in the run's session record. The two pointers are two
	// sentences because they point at two different places, and a reader who is told only that
	// something was left out is told nothing he can act on.
	ToolStepWholeOutput: "in full: " + FileSlot,
	ToolTextCut:         "📄 Not everything is shown: " + OmittedSlot + " of " + TotalSlot + " left out; in full in the pi session, call " + CallSlot,
	ToolTextCutNoCall:   "📄 Not everything is shown: " + OmittedSlot + " of " + TotalSlot + " left out; in full in the pi session of this run",
	QuestionHeader:      "❓ Question:",
	QuestionClosed:      "This question is no longer open: the run that asked it has ended, and nobody is waiting for your answer.",
	FolderMarker:        "📁",
}

// IntervalSlot marks the place a sentence gives to an interval the centre measured. It is spelled
// once so the table above can still be read as sentences, and the substitution that fills it happens
// in ReportLine rather than in the code that measured the interval, which has no business knowing
// that "min" is how this interface says it.
const IntervalSlot = "{interval}"

// ControlSlot carries the control the centre read from the deployment record for a wake-up that could
// not open its session. Like every slot here it is a marker in the table sentence, and fill decides
// whether a value reaches it.
const ControlSlot = "{control}"

// OmittedSlot, TotalSlot and CallSlot mark the places the sentence of a cut tool block gives to the
// characters this block left out, the characters the text runs to, and the handle of the call it came
// from. They are separate constants rather than one shared count slot because a sentence about text
// this interface left out carries three values, and naming which is which is what keeps the wording
// from being assembled in the bridge.
const (
	OmittedSlot = "{omitted}"
	TotalSlot   = "{total}"
	CallSlot    = "{call}"
)

// ReportLine words a report concept for a reader of Telegram and adds the values the agent gave:
// the attempt number it named, its own compaction reason, the error text it produced. The values are
// passed through and never reworded - what this table owns is the sentence, and an interface decides
// whether a value reaches its reader at all. A concept this table has no word for yields an empty
// string rather than an invented line, so an unmapped concept is visible as a missing report instead
// of a wrong one.
func ReportLine(info contract.ReportInfo) string {
	interval := humanInterval(info.Elapsed)
	var code Code
	switch info.Kind {
	case contract.ReportContextCompacted:
		code = ReportContextCompacted
		if interval != "" {
			code = ReportContextCompactedTimed
		}
	case contract.ReportContextCompacting:
		// One concept, two sentences: the first says the agent began, the second says the wait has
		// gone on long enough that the reader is owed more than the announcement - how long it has
		// gone, and the control that stops it. Only the measured interval tells the two apart, so the
		// interval is what picks the code.
		code = ReportContextCompacting
		if interval != "" {
			code = ReportContextCompactingOngoing
		}
	case contract.ReportContextCompactionCancelled:
		code = ReportContextCompactionCut
	case contract.ReportContextCompactionFailed:
		code = ReportContextCompactionFailed
	case contract.ReportStepRetryStarted:
		code = ReportStepRetryStarted
	case contract.ReportStepRetryFinished:
		code = ReportStepRetryFinished
	case contract.ReportSummaryRetryScheduled:
		code = ReportSummaryScheduled
	case contract.ReportSummaryRetryStarted:
		code = ReportSummaryStarted
	case contract.ReportSummaryRetryFinished:
		code = ReportSummaryFinished
	case contract.ReportAgentNotice:
		code = ReportAgentNotice
	case contract.ReportSelfRestartHostEnded:
		code = ReportSelfRestartEnded
	case contract.ReportSelfRestartWakeOwed:
		code = ReportSelfRestartWakeOwed
	case contract.ReportSelfRestartWakeBlocked:
		// A wake-up whose raise gave up: the reader is owed the control he can pull, not only the fact
		// that something is owed. The reason the harness gave rides the values this function already
		// passes through below.
		code = ReportSelfRestartWakeBlocked
	case contract.ReportSelfRestartWakeUp:
		// The age of the window is what the reader asked to see beside the wake-up, and it is a measured
		// interval rather than a value the agent handed over - so the interval picks the sentence, the way
		// it picks the two forms of a compaction that has gone on long enough to name.
		code = ReportSelfRestartWakeUp
		if interval != "" {
			code = ReportSelfRestartWakeUpAgo
		}
	case contract.ReportSessionHandoffOpened:
		code = ReportSessionHandoffOpened
	case contract.ReportSessionHandoffContinued:
		// Which record the successor reads is the fact the centre measured; the record itself reaches the
		// reader as the value Detail already carries.
		code = ReportSessionHandoffContinued
	case contract.ReportSessionHandoffRefused:
		// The age the centre carried as a measured interval is what names the bound; without it the sentence would
		// promise a window it cannot show.
		if interval != "" {
			code = ReportSessionHandoffRefused
		}
	// contract.ReportAgentStatus is deliberately absent from this table. The Master ruled on
	// 2026-11-03 that the agent's own status line is not relayed to him as a report: the text the
	// adapter hands over arrives mangled, and gluing a sentence in front of mangled text only makes a
	// broken message look deliberate. Agent status is meant to reach a reader through row 12.2 - one
	// live line rather than messages arriving mid-stream - so the concept is not worded here, and the
	// empty answer is what the render paths read as a decline.
	default:
		return ""
	}
	line := sentences[code]
	if slot := strings.Index(line, ControlSlot); slot >= 0 {
		line = line[:slot] + strings.TrimSpace(info.Control) + line[slot+len(ControlSlot):]
	}
	if slot := strings.Index(line, IntervalSlot); slot >= 0 {
		line = line[:slot] + interval + line[slot+len(IntervalSlot):]
	}
	if info.Attempt > 0 {
		line = fmt.Sprintf("%s (attempt %d)", line, info.Attempt)
	}
	// Which values reach a reader is this interface's decision, and the compaction reason is the
	// case that makes the rule explicit. The agent names why it narrowed the context with a word of
	// its own vocabulary — "manual", "auto", "threshold" — and a reader can do nothing with
	// "threshold": the line they get for it is «⏳ Context compacted: threshold», which is the message
	// that started the investigation of 2026-11-07 and asked a meaning that was never in it. So the
	// reason stops here for the three kinds that carry it as a stage label, while the value keeps
	// travelling to any interface that can do something with it. A failure is different: the text it
	// carries is a sentence the agent wrote for whoever is reading, so it is passed through.
	switch info.Kind {
	case contract.ReportContextCompacting, contract.ReportContextCompacted, contract.ReportContextCompactionCancelled:
		return line
	}
	if detail := strings.TrimSpace(info.Detail); detail != "" {
		line = fmt.Sprintf("%s: %s", line, detail)
	}
	return line
}

// ToolStepSummary words one finished tool call for the line a reader sees without opening anything:
// which way the step ended, how long it took, and that the text inside is only a window when the
// result itself says the output was cut - or nothing at all, which is its own fact about a step.
//
// Either side may call the step a failure: the result itself (a shell exit code, a script's own
// outcome line) or the flag the agent side put on the finished call. The line carries the failure mark
// if either does, because a reader shown the done mark by a call the agent marked as an error has been told
// the opposite of what the run measured.
//
// shapeRead says whether the result reported anything about itself at all. It is asked because the
// two sources of the timing disagree in kind: the duration the agent side measured is a number, and
// the wall time a result writes into its own header is words the agent wrote - which travel as
// written, and only when there is no measured number to prefer.
func ToolStepSummary(shape ToolResultShape, shapeRead bool, isError bool, durationMS int64, resultEmpty bool) string {
	interval := stepInterval(time.Duration(durationMS) * time.Millisecond)
	if interval == "" && shapeRead {
		interval = strings.TrimSpace(shape.WallTime)
	}
	failed := isError || (shapeRead && !shape.Completed)
	code := ToolStepDone
	switch {
	case failed && interval != "":
		code = ToolStepFailed
	case failed:
		code = ToolStepFailedNoTiming
	case interval != "":
		code = ToolStepDone
	default:
		code = ToolStepDoneNoTiming
	}
	line := fill(sentences[code], IntervalSlot, interval)
	if resultEmpty {
		line += ", " + sentences[ToolStepNoOutput]
	}
	if shapeRead && shape.Truncated {
		line += ", " + sentences[ToolStepCut]
	}
	return line
}

// fill gives one slot of a table sentence the value the centre carried. A sentence that does not carry
// that slot is handed back untouched: the table, not the caller, decides which of its sentences speak
// of a value.
func fill(line, slot, value string) string {
	at := strings.Index(line, slot)
	if at < 0 {
		return line
	}
	return line[:at] + value + line[at+len(slot):]
}

// countedRunes says a number of characters the way a reader of Russian counts them, so that the note of
// a cut block states an amount in words that fit the amount rather than in one form that fits none.
func countedRunes(n int) string {
	return fmt.Sprintf("%d %s", n, humanPlural(n, "character", "characters"))
}

// stepInterval says how long one finished step of the run took. humanInterval rounds anything under a
// second to "less than a second", which is the right thing to say about a wait in the run's life and no
// thing at all to say about a tool call: telling a 40 ms lookup from a 900 ms one is the whole point of
// the collapsed line of a finished step, and the agent reports its own steps to a tenth of a second. So
// a step keeps its milliseconds, and a step of a full second and more is spoken in whole time.
func stepInterval(d time.Duration) string {
	if d <= 0 {
		return ""
	}
	if d < time.Second {
		return fmt.Sprintf("%d ms", d.Milliseconds())
	}
	return humanInterval(d)
}

// humanInterval says how long something took in the words a reader of Telegram counts in: "2 min
// 39 s", "1 h 5 min", "40 s". A zero or negative interval is no interval at all and says nothing, so
// the caller's sentence keeps its unbuilt form; an interval that rounds below a second is named
// honestly rather than shown as "0 s". The two compaction sentences that carry a measured interval
// share this one helper, because the shape of a duration is one wording decision and not two.
func humanInterval(d time.Duration) string {
	if d <= 0 {
		return ""
	}
	rounded := d.Round(time.Second)
	if rounded < time.Second {
		return "less than a second"
	}
	hours := int64(rounded.Hours())
	minutes := int64(rounded.Minutes()) % 60
	seconds := int64(rounded.Seconds()) % 60
	parts := make([]string, 0, 3)
	if hours > 0 {
		parts = append(parts, fmt.Sprintf("%d h", hours))
	}
	if minutes > 0 {
		parts = append(parts, fmt.Sprintf("%d min", minutes))
	}
	// Seconds under an hour are worth their word; inside a span of hours they only make a long wait
	// read as precision this bridge never measured.
	if seconds > 0 && hours == 0 {
		parts = append(parts, fmt.Sprintf("%d s", seconds))
	}
	return strings.Join(parts, " ")
}

// ReasonSlot and CountSlot mark the places a sentence gives to a value the centre carried: the
// agent's own words on a refusal, and a count this interface renders in its own plural forms. Like
// IntervalSlot, they let the table above stay readable as sentences while the values are filled in by
// the function that owns the wording.
const (
	ReasonSlot = "{reason}"
	CountSlot  = "{count}"
	// FileSlot marks the place a sentence gives to a path the result named. Paths travel through this
	// package unchanged: what the agent side called the file is the file.
	FileSlot = "{file}"
)

// StopNotice words one stop request for its reader: which of the four things the stop turned out to be,
// whether a draft that was mid-delivery became a real message, and how many of the agent's own
// questions the stop closed unanswered.
//
// No sentence here claims the run has ended. The centre cannot prove it at this moment — the run's own
// end is a thing the bridge sees later, as the agent's settle — and a stop line that read as a
// completed stop is the exact line this change was written to remove. What the notice states is what
// the bridge holds: what it asked, and what came back.
//
// The agent's own reason on a refusal is passed through unchanged, as with every other value the agent
// produced: showing what the agent said is not this interface improving on it.
func StopNotice(fact contract.RunStopFact) string {
	var parts []string
	switch fact.Outcome {
	case contract.RunStopAcknowledged, contract.RunStopUnacknowledged,
		contract.RunStopNothingInFlight, contract.RunStopRefused:
		line := sentences[stopCode(fact.Outcome)]
		if slot := strings.Index(line, ReasonSlot); slot >= 0 {
			line = line[:slot] + fact.Reason + line[slot+len(ReasonSlot):]
		}
		parts = append(parts, line)
	default:
		// An outcome this table has no word for yields no line at all: a reader shown a stop notice that
		// invented its own fact is worse off than one told nothing.
		return ""
	}
	if fact.AnswerKept {
		parts = append(parts, sentences[StopRunAnswerKept])
	}
	if fact.ParkedQuestions > 0 {
		line := sentences[StopRunQuestionsReleased]
		count := fmt.Sprintf("%d %s", fact.ParkedQuestions, humanPlural(fact.ParkedQuestions, "question", "questions"))
		if slot := strings.Index(line, CountSlot); slot >= 0 {
			line = line[:slot] + count + line[slot+len(CountSlot):]
		}
		parts = append(parts, line)
	}
	return strings.Join(parts, " ")
}

// stopCode names the code of one outcome. The mapping lives here rather than in a table keyed by the
// outcome because the shared concept is a value and this package's table is keyed by its own codes:
// the outcome reaches this interface as a value, and the value is never the sentence.
func stopCode(outcome contract.RunStopOutcome) Code {
	switch outcome {
	case contract.RunStopAcknowledged:
		return StopRunAcknowledged
	case contract.RunStopUnacknowledged:
		return StopRunUnacknowledged
	case contract.RunStopNothingInFlight:
		return StopRunNothingInFlight
	default:
		return StopRunRefused
	}
}

// humanPlural picks the plural form a count asks for and returns the count's word rather than the count
// itself: the digits are already spelled by the caller. English asks one word for a single thing and one word
// for any number of them, so the choice is the count itself - not its last digit, which is what the rule this
// helper carried before row 6.13 decided by, and what made a count ending in 1 take the single form in the
// wording this table used before it moved.
func humanPlural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// Sentence returns the wording for a code. An unknown code yields an empty string rather than an
// invented one: a caller that meant to tell a reader something has to notice it did not.
func Sentence(code Code) string { return sentences[code] }

// CallNotExecutedNotice is the closing line of a run whose tool request never ran, naming the tool the run
// reached for. The table sentence on its own tells the reader to send the message again, and that is exactly
// what reproduces the ending: the run reaches for the same tool again and the bridge executes nothing again.
// Naming the tool is the difference between "send again" and "send again, or stop reaching for read", and the
// bridge holds that fact because the name sits inside the text it has already stripped.
//
// Where the text carried no name, the table sentence comes back unchanged: the bridge never names a tool it
// did not read.
// CallWrittenAsAnswerNotice is the silent line beside an answer that carried a tool request in its
// own text. It names the tool the markup carried and states what the reader cannot see: the bridge
// executed nothing. Where the markup held no name, the table sentence arrives unchanged - the bridge
// never names a tool it did not read.
func CallWrittenAsAnswerNotice(name string) string {
	tool := strings.TrimSpace(name)
	if tool == "" {
		return Sentence(AnswerCarriedCallAsText)
	}
	return "🛁 The agent wrote the call of the tool '" + tool + "' into its answer text, and the bridge did not run it. If it was a question to you, it never reached you: ask the agent to ask again."
}

func CallNotExecutedNotice(name string) string {
	tool := strings.TrimSpace(name)
	if tool == "" {
		return Sentence(RunClosedCallNotExecuted)
	}
	return fmt.Sprintf("🛁 The run asked for a tool named '%s', and this session declares no tool of that name, so the bridge executed nothing and no answer came. What it thought and did is in the messages above; send your message again, or work where that tool is declared.", tool)
}

// LostDeliveriesNotice is the line a run's own last message carries about the messages its transport
// refused twice: the table states the fact, the count and the kinds of block the refused payloads held come
// from the bridge reading its own payload back. Nothing lost is nothing said, which is why an empty count
// answers with no sentence at all (rows 2.2 and 3.1 of name-what-a-refused-delivery-lost).
func LostDeliveriesNotice(messages int, kinds []string) string {
	if messages <= 0 {
		return ""
	}
	line := Sentence(LostOneDelivery)
	if messages != 1 {
		line = fmt.Sprintf(Sentence(LostSeveralDeliveries), messages)
	}
	held := make([]string, 0, len(kinds))
	for _, kind := range kinds {
		if trimmed := strings.TrimSpace(kind); trimmed != "" {
			held = append(held, trimmed)
		}
	}
	if len(held) == 0 {
		return line + "."
	}
	return line + ": " + Labelled(LostDeliveryKindsLabel, strings.Join(held, ", ")) + "."
}

// StatuslineArrival is the footer's word for what became of the reader's last message: the text joined the
// run that was already going, or it waits for a run to end before the agent reads it (row 3.2 of
// reader-text-steers-the-run, D5 there: the reader is told once, in the run's own line, and no separate
// message is sent about it).
//
// The caller answers the third case by not calling: a chat whose reader message started its own run, or whose
// run has closed, has nothing to say here, and a footer that kept claiming a wait after the wait ended would
// be the same lie in the other direction.
func StatuslineArrival(joined bool) string {
	if joined {
		return sentences[StatuslineArrivalJoined]
	}
	return sentences[StatuslineArrivalWaiting]
}

// StreamLevelLabel composes the label a stream carries on a button: its own word and the word for
// the level it is on. The centre decides which stream and which level; the words and the shape of
// the line belong here.
func StreamLevelLabel(stream, level Code) string {
	return Sentence(stream) + ": " + Sentence(level)
}

// Marked puts the current-choice mark next to an option's own word, so the mark is a wording decision
// and not something each caller appends by hand.
func Marked(level Code) string {
	return Sentence(level) + " " + Sentence(DetailLevelMark)
}

// CadenceMenu is the block a reader reads at the top of the delivery submenu: the menu's own line, then
// every cadence the centre offers, in the order the centre lists them, with the one the chat holds marked.
// The reader chooses between whole sentences rather than between words that differ by one letter, and the
// list is the one the drawn rows walk - a window added in the centre appears in this text without a second
// list having to remember it.
func CadenceMenu(current Code) string {
	lines := []string{Sentence(CadenceMenuHeader)}
	for _, choice := range cadenceChoices() {
		code := choice.code
		if code == current {
			lines = append(lines, Marked(code))
			continue
		}
		lines = append(lines, Sentence(code))
	}
	return strings.Join(lines, "\n")
}

// HarnessMenu is the block a reader reads at the top of the harness submenu: the menu's own line, then
// every harness this machine has, with the one the daemon is set to start marked. The harness names a
// machine carries (pi, omp), so the option words are the names themselves and not table sentences, and
// the last line says the fact the tap alone cannot: the daemon starts its CLI at launch, so a new
// harness applies on the next start.
func HarnessMenu(current string, harnesses []string) string {
	lines := []string{Sentence(HarnessMenuHeader)}
	for _, h := range harnesses {
		if h == current {
			lines = append(lines, ControlMark(true)+" "+h)
			continue
		}
		lines = append(lines, h)
	}
	lines = append(lines, Sentence(HarnessRestartNote))
	return strings.Join(lines, "\n")
}

// ThinkingMenu is the body of the reasoning-level screen: the header, then the levels the conversation's
// model accepts with the held one marked - the marks are the ones the controls carry, so the words and
// the keyboard say one thing.
func ThinkingMenu(levels []string, held string) string {
	lines := []string{Sentence(ThinkingMenuHeader)}
	for _, l := range levels {
		if l == held {
			lines = append(lines, ControlMark(true)+" "+l)
			continue
		}
		lines = append(lines, l)
	}
	return strings.Join(lines, "\n")
}

// DetailMenuHeader is the block a reader reads at the top of the detail-levels menu. It is composed
// here because lines that belong to one screen are one wording decision, not four.
func DetailMenuHeader(thinking, tool Code, statusOn bool, cadence Code) string {
	status := Sentence(StatusLineOff)
	if statusOn {
		status = Sentence(StatusLineOn)
	}
	return Sentence(DetailLevelsHeader) + "\n" +
		StreamLevelLabel(DetailStreamThinking, thinking) + "\n" +
		StreamLevelLabel(DetailStreamToolActions, tool) + "\n" +
		status + "\n" +
		Labelled(CadenceLabel, Sentence(cadence))
}

// DetailStreamHeader is the line that says which stream a level submenu belongs to.
func DetailStreamHeader(stream, level Code) string {
	return Sentence(stream) + " detail: " + Sentence(level)
}

// StatusLineMenu is the block a reader reads at the top of the statusline submenu: the menu's own
// line, the state the setting is in, then the entries it offers. The order is the reader's order and
// therefore written here rather than assembled by a caller.
func StatusLineMenu(on bool) string {
	return strings.Join([]string{
		Sentence(StatusLineMenuHeader),
		ToggleState(on),
		Sentence(StatusLineElementState),
		Sentence(StatusLineElementProject),
		Sentence(StatusLineElementContext),
		Sentence(StatusLineElementTokens),
		Sentence(StatusLineElementSession),
		Sentence(StatusLineElementChange),
		Sentence(StatusLineElementProgress),
		Sentence(StatusLineElementPublished),
	}, "\n")
}

// ToggleState is the word a switch carries: one for on, one for off.
func ToggleState(on bool) string {
	if on {
		return Sentence(ToggleOn)
	}
	return Sentence(ToggleOff)
}

// Toggle composes a labelled switch: the label's word, a colon, the state's word.
func Toggle(label Code, on bool) string {
	return Sentence(label) + ": " + ToggleState(on)
}

// Failure composes a refusal: the phrase this table carries, followed by the reason the layer that
// answered gave. Both halves are needed - a reader told only that something failed cannot act on it.
func Failure(code Code, reason string) string {
	return Sentence(code) + reason
}

// Labelled composes a label and a value this package has no word for - a position the centre named,
// an element the centre chose. The label is the table's; the value is passed through as it is.
func Labelled(label Code, value string) string {
	return Sentence(label) + ": " + value
}

// ElementHeader is the line that opens an element submenu. The element is the centre's fact and the
// colon is this interface's formatting; the name itself is passed through because this daemon shows a
// reader the same word the callback carries, and changing that is a wording decision of its own.
func ElementHeader(element string) string {
	return element + ":"
}

// StatusWork is what the /status answer knows about a project's work, in primitives: the bridge maps the
// centre's answer into it, so the wording table names no port type and no planning file, and the answer can be
// composed without a caller holding a struct from another package.
type StatusWork struct {
	// Unreadable is the planning reader's own words when the read failed. It comes before the other cases: a
	// project whose planning state could not be read is not a project with nothing open, and the reader is
	// told which of the two this is.
	Unreadable string
	// Several and Names: more than one open change and nothing in them naming which one the work stands on.
	Several bool
	Names   []string
	// Change and its counts. HasChecklist false means the change has no tasks yet, and then no share is
	// said: a share of nothing is not a fact a reader can act on. Store is the OpenSpec root the change lives
	// in, named the way that root names itself; empty means the reading found no root to name.
	Change       string
	Store        string
	HasChecklist bool
	Closed       int
	Total        int
	Share        int
	// GoalState is what the change's record says about its goal. GoalReason, GoalHands and BlockedOnRow are
	// what it gives with a goal that is not moving on its own - and a reader who sees "blocked" with a reason
	// and hands knows the difference between a slow agent and an agent waiting on them.
	GoalState  string
	GoalReason string
	// GoalSetBy is the hand the record says set the goal state: "agent" or "reader", empty when the record predates
	// the field or names no hand. It is what makes an agent's block read apart from the reader's own block.
	GoalSetBy    string
	GoalHands    []string
	BlockedOnRow string
	// GoalAge is how long the goal state has been standing, measured by the caller from the record's own stamp. A
	// zero duration means the record carries no stamp, and then no age is said: an age of zero would claim the goal
	// was set this instant, which is a fact nobody measured.
	GoalAge time.Duration
	// NextRow is the number of the first row of the checklist still open - where the work stands - empty when the
	// change holds no checklist or no open row.
	NextRow string
	// GoalLeftRow is the row an interruption names as the one it left open, read out of the record. It is empty for
	// every other state, and a record that names no row gets no row line: the row is not invented out of the
	// checklist just because a state calls for one.
	GoalLeftRow string
	// Holder and which side of this chat it is on. Another session's counts are that session's progress.
	Holder        string
	HeldHere      bool
	HeldElsewhere bool
}

// goalHandsSentence says whose hands a goal state is in, out of the hand the record named as its setter. An empty
// record hand answers "", because hands that are not in the record are not invented into the reader's answer.
func goalHandsSentence(state, setBy string) string {
	hand := strings.ToLower(strings.TrimSpace(setBy))
	if hand == "" {
		return ""
	}
	switch hand {
	case "reader":
		if state == "interrupted" {
			return Sentence(StatusGoalInterruptionLine)
		}
		if state == "blocked" {
			return Sentence(StatusGoalReaderBlockLine)
		}
		return Sentence(StatusGoalReaderStopLine)
	case "agent":
		if state == "interrupted" {
			return Sentence(StatusGoalInterruptionLine)
		}
		switch state {
		case "active":
			return Sentence(StatusGoalAgentCarriesLine)
		case "blocked":
			return Sentence(StatusGoalAgentBlockLine)
		case "paused":
			return Sentence(StatusGoalAgentRestLine)
		}
	}
	return ""
}

// goalSpan says how long a goal has been standing in the unit a reader counts projects in: minutes inside an hour,
// whole hours inside a day, whole days beyond that. Ten seconds of a standing goal is said as "under a minute", not
// as a bare figure of seconds, because the record's second is not a precision the reader's question was asking for.
func goalSpan(d time.Duration) string {
	switch {
	case d <= 0:
		return ""
	case d < time.Minute:
		return "under a minute"
	case d < time.Hour:
		return fmt.Sprintf("%d min", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	}
}

// StatusWorkAnswer composes the part of the /status answer that speaks about a project's work. An empty answer
// means there is nothing to say - the project holds no open change - and the caller leaves the answer it had,
// so a quiet project reads to its reader exactly as it did before these lines existed.
func StatusWorkAnswer(w StatusWork) string {
	if w.Unreadable != "" {
		return fmt.Sprintf(Sentence(StatusWorkUnreadableLine), w.Unreadable)
	}
	if w.Several {
		return fmt.Sprintf(Sentence(StatusWorkSeveralLine), strings.Join(w.Names, ", "))
	}
	if w.Change == "" {
		return ""
	}
	lines := []string{fmt.Sprintf(Sentence(StatusWorkChangeLine), w.Change)}
	if w.Store != "" {
		lines = append(lines, fmt.Sprintf(Sentence(StatusWorkStoreLine), w.Store))
	}
	if w.HasChecklist {
		lines = append(lines, fmt.Sprintf(Sentence(StatusWorkTasksLine), w.Closed, w.Total, w.Share))
	} else {
		lines = append(lines, Sentence(StatusWorkNoChecklistLine))
	}
	if w.GoalState != "" {
		state := w.GoalState
		if w.GoalReason != "" {
			state += " - " + w.GoalReason
		}
		lines = append(lines, fmt.Sprintf(Sentence(StatusGoalLine), state))
		if hands := goalHandsSentence(w.GoalState, w.GoalSetBy); hands != "" {
			lines = append(lines, hands)
		}
		if span := goalSpan(w.GoalAge); span != "" {
			if w.GoalState == "active" {
				lines = append(lines, fmt.Sprintf(Sentence(StatusGoalAgeLine), span))
			} else {
				lines = append(lines, fmt.Sprintf(Sentence(StatusGoalRestAgeLine), span))
			}
		}
		if w.NextRow != "" && w.GoalState == "active" {
			lines = append(lines, fmt.Sprintf(Sentence(StatusGoalStandingLine), w.NextRow))
		}
		if w.GoalState == "interrupted" && w.GoalLeftRow != "" {
			lines = append(lines, fmt.Sprintf(Sentence(StatusGoalLeftRowLine), w.GoalLeftRow))
		}
		if len(w.GoalHands) > 0 {
			lines = append(lines, fmt.Sprintf(Sentence(StatusGoalHandsLine), strings.Join(w.GoalHands, ", ")))
		}
		if w.BlockedOnRow != "" {
			lines = append(lines, fmt.Sprintf(Sentence(StatusGoalTaskLine), w.BlockedOnRow))
		}
	}
	if w.Holder != "" {
		switch {
		case w.HeldElsewhere:
			lines = append(lines, fmt.Sprintf(Sentence(StatusHolderOtherLine), w.Holder))
		case w.HeldHere:
			lines = append(lines, Sentence(StatusHolderHereLine))
		}
	}
	return strings.Join(lines, "\n")
}

// StatusLineProgress is the share of an OpenSpec change's tasks that are closed, as the status line shows
// it. Both numbers travel together because a closed count without its total is a progress claim the reader
// cannot place.
func StatusLineProgress(closed, total int) string {
	return fmt.Sprintf(Sentence(StatusLineTasksProgress), closed, total)
}

// Folder names a directory button: the marker this table carries and the name the centre was given.
func Folder(name string) string {
	return Sentence(FolderMarker) + " " + name
}

// SessionExchangePair lays one recorded exchange out the way this interface shows it. The agent's
// store and the centre carry the question and the answer apart - a pair is two values, not a string -
// and this is where they become the two lines a reader reads when a session is reopened. Another
// interface is free to word the same pair another way.
func SessionExchangePair(question string, answer string) string {
	return "Q: " + question + "\nA: " + answer
}

// Command names a command button. The command itself is the centre's fact; the leading slash is how
// this interface shows one.
func Command(name string) string {
	return "/" + name
}

// CutRunWords renders one of the three cut-run sentences. attemptsLeft is the reader's stake in the resumed
// one - how much of the bridge's own budget is still behind that run - and causeClause belongs to the
// unknown-cause one, because a stop the bridge can name is not the same sentence as a stop it cannot.
func CutRunWords(code Code, attemptsLeft int, causeClause string) string {
	sentence, known := sentences[code]
	if !known {
		return ""
	}
	switch code {
	case CutRunResumed:
		return fmt.Sprintf(sentence, attemptsLeft)
	case CutRunUnknownCause:
		return fmt.Sprintf(sentence, causeClause)
	default:
		return sentence
	}
}
