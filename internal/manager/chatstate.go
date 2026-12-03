package manager

import (
	"sync"
	"time"
)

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
// ChatState is the persisted per-chat binding: which project directory a chat is bound to,
// which session file its conversation is on, and what its status line looks like. The JSON
// tags are the shape of the state document, so the record and the document are one
// definition, not three copies kept in step by hand (manager.StateStore writes them).
//
// Every field is reached through a method. A record is shared: the harness holds it in its
// registry, a run writes its session, a menu press writes a visibility flag, and a status
// line is composed while a run is still producing output. A record whose fields can be
// touched directly is a record where two of those writers race, so the lock belongs to the
// record itself rather than to whoever happens to be holding it.
type ChatState struct {
	mu sync.Mutex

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
	// The two elements a project's work adds. Their visibility is a pointer, not a bool: a chat document
	// written before these elements existed holds no field for them, and an absent field is not a choice the
	// reader made to hide something. A nil here means "this chat never chose", and the answer to that is the
	// default every other element starts at.
	StatusLineShowChange       *bool  `json:"statusLineShowChange"`
	StatusLineShowProgress     *bool  `json:"statusLineShowProgress"`
	StatusLinePositionChange   string `json:"statusLinePositionChange"`
	StatusLinePositionProgress string `json:"statusLinePositionProgress"`
	// The part a published status adds. Its visibility is a pointer for the same reason those two work
	// elements are: a chat document written before this element existed holds no field for it, and an absent
	// field is not a reader who asked for it to be hidden.
	StatusLineShowPublished     *bool   `json:"statusLineShowPublished"`
	StatusLinePositionPublished string  `json:"statusLinePositionPublished"`
	Cadence                     Cadence `json:"cadence"`
	// HandoffSpentAt is when this bridge answered each order the agent side placed for a next session, keyed
	// by the identity of the record entry it read (row 4.4 of bridge-doors-and-session-handoff, design decision 7).
	// It rides the chat record rather than a cache file beside it: the fact is about this conversation, and a
	// bridge restart hands the conversation - and the orders it has already answered - over. A chat that never
	// ordered anything writes no field for it.
	HandoffSpentAt map[string]int64 `json:"handoffSpentAt,omitempty"`
}

// SpentHandoff answers whether this bridge already ended one host and raised another for the order one record
// entry of this chat carries, and when it did that.
func (c *ChatState) SpentHandoff(entryID string) (time.Time, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	at, ok := c.HandoffSpentAt[entryID]
	if !ok || at <= 0 {
		return time.Time{}, false
	}
	return time.UnixMilli(at), true
}

// LatestHandoffSpent answers the most recent act for this chat, which is what a chain of orders is measured
// against: an order read while the previous act still stands inside the window is refused.
func (c *ChatState) LatestHandoffSpent() (time.Time, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var newest int64
	for _, at := range c.HandoffSpentAt {
		if at > newest {
			newest = at
		}
	}
	if newest <= 0 {
		return time.Time{}, false
	}
	return time.UnixMilli(newest), true
}

// NoteHandoffSpent records the act against the entry it answered, so one order ends one host however many times
// the same entry is read back.
func (c *ChatState) NoteHandoffSpent(entryID string, at time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.HandoffSpentAt == nil {
		c.HandoffSpentAt = map[string]int64{}
	}
	c.HandoffSpentAt[entryID] = at.UnixMilli()
}

// Cadence names how the stream of a run reaches a chat: each finalised block as a message of its own,
// or the blocks gathered into a window of 15 or of 30 seconds. The names are also what the settings menu
// sends, so they are a contract with the interface and not a detail of the package that reads them.
type Cadence string

const (
	// CadenceEachBlock delivers every finalised block as a message, restarting the live draft onto the
	// block that follows it. This is what a chat gets when it chose nothing: the reader asked for the
	// block, not for a window, and asked that a run be visible while it works.
	CadenceEachBlock Cadence = "eachBlock"
	// CadenceWindows15 gathers the interim blocks into 15-second windows. The reader asked for a
	// second window length on 2026-12-03 and chose the shape himself - a third choice in the delivery
	// submenu - so a window's length is a cadence a chat holds rather than a figure the bridge keeps.
	CadenceWindows15 Cadence = "windows15"
	// CadenceWindows gathers the interim blocks into 30-second windows, which is how the bridge
	// delivered before the reader asked for the block to be the delivery unit. It stays reachable
	// because a long run reads better in windows to some readers, and because it is the way back. Its
	// stored name is unchanged: a chat that chose it before a shorter window existed still means the
	// 30 seconds it chose then.
	CadenceWindows Cadence = "windows"
)

// CadenceDefault is what a chat that never chose gets, stated once so the state record, the centre and
// the menu cannot each invent their own answer to "what does a fresh chat do".
const CadenceDefault Cadence = CadenceEachBlock

// Cadences is the order a menu lists the cadences in.
func Cadences() []Cadence {
	return []Cadence{CadenceEachBlock, CadenceWindows15, CadenceWindows}
}

// Window answers in wall-clock terms what this cadence gathers before it sends: the length of the window,
// and whether it gathers one at all. The delivery bridge reads the answer instead of keeping a figure of
// its own (internal/ui/telegram/bot.go), so every window the centre lists - 15 seconds, 30 seconds, a
// length not yet imagined - reaches the running chat through that one line, and the chat the reader chose
// it for is the only one it moves.
func (c Cadence) Window() (time.Duration, bool) {
	switch c {
	case CadenceWindows15:
		return 15 * time.Second, true
	case CadenceWindows:
		return 30 * time.Second, true
	default:
		// CadenceEachBlock, and any name the centre does not know: the blocks are already messages of
		// their own, so there is no window to hold a reply open for.
		return 0, false
	}
}

// ParseCadence resolves a name the menu sent. An unknown name is reported rather than absorbed into the
// default, because a settings press that names no cadence is a bug worth seeing.
func ParseCadence(name string) (Cadence, bool) {
	switch Cadence(name) {
	case CadenceEachBlock, CadenceWindows15, CadenceWindows:
		return Cadence(name), true
	default:
		return "", false
	}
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
	// The change an OpenSpec project's work stands on, and the share of that change's task rows closed. They
	// are two elements rather than one: a reader who wants the figure without the name of a long change is
	// not made to take both, and a reader who wants the name is not made to read a number beside it.
	ElementChange   StatusElement = "change"
	ElementProgress StatusElement = "progress"
	// What an extension published for this chat: a status it asked the bridge to hold rather than a message it
	// sent. It is its own element because the centre's run state and a published status say different things
	// about the same chat, and one is never drawn over the other.
	ElementPublished StatusElement = "published"
)

// StatusElements is the canonical order of the elements: the order a menu lists them
// in, and the order a status line reads them in. A menu whose rows move between two
// openings is a menu a reader presses the wrong row of, so the order is part of the
// rule rather than an accident of how a map happens to iterate.
func StatusElements() []StatusElement {
	return []StatusElement{ElementState, ElementProject, ElementContext, ElementTokens, ElementSession, ElementChange, ElementProgress, ElementPublished}
}

// ParseStatusElement resolves a name a menu or a command sent, out of the canonical order
// StatusElements lists: the name a row carries and the name a setting resolves are one name,
// so an element cannot join the list a reader is shown and stay unreachable to the door that
// keeps his choice. An unknown name is reported rather than answered with a default: a
// settings press that names no element is a bug worth seeing, not one to absorb.
// The resolver reads the canonical list rather than spelling its own, because a second list is
// where that gap opens - measured 2026-12-03 on a reader's press of Published status -> off,
// refused with "the parts it holds are state, project, context, tokens, session, change,
// progress, published" while the resolver refused the last of the names it had just printed.
func ParseStatusElement(name string) (StatusElement, bool) {
	for _, held := range StatusElements() {
		if held == StatusElement(name) {
			return held, true
		}
	}
	return "", false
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
	c := &ChatState{}
	c.SetEnabled(StatusLineDefaultEnabled)
	c.SetCadence(CadenceDefault)
	for _, el := range StatusElements() {
		c.SetVisible(el, StatusLineDefaultVisible)
		c.SetPosition(el, StatusLineDefaultPosition)
	}
	return c
}

// SettleElementDefaults gives an element the chat never chose the default every element starts at, and leaves
// a choice the chat did make alone. It is called when a document is read: a field an older writer never held
// is not a reader who asked for the element to be hidden, and the next write of the document carries one shape.
func (c *ChatState) SettleElementDefaults() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, el := range StatusElements() {
		switch el {
		case ElementChange:
			if c.StatusLineShowChange == nil {
				yes := StatusLineDefaultVisible
				c.StatusLineShowChange = &yes
			}
			if c.StatusLinePositionChange == "" {
				c.StatusLinePositionChange = string(StatusLineDefaultPosition)
			}
		case ElementProgress:
			if c.StatusLineShowProgress == nil {
				yes := StatusLineDefaultVisible
				c.StatusLineShowProgress = &yes
			}
			if c.StatusLinePositionProgress == "" {
				c.StatusLinePositionProgress = string(StatusLineDefaultPosition)
			}
		case ElementPublished:
			if c.StatusLineShowPublished == nil {
				yes := StatusLineDefaultVisible
				c.StatusLineShowPublished = &yes
			}
			if c.StatusLinePositionPublished == "" {
				c.StatusLinePositionPublished = string(StatusLineDefaultPosition)
			}
		}
	}
}

// IsEnabled reports whether this chat's status line is on.
func (c *ChatState) IsEnabled() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.StatusLineEnabled
}

// SetEnabled turns the chat's status line on or off.
func (c *ChatState) SetEnabled(on bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.StatusLineEnabled = on
}

// DeliveryCadence reports how the stream of a run reaches this chat. A record stored before the cadence
// existed carries an empty field, and an empty field is the default rather than a third cadence: a chat
// the reader never configured must not read as a chat configured to nothing.
func (c *ChatState) DeliveryCadence() Cadence {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.Cadence == "" {
		return CadenceDefault
	}
	return c.Cadence
}

// SetCadence chooses how the stream of a run reaches this chat.
func (c *ChatState) SetCadence(mode Cadence) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Cadence = mode
}

// BoundDir is the project directory this chat is bound to, or "" when the record holds
// no binding. An empty binding is a real answer, not a missing one: unbinding a chat
// keeps the record (its settings) and clears the binding.
func (c *ChatState) BoundDir() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.Dir
}

// BindDir sets the project directory this chat works in.
func (c *ChatState) BindDir(dir string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Dir = dir
}

// BoundSession is the session file this chat's conversation is on, or "" when the record
// names none.
func (c *ChatState) BoundSession() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.Session
}

// BindSession names the session file this chat's conversation is on.
func (c *ChatState) BindSession(path string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Session = path
}

// Visible reports whether an element shows in this chat's status line. An element the
// record does not name is visible: a reader who never chose otherwise is seeing the
// default, and an unrecognised name is not a reason to hide something.
func (c *ChatState) Visible(el StatusElement) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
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
	case ElementChange:
		if c.StatusLineShowChange == nil {
			return StatusLineDefaultVisible
		}
		return *c.StatusLineShowChange
	case ElementProgress:
		if c.StatusLineShowProgress == nil {
			return StatusLineDefaultVisible
		}
		return *c.StatusLineShowProgress
	case ElementPublished:
		if c.StatusLineShowPublished == nil {
			return StatusLineDefaultVisible
		}
		return *c.StatusLineShowPublished
	default:
		return StatusLineDefaultVisible
	}
}

// SetVisible sets one element's visibility. It reports whether the element is one this
// record can hold, so the caller can say no to a name it was given.
func (c *ChatState) SetVisible(el StatusElement, visible bool) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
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
	case ElementChange:
		c.StatusLineShowChange = &visible
	case ElementProgress:
		c.StatusLineShowProgress = &visible
	case ElementPublished:
		c.StatusLineShowPublished = &visible
	default:
		return false
	}
	return true
}

// Position reports where an element sits. A stored empty value and an element this
// record does not name both answer the default.
func (c *ChatState) Position(el StatusElement) StatusPosition {
	c.mu.Lock()
	defer c.mu.Unlock()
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
	case ElementChange:
		stored = c.StatusLinePositionChange
	case ElementProgress:
		stored = c.StatusLinePositionProgress
	case ElementPublished:
		stored = c.StatusLinePositionPublished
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
	c.mu.Lock()
	defer c.mu.Unlock()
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
	case ElementChange:
		c.StatusLinePositionChange = value
	case ElementProgress:
		c.StatusLinePositionProgress = value
	case ElementPublished:
		c.StatusLinePositionPublished = value
	default:
		return false
	}
	return true
}
