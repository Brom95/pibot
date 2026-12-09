package telegram

import strconv "strconv"

// ScreenKind identifies a screen in the Telegram navigation graph.
type ScreenKind string

const (
	ScreenStart    = ScreenKind("start")
	ScreenProjects = ScreenKind("projects")
	ScreenSessions = ScreenKind("sessions")
	ScreenManage   = ScreenKind("manage")
	// ScreenManagement is the management submenu of the start screen: the two emergency controls and
	// the way back (the-start-menu-points-at-the-project-and-hides-management, the reader's word of
	// 2026-12-09).
	ScreenManagement = ScreenKind("management")
	ScreenDetail     = ScreenKind("detail")
	// ScreenFileListing is the file listing of files-travel-between-the-chat-and-the-project. The identity is
	// the one the centre names in ScreenIDs, and the paging controls of the listing carry it: the screen the
	// reader is on is what his page control has to name.
	ScreenFileListing = ScreenKind("file-listing")
	// ScreenDirBrowser is the project-choice browser, which walks directories to pick a project. Its page
	// controls name the directory they continue by the key this bridge issued for it, exactly as the file
	// listing's page controls do (row 1.2 of one-directory-screen-for-files-and-projects).
	ScreenDirBrowser = ScreenKind("dir-browser")
)

// NavAction categorizes a navigation callback.
type NavAction string

const (
	NavBack    = NavAction("back")
	NavForward = NavAction("forward")
	NavPage    = NavAction("page")
	NavActionC = NavAction("action")
)

// NavCallback represents a parsed unified navigation callback.
type NavCallback struct {
	Action  NavAction
	Screen  ScreenKind
	ID      string
	Page    int
	Session string
	Element string
	Value   string
}

// BackCallback builds the unified back callback for a screen.
func BackCallback(screen ScreenKind) string {
	return "nav:back:" + string(screen)
}

// ForwardCallback builds the unified forward callback for a screen and id.
func ForwardCallback(screen ScreenKind, id string) string {
	return "nav:forward:" + string(screen) + ":" + id
}

// ProjectSessionsCallback builds the unified sessions-list forward callback using a
// short numeric index into the merged projects list, keeping the callback well under
// Telegram's 64-byte callback_data limit regardless of project path length.
func ProjectSessionsCallback(index int) string {
	return "nav:forward:sessions:" + strconv.Itoa(index)
}

// ProjectsListCallback builds the unified projects-browser forward callback.
// The projects browser is a global merged view, so no root id is needed and the
// callback stays well under Telegram's 64-byte callback_data limit.
func ProjectsListCallback() string {
	return "nav:forward:projects"
}

// PageCallback builds the unified page callback for a screen, id, and page.
func PageCallback(screen ScreenKind, id string, page int) string {
	return "nav:page:" + string(screen) + ":" + id + ":" + strconv.Itoa(page)
}

// SessionActionCallback builds the unified session switch callback from a
// short session key: nav:action:sessions:<key>.
//
// It takes the key and nothing else. Row 12.5c settled the mapping this closes on: the
// pairing of a session with the project it belongs to is kept by SessionKeys, which is
// where KeyFor records it, and a Telegram control carries only the short key this
// interface issued - which is what the rule «a press names a key this interface issued»
// asks of a builder. An unread project argument here was a second, unused spelling of
// the same fact, and a path glued onto a control is what produced a 95-byte key the
// daemon of 2026-11-03 20:24:40 sent and Telegram refused.
func SessionActionCallback(sessionKey string) string {
	return "nav:action:sessions:" + sessionKey
}

// NewActionCallback builds the new session callback for a directory. The argument is the short key
// DirKeys handed out for that directory, not the path (row 12.5): a Telegram button carries 1-64 bytes of
// callback_data, and a live project path glued onto this prefix is what produced the 95-byte key the
// daemon of 2026-11-03 20:24:40 sent and Telegram refused. The press resolves back to the directory.
func NewActionCallback(key string) string {
	return "nav:action:new:" + key
}

// FileDirActionCallback builds the control that opens one directory of a file listing: nav:action:files:<key>,
// where the key is the one DirKeys handed out for that directory. The press resolves back through that same
// mapping (HandleNavAction case "files"), so a directory no listing ever showed is refused, not opened.
func FileDirActionCallback(key string) string {
	return "nav:action:files:" + key
}

// FileSendActionCallback builds the control that asks for one file of a listing: nav:action:file:<key>, where
// the key is the one FileKeys handed out for that file. Row 3.1 of files-travel-between-the-chat-and-the-project
// answers the press; the key is issued with the listing, because the listing is what named the file.
func FileSendActionCallback(key string) string {
	return "nav:action:file:" + key
}

// FilePutActionCallback builds the control that sits under a document the reader sent: nav:action:fileput:<key>,
// the LandingDocs key for that document. Row 4.2 of files-travel-between-the-chat-and-the-project answers the
// press by writing the document into the project directory the chat works in; the key is issued when the document
// arrives, because that is the moment the bridge learned the document existed.
func FilePutActionCallback(key string) string {
	return "nav:action:fileput:" + key
}

// LastActionCallback builds the last working session callback.
func LastActionCallback() string {
	return "nav:action:last"
}

// UpdateActionCallback builds the update control's callback: a nav:action press like every control
// this interface owns (the-update-button-installs-the-latest-release-from-github).
func UpdateActionCallback() string {
	return "nav:action:update"
}

// StopActionCallback builds the reader's control that ends the run in flight, and RebootActionCallback
// the one that ends it and brings the daemon straight back up. Both are `nav:action:` presses because
// that is the shape every control this interface owns carries.
//
// Each of them is also the tap twin of a command the reader can type — `/stop` and `/reboot` — and the
// pair is deliberate: a control a run is stopped with has to be reachable when the keyboard in front of
// the reader is the one the run left on screen. Which shape he used is not a fact the centre is told
// about; both reach the same handler.
func StopActionCallback() string {
	return "nav:action:stop"
}

// RebootActionCallback builds the emergency restart press. It is a different control from the held
// restart the `/restart` command asks for, and the difference is not cosmetic: a held restart waits for
// the run in flight to settle, which is precisely the wait a reader looking at a run that will not
// settle cannot afford.
func RebootActionCallback() string {
	return "nav:action:reboot"
}

// AddActionCallback builds the add project callback for the directory a browser was opened over, carried
// as its DirKeys key rather than as a path (row 12.5).
func AddActionCallback(key string) string {
	return "nav:action:add:" + key
}

// DirActionCallback builds the directory-browser select callback for one of the directories the browser
// listed: nav:action:dir:<key>, the DirKeys key for that directory and not its path (row 12.5).
func DirActionCallback(key string) string {
	return "nav:action:dir:" + key
}

// NewFolderActionCallback builds the directory-browser new-folder callback for a parent directory:
// nav:action:newfolder:<key>, the DirKeys key of that parent (row 12.5).
func NewFolderActionCallback(key string) string {
	return "nav:action:newfolder:" + key
}

// ChooseDirActionCallback builds the directory-browser choose-current callback for the directory the
// browser is open over: nav:action:choose:<key>, its DirKeys key (row 12.5).
func ChooseDirActionCallback(key string) string {
	return "nav:action:choose:" + key
}

// CreateNewDirActionCallback builds the directory-browser create-new-dir callback for a parent directory:
// nav:action:create-newdir:<key>, its DirKeys key (row 12.5). This prefix is the longest one this package
// glues a directory key onto, at 23 bytes of the 64 a button can carry.
func CreateNewDirActionCallback(key string) string {
	return "nav:action:create-newdir:" + key
}

// UpDirActionCallback builds the directory-browser up-directory callback for the parent a browser would
// open: nav:action:up:<key>, its DirKeys key (row 12.5).
func UpDirActionCallback(key string) string {
	return "nav:action:up:" + key
}

// ManageActionCallback builds the manage menu forward callback using a short index.
func ManageActionCallback(index int) string {
	return "nav:forward:manage:" + strconv.Itoa(index)
}

// DeleteAllActionCallback builds the delete-all callback using a short index.
func DeleteAllActionCallback(index int) string {
	return "nav:action:delete-all:" + strconv.Itoa(index)
}

// DeleteProjectActionCallback builds the callback that starts the whole deletion of one project (row 3.1
// of delete-a-project-with-its-sessions), using a short index like the deletion of the finished sessions.
func DeleteProjectActionCallback(index int) string {
	return "nav:action:delete-project:" + strconv.Itoa(index)
}

// ConfirmDeleteProjectCallback builds the confirmation callback of the whole deletion, carrying the
// project's directory the way ConfirmDeleteCallback carries it for the finished sessions.
func ConfirmDeleteProjectCallback(projectDir string) string {
	return "confirm-delete-project:" + projectDir
}

// DetailActionCallback builds a detail level action callback.
func DetailActionCallback(stream string) string {
	return "nav:action:detail:" + stream
}

// StatuslineActionCallback builds the statusline submenu action callback.
func StatuslineActionCallback() string {
	return "nav:action:statusline-menu"
}

// StatuslineEnabledActionCallback builds the callback of the statusline on/off switch. It is an action of its
// own rather than the submenu's callback, because the control that wears a state has to move that state when it
// is pressed: until now that control carried the submenu's own key, so a press re-opened the screen and the
// state the label showed never changed.
func StatuslineEnabledActionCallback() string {
	return "nav:action:statusline-toggle"
}

// CadenceActionCallback builds the delivery submenu action callback.
func CadenceActionCallback() string {
	return "nav:action:cadence-menu"
}

// CadenceSetActionCallback builds the callback that puts a chat into one delivery cadence. The value it
// carries is the centre's name for the cadence, because the callback asks the centre to store it and the
// interface's words for the same choice are this package's to render, never to send.
func CadenceSetActionCallback(mode string) string {
	return "nav:action:cadence-set:" + mode
}

// HarnessActionCallback builds the harness submenu action callback - the settings-menu row that opens the
// harness choice (row 3.2 of pibot-selects-its-agent-harness).
func HarnessActionCallback() string {
	return "nav:action:harness-menu"
}

// HarnessSetActionCallback builds the callback that states the harness the reader tapped. The value it
// carries is the harness's own name, because the tap asks the wiring to write that name into the settings
// and the name is the one the agent layer resolves a CLI from.
func HarnessSetActionCallback(harness string) string {
	return "nav:action:harness-set:" + harness
}

// ThinkingSetActionCallback builds the callback that states the reasoning level the reader tapped. The
// value it carries is the level's own name in the agent's words, because the tap asks the centre to put
// the conversation on that level and the centre answers with the agent's own answer.
func ThinkingSetActionCallback(level string) string {
	return "thinking:" + level
}

// StatuslineOptionActionCallback builds a statusline option toggle callback.
func StatuslineOptionActionCallback(option string) string {
	return "nav:action:statusline-option:" + option
}

// StatuslineSubmenuActionCallback builds the statusline element submenu action callback.
func StatuslineSubmenuActionCallback(element string) string {
	return "nav:action:statusline-submenu:" + element
}

// StatuslinePositionActionCallback builds a statusline element position toggle callback.
func StatuslinePositionActionCallback(element string, position string) string {
	return "nav:action:statusline-position:" + element + ":" + position
}

// StatuslineVisibilityActionCallback builds a statusline element visibility toggle callback.
func StatuslineVisibilityActionCallback(element string, visible string) string {
	return "nav:action:statusline-visibility:" + element + ":" + visible
}

// ParseNavCallback parses a unified navigation callback string.
// Scheme:
//
//	nav:back:<screen>
//	nav:forward:<screen>:<id>
//	nav:page:<screen>:<id>:<n>
//	nav:action:<type>:<arg>
func ParseNavCallback(data string) NavCallback {
	c := NavCallback{}
	parts := splitByColon(data)
	if len(parts) < 3 || parts[0] != "nav" {
		return c
	}
	c.Action = NavAction(parts[1])
	if len(parts) >= 3 {
		c.Screen = ScreenKind(parts[2])
	}
	switch c.Action {
	case NavBack:
	case NavForward:
		if len(parts) >= 4 {
			c.ID = parts[3]
		}
	case NavPage:
		if len(parts) >= 5 {
			c.ID = parts[3]
			c.Page, _ = parseInt(parts[4])
		}
	case NavActionC:
		if len(parts) >= 4 {
			c.ID = parts[3]
			if c.Screen == "statusline-position" && len(parts) >= 5 {
				c.Element = parts[3]
				c.Value = parts[4]
			} else if c.Screen == "statusline-visibility" && len(parts) >= 5 {
				c.Element = parts[3]
				c.Value = parts[4]
			}
		}
	}
	return c
}

func splitByColon(s string) []string {
	out := make([]string, 0, 1)
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == ':' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	out = append(out, s[start:])
	return out
}

func parseInt(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	n := 0
	neg := false
	if s[0] == '-' {
		neg = true
		s = s[1:]
	}
	if s == "" {
		return 0, false
	}
	for i := 0; i < len(s); i++ {
		d := int(s[i]) - int('0')
		if d < 0 || d > 9 {
			return 0, false
		}
		n = n*10 + d
	}
	if neg {
		n = -n
	}
	return n, true
}

// ParentScreen returns the parent screen kind for navigation back routing.
func ParentScreen(screen ScreenKind) ScreenKind {
	switch screen {
	case ScreenProjects, ScreenSessions, ScreenManage:
		return ScreenStart
	case ScreenDetail:
		return ScreenStart
	default:
		return ScreenStart
	}
}

// ForwardTarget returns the forward callback target for a screen selection.
func ForwardTarget(screen ScreenKind, id string) string {
	return ForwardCallback(screen, id)
}
