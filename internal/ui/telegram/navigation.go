package telegram

import strconv "strconv"

// ScreenKind identifies a screen in the Telegram navigation graph.
type ScreenKind string

const (
	ScreenStart    = ScreenKind("start")
	ScreenProjects = ScreenKind("projects")
	ScreenSessions = ScreenKind("sessions")
	ScreenManage   = ScreenKind("manage")
	ScreenDetail   = ScreenKind("detail")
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
func SessionActionCallback(project string, sessionID string) string {
	return "nav:action:sessions:" + sessionID
}

// NewActionCallback builds the new session callback.
func NewActionCallback(dir string) string {
	return "nav:action:new:" + dir
}

// LastActionCallback builds the last working session callback.
func LastActionCallback() string {
	return "nav:action:last"
}

// AddActionCallback builds the add project callback.
func AddActionCallback(root string) string {
	return "nav:action:add:" + root
}

// DirActionCallback builds the directory-browser select callback for an absolute
// directory path: nav:action:dir:<abs>.
func DirActionCallback(abs string) string {
	return "nav:action:dir:" + abs
}

// NewFolderActionCallback builds the directory-browser new-folder callback for a
// parent directory: nav:action:newfolder:<parent>.
func NewFolderActionCallback(parent string) string {
	return "nav:action:newfolder:" + parent
}

// ChooseDirActionCallback builds the directory-browser choose-current callback for
// the currently opened directory: nav:action:choose:<root>.
func ChooseDirActionCallback(root string) string {
	return "nav:action:choose:" + root
}

// CreateNewDirActionCallback builds the directory-browser create-new-dir callback
// for a parent directory: nav:action:create-newdir:<parent>.
func CreateNewDirActionCallback(parent string) string {
	return "nav:action:create-newdir:" + parent
}

// UpDirActionCallback builds the directory-browser up-directory callback for a
// parent directory: nav:action:up:<parent>.
func UpDirActionCallback(parent string) string {
	return "nav:action:up:" + parent
}

// ManageActionCallback builds the manage menu forward callback using a short index.
func ManageActionCallback(index int) string {
	return "nav:forward:manage:" + strconv.Itoa(index)
}

// DeleteAllActionCallback builds the delete-all callback using a short index.
func DeleteAllActionCallback(index int) string {
	return "nav:action:delete-all:" + strconv.Itoa(index)
}

// DetailActionCallback builds a detail level action callback.
func DetailActionCallback(stream string) string {
	return "nav:action:detail:" + stream
}

// StatuslineActionCallback builds the statusline submenu action callback.
func StatuslineActionCallback() string {
	return "nav:action:statusline-menu"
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
