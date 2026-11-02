package telegram

import "strings"

// Code names a sentence the bridge shows a reader of Telegram. The centre carries the code;
// this package carries the words. A wording change is then an edit in one table instead of a
// hunt through the code that decides what happens, and a test can assert what a user is told
// without running a daemon.
type Code string

const (
	// RunInterrupted is the outcome line when the stream ended before the answer did.
	RunInterrupted Code = "run-interrupted"
	// DaemonRestarted is the outcome line of a run the drain ended by asking the manager to
	// finish it. It names the daemon restart: a chat watching a reinstall is not served by an
	// unexplained interruption.
	DaemonRestarted Code = "daemon-restarted"
	// GenerationStopped is the system line the agent harness writes into the streamed text when
	// it cut a run. It is harness bookkeeping, not answer text, and it never reaches a reader as
	// part of an answer - the centre strips it, and it is named here because it is still wording.
	GenerationStopped Code = "generation-stopped"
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
)

var sentences = map[Code]string{
	RunInterrupted:           "⚠️ The run was interrupted before its answer finished. Send your message again to continue.",
	DaemonRestarted:          "⚠️ The daemon restarted while this run was working, so its turn was ended. What the run had already written is above; the rest of that answer is not coming. Send your message again to continue.",
	GenerationStopped:        "Generation stopped",
	DetailLevelsHeader:       "Detail levels:",
	DetailStreamThinking:     "Thinking",
	DetailStreamToolActions:  "Tool actions",
	DetailStreamToolsShort:   "Tools",
	DetailLevelOff:           "off",
	DetailLevelSummary:       "summary",
	DetailLevelFull:          "full",
	DetailLevelMark:          "✓",
	StatusLineOn:             "Status line: on",
	StatusLineOff:            "Status line: off",
	StatusLineSubmenu:        "Status line ▸",
	StatusLineLabel:          "Status line",
	BackToMenu:               "◀ Назад",
	BackShort:                "◀ Back",
	StatusLineMenuHeader:     "Status line:",
	StatusLineElementState:   "State ▸",
	StatusLineElementProject: "Project ▸",
	StatusLineElementContext: "Context ▸",
	StatusLineElementTokens:  "Tokens ▸",
	StatusLineElementSession: "Session ▸",
}

// Sentence returns the wording for a code. An unknown code yields an empty string rather than an
// invented one: a caller that meant to tell a reader something has to notice it did not.
func Sentence(code Code) string { return sentences[code] }

// StreamLevelLabel composes the label a stream carries on a button: its own word and the word for
// the level it is on. The centre decides which stream and which level; the words and the shape of
// the line belong here.
func StreamLevelLabel(stream, level Code) string {
	return Sentence(stream) + ": " + Sentence(level)
}

// Marked puts the current-level mark next to a level's own word, so the mark is a wording decision
// and not something each caller appends by hand.
func Marked(level Code) string {
	return Sentence(level) + " " + Sentence(DetailLevelMark)
}

// DetailMenuHeader is the block a reader reads at the top of the detail-levels menu. It is composed
// here because lines that belong to one screen are one wording decision, not four.
func DetailMenuHeader(thinking, tool Code, statusOn bool) string {
	status := Sentence(StatusLineOff)
	if statusOn {
		status = Sentence(StatusLineOn)
	}
	return Sentence(DetailLevelsHeader) + "\n" +
		StreamLevelLabel(DetailStreamThinking, thinking) + "\n" +
		StreamLevelLabel(DetailStreamToolActions, tool) + "\n" +
		status
}

// DetailStreamHeader is the line that says which stream a level submenu belongs to.
func DetailStreamHeader(stream, level Code) string {
	return Sentence(stream) + " detail: " + Sentence(level)
}

// StatusLineMenu is the block a reader reads at the top of the statusline submenu: the menu's own
// line and the entries it offers, composed here because a list of entries is one wording decision.
func StatusLineMenu() string {
	return strings.Join([]string{
		Sentence(StatusLineMenuHeader),
		Sentence(StatusLineElementState),
		Sentence(StatusLineElementProject),
		Sentence(StatusLineElementContext),
		Sentence(StatusLineElementTokens),
		Sentence(StatusLineElementSession),
	}, "\n")
}
