package manager

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/ui"
)

// Centre is the centre's own side of the seam an interface layer asks through: the one value that
// answers ui.Host, and the one value an agent adapter reports into (agent.Reporter). It exists
// because the alternative is what this change set out to stop - an interface layer reaching into
// whatever the bridge happened to keep in its own fields.
//
// The architecture guard is why this is the right home rather than a convenience: it allows
// internal/manager to import internal/agent, internal/contract and internal/ui and nothing else
// (TestPackageDependencyArrows), so the centre can answer the interface's asks and take the
// adapter's reports without ever naming a transport or an agent implementation.
//
// What it answers today is only what its own components actually hold. An ask whose capability
// still lives somewhere else is refused out loud, naming the capability it needs and the task that
// moves that capability here: a silent "no rows" answer is the failure this row exists to avoid,
// because the reader would be shown an empty menu instead of being told the centre cannot fill it.
// Each ask is announced in the journal once, not once per call, so a bridge that asks on every
// delivery does not bury the reason under repeated identical lines.
type Centre struct {
	bindings *Bindings
	details  *DetailStore
	reporter agent.Reporter
	state    *StateStore
	doors    Doors
	// defaultDir is the directory a conversation's prompt runs in when its bindings name none: the
	// deployment's working directory, stated by the composition root through WithDefaultDir rather than
	// carried by the interface side in its own settings copy.
	defaultDir string

	mu        sync.Mutex
	announced map[string]bool
}

// The compile-time assertions row 5.2 asks for: a centre that stops answering the seam, or stops
// accepting an adapter's report, stops compiling instead of drifting into whatever the bridge
// happens to call.
var (
	_ ui.Host        = (*Centre)(nil)
	_ agent.Reporter = (*Centre)(nil)
)

// NewCentre wires the facade over the components that hold the answers. A component may be nil
// when nothing will ask it anything yet; the ask that needs it then refuses with its reason, which
// is the same outcome as the capability never having moved, only said.
func NewCentre(bindings *Bindings, details *DetailStore, reporter agent.Reporter) *Centre {
	return &Centre{bindings: bindings, details: details, reporter: reporter, announced: map[string]bool{}}
}

// Report is an adapter's door into the centre: the event goes to the bus the interface layer
// subscribes to, and the centre - never the adapter - decides what the reader is told.
func (c *Centre) Report(ctx context.Context, conv contract.ConversationID, ev contract.Event) error {
	if c.reporter == nil {
		return c.refuse("Report", "no output bus is wired into this centre to carry run events onto", "9.3 moves the bus the bridge subscribes to into the centre")
	}
	return c.reporter.Report(ctx, conv, ev)
}

// Details answers what this conversation can be made to show, stream by stream. This is a live
// answer: the verbosity choices are the centre's own store, and the stream names and level names
// are the centre's vocabulary rather than the interface's wording for them.
func (c *Centre) Details(ctx context.Context, conv contract.ConversationID) ([]ui.DetailRow, error) {
	if c.details == nil {
		return nil, c.refuse("Details", "no verbosity store is wired into this centre", "5.1 moved the store here, so a centre built without it cannot answer")
	}
	levels := c.details.Levels()
	rows := make([]ui.DetailRow, 0, 2)
	for _, stream := range []string{StreamThinking, StreamToolAction} {
		active := string(levels.Thinking)
		if stream == StreamToolAction {
			active = string(levels.ToolAction)
		}
		rows = append(rows, ui.DetailRow{
			Stream: stream,
			Levels: []string{string(DetailOff), string(DetailSummary), string(DetailFull)},
			Active: active,
		})
	}
	return rows, nil
}

// SetDetail changes how much of one stream this conversation shows. An unknown level name is
// reported rather than repaired into a default, because a setting that says something a reader
// wrote and is answered with "off" in silence is how a configuration quietly stops meaning what it
// says - the rule the verbosity store states about itself.
func (c *Centre) SetDetail(ctx context.Context, conv contract.ConversationID, stream string, level string) error {
	if c.details == nil {
		return c.refuse("SetDetail", "no verbosity store is wired into this centre", "5.1 moved the store here, so a centre built without it cannot answer")
	}
	parsed, ok := DetailLevelFromString(level)
	if !ok {
		return fmt.Errorf("the centre cannot set the verbosity of stream %q to %q: the level names it knows are %q, %q and %q", stream, level, DetailOff, DetailSummary, DetailFull)
	}
	c.details.SetLevel(stream, parsed)
	return nil
}

// Menu answers what the agent said it can do for the project this conversation works in. The answer
// is a projection, not a second composition: the command answer is already this package's (the
// warming lives in Manager.agentCommands, and agent.CommandSpec since row 16.8), and the centre adds
// only the seam's shape - the name as a reader types it and the description as the agent spells it.
// What the centre does not do is decide how many of those entries reach a reader: the transport's
// command budget and the reader's wording stay on the interface side, which is where they were measured
// to be needed.
func (c *Centre) Menu(ctx context.Context, conv contract.ConversationID) (ui.Menu, error) {
	if c.doors.Commands == nil {
		return ui.Menu{}, c.refuse("Menu", "this centre was handed no door onto the command answer - it warms none of its own", "the one that raises this centre hands Doors.Commands (see NewCentreFor), which is the orchestration's own command answer")
	}
	chatID, ok := conv.Int64()
	if !ok {
		return ui.Menu{}, c.refuse("Menu", "the conversation identity handed to this centre does not carry a chat the command answer is keyed by", "whoever produced this conversation handed over an identity this centre cannot read")
	}
	specs, err := c.doors.Commands.AgentCommands(ctx, chatID)
	if err != nil {
		return ui.Menu{}, fmt.Errorf("the centre could not ask what the agent can do for this conversation: %w", err)
	}
	entries := make([]ui.MenuEntry, 0, len(specs))
	for _, s := range specs {
		entries = append(entries, ui.MenuEntry{Name: s.Name, Description: s.Description})
	}
	return ui.Menu{Entries: entries}, nil
}

// ScreenIDs is the vocabulary of views this centre names in its Screens answer. The names are the
// centre's, the screens they stand for are the interface's, and the interface's own screen inventory is
// checked against this list by a test in internal/ui/telegram, so neither side can drift into naming a
// view the other does not have. The order is the order an answer comes back in, which keeps a caller
// from sorting a list that has no reason to move.
func ScreenIDs() []string {
	return []string{
		"start", "projects", "manage-project", "dir-browser", "sessions",
		"management",
		"file-listing",
		"detail", "detail-stream",
		"statusline", "statusline-element", "cadence", "harness",
		"thinking",
	}
}

// Screens answers which views this conversation is in a state to be shown, as identities with an
// availability and a barrier code. What it does not answer is the screen itself: ui.Screen carries a
// title and rows carrying keys, and the layer-boundaries spec gives a sentence shown to a reader to the
// layer that shows it and a button key to the layer that mints it.
//
// The answer is a statement about state this centre holds, which is also its limit: a view is excluded
// only when something here excludes it (no catalogue door, no project registry, a conversation bound to
// no directory, no store behind a settings family). A view the centre holds nothing about is answered
// available rather than refused, because the absence of an exclusion is the fact the centre can prove -
// and each exclusion names the state it is missing, so a reader of the answer learns what would change
// it.
func (c *Centre) Screens(ctx context.Context, conv contract.ConversationID) ([]ui.View, error) {
	chatID, ok := conv.Int64()
	if !ok {
		return nil, c.refuse("Screens", "the conversation identity handed to this centre does not carry a chat the state is keyed by", "whoever produced this conversation handed over an identity this centre cannot read")
	}
	var st *ChatState
	if c.bindings != nil {
		st = c.bindings.Get(chatID)
	}
	projectCount := -1
	if c.doors.Projects != nil {
		projectCount = c.doors.Projects.Count()
	}

	views := make([]ui.View, 0, len(ScreenIDs()))
	for _, id := range ScreenIDs() {
		view := ui.View{ID: id, Available: true}
		switch id {
		case "sessions":
			switch {
			case c.doors.Catalog == nil:
				view.Available, view.Barrier = false, "no-catalogue-door"
			case c.bindings == nil:
				view.Available, view.Barrier = false, "no-conversation-bindings"
			case st == nil || st.Dir == "":
				view.Available, view.Barrier = false, "conversation-not-bound-to-a-project"
			}
		case "projects", "manage-project":
			switch {
			case c.doors.Projects == nil:
				view.Available, view.Barrier = false, "no-project-registry-door"
			case projectCount == 0:
				view.Available, view.Barrier = false, "no-projects-registered"
			case id == "manage-project" && (st == nil || st.Dir == "" || !c.doors.Projects.Has(st.Dir)):
				view.Available, view.Barrier = false, "conversation-not-in-a-registered-project"
			}
		case "detail", "detail-stream":
			if c.details == nil {
				view.Available, view.Barrier = false, "no-verbosity-store"
			}
		case "statusline", "statusline-element", "cadence":
			if c.state == nil {
				view.Available, view.Barrier = false, "no-chat-document"
			}
		case "harness":
			// The harness submenu lists the harnesses this machine has - a fact about the deployment's
			// search path the interface reads for itself - and writes the tap back through the settings
			// store, so nothing this centre holds excludes the view.

		case "start", "dir-browser", "management":
			// Nothing this centre holds excludes these. Browsing a directory is a walk of the
			// filesystem the deployment allows, and the start view is where a reader who has bound
			// nothing at all still lands; a centre that claimed either closed would be naming a
			// condition it does not own. The management view is the submenu the start screen's
			// management control opens (the-start-menu-points-at-the-project-and-hides-management): it
			// carries the emergency controls and the way back, and nothing here gates them.
		case "file-listing":
			// The file listing of files-travel-between-the-chat-and-the-project is drawn from the directory the
			// conversation works in, which is state this centre holds (row 2.3 of that change): a conversation
			// bound to no project directory is not offered a listing of somewhere else. The centre states the
			// missing state; the sentence the reader hears is the interface's own.
			switch {
			case c.bindings == nil:
				view.Available, view.Barrier = false, "no-conversation-bindings"
			case st == nil || st.Dir == "":
				view.Available, view.Barrier = false, "conversation-not-bound-to-a-project"
			}
		}
		views = append(views, view)
	}
	return views, nil
}

// Sessions answers the sessions this conversation can be moved onto. The catalogue is already this
// centre's own ask (agent.SessionCatalog, row 3.4) and the project a conversation works in is what the
// bindings hold, so the answer comes out of state this package keeps: a record's identity, which session
// the conversation is on, and what the agent side says about each record, in the agent's own bytes.
//
// Two things are deliberately absent. The line a reader reads - wording, the clock glyph, the truncation,
// the order the halves of a title read - is produced by the interface layer, which is what the
// layer-boundaries spec says about a sentence shown to a user (see ui.SessionRow for the shape that
// change made). And the order a listing is shown in is presentation, not fact, so the rows come back in
// the catalogue's own order and the interface orders them.
func (c *Centre) Sessions(ctx context.Context, conv contract.ConversationID) ([]ui.SessionRow, error) {
	if c.doors.Catalog == nil {
		return nil, c.refuse("Sessions", "this centre was handed no door onto the session catalogue - it holds no catalogue of its own", "the one that raises this centre hands Doors.Catalog (see NewCentreFor), which is the orchestration's own ask to the agent side")
	}
	if c.bindings == nil {
		return nil, c.refuse("Sessions", "this centre holds no conversation bindings, so it cannot say which project's sessions this conversation is shown", "5.1 moved the conversation document here; a centre raised without it cannot answer this ask")
	}
	chatID, ok := conv.Int64()
	if !ok {
		return nil, c.refuse("Sessions", "the conversation identity handed to this centre does not carry a chat the bindings are keyed by", "whoever produced this conversation handed over an identity this centre cannot read")
	}
	st := c.bindings.Get(chatID)
	if st == nil || st.Dir == "" {
		return nil, c.refuse("Sessions", "this conversation is not bound to a project directory, so there is no listing to answer for it", "a conversation the reader never pointed at a project has no sessions to list; answering with an empty list would reach the reader as 'this project has none'")
	}
	metas, err := c.doors.Catalog.Sessions(ctx, st.Dir)
	if err != nil {
		return nil, fmt.Errorf("the centre could not ask the agent side for the sessions of %s: %w", st.Dir, err)
	}
	rows := make([]ui.SessionRow, 0, len(metas))
	for _, m := range metas {
		rows = append(rows, ui.SessionRow{
			Ref:          string(m.Ref),
			Active:       m.Current,
			Name:         m.Name,
			FirstPrompt:  m.FirstPrompt,
			LastActiveAt: m.LastActiveAt,
			Turns:        m.Turns,
			Waiting:      m.Waiting,
		})
	}
	return rows, nil
}

// The ask to drop one named session record is gone from the seam (internal/ui/ui.go), and with it
// this centre's refusal of it: measured, the product has no control that would press it, and the
// removal a reader can ask for today - a project's finished sessions - is answered here already
// through the centre's own port (manager.SessionCatalogReader.DeleteCompletedSessions).

// Submit, StartRun and EndRun are answered or refused by one thing: the doors. The run record is handed
// through Doors.Runs (row 5.4 brought the record and its store into this package, row 16.13 carried the
// machinery that writes it over, and the first piece of the run-ownership slice moved its building to the
// composition root), so StartRun and EndRun now write and close that one record. Submit still refuses on
// one named gap: the media a reader attached arrive as opaque handles, and nothing in the core resolves
// a handle into what the agent side is asked with.
// Submit hands the centre what a reader said. The prompt path is a port this package declares
// (PromptRunner) and the orchestration implements (ports.go:133), so a prompt sent through this ask
// travels the same path the interface side sends through today, with the project the conversation is
// bound to chosen by the centre rather than by the caller.
//
// A prompt that carries media refuses, and the gap is named rather than worked around: the media arrive
// as contract.MediaRef handles, and turning a handle into what the agent side is asked with (agent.Image
// bytes and a mime type, or an attachment path) is an ask the core does not have - measured, nothing in
// this tree ever produces a MediaRef value, so no reader is being refused something that works today.
// Passing the handles through as attachment paths would be the centre guessing what a handle holds,
// which is exactly the kind of confident wrong answer this row exists to prevent.
func (c *Centre) Submit(ctx context.Context, conv contract.ConversationID, text string, media []contract.MediaRef) error {
	if c.doors.Prompts == nil {
		return c.refuse("Submit", "this centre was handed no door onto the prompt path - it drives no agent of its own", "the one that raises this centre hands Doors.Prompts (see NewCentreFor), which is the orchestration's own prompt path")
	}
	if len(media) > 0 {
		return c.refuse("Submit", fmt.Sprintf("the prompt carries %d media handles, and the core has no ask that resolves a handle into what the agent side is asked with", len(media)), "5.2 opens that ask in the core (agent.SessionCatalog answers reads only), then answers here")
	}
	if c.bindings == nil {
		return c.refuse("Submit", "this centre holds no conversation bindings, so it cannot say which project this prompt belongs to", "5.1 moved the conversation document here; a centre raised without it cannot answer this ask")
	}
	chatID, ok := conv.Int64()
	if !ok {
		return c.refuse("Submit", "the conversation identity handed to this centre does not carry a chat the prompt path is keyed by", "whoever produced this conversation handed over an identity this centre cannot read")
	}
	st := c.bindings.Get(chatID)
	if st == nil || st.Dir == "" {
		return c.refuse("Submit", "this conversation is not bound to a project directory, so there is nowhere for its prompt to run", "a conversation the reader never pointed at a project has no working directory to answer from")
	}
	if err := c.doors.Prompts.SendPrompt(ctx, chatID, st.Dir, text, nil, nil); err != nil {
		return fmt.Errorf("the centre could not hand this conversation's prompt to the agent side: %w", err)
	}
	return nil
}

// StartRun opens a run of this centre's own kind for the conversation - what a reader's /new asks for.
// The run record it writes is the one the composition root raised and handed through the doors, which is
// the same record the interface side reaches and the same one the centre's resume rules read: after the
// first piece of row 5.2's run-ownership slice there is one run per conversation in this process, so
// opening it here cannot create a second one. The session the conversation is on travels with the run,
// because a run that names no session is a run the resume rules cannot direct.
func (c *Centre) StartRun(ctx context.Context, conv contract.ConversationID) error {
	if c.doors.Runs == nil {
		return c.refuse("StartRun", "this centre was handed no run record to open a run in", "the one that raises this centre hands Doors.Runs (see NewCentreFor): the composition root raises the run record")
	}
	if c.bindings == nil {
		return c.refuse("StartRun", "this centre holds no conversation bindings, so it cannot say which session a run of this conversation belongs to", "5.1 moved the conversation document here; a centre raised without it cannot answer this ask")
	}
	chatID, ok := conv.Int64()
	if !ok {
		return c.refuse("StartRun", "the conversation identity handed to this centre does not carry a chat the bindings are keyed by", "whoever produced this conversation handed over an identity this centre cannot read")
	}
	sessionRef := ""
	if st := c.bindings.Get(chatID); st != nil {
		sessionRef = st.BoundSession()
	}
	c.doors.Runs.OpenRun(conv, sessionRef)
	return nil
}

// EndRun closes the run this conversation is in. The identity the interface handed back names the run in
// the interface's terms; this centre's record keys the open run by the conversation, which is what the
// drain and the resume rules read - so the identity is not what the lookup goes by, and that is stated
// here rather than hidden: an ask that closed nothing while reporting success would be the silent
// emptiness this row exists to avoid, so a conversation with no open run is answered with a refusal.
func (c *Centre) EndRun(ctx context.Context, conv contract.ConversationID, run contract.RunRef) error {
	if c.doors.Runs == nil {
		return c.refuse("EndRun", "this centre was handed no run record to close a run in", "the one that raises this centre hands Doors.Runs (see NewCentreFor)")
	}
	if !c.doors.Runs.CloseRun(conv) {
		return fmt.Errorf("the centre could not end the run of conversation %s: it holds no open run for it (the run identity the interface handed back, %q, is the interface's own and is not what the record goes by)", conv, run)
	}
	return nil
}

// The owners of a press this centre acts on. A press arrives as ui.PressedIntent - the part of the
// interface the control belonged to, and the item inside it - because the key itself is minted where the
// transport's byte rules live, and the spelling of one is the interface's to change.
const (
	PressedOwnerDetail     = "detail"
	PressedOwnerStatusline = "statusline"
)

// PressedOwners names the owners this centre answers for, in the order a refusal lists them.
func PressedOwners() []string {
	return []string{PressedOwnerDetail, PressedOwnerStatusline}
}

// Pressed acts on what a reader's press meant, for the owners whose meaning this centre holds.
//
// "detail" carries "<stream>:<level>" and goes through the same verbosity path the seam's SetDetail ask
// uses, so a press and a settings screen cannot end up holding two sources for one setting. "statusline"
// carries "enabled", "toggle:<element>" or "position:<element>:<above|below>", and each of those reads the
// chat document before flipping it, which is what keeps a toggle from depending on what the interface
// believed the value was. Any other owner is refused by name, with the owners this centre knows listed - a
// press whose meaning lives on the interface side is not absorbed into silence.
func (c *Centre) Pressed(ctx context.Context, conv contract.ConversationID, intent ui.PressedIntent) error {
	switch string(intent.Owner) {
	case PressedOwnerDetail:
		stream, level, ok := strings.Cut(intent.Item, ":")
		if !ok || stream == "" || level == "" {
			return fmt.Errorf(`pibot: the centre cannot act on a press of the %q owner carrying the item %q, which is not "<stream>:<level>"`, PressedOwnerDetail, intent.Item)
		}
		return c.SetDetail(ctx, conv, stream, level)
	case PressedOwnerStatusline:
		return c.pressedStatusline(ctx, conv, intent.Item)
	default:
		return c.refuse("Pressed", fmt.Sprintf("the meaning of a press owned by %q is composed where that part's controls are minted, and this centre holds no part of it", string(intent.Owner)), "the owners this centre answers for are: "+strings.Join(PressedOwners(), ", "))
	}
}

// pressedStatusline flips the status line family out of the per-chat document this centre keeps: the
// current value is read first, so a press states an intent ("this element, the other way") rather than a
// value the interface computed on its own.
func (c *Centre) pressedStatusline(ctx context.Context, conv contract.ConversationID, item string) error {
	settings, err := c.StatusSettings(ctx, conv)
	if err != nil {
		return err
	}
	switch {
	case item == "enabled":
		return c.SetStatusEnabled(ctx, conv, !settings.Enabled)
	case strings.HasPrefix(item, "toggle:"):
		name := strings.TrimPrefix(item, "toggle:")
		for _, element := range settings.Elements {
			if element.Name == name {
				return c.SetStatusElementVisibility(ctx, conv, name, !element.Visible)
			}
		}
		return fmt.Errorf("pibot: the centre cannot toggle %q for the %q owner, because that is not one of the elements a status line is made of", name, PressedOwnerStatusline)
	case strings.HasPrefix(item, "position:"):
		name, position, ok := strings.Cut(strings.TrimPrefix(item, "position:"), ":")
		if !ok || name == "" || !isStatusPosition(position) {
			return fmt.Errorf(`pibot: the centre cannot move an element from a press carrying the item %q, which is not "position:<element>:<%s|%s>"`, item, PositionHeader, PositionFooter)
		}
		for _, element := range settings.Elements {
			if element.Name == name {
				return c.SetStatusElementPosition(ctx, conv, name, position)
			}
		}
		return fmt.Errorf("pibot: the centre cannot move %q for the %q owner, because that is not one of the elements a status line is made of", name, PressedOwnerStatusline)
	default:
		return fmt.Errorf(`pibot: the centre cannot act on a press of the %q owner carrying the item %q, which is none of "enabled", "toggle:<element>" or "position:<element>:<%s|%s>"`, PressedOwnerStatusline, item, PositionHeader, PositionFooter)
	}
}

// isStatusPosition reports whether a press named one of the two places an element can sit, so a malformed
// item is reported rather than written as a position nothing renders.
func isStatusPosition(position string) bool {
	for _, want := range StatusPositions() {
		if string(want) == position {
			return true
		}
	}
	return false
}

// StatusSettings answers, part by part, what a conversation's status line is made of and how each
// part is set - out of the per-chat document this centre already holds, in the order the centre's
// own vocabulary lists the parts, with the centre's own names for them. This is a live answer rather
// than a refusal: row 5.1 moved the document here (ChatState and its ten statusline fields over the
// same keys the running daemon writes), so what a reader's statusline menu reads is now answered
// here, and what it changes is answered here too.
//
// A centre that was never given the document refuses instead of answering with defaults, because a
// menu of defaults a reader cannot change is worse than being told the centre cannot hold the
// change: the reader would be shown a settings screen that quietly forgets every tap.
func (c *Centre) StatusSettings(ctx context.Context, conv contract.ConversationID) (ui.StatusSettings, error) {
	chatID, ok := conv.Int64()
	if !ok {
		return ui.StatusSettings{}, c.refuse("StatusSettings", "the conversation identity handed to this centre does not carry a chat the state is keyed by", "whoever produced this conversation handed over an identity this centre cannot key a reader's settings by")
	}
	if c.state == nil {
		return ui.StatusSettings{}, c.refuse("StatusSettings", "no chat state document is wired into this centre, so it cannot keep a status line setting a reader changed", "the bridge still drives the per-chat document; 9.3 hands it to the centre, and until then a choice made here would be kept in memory and lost with the process")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	state := c.bindings.Ensure(chatID)
	settings := ui.StatusSettings{Enabled: state.IsEnabled()}
	for _, element := range StatusElements() {
		settings.Elements = append(settings.Elements, ui.StatusElementState{
			Name:     string(element),
			Visible:  state.Visible(element),
			Position: string(state.Position(element)),
		})
	}
	return settings, nil
}

// SetStatusEnabled switches a conversation's status line on or off, and writes the choice to the
// per-chat document the centre holds. Persisting is the point: the seam asks the centre rather than
// the interface because internal/ui/telegram may import internal/ui and internal/contract and
// nothing else, so an interface layer cannot hold a file-backed store, and a setting a reader made
// has to outlive the process that read it back.
func (c *Centre) SetStatusEnabled(ctx context.Context, conv contract.ConversationID, on bool) error {
	chatID, ok := conv.Int64()
	if !ok {
		return c.refuse("SetStatusEnabled", "the conversation identity handed to this centre does not carry a chat the state is keyed by", "whoever produced this conversation handed over an identity this centre cannot key a reader's settings by")
	}
	if c.state == nil {
		return c.refuse("SetStatusEnabled", "no chat state document is wired into this centre, so a status line switched here would be forgotten when the process ended", "the bridge still drives the per-chat document; 9.3 hands it to the centre")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.bindings.Ensure(chatID).SetEnabled(on)
	return c.saveChatStateLocked()
}

// SetStatusElementVisibility changes whether one part of a conversation's status line is shown.
// The part is named in the centre's own words (StatusElements), and a name the centre does not hold
// is refused with the names it does hold rather than written down anyway: a setting kept under a
// spelling nothing reads is how a configuration stops meaning what it says - the same rule the
// verbosity store states about its own level names.
func (c *Centre) SetStatusElementVisibility(ctx context.Context, conv contract.ConversationID, element string, visible bool) error {
	chatID, ok := conv.Int64()
	if !ok {
		return c.refuse("SetStatusElementVisibility", "the conversation identity handed to this centre does not carry a chat the state is keyed by", "whoever produced this conversation handed over an identity this centre cannot key a reader's settings by")
	}
	if c.state == nil {
		return c.refuse("SetStatusElementVisibility", "no chat state document is wired into this centre, so a part of a status line hidden here would be shown again on the next start", "the bridge still drives the per-chat document; 9.3 hands it to the centre")
	}
	parsed, known := ParseStatusElement(element)
	if !known {
		names := make([]string, 0, len(StatusElements()))
		for _, held := range StatusElements() {
			names = append(names, string(held))
		}
		return fmt.Errorf("the centre cannot change the visibility of a status line part named %q: the parts it holds are %s, and a name it was not given is not stored where nothing would read it", element, strings.Join(names, ", "))
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.bindings.Ensure(chatID).SetVisible(parsed, visible)
	return c.saveChatStateLocked()
}

// SetStatusElementPosition moves one part of a conversation's status line above or below the message.
// The position words are the centre's (StatusPositions), and an unknown one is answered with them
// rather than accepted and defaulted: a reader who wrote one word and was given another is what a
// refused ask exists to prevent.
func (c *Centre) SetStatusElementPosition(ctx context.Context, conv contract.ConversationID, element string, position string) error {
	chatID, ok := conv.Int64()
	if !ok {
		return c.refuse("SetStatusElementPosition", "the conversation identity handed to this centre does not carry a chat the state is keyed by", "whoever produced this conversation handed over an identity this centre cannot key a reader's settings by")
	}
	if c.state == nil {
		return c.refuse("SetStatusElementPosition", "no chat state document is wired into this centre, so a part of a status line moved here would be back where it was on the next start", "the bridge still drives the per-chat document; 9.3 hands it to the centre")
	}
	parsedElement, known := ParseStatusElement(element)
	if !known {
		names := make([]string, 0, len(StatusElements()))
		for _, held := range StatusElements() {
			names = append(names, string(held))
		}
		return fmt.Errorf("the centre cannot move a status line part named %q: the parts it holds are %s", element, strings.Join(names, ", "))
	}
	parsedPosition, known := ParseStatusPosition(position)
	if !known {
		return fmt.Errorf("the centre cannot move a status line part to %q: the positions it holds are %q and %q", position, PositionHeader, PositionFooter)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.bindings.Ensure(chatID).SetPosition(parsedElement, parsedPosition)
	return c.saveChatStateLocked()
}

// saveChatStateLocked writes the whole per-chat document through the store this centre was given.
// It writes the whole map rather than editing one chat, which is what the document has always been,
// so the keys and values the running daemon already wrote stay byte for byte the same and a reader's
// settings survive an upgrade of the process that reads them.
func (c *Centre) saveChatStateLocked() error {
	if err := c.state.Save(c.bindings.All()); err != nil {
		return fmt.Errorf("the centre changed a reader's setting and could not write the chat state document %s: %w", c.state.Path(), err)
	}
	return nil
}

// WithChatState hands the facade the per-chat document a reader's status line settings live in, and
// returns the centre so the wiring reads as one expression. A centre never given it keeps refusing,
// which is the outcome row 5.2 exists to remove rather than a failure to hide.
// WithDefaultDir states the deployment's working directory to this centre: the directory a prompt runs in
// when the conversation is bound to none. It is the same value the root hands the orchestration and the
// interface settings, named here so the decision about a conversation's project is made in one place.
func (c *Centre) WithDefaultDir(dir string) *Centre {
	c.defaultDir = dir
	return c
}

func (c *Centre) WithChatState(store *StateStore) *Centre {
	c.state = store
	return c
}

// Bindings returns the chat state this centre answers from, for whoever read the document and needs
// to put it where the centre will find it. It is not a convenience getter for poking state in: a
// facade never keeps a second copy of a document two owners would race over, so the same *Bindings
// is handed in, filled from the file, and read back out here.
func (c *Centre) Bindings() *Bindings { return c.bindings }

// refuse says an ask out loud: what was asked, what this centre lacks, and the task that puts it
// here. The first refusal of an ask is written to the journal as well, so a reader of the journal
// sees the gap rather than only its symptom; later refusals of the same ask return the same
// statement without repeating the line.
func (c *Centre) refuse(ask, lacking, task string) error {
	err := fmt.Errorf("the centre cannot answer %s: %s; %s", ask, lacking, task)
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.announced[ask] {
		c.announced[ask] = true
		log.Printf("manager: %v", err)
	}
	return err
}
