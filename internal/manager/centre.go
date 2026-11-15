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
// this conversation works in - arrives through the centre's own command port (CommandWarmer, and
// agent.CommandSpec since row 16.8), and the centre holds no composition of it: the offer a reader
// is shown, in the order it is shown with the bounds the transport imposes, is composed on the
// interface side (internal/ui/telegram/menu.go, moved there by 4.3).
func (c *Centre) Menu(ctx context.Context, conv contract.ConversationID) (ui.Menu, error) {
	return ui.Menu{}, c.refuse("Menu", "the command answer for this conversation's project is still composed on the interface side", "5.2 moves that composition behind this centre's ask")
}

// Screens refuses: nothing in this centre decides which views a conversation can be shown, so
// answering with a list would be the interface side's screen logic wearing a new name. The centre is
// not ignorant of screens - it knows what a drain and a restart can show - but the set a reader may
// navigate is composed where the screens are drawn.
func (c *Centre) Screens(ctx context.Context, conv contract.ConversationID) ([]ui.Screen, error) {
	return nil, c.refuse("Screens", "the set of views a conversation may navigate is composed where the screens are drawn, and this centre holds no part of that composition", "5.2 moves that composition ask by ask, with the screens still drawn on the interface side")
}

// Sessions refuses, and its reason is not the one it used to carry: reading the catalogue is the
// centre's own ask since 3.4 moved it onto agent.SessionCatalog, so the seam package no longer holds
// this question at all. What still lives on the interface side is the composition of the row a reader is
// shown - which record, what its button says, which session the conversation is on - and answering
// here while that side composes the same rows would be two places spelling one screen. The drop
// half (ForgetSession below) genuinely still travels through the agent seam.
func (c *Centre) Sessions(ctx context.Context, conv contract.ConversationID) ([]ui.SessionRow, error) {
	return nil, c.refuse("Sessions", "the catalogue reads are already this centre's ask (agent.SessionCatalog, 3.4), but the rows a reader is shown are still composed on the interface side", "5.2 moves the composition of a session row here, so one place spells the screen")
}

// ForgetSession refuses, and the measurement says why the refusal is not a missing move. What the
// reader's delete screen offers today is answered and answered by this centre: the sweep of a project's
// finished records goes through the centre's own port (manager.SessionCatalogReader.DeleteCompletedSessions,
// ports.go:100), which the interface side asks rather than working a listing out for itself. What the
// seam's ask names is narrower - one named record, dropped - and the product has no such control
// anywhere: no screen mints the key, no wording waits to be shown. So this ask cannot be answered by
// moving something; it can only be answered by adding a capability the reader does not have today, or
// by taking the ask out of the seam. That is a decision about what the product does, not about where a
// line of code sits, and it is the reader's.
func (c *Centre) ForgetSession(ctx context.Context, conv contract.ConversationID, ref string) error {
	return c.refuse("ForgetSession", "the sweep this product offers is already answered here (DeleteCompletedSessions), and no screen anywhere offers the drop of one named record this ask names", "5.2 either opens the per-record drop as a feature and answers it here, or retires the ask from the seam - which one is the reader's call")
}

// Submit, StartRun and EndRun refuse, and not for the reason this change first wrote. The run
// bookkeeping is the centre's - row 5.4 brought the record and its store here, and row 16.13 carried
// over the machinery that writes it - and what a reader said reaches the agent through a prompt path
// the centre declares a port for. What has not happened is the half that matters for these three asks:
// the run a reader's message opens is opened by the interface side in the delivery ledger it holds,
// and the same run is recorded in this centre's ledger. Two owners of one fact is the shape Decision 16
// refuses, so the asks wait for the run to have one holder rather than for a fourth place to say it.
func (c *Centre) Submit(ctx context.Context, conv contract.ConversationID, text string, media []contract.MediaRef) error {
	return c.refuse("Submit", "what a reader said reaches the agent through a prompt path the interface side drives, and this centre records the run that path opens instead of driving it", "5.2 gives the run one holder, then answers here")
}

func (c *Centre) StartRun(ctx context.Context, conv contract.ConversationID) error {
	return c.refuse("StartRun", "the run a reader's message opens is opened in the delivery ledger the interface side holds, and this centre records that run rather than opening it", "5.2 gives the run one holder, then answers here")
}

func (c *Centre) EndRun(ctx context.Context, conv contract.ConversationID, run contract.RunRef) error {
	return c.refuse("EndRun", "the delivery half of the run belongs to the ledger the interface side holds, and ending it here would end one holder's copy of a run two places hold", "5.2 gives the run one holder, then answers here")
}

// Pressed refuses: the dialog ledger is in the centre, but the table saying what a pressed key
// means is still the bridge's, and answering this ask means owning that table.
func (c *Centre) Pressed(ctx context.Context, conv contract.ConversationID, key ui.CallbackKey) error {
	return c.refuse("Pressed", "the table saying what a pressed key means is composed where the keys are minted, and the transport's own key rules belong to that side", "5.2 moves the meaning of a key here, with the key staying where the transport owns it")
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
