package manager

// ChatState is the centre's record of one chat: which project the reader is working
// in, which agent session that chat is bound to, and how the reader wants the status
// line of that chat to read.
//
// The three roles are genuinely different and they are genuinely one record: the
// binding decides which agent a message reaches, the settings decide what the reader
// sees while that agent works, and both are about the same chat. Splitting them into
// two stores would put the split where a reader cannot see it and would have to be
// joined back together on every answer.
//
// The field names and JSON tags are the shape of the state file the daemon writes, so
// they are pinned by internal/pi/state_golden_test.go rather than being free to
// change. A reader who toggled a status-line element keeps that choice across a
// restart, and the only reason they keep it is that this document is what is read back.
type ChatState struct {
	Dir                       string `json:"dir"`
	Session                   string `json:"session"`
	StatusLineEnabled         bool   `json:"statusLineEnabled"`
	StatusLineShowState       bool   `json:"statusLineShowState"`
	StatusLineShowProject     bool   `json:"statusLineShowProject"`
	StatusLineShowContext     bool   `json:"statusLineShowContext"`
	StatusLineShowTokens      bool   `json:"statusLineShowTokens"`
	StatusLineShowSession     bool   `json:"statusLineShowSession"`
	StatusLinePositionState   string `json:"statusLinePositionState"`
	StatusLinePositionProject string `json:"statusLinePositionProject"`
	StatusLinePositionContext string `json:"statusLinePositionContext"`
	StatusLinePositionTokens  string `json:"statusLinePositionTokens"`
	StatusLinePositionSession string `json:"statusLinePositionSession"`
}

// StatusElement names one part of a chat's status line. The names are also what the
// settings menu sends, so they are a contract with the interface and not a private
// detail of the package that happens to read them.
type StatusElement string

const (
	ElementState   StatusElement = "state"
	ElementProject StatusElement = "project"
	ElementContext StatusElement = "context"
	ElementTokens  StatusElement = "tokens"
	ElementSession StatusElement = "session"
)

// StatusElements is the canonical order of the elements: the order a menu lists them
// in, and the order a status line reads them in. A menu whose rows move between two
// openings is a menu a reader presses the wrong row of, so the order is part of the
// rule rather than an accident of how a map happens to iterate.
func StatusElements() []StatusElement {
	return []StatusElement{ElementState, ElementProject, ElementContext, ElementTokens, ElementSession}
}

// ParseStatusElement resolves a name a menu or a command sent. An unknown name is
// reported rather than answered with a default: a settings press that names no element
// is a bug worth seeing, not one to absorb.
func ParseStatusElement(name string) (StatusElement, bool) {
	switch StatusElement(name) {
	case ElementState, ElementProject, ElementContext, ElementTokens, ElementSession:
		return StatusElement(name), true
	default:
		return "", false
	}
}

// StatusPosition is where an element sits relative to the run's streamed output.
type StatusPosition string

const (
	PositionHeader StatusPosition = "header"
	PositionFooter StatusPosition = "footer"
)

// StatusPositions is the canonical order of the two positions a reader can choose.
func StatusPositions() []StatusPosition {
	return []StatusPosition{PositionHeader, PositionFooter}
}

// ParseStatusPosition resolves a position name, reporting an unknown one instead of
// quietly choosing the default.
func ParseStatusPosition(name string) (StatusPosition, bool) {
	switch StatusPosition(name) {
	case PositionHeader, PositionFooter:
		return StatusPosition(name), true
	default:
		return "", false
	}
}

// A chat that has never set anything gets this: the status line on, every element
// visible, every element in the footer. That is the reader's starting point, and it is
// stated once here rather than being re-derived at each place a status line is read.
const (
	StatusLineDefaultEnabled                 = true
	StatusLineDefaultVisible                 = true
	StatusLineDefaultPosition StatusPosition = PositionFooter
)

// NewChatState returns a record for a chat that has configured nothing: status line on,
// every element visible, every element in the footer.
//
// This exists because a record is written for a chat long before the reader touches the
// settings menu — binding a project to a chat writes one — and a record built as an empty
// value reports every element hidden and the status line off. That made a chat the reader
// never configured look unlike the one they did, and what a chat's output looks like is
// something the reader is entitled to know in advance. A chat that has a stored document
// keeps what the document says (loadChatStates reads it verbatim); this is only what a
// brand-new record starts as.
func NewChatState() *ChatState {
	c := &ChatState{StatusLineEnabled: StatusLineDefaultEnabled}
	for _, el := range StatusElements() {
		c.SetVisible(el, StatusLineDefaultVisible)
		c.SetPosition(el, StatusLineDefaultPosition)
	}
	return c
}

// IsEnabled reports whether this chat's status line is on.
func (c *ChatState) IsEnabled() bool { return c.StatusLineEnabled }

// SetEnabled turns the chat's status line on or off.
func (c *ChatState) SetEnabled(on bool) { c.StatusLineEnabled = on }

// Visible reports whether an element shows in this chat's status line. An element the
// record does not name is visible: a reader who never chose otherwise is seeing the
// default, and an unrecognised name is not a reason to hide something.
func (c *ChatState) Visible(el StatusElement) bool {
	switch el {
	case ElementState:
		return c.StatusLineShowState
	case ElementProject:
		return c.StatusLineShowProject
	case ElementContext:
		return c.StatusLineShowContext
	case ElementTokens:
		return c.StatusLineShowTokens
	case ElementSession:
		return c.StatusLineShowSession
	default:
		return StatusLineDefaultVisible
	}
}

// SetVisible sets one element's visibility. It reports whether the element is one this
// record can hold, so the caller can say no to a name it was given.
func (c *ChatState) SetVisible(el StatusElement, visible bool) bool {
	switch el {
	case ElementState:
		c.StatusLineShowState = visible
	case ElementProject:
		c.StatusLineShowProject = visible
	case ElementContext:
		c.StatusLineShowContext = visible
	case ElementTokens:
		c.StatusLineShowTokens = visible
	case ElementSession:
		c.StatusLineShowSession = visible
	default:
		return false
	}
	return true
}

// Position reports where an element sits. A stored empty value and an element this
// record does not name both answer the default.
func (c *ChatState) Position(el StatusElement) StatusPosition {
	var stored string
	switch el {
	case ElementState:
		stored = c.StatusLinePositionState
	case ElementProject:
		stored = c.StatusLinePositionProject
	case ElementContext:
		stored = c.StatusLinePositionContext
	case ElementTokens:
		stored = c.StatusLinePositionTokens
	case ElementSession:
		stored = c.StatusLinePositionSession
	default:
		return StatusLineDefaultPosition
	}
	if pos, ok := ParseStatusPosition(stored); ok {
		return pos
	}
	return StatusLineDefaultPosition
}

// SetPosition moves one element. It reports whether the element is one this record can
// hold; an invalid position never reaches here, because ParseStatusPosition is the gate
// a caller goes through first.
func (c *ChatState) SetPosition(el StatusElement, pos StatusPosition) bool {
	value := string(pos)
	switch el {
	case ElementState:
		c.StatusLinePositionState = value
	case ElementProject:
		c.StatusLinePositionProject = value
	case ElementContext:
		c.StatusLinePositionContext = value
	case ElementTokens:
		c.StatusLinePositionTokens = value
	case ElementSession:
		c.StatusLinePositionSession = value
	default:
		return false
	}
	return true
}
