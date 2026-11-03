package manager

import (
	"context"
	"fmt"
	"log"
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

// Menu refuses: the command answer this ask needs - what the agent said it can do for the project
// this conversation works in - is held by internal/pi today, while the offer itself is composed by
// the Telegram interface layer (internal/ui/telegram/menu.go, moved there by 4.3).
func (c *Centre) Menu(ctx context.Context, conv contract.ConversationID) (ui.Menu, error) {
	return ui.Menu{}, c.refuse("Menu", "the agent's command answer for this conversation's project is still held by internal/pi", "9.3 moves the command answer into the centre")
}

// Screens refuses: nothing in this centre decides which views a conversation can be shown, so
// answering with a list would be the bridge's screen logic wearing a new name.
func (c *Centre) Screens(ctx context.Context, conv contract.ConversationID) ([]ui.Screen, error) {
	return nil, c.refuse("Screens", "no component in this centre decides which views a conversation can show", "5.1 moves the screen decisions here once the bridge is not the only thing composing them")
}

// Sessions and ForgetSession refuse: the session catalogue this conversation reads from and the
// sessions it may drop are still held behind the agent seam.
func (c *Centre) Sessions(ctx context.Context, conv contract.ConversationID) ([]ui.SessionRow, error) {
	return nil, c.refuse("Sessions", "the session catalogue this conversation reads from is still held by internal/pi", "9.3 moves the session catalogue into the centre")
}

func (c *Centre) ForgetSession(ctx context.Context, conv contract.ConversationID, ref string) error {
	return c.refuse("ForgetSession", "the session this ask would drop is not owned by this centre", "9.3 moves the session catalogue into the centre")
}

// Submit, StartRun and EndRun refuse: the prompt path and the run bookkeeping they drive are still
// the bridge's, which is precisely what 5.4 moves.
func (c *Centre) Submit(ctx context.Context, conv contract.ConversationID, text string, media []contract.MediaRef) error {
	return c.refuse("Submit", "the path that hands what a reader said to the agent is still the bridge's", "5.4 moves the run bookkeeping into the centre, and 9.3 dissolves the bridge's agent wiring")
}

func (c *Centre) StartRun(ctx context.Context, conv contract.ConversationID) error {
	return c.refuse("StartRun", "this centre does not open a run of its own yet", "5.4 moves the run bookkeeping into the centre")
}

func (c *Centre) EndRun(ctx context.Context, conv contract.ConversationID, run contract.RunRef) error {
	return c.refuse("EndRun", "the run this ask would stop is not held by this centre", "5.4 moves the run bookkeeping into the centre")
}

// Pressed refuses: the dialog ledger is in the centre, but the table saying what a pressed key
// means is still the bridge's, and answering this ask means owning that table.
func (c *Centre) Pressed(ctx context.Context, conv contract.ConversationID, key ui.CallbackKey) error {
	return c.refuse("Pressed", "the mapping from a pressed key to what it means is still the bridge's", "5.1 moves the routing of a pressed key into the centre")
}

// StatusChoices and SetStatusChoice refuse: the statusline settings a reader changes are still held
// by internal/pi, and a statusline the centre cannot change is a settings menu that promises more
// than it can do.
func (c *Centre) StatusChoices(ctx context.Context, conv contract.ConversationID) ([]ui.Row, error) {
	return nil, c.refuse("StatusChoices", "the statusline settings this ask reads are still held by internal/pi", "9.3 moves the statusline settings into the centre")
}

func (c *Centre) SetStatusChoice(ctx context.Context, conv contract.ConversationID, key ui.CallbackKey, value string) error {
	return c.refuse("SetStatusChoice", "the statusline settings this ask changes are still held by internal/pi", "9.3 moves the statusline settings into the centre")
}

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
