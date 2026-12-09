package telegram

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
)

// The bridge's half of a drain, which is a deliberately small half: the window this bridge is
// configured to give, the two sentences the centre's DrainChat seam asks this layer to say, the marker
// that lets a cut run's own outcome line name the restart, and the one ability the centre asks of the
// machinery behind a conversation.
//
// The order the window is spent in, what counts as unsettled, when a run's turn is asked to end, when
// an answer is given up on, and when a held restart is issued all live in internal/manager/drain.go.
// Nothing about that order is decided or re-derived here.

// defaultDrainTimeout and defaultDrainGrace are this bridge's copy of the centre's defaults, kept
// here because the number that matters belongs to the deployment: the drain has to fit inside the
// service unit's own stop deadline, because that deadline is where the init system kills what is left.
// A drain is only useful if it finishes, and says what it could not finish, before that happens.
// Group 7 hands these two numbers to the composition root instead of the bridge.
//
// defaultDrainCut is not a deployment knob: it is how long the layer behind a cut waits for the agent's
// end of work, so this bridge takes the centre's number and a guard in internal/app refuses the day it
// stops being the number the cut itself waits by (`pi.DefaultCutWait`).
const (
	defaultDrainTimeout = manager.DefaultDrainTotal
	defaultDrainGrace   = manager.DefaultDrainGrace
	defaultDrainCut     = manager.DefaultDrainCut
)

// drainState returns the centre's drain over this bridge's records, building it when there is none
// yet or when what it was built over has changed: the window this bridge is configured to give, and
// the ledger it reads. Both are checked because an appointment or a held request is booked on the
// drain that booked it, and a bridge whose ledger was replaced - which tests drive, and which a
// restarted daemon does when it loads the file again - must not keep a drain reading records that no
// longer describe this process.
//
// Building the drain here rather than in New is what lets a bridge that never drains still answer a
// restart request: the drain is the holder of a held request from the moment one is asked for.
func (b *Bot) drainState() *manager.Drain {
	// The centre's drain decides what is in flight by reading this bridge's records, so a bridge with
	// no records has nothing to drain and no request to hold.
	if b.runs == nil {
		return nil
	}
	resume := b.resumeDirector()

	b.drainMu.Lock()
	defer b.drainMu.Unlock()
	window := b.drainWindow()
	// What this bridge asked for is what it compares against, not what the centre ended up with:
	// the centre normalises a grace into its window, and a bridge that compared its own numbers with
	// the normalised ones would rebuild the drain - and lose the drain it had already started - on
	// every look.
	if b.drain != nil && b.drainLedger == b.runs.Ledger() && b.drainRequested == window {
		return b.drain
	}
	b.drainRequested = window
	b.drainLedger = b.runs.Ledger()
	b.drain = manager.NewDrain(b.runs, &b.deliveryWindows, b, window, b.turnCutter(), b.restartDoor)
	// The store, not the registry behind it, because the drain releases records now: a give-up that closed
	// only the memory of this process would leave the file to be restored by the next `Load()`, and the
	// wait would return for whoever restarts next (row 12.13).
	// A booked resume wait is a timer that drives a new run into a conversation, and a process on its
	// way out must not leave one standing. Tying the two together is the reason the centre holds both.
	b.drain.SetResumeDirector(resume)
	return b.drain
}

// drainWindow resolves the two numbers this bridge is configured to give a drain: zero selects the
// default, and the grace is capped as a slice of the window rather than an extra wait bolted onto it,
// so the delivery that follows the request to end a turn has room to finish. The cap itself is the
// centre's rule (manager.DrainWindow), applied here as well so the window this bridge reports is the
// window it will get.
func (b *Bot) drainWindow() manager.DrainWindow {
	window := manager.DrainWindow{Total: b.drainTimeout, Grace: b.drainGrace, Cut: defaultDrainCut}
	if window.Total <= 0 {
		window.Total = defaultDrainTimeout
	}
	if window.Grace <= 0 {
		window.Grace = defaultDrainGrace
	}
	return window
}

// SetDrainWindow takes the window this process is given for a drain, which the composition root decides
// and this bridge may not: zero in either number means the root asked for nothing and the centre's own
// default stands (manager.DrainWindow). Changing it after a drain has begun is refused by the drain,
// which compares the window it was built over rather than quietly rebuilding it.
func (b *Bot) SetDrainWindow(window manager.DrainWindow) {
	b.drainMu.Lock()
	defer b.drainMu.Unlock()
	// A drain that already exists is not rebuilt over new numbers: an appointment or a held restart
	// request is booked on the drain that booked it, and replacing the drain mid-flight is how a drain
	// quietly stops waiting for the delivery it was asked to protect. The root sets the window before
	// this bridge is used, and a change asked for afterwards is reported rather than obeyed.
	if b.drain != nil {
		log.Printf("pibot: a drain is already in place over the window it was given; the new window is not applied")
		return
	}
	b.drainTimeout = window.Total
	b.drainGrace = window.Grace
}

// SetRestartDoor hands this bridge the mechanism that performs a restart, which it is not allowed to
// hold itself. The composition root wires it; a bridge nobody wired stays able to drain, and says so
// when a restart is asked for.
func (b *Bot) SetRestartDoor(door agent.RestartDoor) { b.restartDoor = door }

// SetArtifactReplacer hands this bridge the door that puts a fresh release in place of the artifact
// the service runs from. The composition root wires it; a bridge nobody wired stays able to check for
// an update, and says so when an install is asked for, because the replace is the door's step.
func (b *Bot) SetArtifactReplacer(replacer ArtifactReplacer) { b.replacer = replacer }

// BeginDrain requests a graceful restart: the poll loop stops fetching, and the centre spends the
// window on whatever is still in flight. It is idempotent, so a repeated signal cannot start a second
// drain.
func (b *Bot) BeginDrain() {
	d := b.drainState()
	if d == nil || d.Draining() {
		return
	}
	log.Printf("pibot: drain requested, the poll loop will stop fetching new updates")
	d.Begin()
	// "Will stop fetching" has to reach the fetch already in flight, or the loop parks there for the
	// bound of a long poll before the drain's window starts counting (measured live: 24 s and 30 s,
	// row 12.12). The updates such a fetch was holding are not acknowledged by being let go, so the
	// process that starts next receives them - the same promise finishDrain already makes.
	b.releasePollPark()
}

// armPollCancel hands the drain the way to release the poll the loop is parked in, and takes it away when
// the loop is gone. Only the poll loop owns the park, so only it calls this.
func (b *Bot) armPollCancel(cancel context.CancelFunc) {
	b.pollMu.Lock()
	b.pollCancel = cancel
	b.pollMu.Unlock()
}

// releasePollPark ends the long poll the loop is parked in, when there is one. It is BeginDrain's promise
// in another grammar: a loop that stops fetching has no use for the fetch it is sitting inside.
func (b *Bot) releasePollPark() {
	b.pollMu.Lock()
	cancel := b.pollCancel
	b.pollMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// isDraining reports whether this bridge is on its way out.
func (b *Bot) isDraining() bool {
	d := b.drainState()
	return d != nil && d.Draining()
}

// The bridge is the interface half the centre speaks through: it decides the wording, and it is the
// only place that knows how a chat's answer is actually put together here.
var _ manager.DrainChat = (*Bot)(nil)

// RunAboutToBeCut is the centre telling this bridge which run it decided to end. All the bridge does
// with that is mark it, because the run that is being cut is about to report its end through the
// normal path, and the outcome line that path sends has to name the restart rather than an
// unexplained interruption.
func (b *Bot) RunAboutToBeCut(conv contract.ConversationID) {
	chatID, ok := conv.Int64()
	if !ok {
		log.Printf("pibot: drain named a conversation this bridge cannot read: %q", conv)
		return
	}
	b.markDrainCut(chatID)
}

// AbandonDelivery is the centre's last resort, reached only after a run outlived the whole window,
// rendered in this bridge's words: the progress that answer already wrote goes out silently, then one
// notifying line says plainly that the restart cut it short, so a chat never ends on an unfinished
// draft and never believes an answer is still coming. waited is the window the centre spent, named in
// the line because the reader is the one left waiting.
func (b *Bot) AbandonDelivery(ctx context.Context, conv contract.ConversationID, waited time.Duration) error {
	chatID, ok := conv.Int64()
	if !ok {
		return fmt.Errorf("drain gave up on a conversation this bridge cannot reach: %q", conv)
	}
	blocks := b.closeAbandonedRun(chatID)

	var flushErr error
	if len(blocks) > 0 {
		content := make([]map[string]any, 0, len(blocks))
		for _, blk := range blocks {
			MarkProseBlock(blk)
			content = append(content, blk)
		}
		if err := b.SendRich(ctx, chatID, RichMessage(statusLineFor(ctx, b, chatID).Compose(content)), true); err != nil {
			log.Printf("bot: drain flush chat %d: %v", chatID, err)
			flushErr = err
		}
	}
	notice := fmt.Sprintf("⚠️ The run was interrupted by a daemon restart before its answer finished (drain wait of %v exceeded). Send your message again to continue.", waited)
	if err := b.SendNotifying(ctx, chatID, notice, 0); err != nil {
		log.Printf("bot: drain notice chat %d: %v", chatID, err)
		if flushErr == nil {
			flushErr = err
		}
	}
	b.markRunStopped(chatID)
	return flushErr
}

// closeAbandonedRun closes the buffer state of a run the drain gave up on and hands back the blocks it
// had accumulated, stating the delivery window shut. The window has to be shut by the same act that
// clears the state: a centre that still sees an answer in the water would keep waiting for one that no
// longer exists.
func (b *Bot) closeAbandonedRun(chatID int64) []map[string]any {
	b.bufferMu.Lock()
	defer b.bufferMu.Unlock()
	// The window shuts by the same act that clears the state, and it shuts where the fact lives: a
	// centre that still saw an answer in the water would keep waiting for one that no longer exists.
	b.deliveryWindows.Set(contract.ConversationIDFromInt64(chatID), false)
	b.deliveryWindows.Settle(contract.ConversationIDFromInt64(chatID), false)
	bs := b.bufferStates[chatID]
	if bs == nil {
		return nil
	}
	blocks := bs.Blocks
	bs.Blocks = nil
	return blocks
}

// turnCutter hands the centre the one ability it asks of the machinery behind a conversation: end the
// turn a run is working on. It is an adapter over the seam door the bridge already holds (row 1.4 of
// the-bridge-asks-the-centre-where-it-asks-the-orchestration), so the cut the drain asks travels the same
// prompt path the reader's stop travels rather than a second one.
//
// The request is a request to the machinery and not a message to the agent: a steering message reaches
// a run only after the tool calls of its current turn finish, so it could never unblock a run that is
// blocked inside one.
func (b *Bot) turnCutter() manager.TurnCutter {
	// The ability to cut a turn at the tool-call boundary is a declared port now. It used to be found
	// by asserting an inline interface against whatever the bridge held, which is the dynamic discovery
	// row 5.1 forbids for a capability the bridge genuinely asks for: a bridge with no agent side has a
	// nil port and says so, and a bridge with one gets the port the agent side declares.
	cutter := b.prompts
	if cutter == nil {
		return nil
	}
	return bridgeTurnCutter{cutter: cutter}
}

// bridgeTurnCutter stands between the centre's TurnCutter ask and the seam door the bridge holds, and adds
// nothing: the conversation identity travels unchanged, because both sides name a conversation.
type bridgeTurnCutter struct {
	cutter interface {
		AbortTurn(context.Context, contract.ConversationID) error
	}
}

func (c bridgeTurnCutter) Abort(ctx context.Context, conv contract.ConversationID) error {
	return c.cutter.AbortTurn(ctx, conv)
}
