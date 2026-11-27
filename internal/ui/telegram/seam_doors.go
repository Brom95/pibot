package telegram

import (
	"context"
	"log"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
	"github.com/brom/pibot/internal/ui"
)

// statusDoor and detailDoor are the halves of the centre's side of the seam this bridge asks a conversation's
// settings through (row 1.2 of the-bridge-asks-the-centre-where-it-asks-the-orchestration). They are not new
// capabilities: ui.Host already names these asks and manager.Centre already answers them out of the chat state
// and the verbosity store it holds. Naming them here is what lets the bridge hold the seam's own answer for one
// family of asks instead of the whole orchestration it is also handed, and lets a test be given exactly this
// half rather than a stand-in for everything the centre can do.
type statusDoor interface {
	StatusSettings(ctx context.Context, c contract.ConversationID) (ui.StatusSettings, error)
	SetStatusEnabled(ctx context.Context, c contract.ConversationID, on bool) error
	SetStatusElementVisibility(ctx context.Context, c contract.ConversationID, element string, visible bool) error
	SetStatusElementPosition(ctx context.Context, c contract.ConversationID, element string, position string) error
}

type detailDoor interface {
	Details(ctx context.Context, c contract.ConversationID) ([]ui.DetailRow, error)
	SetDetail(ctx context.Context, c contract.ConversationID, stream string, level string) error
}

// commandDoor and workDoor are the next halves of the same seam (row 1.3 of
// the-bridge-asks-the-centre-where-it-asks-the-orchestration): what the agent said it can do in the project this
// conversation works in, whether that answer is held at all and how it is warmed or dropped, and which change the
// project's work stands on with how far its task rows have come.
//
// The command answer travels as the agent's own specification rather than as ui.MenuEntry, because this bridge
// curates the offer against the project root and against the kind of each command, and ui.MenuEntry carries only
// the name a reader types and the description the agent spells. The seam's ui-shaped answer for the same state
// stays ui.Host.Menu, and both are projections of one command answer rather than two answers.
type commandDoor interface {
	AgentCommands(ctx context.Context, c contract.ConversationID) ([]agent.CommandSpec, error)
	WarmCommands(ctx context.Context, c contract.ConversationID) error
	RefreshCommands(ctx context.Context, c contract.ConversationID) error
	HasCommands(ctx context.Context, c contract.ConversationID) (bool, error)
}

// workDoor answers the planning state of the project this conversation works in. The centre already answers it -
// manager.Centre.ChatWork - out of the bindings it holds and the reader of the planning directory the composition
// root hands it; this bridge was reaching the same decision through the orchestration's reader port.
type workDoor interface {
	ChatWork(ctx context.Context, c contract.ConversationID) (manager.WorkAnswer, error)
}

// centreSide is the whole of the centre's side of the seam this bridge asks through: the seam's own host asks plus
// every half declared above. The composition root hands one value that answers all of it - the centre it raised -
// and a bridge handed a value that answers less does not start, rather than discovering the gap when a reader asks.
type centreSide interface {
	ui.Host
	statusDoor
	detailDoor
	commandDoor
	workDoor
}

// A centre that stops answering one of these halves stops this package compiling, instead of drifting back into
// whatever the bridge happens to hold.
var (
	_ statusDoor = ui.Host(nil)
	_ detailDoor = ui.Host(nil)
	_ centreSide = (*manager.Centre)(nil)
)

// statusSettings asks the centre, once, what this conversation's status line is made of. A centre that cannot
// answer costs the status line and nothing else: the message is still sent, and the log says why its parts are
// absent - which is what layer-boundaries requires of a capability that is not there.
func (b *Bot) statusSettings(ctx context.Context, chatID int64) (ui.StatusSettings, bool) {
	if b.statusline == nil {
		log.Printf("pibot: chat %d asks for a status line and this bridge was handed no status door; the parts stay out of the line", chatID)
		return ui.StatusSettings{}, false
	}
	settings, err := b.statusline.StatusSettings(ctx, chatRef(chatID))
	if err != nil {
		log.Printf("pibot: the centre could not answer chat %d's status line, so its messages carry no status parts: %v", chatID, err)
		return ui.StatusSettings{}, false
	}
	return settings, true
}

func statusElementVisible(settings ui.StatusSettings, name string) bool {
	element, ok := statusElement(settings, name)
	if !ok {
		return false
	}
	return element.Visible
}

func statusElementPosition(settings ui.StatusSettings, name string) string {
	element, ok := statusElement(settings, name)
	if !ok {
		return ""
	}
	return element.Position
}

func statusElement(settings ui.StatusSettings, name string) (ui.StatusElementState, bool) {
	for _, element := range settings.Elements {
		if element.Name == name {
			return element, true
		}
	}
	return ui.StatusElementState{}, false
}
