package telegram

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/build"
	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
	"github.com/brom/pibot/internal/telegram"
	"github.com/brom/pibot/internal/ui"
)

type Bot struct {
	// questionMessages maps a chat to the questions this bridge rendered into it and never resolved, keyed by
	// the answer handle, each entry naming the message the controls rode on (row 3.4 of
	// stale-question-controls-and-late-callback-answers). A question the reader answered drops out of this map,
	// so what stays in it is exactly what a run left hanging.
	questionMsgMu    sync.Mutex
	questionMessages map[int64]map[string]questionRecord
	// redrawAfter remembers, per chat, the question a tap of the reader just closed and the message it rode on:
	// the asking side may come back with the same controls and one mark moved, and that question belongs on the
	// message that is already there (change one-question-several-answers).
	redrawMu    sync.Mutex
	redrawAfter map[int64]redrawRecord
	// chatFlow is one chat's question flow worked one step at a time: the drawing of a question, the working
	// of a tap on one, and the taking of controls off are all drawn under this lock, so the asking side -
	// released by an accepted answer, and asking the next step of the question it is walking through at once -
	// cannot draw that step over the question message while this bridge is still writing the mark of the tap
	// there, nor find the shape of the step just closed still claimed by it. Measured live 2026-11-14
	// 05:57-05:59: one question the reader toggled put nine messages in front of him while every test stayed
	// green, because a test always asks its next step after the previous one has been tidied away.
	flowMu   sync.Mutex
	chatFlow map[int64]*sync.Mutex
	cfg      *Settings
	store    SettingsStore
	tg       telegram.Transport
	// The agent side is held as the capabilities this bridge actually asks through (internal/pi/ports.go),
	// not as one seam with every member the centre happens to have: row 3.5 removed the Harness
	// interface, so a test can be given a stand-in for exactly the capabilities it exercises, and a
	// capability no call site ever reached cannot keep hiding as a member of a god-seam.
	// prompts is the run-control half of the centre's side of the seam (row 1.4 of
	// the-bridge-asks-the-centre-where-it-asks-the-orchestration): the reader's words, his stop, his compression,
	// the state of the run, what became of his last message, and the closing of every run at shutdown are asked
	// from the centre that runs them, not from the orchestration this bridge is also handed.
	prompts promptDoor
	// sessions, catalog and catalogRead are the session half of the centre's side of the seam (row 1.5 of
	// the-bridge-asks-the-centre-where-it-asks-the-orchestration): which session a conversation works in and how it
	// came to be on one, and what the agent's store holds. Each is asked of the centre that keeps the
	// chat-to-session registry, not of the orchestration this bridge is also handed.
	sessions chatSessionDoor
	catalog  sessionStoreDoor
	// catalogRead is the same centre value asked a different way: which sessions a project holds,
	// what one session is, and what a finished session holds are capabilities the core already
	// declares (agent.SessionCatalog), so the bridge asks them through the core's port instead of a
	// copy declared in the centre's own vocabulary - which is what row 14.3 measured as the coupling,
	// and why the reader port's ListSessions, SessionEntryByPath and LastQAEntries members are gone.
	catalogRead sessionRecordDoor
	// naming is the reader door for session names (row 13.4): the centre puts a name on the session this
	// chat works in through the agent that is live in it, and sessionLabel shows that name in the button.
	// Row 14.3 slice 1 tried to ask this door through the core instead and measured the blockers, recorded in
	// rows 14.3 and 14.5: the door is keyed by a chat, the chat-to-session registry lives with the
	// orchestration this centre holds, and the abstraction refuses transport words in its method names.
	// naming is the reader's own word for the session a conversation works in, asked of the centre through the
	// seam (row 1.5); row 14.3 measured why it cannot be asked through the core instead, recorded in rows 14.3
	// and 14.5: the door is keyed by a conversation, the registry lives with the orchestration, and the
	// abstraction refuses transport words in its method names.
	naming sessionNameDoor
	// sessionKeyMap is this bridge's own mapping between a session file and the short key a session
	// button carries. It lives here rather than behind the agent seam because the reason it exists is
	// a Telegram fact - callback_data carries at most 64 bytes, a session record path is far longer -
	// and the Master put that functionality in the Telegram module on 2026-11-03. The types it works
	// with are the Telegram interface module's own.
	sessionKeyMap *SessionKeys
	sessionKeyMu  sync.Mutex
	// dirKeyMap is this bridge's mapping between a directory and the short key a directory button carries
	// (row 12.5). The reason it exists is the same Telegram fact the session keys were created for: a
	// button carries at most 64 bytes of callback_data, and a live project path glued onto
	// nav:action:choose: measured 95 bytes in the journal of 2026-11-03 20:24:40, which Telegram refused to
	// deliver. The Master put that functionality in the Telegram module the same day, so the map lives in
	// internal/ui/telegram and this side only holds the instance.
	dirKeyMap *DirKeys
	dirKeyMu  sync.Mutex
	// fileKeyMap is this bridge's mapping between a file path and the short key a file control carries
	// (row 2.1 of files-travel-between-the-chat-and-the-project). The reason it exists is the same Telegram
	// fact the directory keys were created for: one button carries at most 64 bytes of callback_data, and a
	// file inside a project is named by a path far longer than that.
	fileKeyMap *FileKeys
	fileKeyMu  sync.Mutex
	// landingMap is this bridge's memory of the documents its chats sent, addressed by the short key the
	// control under each one carries (row 4.2 of files-travel-between-the-chat-and-the-project). landingMu
	// guards it the way fileKeyMu guards the listing keys: a press arrives on the update goroutine while the
	// bridge that sent the document may still be on another.
	landingMap *LandingDocs
	landingMu  sync.Mutex
	// projects is the abstraction's own project port (agent.ProjectSource), the route row
	// 3.4 asks a project read to travel: the bridge asks the declared capability, not the
	// ten-method reader it happens to hold.
	// projects is the same read the agent side's own door answers, asked through the seam (row 1.6).
	projects projectDoor
	// statusline and verbosity are halves of the centre's side of the seam (row 1.2 of
	// the-bridge-asks-the-centre-where-it-asks-the-orchestration): what a conversation's status line is made of and
	// how much of each stream it shows are asked from the centre that keeps them, not from the orchestration this
	// bridge is also handed.
	statusline statusDoor
	verbosity  detailDoor
	// thinking is the reasoning-level half of the same seam: the levels the conversation's model accepts,
	// the level it is on, and the set carried to the agent in its own words.
	thinking thinkingDoor
	// cadence is how this chat wants its run delivered: every block as a message of its own, or the
	// blocks gathered into 30-second windows. It is read when a block arrives, not when the run starts,
	// so the reader's tap takes effect with the next block and never queues behind the run's end.
	// cadence and usage are halves of the centre's side of the seam (row 1.6 of
	// the-bridge-asks-the-centre-where-it-asks-the-orchestration): how this chat wants its run delivered, and what
	// its session has spent, are asked from the centre that keeps the chat document and reads the session.
	cadence cadenceDoor
	usage   usageDoor
	// work is the door onto the change the chat's project stands on and how far its task rows have come. The
	// two elements that show it are drawn from this ask, made while the message is composed: a figure carried
	// over from the previous message is a figure the reader was told twice.
	// work and commands are halves of the centre's side of the seam (row 1.3 of
	// the-bridge-asks-the-centre-where-it-asks-the-orchestration): the change this chat's project stands on, and
	// what the agent said it can do in that project, are asked from the centre that holds those answers rather
	// than from the orchestration this bridge is also handed.
	work     workDoor
	commands commandDoor
	// published is the centre's holding place for a status an extension published for this chat. It is an
	// optional door like the settings halves: a bridge assembled by hand in a test sets it directly, and a
	// centre that answers nothing here costs the chat one status-line part and nothing else.
	published publishedDoor
	// notices is the centre's door for telling an agent that its session was restarted mid-run (row 12.7):
	// the bridge reports which conversations its own records say were cut, and the centre carries the notice
	// once, in the agent adapter's words, never as a chat message.
	// notices is the centre's own carrier for telling an agent that its session was restarted mid-run
	// (row 12.7), asked through the seam (row 1.6).
	notices noticeDoor
	// The two capabilities this bridge used to discover by asserting on the whole centre. Row 5.1
	// already stated the rule that a declared capability is not discovered by a dynamic probe; these are
	// fields now, and nil states that the capability is absent, which the asks answer with a reason
	// rather than with a fallback that pretends the capability was asked for.
	// dialogs and resumer are the dialog and resume halves of the centre's side of the seam (row 1.7 of
	// the-bridge-asks-the-centre-where-it-asks-the-orchestration): the questions this daemon holds open and the
	// reopening of a session a drained run needs carried back onto it are asked of the centre that keeps the dialog
	// ledger and drives the adapter, not of the orchestration this bridge used to be handed.
	dialogs  dialogDoor
	resumer  resumeDoor
	drafts   map[int64]*Draft
	draftMu  sync.Mutex
	lastChat int64
	// pollRetryDelay is the base wait before polling again after a failed poll. Zero means the
	// production default of one second, doubling up to pollRetryCeiling.
	pollRetryDelay     time.Duration
	lastMenuCommands   string
	agentCommandLookup map[string]string
	draftSeq           int64
	pollOffset         int64
	// batches holds per-chat 30-second batch accumulators sent as a safety net
	// when the chat is closed and the real-time stream is hidden.
	batches map[int64]*BatchRun
	batchMu sync.Mutex
	// pendingDirName holds chatID -> parent dir when waiting for a dir name
	// for a new directory creation.
	pendingDirName map[int64]string
	pendingDirMu   sync.Mutex
	// bufferStates holds per-chat buffer state for the ~30-second buffer
	// message: the time the last stream block arrived and whether a run is active.
	bufferStates map[int64]*BufferWindow
	bufferMu     sync.Mutex
	// stoppedChats marks chats whose run the user stopped, so that run's own
	// closing delivery arrives silently and the stop acknowledgement stays the
	// run's single notifying message. Guarded by draftMu.
	stoppedChats map[int64]bool

	// readerMessages holds, for each chat, the Telegram id of the newest reader message this bridge
	// forwarded toward the agent. That id is what the answer of the chat arrives as a reply to, because the
	// reader's rule of 2026-11-19 names «what managed to reach you» — the newest of his messages that
	// reached this bridge. Guarded by readerMu rather than draftMu, so no delivery path has to order a draft
	// lock against the answer it is about to send.
	readerMessages map[int64]int64
	readerMu       sync.Mutex

	// lostDeliveries counts, for the run in flight in a chat, the messages its transport refused twice.
	// The account belongs to the run and not to the draft that noticed the loss: drafts are replaced at
	// every boundary, while the two messages that owe the reader the loss line - the answer at finalise,
	// the acknowledgement at stop - arrive after that draft is gone. Row 2.1 of
	// name-what-a-refused-delivery-lost.
	lostMu         sync.Mutex
	lostDeliveries map[int64]*lostTally
	// typingRenew is how long one chat's typing indicator is left standing before keepTypingAlive puts
	// it up again. Zero means typingRenewInterval, which is the transport's bound; a test sets it to
	// milliseconds so the cadence is measured rather than waited for.
	typingRenew time.Duration
	// runs is the centre's durable run record (manager.RunLedgerStore): the ledger of
	// open runs, the last message delivered per chat, the resume budgets and the stop
	// reasons, kept in one document so a process that died mid-run can be reconciled from
	// disk rather than from memory that no longer exists. The bridge holds a pointer to it
	// and no rule of its own about it; the record's rules and its writer are the centre's.
	runs *manager.RunLedgerStore
	// host is the centre's side of the seam (ui.Host), handed by the composition root over the very
	// orchestration this bridge already asks through: the one value that answers what a bridge may ask
	// about a conversation. The daemon is always handed one, and the asks the centre already answers are
	// asked through it. A bridge assembled by hand - a test's bridge, which builds its own fields - is
	// not, and those asks then travel the orchestration's ports instead, which reach the same store the
	// centre answers from. Two doors, one answer behind them, and no second copy of the answer.
	host ui.Host
	// delivery holds the identities this bridge recorded for the messages it
	// delivered, and only this package can read them (row 14.8).
	delivery deliveryHandles
	// streamCh is the output-bus subscription channel: the manager publishes
	// universal run events here and the bot dispatches them onto the drafts.
	streamCh chan contract.Event
	// drain is the centre's shutdown state machine (internal/manager/drain.go): the window, the
	// order that window is spent in, and the restart request waiting inside it. The bridge keeps no
	// drain logic of its own - it is the DrainChat the centre speaks through, and the layer that
	// renders what the centre decided about a run and an answer. Built by drainState over the records
	// as they are, so a bridge whose ledger was replaced does not keep a drain reading old ones.
	// Guarded by drainMu.
	drain          *manager.Drain
	drainLedger    *manager.RunLedger
	drainRequested manager.DrainWindow
	drainMu        sync.Mutex
	// drainCutChats remembers the chats whose run this drain ended, so that run's outcome line can
	// name the restart that cut it. The run that ends consumes the mark. Guarded by drainMu.
	drainCutChats map[int64]bool
	// pollCancel releases the long poll the poll loop is parked in. A drain says the loop stops
	// fetching, and that promise cannot reach the fetch already in flight by itself: the loop waited out
	// the poll's own bound before the drain's window began (30 s, measured live twice on 2026-11-07,
	// row 12.12). Guarded by pollMu; nil while no poll loop is running.
	pollMu     sync.Mutex
	pollCancel context.CancelFunc
	// restartProjectDir is the directory this deployment recorded for a rebuild, empty when it
	// recorded none. It is what /restart rebuilds in, never the bridge's working directory.
	restartProjectDir string
	// restartDoor is what performs a restart, and it is handed to the bridge rather than built by
	// it: a bridge that held the spawner would be a bridge able to escape its own service unit. The
	// centre's held request is issued through this door and no other.
	restartDoor agent.RestartDoor
	// updates is the seam the update button asks: GitHub answers it in the running program, and a
	// test answers it itself. Nil selects GitHub.
	updates updateSource
	// replacer is the door the composition root hands the bridge to put a fresh release in place of
	// the artifact the service runs from. The bridge prepares the fresh binary but never renames its
	// own artifact - that move is the door's, the way the restart is. Nil until the root hands it.
	replacer ArtifactReplacer
	// drainTimeout bounds how long a drain waits for a run in flight. Zero selects
	// defaultDrainTimeout.
	drainTimeout time.Duration
	// drainGrace is how long a drain lets a run in flight finish on its own before it asks the
	// machinery behind the conversation to end that run's turn. Zero selects defaultDrainGrace, and
	// the grace is always capped at a third of the drain window so the delivery after the request has
	// room to finish.
	drainGrace time.Duration
	// resume is the centre's resume director (internal/manager/resume.go) built over this
	// bridge's own records: the half that decides when to reopen a chat, how many times to
	// try, how long the next attempt waits, and when to stop trying.
	resume *manager.ResumeDirector
	// resumeLedger names the records the cached director was built over, so a bridge whose
	// ledger was replaced builds a new director instead of letting two of them spend one
	// chat's budget. Guarded by resumeMu.
	resumeMu     sync.Mutex
	resumeLedger *manager.RunLedger
	// deliveryWindows is the centre's own record of this chat's delivery window. This bridge states
	// which half the window is - a run in flight (Set), or a run that reported its end while its
	// answer is still being written (Settle) - and the centre drives no resume into a chat the window
	// covers. Only the first half keeps a buffer flushing, which is why the bridge reads Running.
	deliveryWindows manager.DeliveryWindows
}

const (
	selectProjectText = "Select project:"
	selectDirText     = "Select or create project directory:"
)

// detailStream names mirror the manager's stream identifiers. They appear in
// callback data ("detail:<stream>[:<level>]") and are passed to
// Manager.SetDetailLevel.
const (
	detailStreamThinking   = "thinking"
	detailStreamToolAction = "toolAction"
)

const (
	commandSetHome    = "home"
	commandSetSession = "session"
)

// homeCommands and sessionCommands are the contextual sets this bridge registers, taken from
// the interface's own declaration rather than written down here: the names a Telegram reader
// is offered belong to internal/telegram, which is also the package that states Telegram's
// limits on what such a name may be.
var homeCommands = telegram.HomeCommands()

var sessionCommands = telegram.SessionCommands()

// commandSet picks the contextual command set from the chat's session state.
func (b *Bot) commandSet(chatID int64) string {
	if !b.agentWired() {
		return commandSetHome
	}
	if b.sessions.ChatWorkingDir(chatRef(chatID)) != "" {
		return commandSetSession
	}
	return commandSetHome
}

// applyMenuCommands registers the contextual command set for the chat via
// setMyCommands. The Telegram menu is global to the bot: the set is chosen from
// the chat's session state, and the selected agent's own commands (tools and
// skills) are merged in with their descriptions so the menu surfaces the agent
// capabilities.
//
// What decides a re-registration is the resolved command list itself, not the
// name of the contextual set. The agent's commands become known only once an
// agent process exists for the chat, which is typically after the menu for the
// current contextual state has already been registered once; deduplicating by
// state name would then freeze a menu that was resolved too early and the user
// would see the agent's commands as permanently missing.
func (b *Bot) applyMenuCommands(ctx context.Context, chatID int64) error {
	set := b.commandSet(chatID)
	commands := homeCommands
	if set == commandSetSession {
		// While a session is bound the menu registers the manager commands
		// (/start and friends) above the session commands, plus the selected
		// agent's commands on top of that.
		commands = append([]telegram.Command{}, homeCommands...)
		commands = append(commands, sessionCommands...)
		// A session is bound: drop the cached agent command set so the merged
		// menu re-resolves the selected agent's tools and skills instead of
		// reusing a stale or empty cached entry. The agent process may have come
		// up, gone away or changed its tools and skills since the last resolution.
		// The cached answer is dropped only when this centre holds none for the project
		// this chat works in: refreshing every time would throw away the answer a startup
		// warm just carried in, and re-asking the agent on every menu application is what
		// the warm exists to avoid.
		held, heldErr := b.commands.HasCommands(ctx, chatRef(chatID))
		if heldErr != nil {
			log.Printf("pibot: menu warm chat=%d could not ask the centre whether a command answer is held: %v", chatID, heldErr)
		}
		if !held {
			if err := b.commands.RefreshCommands(ctx, chatRef(chatID)); err != nil {
				return err
			}
		}
	}

	botNames := make(map[string]bool, len(commands))
	for _, c := range commands {
		botNames[c.Command] = true
	}

	// The offer itself - which entries, in which order, and no more than the number the
	// transport accepts at all - is resolved by the Telegram interface layer through
	// menuCommands and ComposeMenu: the interface's own commands first, no agent
	// command allowed to shadow one, and cut at telegram.MenuCommandsMax so what falls off
	// is the tail of the agent's half rather than a command the reader drives the bridge with.
	resolved := b.menuCommands(ctx, chatID, commands)

	// The composition is counted from the resolved menu whether Telegram accepts it or refuses
	// it: menuCommands deduplicates the contextual commands, so a resolved command carrying
	// one of the contextual names is the bot's own and every other one came from the agent. A
	// menu that surfaced no agent command and one that surfaced all of them look identical in
	// the Telegram response, and a refusal that names nothing leaves the journal unable to say
	// what was offered - measured on 2026-11-03, three BOT_COMMANDS_TOO_MUCH refusals at
	// 06:03:56, 06:04:01 and 06:04:04 left no composition anywhere near them.
	botCount, agentCount := 0, 0
	longestName, longestDescription := 0, 0
	for _, c := range resolved {
		if n := telegram.Characters(c.Command); n > longestName {
			longestName = n
		}
		if n := telegram.Characters(c.Description); n > longestDescription {
			longestDescription = n
		}
		if botNames[c.Command] {
			botCount++
			continue
		}
		agentCount++
	}

	// Telegram holds the descriptions of one setMyCommands call to a total of its own,
	// telegram.MenuDescriptionTotalMax, measured against the Bot API on 2026-11-03: the
	// answer this project's agent really gives adds up to more description than that, which
	// is what the live refusal of total=59 bot=11 agent=48 was objecting to - not the number
	// of commands, since Telegram was measured taking 59 and 100 of them. Shortening the
	// longest descriptions is tried first because it keeps every command the reader can
	// press; dropping the agent half is what is left when no short enough description exists.
	fitted, shortened, ceiling, fits := fitMenuDescriptions(resolved)
	if fits && shortened > 0 {
		log.Printf("pibot: menu shortened chat=%d shortened=%d ceiling=%d budget=%d total=%d bot=%d agent=%d", chatID, shortened, ceiling, telegram.MenuDescriptionTotalMax, len(resolved), botCount, agentCount)
	}
	if !fits {
		log.Printf("pibot: menu offer chat=%d carries %d characters of description past Telegram's budget of %d even at %d characters per command (total=%d bot=%d agent=%d)", chatID, descriptionTotal(resolved), telegram.MenuDescriptionTotalMax, menuDescriptionFloor, len(resolved), botCount, agentCount)
		if agentCount == 0 {
			return fmt.Errorf("the declared menu alone carries %d characters of description, past Telegram's budget of %d", descriptionTotal(resolved), telegram.MenuDescriptionTotalMax)
		}
		return b.narrowMenuToDeclared(ctx, chatID, commands, botCount, agentCount, "the description budget")
	}
	resolved = fitted

	signature := menuCommandSignature(resolved)
	if signature == b.lastMenuCommands {
		return nil
	}
	written, setErr := b.registerAdvertMenu(ctx, resolved)
	if setErr == nil {
		b.lastMenuCommands = signature
		log.Printf("pibot: menu registered chat=%d total=%d bot=%d agent=%d scopes=%d", chatID, len(resolved), botCount, agentCount, written)
		return nil
	}
	log.Printf("pibot: menu refused chat=%d total=%d bot=%d agent=%d longestName=%d longestDescription=%d: %v", chatID, len(resolved), botCount, agentCount, longestName, longestDescription, pollFailureReason(setErr))
	if agentCount == 0 {
		// There is nothing left to narrow to: the refused set was already only the
		// interface's own declared commands, so the refusal is reported as it stands.
		return setErr
	}
	return b.narrowMenuToDeclared(ctx, chatID, commands, botCount, agentCount, "Telegram")
}

// registerAdvertMenu writes one command list into every scope the transport says a chat can be read in, and
// answers how many took it plus the first refusal. Writing only the default scope is what made this project's
// curated offer invisible: a private chat resolves all_private_chats first and never looks down, so a stale
// list up there shadows everything registered below it however recently (see telegram.AdvertScopes, measured
// 2026-11-08). The scope that shadows the rest is written first, so a partial failure leaves the visible scope
// holding the new list rather than the old one.
func (b *Bot) registerAdvertMenu(ctx context.Context, resolved []telegram.Command) (int, error) {
	var firstErr error
	written := 0
	for _, scope := range telegram.AdvertScopes() {
		if err := b.tg.SetMyCommands(ctx, scope, resolved); err != nil {
			log.Printf("pibot: menu scope %s refused (%d command(s)): %v", scope, len(resolved), pollFailureReason(err))
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		written++
	}
	return written, firstErr
}

// narrowMenuToDeclared re-offers the interface's own declared commands after a wider menu
// was refused or could not be fitted. Telegram registers a whole list or none of it, so a
// refusal leaves nothing registered: without this the reader keeps whatever menu happened to
// be registered before this state existed. Measured live on 2026-11-03 at 08:29:37, where
// total=59 bot=11 agent=48 was refused outright and the reader was left with the 11-command
// menu the previous registration had set.
func (b *Bot) narrowMenuToDeclared(ctx context.Context, chatID int64, commands []telegram.Command, botCount, agentCount int, refusedBy string) error {
	fallback := telegram.DedupeCommands(commands)
	written, err := b.registerAdvertMenu(ctx, fallback)
	if err != nil {
		return fmt.Errorf("menu narrowed to %d declared commands and %d of %d scopes took it: %w", len(fallback), written, len(telegram.AdvertScopes()), err)
	}
	b.lastMenuCommands = menuCommandSignature(fallback)
	log.Printf("pibot: menu narrowed chat=%d total=%d bot=%d agent=0 scopes=%d after %s refused %d agent command(s)", chatID, len(fallback), botCount, written, refusedBy, agentCount)
	return nil
}

// menuCommandSignature is the Telegram interface layer identity of a resolved menu
// (Signature): each command name and each description with its own length, in
// registration order, so no command text can forge another command boundary.
func menuCommandSignature(commands []telegram.Command) string {
	return Signature(toMenuEntries(commands))
}

// menuCommands merges the base command set with the commands the currently
// selected agent exposes through the manager. Agent command names are
// normalized to Telegram-safe command names; descriptions come from the agent
// and fall back to the source when the agent did not provide one. Agent
// commands (tools and skills) are surfaced only while the user is in a session
// context; the home command set stays bot-level only.
func (b *Bot) menuCommands(ctx context.Context, chatID int64, base []telegram.Command) []telegram.Command {
	// Agent commands (tools and skills) are merged into the menu only while the reader is
	// in a session context: the home set stays the interface's own commands. Which entry
	// wins a name, how many are advertised, and what each menu entry stands for on the
	// agent side is the Telegram interface layer's decision, in ComposeMenu.
	var presented []Presentation
	if b.commandSet(chatID) == commandSetSession {
		// The offer is what the agent reports for this chat: every command reaches the Telegram command list,
		// a skill or a command installed into the reader's agent environment included (change
		// every-menu-redrawn-in-its-message, row 4.5). The rule that used to live here asked who shipped the
		// command, and the live capture of 2026-11-06 11:44:02 measured what that cost: 17 commands reported,
		// 6 offered, 11 held out. What is kept out now is kept out for its name, and it is named in the journal
		// one line per command, with the reason ComposeMenuReport gives.
		root := b.sessions.ChatWorkingDir(chatRef(chatID))
		offered, heldBack, withoutRoot := offerableAgentCommands(b.agentCommands(ctx, chatID), root)
		if withoutRoot {
			log.Printf("pibot: menu curated chat=%d: no project root resolved for this chat, so %d agent command(s) are not offered; the menu carries this bridge own commands only", chatID, heldBack)
		}
		presented = presentAgentCommands(offered)
	} else if b.agentWired() && b.sessions.ChatWorkingDir(chatRef(chatID)) == "" {
		// The other half of the same rule: a chat this bridge has an agent answer for, but no resolved
		// project root to decide ownership against, offers nothing of the agent's. Said out loud, because
		// the journal line the operator reads next says agent=0, and that number has to be distinguishable
		// from a lost command (row 1.2 of command-menu-carries-this-project).
		if n := len(b.agentCommands(ctx, chatID)); n > 0 {
			log.Printf("pibot: menu curated chat=%d: no project root resolved for this chat, so %d agent command(s) are not offered; the menu carries this bridge own commands only", chatID, n)
		}
	}
	if b.agentCommandLookup == nil {
		b.agentCommandLookup = map[string]string{}
	}
	entries, heldForName := ComposeMenuReport(toMenuEntries(base), presented, b.agentCommandLookup, botMenuRules)
	for _, h := range heldForName {
		log.Printf("pibot: menu curated chat=%d: agent command %q is held out of the Telegram command list: %s", chatID, h.Command, h.Reason)
	}
	return fromMenuEntries(entries)
}

// agentCommands returns the commands the currently selected agent exposes via
// the manager. Failures degrade to no agent commands so the fixed set still
// works.
func (b *Bot) agentCommands(ctx context.Context, chatID int64) []agent.CommandSpec {
	if !b.agentWired() {
		return nil
	}
	cmds, err := b.commands.AgentCommands(ctx, chatRef(chatID))
	if err != nil {
		return nil
	}
	return cmds
}

// The command-menu rules this bridge used to hold in its own file now live in the Telegram
// interface layer (internal/ui/telegram/menu.go), which is what this row asks for: the name a
// command gets in the reader's menu, what its description may say, how the interface's own
// commands and the agent's are put together, how the offer is fitted into the description
// budget, and what counts as the same menu twice. What is left here is the bridge's own view
// of those rules - it asks the interface to resolve an agent command answer into menu entries
// and keeps the presentation type the rest of the bridge reads, so no other part of the
// bridge had to change. The bodies are the ones deleted from this file, moved unchanged.
type agentCommandPresentation = Presentation

func telegramCommandName(name string) string { return CommandName(name, botMenuRules) }

// offerableAgentCommands decides what the Telegram command list may advertise out of what the agent reported.
// The rule used to be ownership: only a prompt template or an extension command whose source path resolved
// inside the project root the chat works in was offered, and every skill, every registry install and every
// agent own command was held back - because those commands had a door of their own on the sessions screen.
// That door is gone (change every-menu-redrawn-in-its-message, row 4.1), and the Master named the replacement
// the same day he was shown what removing it would cost: «put them into the Telegram command list too». Measured before
// that choice, on the live capture read 2026-11-06 11:44:02: 17 agent commands reported for this project, 6
// offered, 11 held out - and the 11 were the reader's own skills and installed commands, reachable only by a
// press on the sessions screen.
//
// So ownership no longer decides the offer: what the agent reports for this chat is offered. What is still held
// back is held back for its name, and that is counted where the name is resolved - ComposeMenuReport names each
// one with its reason, and the bridge writes it out. An empty root still offers nothing of the agent's: with no
// project resolved for the chat there is no session's command set to advertise, and the journal names that fact
// as distinct from a chat that has no agent commands (the half of the old rule that stands).
func offerableAgentCommands(commands []agent.CommandSpec, root string) (offered []agent.CommandSpec, heldBack int, withoutRoot bool) {
	offered = make([]agent.CommandSpec, 0, len(commands))
	if root == "" && len(commands) > 0 {
		// Every one of them is held back because the project the chat works in is unknown, which is a
		// different fact from "this chat has no session commands" - the journal has to tell them apart.
		return nil, len(commands), true
	}
	return commands, 0, false
}

func presentAgentCommands(commands []agent.CommandSpec) []agentCommandPresentation {
	inputs := make([]AgentCommandInput, 0, len(commands))
	for _, c := range commands {
		inputs = append(inputs, AgentCommandInput{Name: c.Name, Description: c.Description, Source: c.Kind})
	}
	return PresentAgentCommands(inputs, botMenuRules)
}

// menuDescriptionFloor is the shortest a menu description is cut to while an offer is being
// fitted into the transport's total description budget. The transport itself would accept a
// one-character description; this floor is a choice made here, so a command that stays in the
// menu still says something to the reader, and it is handed to the interface layer as part of
// the rules rather than repeated there.
const menuDescriptionFloor = 12

// botMenuRules is what the Telegram transport has measured about itself, handed to the
// interface layer when a menu is composed. The numbers stay declared in internal/telegram,
// where the measurement against api.telegram.org is recorded, so the interface layer composes
// against one source of them instead of a copy of them - the same shape this package uses for
// a callback key, where the transport's check is passed in rather than imported.
var botMenuRules = Rules{
	MaxCommandNameLen:   telegram.CommandNameMaxLen,
	MaxDescriptionLen:   telegram.CommandDescriptionMaxLen,
	MaxTotalDescription: telegram.MenuDescriptionTotalMax,
	MaxEntries:          telegram.MenuCommandsMax,
	DescriptionFloor:    menuDescriptionFloor,
	CountCharacters:     telegram.Characters,
}

// toMenuEntries and fromMenuEntries are the two directions between the transport's command
// type and the interface layer's own entry shape. They exist because the architecture guard
// refuses an import from internal/ui/telegram back to internal/telegram: what crosses is the
// data, never the package.
func toMenuEntries(commands []telegram.Command) []Entry {
	entries := make([]Entry, 0, len(commands))
	for _, c := range commands {
		entries = append(entries, Entry{Command: c.Command, Description: c.Description})
	}
	return entries
}

func fromMenuEntries(entries []Entry) []telegram.Command {
	commands := make([]telegram.Command, 0, len(entries))
	for _, e := range entries {
		commands = append(commands, telegram.Command{Command: e.Command, Description: e.Description})
	}
	return commands
}

func fitMenuDescriptions(commands []telegram.Command) ([]telegram.Command, int, int, bool) {
	fitted, shortened, ceiling, fits := FitDescriptions(toMenuEntries(commands), botMenuRules)
	return fromMenuEntries(fitted), shortened, ceiling, fits
}

func descriptionTotal(commands []telegram.Command) int {
	return DescriptionTotal(toMenuEntries(commands), botMenuRules)
}

// streamBlockForTag converts a manager stream tag into the universal block kind
// it renders, or nil for an unknown tag.
func streamBlockForTag(tag, text string) *contract.Block {
	switch tag {
	case "preformatted":
		return &contract.Block{Kind: contract.BlockToolCall, Text: text}
	case "thinking":
		return &contract.Block{Kind: contract.BlockThinking, Text: text}
	case "paragraph":
		return &contract.Block{Kind: contract.BlockAnswer, Text: text}
	case "heading":
		return &contract.Block{Kind: contract.BlockHeading, Text: text}
	case "report":
		return &contract.Block{Kind: contract.BlockReport, Text: text}
	default:
		return nil
	}
}

// newDraftID allocates the next per-run draft id (a non-zero integer string).
func (b *Bot) newDraftID() string {
	b.draftSeq++
	return strconv.FormatInt(b.draftSeq, 10)
}

// agentWired states whether this bridge has an agent side at all. It replaces the guards that asked
// whether the value in b.pi was there: the capability is declared fields now, so a bridge built without
// one says so instead of probing a value for the methods it hoped it had.
func (b *Bot) agentWired() bool { return b.prompts != nil }

// Settings are the settings this side reads, stated in this side's own words. Decision 18 of
// layered-module-architecture (row 16.14) puts the settings file behind the wiring: the package that
// reads a settings file is not reachable from here, so what this side needs arrives as this shape, and
// the one setting it learns while it runs goes back through SettingsStore. The names are the
// configuration's own, so the wiring's restatement is a copy and not an interpretation.
type Settings struct {
	StateFile             string
	WorkingDir            string
	TelegramAllowedUserID int64
	MaxSessions           int
	LogFile               string
	TempDir               string
	// Harness carries the reader's agent-harness selection and Harnesses the harnesses this machine
	// has, both restated by the wiring from the side that owns the settings file (row 3.1 of
	// pibot-selects-its-agent-harness): the settings menu offers what the machine has, and a tap is
	// written back through SettingsStore.
	Harness   string
	Harnesses []string
	// StatusCueEmoji names the custom emoji each run state's cue travels as when the settings carry one
	// (row 2.2 of telegram-rich-surfaces): a state whose name the map does not carry keeps the plain emoji
	// it carries today. The map is empty by default.
	StatusCueEmoji map[string]string
}

// SettingsStore hands back the settings this side learns from the traffic: the id of the user
// allowed to speak to it, and the harness selection a settings tap states. The store writes the
// settings where they came from, and answers with ErrNoSettingsFile when they came from no file at
// all - a refusal this side logs rather than treats as a failure, exactly as it did while it held the
// settings file itself.
type SettingsStore interface {
	KeepAllowedUser(userID int64) error
	// KeepHarness states the harness selection this side learned from a tap and asks the wiring to
	// write it back where the settings came from (row 3.1 of pibot-selects-its-agent-harness).
	KeepHarness(harness string) error
}

// ErrNoSettingsFile says the settings this side was handed came from no file, so asking for them to be
// written cannot succeed. The wiring speaks it when the package that owns the file refuses for that
// reason; the sentence is the one the operator read before the settings file moved out of this side.
var ErrNoSettingsFile = errors.New("this configuration was not loaded from a file, so it has no file to save to and nothing was written")

// New builds the bridge out of what the wiring raised: the settings in this side's own shape, the
// transport its words travel on, the orchestration whose doors it stores, and the store that writes
// back the one setting it learns from the traffic.
func New(cfg *Settings, tg telegram.Transport, store SettingsStore, runs *manager.RunLedgerStore, host centreSide) (*Bot, error) {
	// Row 16.10 of layered-module-architecture: the transport and the orchestration arrive built. The
	// bridge used to raise both - `telegram.New` and `manager.NewManager` stood in these three lines -
	// and the composition root raises them now, because a bridge that constructs its own transport and
	// its own centre decides what its layers are, which is the root's job and not the bridge's.
	if tg == nil {
		return nil, fmt.Errorf("no transport was handed to the bridge")
	}
	// The run record arrives built for the same reason the transport and the orchestration do: the
	// document says which runs are open, and a layer that reads it must not be the layer that decides
	// it exists. The wording stays the bridge's own, so an operator reading the failure still learns
	// what is missing in the words this layer speaks.
	if runs == nil {
		return nil, fmt.Errorf("no run record was handed to the bridge")
	}
	// The seam's side of the centre is handed for the same reason the transport, the orchestration and
	// the run record are: a bridge that reaches past the seam decides for itself what it may ask, which
	// is the shape this change exists to end. A bridge assembled by hand in a test sets the field
	// directly and never passes through here.
	if host == nil {
		return nil, fmt.Errorf("no centre was handed to the bridge")
	}
	b := &Bot{cfg: cfg, store: store, tg: tg, sessions: host, catalog: host, catalogRead: host, naming: host, verbosity: host, thinking: host, statusline: host, work: host, commands: host, published: host, prompts: host, cadence: host, usage: host, projects: host, notices: host, dialogs: host, resumer: host, drafts: map[int64]*Draft{}, batches: map[int64]*BatchRun{}, pendingDirName: map[int64]string{}, bufferStates: map[int64]*BufferWindow{}, stoppedChats: map[int64]bool{}, readerMessages: map[int64]int64{}}
	b.runs = runs
	b.host = host

	b.runs.Load()
	ctx := context.Background()
	// A failed deleteWebhook (e.g. a transient Telegram API error) must not take
	// the whole bridge down: the update loop polls getUpdates, so a blip here
	// only means the cleanup step did not complete and should be retried later.
	if err := tg.DeleteWebhook(ctx, false); err != nil {
		log.Printf("pibot: deleteWebhook failed: %v", err)
	}
	// The wake-up notice for every conversation this centre remembers travels inside the startup command warm
	// (internal/pi warm_commands.go), which is the loop that already raises that session: the Master asked for
	// the notice twice on 2026-11-03 («the session must be notified regardless of whether the run is finished or not») and
	// then proposed making it part of the warm («why not make this notice part of the warm?»).
	// A separate announcement goroutine beside the warm was measured colliding with it on one freshly started
	// process (rows 12.11-12.12), and the sentence stays the centre own because the bridge may not speak
	// agent-facing words - TestPackageDependencyArrows refused an import of internal/agent/pi here twice.
	// Start the batch safety-net ticker.
	b.startBatchTicker(ctx)

	return b, nil
}

// JoinRunStream joins this side to the centre's run output bus and starts the loop that carries
// what the bus publishes onto the draft lifecycle: run_start opens the draft, each interim block is
// appended to it, and run_end finalises it, so a reader gets one message with the reasoning ahead of
// the answer. Row 7.1 of layered-module-architecture moves this join to the composition root, because
// the fact that the two things the root raised speak to each other is a wiring decision and not a
// constructor's side effect - and the root calls it after the centre is initialised, which is where the
// constructor held it, so the warm the centre starts on Init cannot be joined mid-flight.
//
// The returned channel closes when the loop has taken everything the bus gave it. Production discards
// it; a test that reads what the loop wrote to its transport waits on it first, because the loop is a
// goroutine writing to records the test then reads.
func (b *Bot) JoinRunStream(bus manager.OutputHub) (finished <-chan struct{}) {
	// 512 is the slack between a slow run loop and a centre that must not wait: a
	// 429 retry or a slow send lets the bridge fall tens of blocks behind before the
	// bus's blocking hand-off ever makes the centre hold. It is bounded, so a loop that
	// never drains holds its publisher instead of growing memory without end.
	b.streamCh = make(chan contract.Event, 512)
	bus.Subscribe(b.streamCh)
	done := make(chan struct{})
	go func() {
		b.streamLoop(context.Background())
		close(done)
	}()
	return done
}

// streamLoop dispatches universal run events from the output bus onto the
// Telegram draft lifecycle.
func (b *Bot) streamLoop(ctx context.Context) {
	for ev := range b.streamCh {
		b.handleStreamEvent(ctx, ev)
	}
}

// handleStreamEvent maps one universal run event from the output bus onto the
// Telegram rich-message draft lifecycle for its chat.
func (b *Bot) handleStreamEvent(ctx context.Context, ev contract.Event) {
	// Every branch below keys the bot's own state by the Telegram chat id, so the
	// shared conversation identity is translated back to it once, here at the boundary.
	chatID, ok := chatIDOfEvent(ev)
	if !ok {
		return
	}
	switch ev.Kind {
	case contract.RunStart:
		// The record of a run is opened by the fact that a run began, not by the door it arrived through. Two
		// doors used to write it - an incoming message (bot.go, the prompt path) and the resume director
		// (manager/resume.go:302) - and every reader of that record then called a woken run a settled one:
		// measured 2026-11-16, `emit run_start chat=123456789 draft="1"` at 11:46:39 after a service restart,
		// and at 11:47:09 `draft closed instead of replayed ... no run of this chat is open`, while that run
		// worked on until 11:52:47. A record a door already wrote is left alone, with its start and the session
		// reference that door named.
		b.openRunRecordForStream(chatID)
		b.StreamStartHandler(ctx, chatID)
		// A question the previous process left unanswered is asked again here, once, before this run is
		// allowed to leave it behind again (row 4.4 of stale-question-controls-and-late-callback-answers).
		b.reaskOpenQuestion(ctx, chatID)
	case contract.RunBlock:
		b.StreamUpdateHandler(ctx, chatID, ev.Block)
	case contract.RunBlockGrowth:
		// The growth of an open thought shows in the live draft while the block is still being written
		// (the reader's request of 2026-12-08): raw text at the centre's pace, owing the history
		// nothing. The finished block still travels the RunBlock door when it closes, and replaces the
		// tail in the draft's place.
		if ev.Block != nil {
			b.StreamGrowthHandler(ctx, chatID, ev.Block.Text)
		}
	case contract.RunEnd:
		// A run that ends with a question it asked still open leaves controls that nothing can answer: they
		// come off the message now, with the reason written under the words of the question.
		b.clearQuestionsLeftOpen(ctx, chatID)
		// Link the final answer delivery to the correlation id of the Telegram
		// update that delivered the prompt whose run produced it.
		if ev.Trace != "" {
			ctx = contract.WithTraceID(ctx, ev.Trace)
		}
		b.beginRunSettlement(chatID)
		b.StreamFinaliseHandler(ctx, chatID, ev.Text, string(ev.Cause))
		// The run reported its end, so this chat has nothing left to reconcile. The
		// identity of what the bridge delivered -- a message id, or the draft Telegram
		// finalised -- is recorded first, because it is the one delivery fact the agent
		// cannot read out of its own session history.
		b.runs.RecordDelivery(chatRef(chatID), b.ledgerDraftRef(chatID))
		b.runs.CloseRun(chatRef(chatID))
		// The run is over in every sense the next process could mistake for an unfinished one.
		b.endRunSettlement(chatID)
	case contract.RunError:
		// A run that failed leaves its questions open just as a finished one does: the controls come off here
		// too, because nothing is waiting behind them either way.
		b.clearQuestionsLeftOpen(ctx, chatID)
		// The error ending is a run's end in the centre's own grammar - contract.RunError is "a first-class
		// kind, not a RunEnd", and the session reports one ending or the other, never both. So the error
		// branch settles what it ended, exactly as the words branch does: the run's record is closed, and the
		// restart held behind that record is issued here instead of waiting for an ending that was already
		// reported. Left open, the record is a run with no future, and every later drain stands still for it
		// (measured live on 2026-11-07: 1m8.7s spent over a run that had been over for 74 s).
		b.beginRunSettlement(chatID)
		// The distinction row 1.2 of openspec/changes/a-cut-run-comes-back-on-its-own asked for. The bridge knows
		// which run its own drain ended (drain.go:174 marks the chat before the signal goes), and an error line
		// about a restart the Master asked for is not his to decode: the record already carries the reason, the
		// resume director continues that conversation in the new process, and it speaks to the chat only if it
		// gives up. An abort this bridge did not cause keeps the line it has always had.
		if b.takeDrainCut(chatID) {
			log.Printf("bot: run_error chat=%d spent on this bridge own drain, the reader is told nothing: %q", chatID, ev.Text)
		} else {
			b.StreamErrorHandler(ctx, chatID, ev.Text)
		}
		b.runs.RecordDelivery(chatRef(chatID), b.ledgerDraftRef(chatID))
		b.runs.CloseRun(chatRef(chatID))
		b.endRunSettlement(chatID)
	case contract.QuestionAsked:
		// Guard against a report the centre published but that never reached the draw: when this line stands for
		// a token whose card is never drawn, the loss is between the centre and this bridge, not in the draw.
		log.Printf("bot: question_asked received chat=%d token=%q, the card is drawn next", chatID, ev.AnswerToken)
		// The stream is closed and everything it already carried is delivered before the reader is asked
		// anything: the run content travels first, the question after it.
		b.closeStreamForQuestion(ctx, chatID)
		b.flushBatch(ctx, chatID)
		// A question the agent asked its reader is its own message: a reader has to see what is being
		// asked and where to answer it, and a run paused on a question is not a run that went quiet.
		b.renderQuestion(ctx, chatID, ev.AnswerToken, ev.Text, ev.Options, ev.Recommended)
	case contract.QuestionUncarried:
		// A question this interface cannot answer is still said out loud: a run that stopped because of it
		// has to arrive with a reason, not as silence the reader has to explain themselves. The stream is
		// closed first for the same reason as above.
		b.closeStreamForQuestion(ctx, chatID)
		b.flushBatch(ctx, chatID)
		b.renderUncarriedQuestion(ctx, chatID, ev.Text)
	case contract.AgentReport:
		// A word the agent side said about what it did is not a run and never was one: it
		// arrives on its own, this interface decides that its reader is told about it, and
		// the words come from this package's own table.
		b.renderAgentReport(ctx, chatID, ev.Block)
	case contract.FileSend:
		// The file the agent's session asked for is delivered here, under this bridge's own guards -
		// the ask says which file, the delivery says whether it may leave (row 3.2 of
		// agent-sends-a-file-to-the-chat).
		if ev.File != nil {
			b.deliverAgentFile(ctx, chatID, ev.File.Path, ev.File.Caption)
		}
	}
}

// batchFlushInterval is the standing window length in seconds this bridge falls back to for a chat whose
// cadence gathers no window at all: a chat delivered block by block still has its live draft replayed and
// its safety-net batch guarded, and those two have to be paced by some length. Every chat that chose a
// window is paced by the length of its own cadence instead (Bot.chatDeliveryWindow).
const batchFlushInterval = 30

// typingRenewInterval is how long the typing indicator of a working run is left standing before the
// bridge puts it up again. The figure is the transport's: a Telegram chat action lapses after five
// seconds, so the one report sent when a run begins stops showing long before the run does - which is
// what the reader answered on 2026-11-10 when he asked for the indicator to stand while the agent works.
// Four seconds leaves a second of slack under that lapse.
const typingRenewInterval = 4 * time.Second

// startBatchTicker starts a background loop that flushes any 30-second batch
// accumulator whose window has elapsed and streams buffer messages for active
// runs that have gone quiet.
func (b *Bot) startBatchTicker(ctx context.Context) {
	go func() {
		for {
			time.Sleep(time.Second)
			b.flushExpiredBatches(ctx)
			b.emitBufferMessages(ctx)
			// A run that has gone quiet still has to keep its draft alive: a reader who came back
			// into the chat mid-run attaches to the replayed draft.
			b.replayLiveDrafts(ctx)
			// A run that is working is shown as working: the typing indicator the run opened its
			// first message with lapses on Telegram's own clock, and the loop puts it back.
			b.keepTypingAlive(ctx)
		}
	}()
}

// keepTypingAlive puts the typing indicator back up for every chat whose run still holds a draft, once
// that chat's indicator has been standing long enough to be close to lapsing.
//
// The draft is what says a run of this chat is working: it is opened when the run starts and closed on
// every path that ends one - the final answer, the error, the reader's stop - so a chat with no draft
// renews nothing and the bridge cannot be left announcing a run that is over. This is the rule the
// capability telegram-typing-status used to state the other way round: the indicator was cleared when
// the first stream block arrived, and a long call or a long thought then left the chat looking idle
// while the agent was working (the reader asked for the opposite on 2026-11-10).
func (b *Bot) keepTypingAlive(ctx context.Context) {
	interval := b.typingRenew
	if interval <= 0 {
		interval = typingRenewInterval
	}
	var chats []int64
	b.draftMu.Lock()
	now := time.Now()
	for chatID, ds := range b.drafts {
		if ds == nil {
			continue
		}
		if now.Sub(ds.LastTyping) < interval {
			continue
		}
		chats = append(chats, chatID)
	}
	b.draftMu.Unlock()
	for _, chatID := range chats {
		// A run parked on an answer only the reader can give is not working, and a chat shown typing
		// while its reader is being asked something he owes says the opposite of what the chat holds. The
		// fact is the centre's - it knows which of its questions are unanswered - and the bridge asks it,
		// because which tool of the agent's happens to wait on a human is not the bridge's business. The
		// indicator is left unmarked here, so the next turn of this loop puts it up the moment the answer
		// arrives rather than waiting out an interval nobody is waiting through.
		if b.centreHoldsAQuestion(chatID) {
			continue
		}
		b.draftMu.Lock()
		if ds := b.drafts[chatID]; ds != nil {
			ds.LastTyping = now
		}
		b.draftMu.Unlock()
		if err := b.tg.SendChatAction(ctx, chatID, "typing"); err != nil {
			// A failed renewal is the indicator lapsing for a few seconds: the next turn of this loop
			// puts it up again, and the run's own messages say what it produced either way.
			log.Printf("bot: sendChatAction typing renew chat %d: %v", chatID, err)
		}
	}
}

// replayLiveDrafts re-sends the draft of every run that is still live and has gone quiet
// longer than the window. A run draft is a chat-composer draft rather than a chat message, so
// a reader who leaves the chat and comes back has nothing on screen until a draft is sent
// again: the Master ruled on 2026-11-03 that the bridge re-sends it on a timer so he can
// attach to a long run («will the stream be restarted from time to time, so that I could
// attach to it?»). saveDraft would refuse the identical content, so the replay clears
// the hash guard it compares against and sends the current content as it stands.
func (b *Bot) replayLiveDrafts(ctx context.Context) {
	type replayTarget struct {
		chatID  int64
		DraftID int64
		Blocks  []map[string]any
		quiet   time.Duration
	}
	// How long a chat has to have been quiet before its draft is replayed is the length of the window that
	// chat chose, and that is the centre's answer about the cadence the chat holds. It is asked between the
	// two times this pass takes its own lock: the drafts on screen first, the lengths second, the decision
	// third - a door into the centre is not walked while the drafts are held.
	type liveDraft struct {
		chatID      int64
		lastUpdated time.Time
	}
	var live []liveDraft
	b.draftMu.Lock()
	for chatID, ds := range b.drafts {
		if ds == nil || len(ds.Blocks) == 0 {
			continue
		}
		live = append(live, liveDraft{chatID: chatID, lastUpdated: ds.LastUpdated})
	}
	b.draftMu.Unlock()

	windows := make(map[int64]time.Duration, len(live))
	for _, draft := range live {
		windows[draft.chatID] = b.chatDeliveryWindow(draft.chatID)
	}

	var targets []replayTarget
	var settled []replayTarget
	b.draftMu.Lock()
	now := time.Now()
	for _, draft := range live {
		chatID := draft.chatID
		interval, held := windows[chatID]
		if !held {
			continue
		}
		ds := b.drafts[chatID]
		if ds == nil || len(ds.Blocks) == 0 {
			continue
		}
		if now.Sub(ds.LastUpdated) < interval {
			continue
		}
		DraftID, err := strconv.ParseInt(ds.DraftID, 10, 64)
		if err != nil {
			continue
		}
		if !b.chatHoldsAnOpenRun(chatID) {
			settled = append(settled, replayTarget{chatID: chatID, DraftID: DraftID, Blocks: append([]map[string]any(nil), ds.Blocks...), quiet: interval})
			continue
		}
		ds.LastDraftHash = ""
		ds.LastUpdated = now
		targets = append(targets, replayTarget{chatID: chatID, DraftID: DraftID, Blocks: append([]map[string]any(nil), ds.Blocks...), quiet: interval})
	}
	b.draftMu.Unlock()
	for _, t := range targets {
		if _, err := b.tg.SendRichMessageDraft(ctx, t.chatID, t.DraftID, RichDraftMessage(t.Blocks), true); err != nil {
			log.Printf("bot: draft replay chat %d: %v", t.chatID, err)
			continue
		}
		// A replay that succeeded left no trace in the journal, and row 12.4 of layered-module-architecture
		// reads its live proof from that journal: without this line a heartbeat replay and a fresh stream
		// update look identical there, and the row cannot be closed by anyone who only reads the log.
		log.Printf("bot: draft replayed chat=%d draft_id=%d blocks=%d quiet=%ds", t.chatID, t.DraftID, len(t.Blocks), t.quiet/time.Second)
	}
	// A draft of a chat with no run open is not the live view of anything. The run that opened it had reported
	// its ending, and what such a draft carries afterwards is a block that arrived after that ending: measured
	// in the live journal of 2026-11-14, `draft closed chat 123456789: "232" -> "233" outcome=taken blocks=4`
	// at 19:27:54 left a successor draft of one block with no run behind it, and this pass replayed it at
	// 19:28:24, 19:28:55, 19:29:25 and 19:29:55 until a delivery closed it at 19:31:57 - 4 min 3 s of a chat
	// looking at a draft of a run that was over, ended by nothing but the bridge standing still. Here that
	// draft gets its ending once, out through the door every other closed draft goes out by, and it stops
	// being live.
	for _, s := range settled {
		// The blocks are the ones this pass read, handed to the same door every other closed draft goes out
		// by. The draft's own "carries something" counter is not asked: it counts blocks of a run that is
		// still streaming, and a draft left behind by a settled run is not carrying a run.
		delivered := b.deliverDraftBlocks(ctx, s.chatID, s.Blocks)
		b.draftMu.Lock()
		delete(b.drafts, s.chatID)
		b.draftMu.Unlock()
		log.Printf("bot: draft closed instead of replayed chat=%d draft_id=%d blocks=%d delivered=%t: no run of this chat is open, so the pass that keeps a run visible has nothing to keep", s.chatID, s.DraftID, len(s.Blocks), delivered)
	}
}

// chatHoldsAnOpenRun asks the centre's run record whether this chat still has a run whose end was never
// reported - the only thing a replayed draft is a view of. A bridge with no ledger wired, or with one that
// was given no file, cannot be answered: it answers "open", so such a bridge keeps the pass it had before
// this question was asked rather than closing drafts on a fact it was never told.
func (b *Bot) chatHoldsAnOpenRun(chatID int64) bool {
	if b.runs == nil || b.runs.Path() == "" {
		return true
	}
	return b.runs.HasOpenRun(chatRef(chatID))
}

// emitBufferMessages sends a new separated buffer message when the window this
// chat chose has run, for active runs, so the user sees progress even if the draft
// path is silent or the chat is not private. The length of that window is the
// cadence's own answer (chatDeliveryWindow): a chat in 15-second windows is held 15
// seconds, a chat in 30-second windows 30. The buffer message contains all accumulated
// interim blocks from the window that just closed, rendered with header and footer
// statusline blocks, paragraph blocks prefixed with 💬, delivered via
// sendRichMessage with notifications enabled; the buffer state is reset and the
// draft stream is closed and restarted so a new buffer stream and new draft
// start fresh.
func (b *Bot) emitBufferMessages(ctx context.Context) {
	now := time.Now()
	type windowOpened struct {
		chatID int64
		at     time.Time
	}
	opened := make([]windowOpened, 0)
	b.bufferMu.Lock()
	for id, bs := range b.bufferStates {
		if bs == nil || bs.WindowStart.IsZero() || !b.deliveryWindows.Running(contract.ConversationIDFromInt64(id)) {
			continue
		}
		opened = append(opened, windowOpened{chatID: id, at: bs.WindowStart})
	}
	copies := make(map[int64]*BufferWindow, len(b.bufferStates))
	for id, bs := range b.bufferStates {
		copies[id] = bs
	}
	b.bufferMu.Unlock()

	// How long each of those windows runs is the centre's answer about the cadence that chat holds, and a
	// door into the centre is not walked while this bridge's accumulators are held.
	toEmit := make([]int64, 0, len(opened))
	for _, window := range opened {
		if now.Sub(window.at) >= b.chatDeliveryWindow(window.chatID) {
			toEmit = append(toEmit, window.chatID)
		}
	}

	for _, id := range toEmit {
		b.bufferMu.Lock()
		bs := b.bufferStates[id]
		// Don't send an empty buffer: only emit when there are accumulated interim blocks.
		if bs == nil || len(bs.Blocks) == 0 {
			b.bufferMu.Unlock()
			continue
		}
		// Snapshot the blocks and reset immediately under the lock so any block
		// arriving during the send goes to the new buffer, not a wiped one.
		blocksCopy := make([]map[string]any, len(bs.Blocks))
		for i, blk := range bs.Blocks {
			blocksCopy[i] = blk
		}
		bs.Blocks = []map[string]any{}
		bs.WindowStart = now
		// A copy another door of this run already carried is not this drain's to send again. The run's
		// account answers that, and it is asked here, under the same lock the buffer is emptied under -
		// the window drain was the one door of the run that did not ask it (row 6.3 of
		// the-bridge-says-everything-in-english-and-says-less-on-a-restart; sendBufferIfActive asks the
		// same question at bot.go:1215, and flushBatch holds the same account as its guard).
		carried := 0
		if bs.Deliveries != nil {
			kept := bs.Deliveries.Undelivered(blocksCopy)
			carried = len(blocksCopy) - len(kept)
			blocksCopy = kept
		}
		hasBlocks := len(blocksCopy) > 0
		b.bufferMu.Unlock()
		if carried > 0 {
			log.Printf("bot: emitBufferMessages chat %d: %d block copy of this run already carried by another door, not sent again", id, carried)
		}
		if !hasBlocks {
			continue
		}
		// The new window starts with the run still in flight, and the centre is the one that says so.
		b.deliveryWindows.Set(contract.ConversationIDFromInt64(id), true)

		// An unmarked buffer paragraph is prose, so it gets the prose marker. A
		// block that already carries a vocabulary marker (a section anchor, for
		// example) keeps the kind it was minted with and is never given a second
		// marker; thinking/tool/report blocks are untouched.
		content := make([]map[string]any, 0, len(blocksCopy))
		for _, blk := range blocksCopy {
			MarkProseBlock(blk)
			// The window message is the history copy of the working text, and the Master
			// ruled on 2026-11-03 that this copy arrives collapsed: the open thinking and
			// tool blocks belong to the live stream, while what the reader scrolls back
			// through keeps them folded.
			content = append(content, CollapseWorkingBlocks(blk))
		}
		blocks := statusLineFor(ctx, b, id).Compose(content)
		if _, err := b.sendRichContent(ctx, id, blocks, false, true, 0); err != nil {
			log.Printf("bot: emitBufferMessages chat %d: %v", id, err)
			// The window message was refused, so the blocks it was rendered from reached nobody. The batch of
			// the same run holds those blocks and is the door that still owes them (row 3.6).
			b.noteInterimBlocksRefused(id, blocksCopy)
			continue
		}
		// The window message is the delivery the chat now has; the safety net holds blocks it was rendered
		// from, and it is told so.
		b.noteInterimDelivered(id, blocksCopy)
		// Close the current draft stream and start a new one, matching the
		// buffer reset so the next 30s collects fresh blocks into a new stream.
		b.closeAndRestartDraft(ctx, id)
	}
}

// sendAnswerBlocks formats and sends a final-answer message: the prose marker
// for a common (pure prose) answer, header/footer statusline, and a notifying
// send. Used notify selects the delivery mode: the run's final answer notifies,
// every interim answer is sent with disable_notification=true.
// harnessCallStripFromAnswer is the delivery-side use of the one recognizer this package has for
// a harness tool call written as text: it strips the markup and names what it removed. Nothing is
// reported when the text carried markup the recognizer did not cut, so a caller never announces a
// strip that did not happen.
func harnessCallStripFromAnswer(text string) (string, []string) {
	stripped, found := harnessCallStrip(text)
	if !found {
		return text, nil
	}
	return stripped, harnessCallNames(text)
}

func (b *Bot) sendAnswerBlocks(ctx context.Context, chatID int64, answerText string, notify bool) {
	// Answer text is the last place a harness tool call can still be hiding: the streaming path
	// strips it from the draft, finalize strips it from the run-end text, and every answer this
	// function delivers - the held interim one, the partial one, the final one - is stripped here
	// too. An answer the strip leaves without words is not delivered: a notifying message holding
	// nothing is a worse reader experience than the ending that names the shape.
	if stripped, names := harnessCallStripFromAnswer(answerText); len(names) > 0 {
		log.Printf("bot: harness tool call written inside an answer stripped before delivery chat %d: %s", chatID, strings.Join(names, ", "))
		answerText = stripped
	}
	if strings.TrimSpace(answerText) == "" {
		return
	}
	blocks := RichBlocksFromMarkdown(answerText, true, richTextLimit)
	// The prose marker applies to a common message only: an answer the agent wrote
	// as a document (heading, list, code, table) keeps its structure.
	MarkProseMessage(blocks)
	if len(blocks) > 0 {
		blocks = statusLineFor(ctx, b, chatID).Compose(blocks)
		// This is one of the doors that answer the reader, so it replies to the message of his it answers
		// (answers-reply-to-the-readers-message row 1.1). The doors that carry working text name no reply.
		if _, err := b.sendRichContent(ctx, chatID, blocks, notify, true, b.replyToReaderMessage(chatID)); err != nil {
			log.Printf("bot: sendAnswer chat %d: %v", chatID, err)
		}
	}
}

// noteReaderMessage records the Telegram id of a reader message this bridge forwarded toward the agent, so the
// answer this chat later sends knows which message of his it answers.
func (b *Bot) noteReaderMessage(chatID, messageID int64) {
	b.readerMu.Lock()
	defer b.readerMu.Unlock()
	if b.readerMessages == nil {
		b.readerMessages = map[int64]int64{}
	}
	b.readerMessages[chatID] = messageID
}

// replyToReaderMessage answers what reply_to a message that answers this reader should carry: the id of his newest
// message that reached this bridge, or 0 when he sent none here. A stale id costs a transport refusal, and the
// second offer of that refusal gives the reply up rather than the answer (row 2.1).
func (b *Bot) replyToReaderMessage(chatID int64) int64 {
	b.readerMu.Lock()
	defer b.readerMu.Unlock()
	return b.readerMessages[chatID]
}

// sendBufferIfActive sends a buffer message with accumulated interim blocks if
// the buffer has content, then resets the buffer state so no empty buffer is
// sent and the next interval starts fresh.
func (b *Bot) sendBufferIfActive(ctx context.Context, chatID int64) {
	b.bufferMu.Lock()
	bs := b.bufferStates[chatID]
	// Snapshot the blocks and reset immediately under the lock so no block
	// arriving during the send is lost or sent twice.
	blocksCopy := []map[string]any{}
	if bs != nil && len(bs.Blocks) > 0 {
		blocksCopy = make([]map[string]any, len(bs.Blocks))
		for i, blk := range bs.Blocks {
			blocksCopy[i] = blk
		}
		bs.Blocks = []map[string]any{}
		bs.WindowStart = time.Now()
		// A copy the chat already received is not this door's to send again; the run's account is what says
		// so, and it is read here, under the lock the buffer is being emptied under.
		if bs.Deliveries != nil {
			blocksCopy = bs.Deliveries.Undelivered(blocksCopy)
		}
	}
	hasBlocks := len(blocksCopy) > 0
	b.bufferMu.Unlock()

	if !hasBlocks {
		return
	}
	content := make([]map[string]any, 0, len(blocksCopy))
	for _, blk := range blocksCopy {
		// An unmarked buffer paragraph is prose; a block that already carries a
		// vocabulary marker keeps the kind it was minted with.
		MarkProseBlock(blk)
		// The same history rule as the window dump: working text arrives folded here,
		// open only in the live draft.
		content = append(content, CollapseWorkingBlocks(blk))
	}
	blocks := statusLineFor(ctx, b, chatID).Compose(content)
	// Buffer content is interim: it arrives silently, never as a notification.
	if _, err := b.sendRichContent(ctx, chatID, blocks, false, true, 0); err != nil {
		log.Printf("bot: sendBufferIfActive chat %d: %v", chatID, err)
		b.noteInterimBlocksRefused(chatID, blocksCopy)
	}
}

// noteInterimBlocksTaken records that the chat's transport took a message rendered from these blocks. It is
// the shape the safety net reports in: the batch keeps the block itself, while the draft and the window
// keep the rendering of it, and the run's account names a block by both.
func (b *Bot) noteInterimBlocksTaken(chatID int64, blocks []*contract.Block) {
	b.bufferMu.Lock()
	var account *InterimDelivery
	if bs := b.bufferStates[chatID]; bs != nil {
		account = bs.Deliveries
	}
	b.bufferMu.Unlock()
	if account != nil {
		account.TakenBlocks(blocks)
	}
}

// noteInterimBlocksRefused records that the chat's transport refused a message carrying these interim
// blocks. A refusal is not a delivery, and the door that still holds the blocks the refused message was
// rendered from has to know that - its own guard is the draft clock, which cannot tell a reader who was
// shown the block from a reader whose copy never arrived.
func (b *Bot) noteInterimBlocksRefused(chatID int64, blocks []map[string]any) {
	b.bufferMu.Lock()
	var account *InterimDelivery
	if bs := b.bufferStates[chatID]; bs != nil {
		account = bs.Deliveries
	}
	b.bufferMu.Unlock()
	if account != nil {
		account.Refused(blocks)
	}
}

// noteInterimDelivered records that the chat's transport took a message carrying these interim blocks, so
// no other door of the same run sends its copy of them. A refusal reaches no door of this bridge, which is
// why only a taken send is recorded here - and a refusal is recorded by noteInterimBlocksRefused, which is
// a mark of a different kind.
func (b *Bot) noteInterimDelivered(chatID int64, blocks []map[string]any) {
	b.bufferMu.Lock()
	var account *InterimDelivery
	if bs := b.bufferStates[chatID]; bs != nil {
		account = bs.Deliveries
	}
	b.bufferMu.Unlock()
	if account != nil {
		account.Taken(blocks)
	}
}

// closeAndRestartDraft is the mid-run close of a live draft for the paths that open the next one with a
// working marker: the buffer window, just after it sent its window message, and the mid-run answer, just
// before it sends the answer it released. The closing itself lives in endDraftAndOpenNext, the one place a
// draft ends mid-run: what the closed draft carried reaches the chat first in per-block cadence, because
// in that cadence nothing accumulates into the 30-second buffer that carries those blocks in window
// cadence, where the caller's own sendBufferIfActive has already said so out loud.
func (b *Bot) closeAndRestartDraft(ctx context.Context, chatID int64) {
	b.endDraftAndOpenNext(ctx, chatID, nil, true, b.chatWantsEachBlock(chatID))
}

// flushExpiredBatches checks every active batch and flushes those whose window has
// elapsed since their first block arrived. The length of that window is the one the chat
// chose (chatDeliveryWindow): the safety-net grouping keeps the shape the reader asked
// for rather than a pace the bridge picked for every chat at once.
func (b *Bot) flushExpiredBatches(ctx context.Context) {
	now := time.Now()
	started := make(map[int64]time.Time, len(b.batches))
	b.batchMu.Lock()
	for id, bt := range b.batches {
		if bt != nil {
			started[id] = bt.Start
		}
	}
	b.batchMu.Unlock()

	// The window length is the centre's answer about each chat's cadence, asked after this bridge's own
	// lock is let go.
	toFlush := make([]int64, 0, len(started))
	for id, at := range started {
		if now.Sub(at) >= b.chatDeliveryWindow(id) {
			toFlush = append(toFlush, id)
		}
	}

	for _, id := range toFlush {
		b.flushBatch(ctx, id)
	}
}

// addBatchBlock appends a stream block to the current 30-second batch for a chat,
// starting a new batch if none is active.
func (b *Bot) addBatchBlock(chatID int64, block *contract.Block) {
	// The batch shares the window's account of what the chat already received rather than answering that
	// question from the draft's clock alone. The account is read before this bridge's batch lock is held.
	b.bufferMu.Lock()
	var account *InterimDelivery
	if bs := b.bufferStates[chatID]; bs != nil {
		account = bs.Deliveries
	}
	b.bufferMu.Unlock()
	b.batchMu.Lock()
	if b.batches == nil {
		b.batches = map[int64]*BatchRun{}
	}
	bt := b.batches[chatID]
	if bt == nil {
		bt = &BatchRun{Deliveries: account}
		b.batches[chatID] = bt
	}
	bt.Add(block, time.Now())
	b.batchMu.Unlock()
}

// flushBatch renders the accumulated blocks for a batch as one rich message and
// clears the batch. This is the safety-net: it only sends if the real-time stream
// did not (chat closed/inactive). For an active chat the draft was updated
// incrementally, so sending the batch would duplicate the stream.
// closeStreamForQuestion finishes the live stream of a chat before that chat is asked something, which is
// the rule the Master gave on 2026-11-02 and repeated on 2026-11-02 21:3x: what the run has already
// produced travels first, the question after it. Row 4.5 of the archived dialog-bridge change drained the
// 30-second buffer for a chat that had gone quiet; this is the same rule for a chat whose draft is being
// edited right now, where flushBatch skips delivery on purpose because the stream is the delivery, and the
// question otherwise lands on top of a draft that goes on being edited after it - the reader then reads the
// run's own words as though they followed the question. The draft message is finished with the content it
// carries, an answer text it was holding is delivered, and the buffered blocks go out, all silently: the
// question is the one message allowed to interrupt. The run may go on after the question, so the stream
// restarts from a clean draft with its own draft id, and the message the question sits on is never edited
// again.
func (b *Bot) closeStreamForQuestion(ctx context.Context, chatID int64) {
	b.draftMu.Lock()
	ds := b.drafts[chatID]
	if ds == nil {
		b.draftMu.Unlock()
		return
	}
	blocks := ds.Blocks
	held := ds.HeldAnswer
	b.drafts[chatID] = &Draft{DraftID: b.newDraftID(), LastUpdated: time.Now()}
	b.draftMu.Unlock()
	if len(blocks) > 0 {
		if _, err := b.sendRichContent(ctx, chatID, blocks, false, false, 0); err != nil {
			log.Printf("bot: closing the stream of chat %d before a question: %v", chatID, err)
		} else {
			// The closed draft carried the window's blocks too, in window cadence: what this send took is
			// recorded so the buffered copy below is not a second delivery of the same content.
			b.noteInterimDelivered(chatID, blocks)
		}
	}
	if held != "" {
		b.sendAnswerBlocks(ctx, chatID, held, false)
	}
	b.sendBufferIfActive(ctx, chatID)
}

func (b *Bot) flushBatch(ctx context.Context, chatID int64) {
	b.batchMu.Lock()
	bt := b.batches[chatID]
	delete(b.batches, chatID)
	b.batchMu.Unlock()
	if bt == nil || len(bt.Blocks) == 0 {
		return
	}
	// Skip batch delivery while the live stream delivers: the draft was updated
	// incrementally and StreamFinaliseHandler sends the final answer, so a batch
	// message would duplicate content. The rule of when the stream still delivers is
	// stated in Draft.StreamedRecently, and the length it is measured over is the window
	// this chat chose - asked before this bridge's own lock is taken, because the answer
	// is the centre's about the cadence this chat holds.
	window := b.chatDeliveryWindow(chatID)
	b.draftMu.Lock()
	streamed := b.drafts[chatID].StreamedRecently(time.Now(), window)
	b.draftMu.Unlock()
	if streamed {
		// The stream is the delivery while it is fresh, with one exception the draft clock cannot see: a copy
		// the transport refused reached nobody, and this batch is the door that still holds the blocks that
		// message was rendered from. The run's account names those blocks; how recently the draft was pushed
		// says nothing about them (row 3.6).
		owed := bt.Owed()
		if len(owed) == 0 {
			return
		}
		// bt was taken out of b.batches above, so narrowing it to what this run owes is not a change to the
		// batch the next block arrives at.
		bt.Blocks = owed
	}
	// The batch rendering belongs to the presentation: it renders every block and
	// declines the ones this interface does not show.
	blocks := bt.Render(richTextLimit)
	if len(blocks) == 0 {
		return
	}
	// Statusline header run, then the batch stream blocks, then the footer.
	blocks = statusLineFor(ctx, b, chatID).Compose(blocks)
	if _, err := b.sendRichContent(ctx, chatID, blocks, false, false, 0); err != nil {
		log.Printf("bot: sendRichMessage batch chat %d: %v", chatID, err)
	} else {
		// The batch holds the blocks the window's message was rendered from, not the renderings
		// themselves, so the run's account is told about the blocks. Whichever door gets there first,
		// the other one is left with nothing to send.
		b.noteInterimBlocksTaken(chatID, bt.Blocks)
		if err := b.tg.SendChatAction(ctx, chatID, "typing"); err != nil {
			log.Printf("bot: sendChatAction typing batch chat %d: %v", chatID, err)
		}
	}
}

// handleUpdate processes a single Telegram update: one journal record naming the update, then the handler chain, whose
// failures are logged here instead of letting them terminate the bot's update loop.
func (b *Bot) handleUpdate(ctx context.Context, u *telegram.TelegramUpdate) {
	if u == nil {
		return
	}
	// The Telegram update id is the delivery correlation id of the prompt that
	// this update carries: it is minted here, on the way into the handler chain,
	// so every downstream stage (dispatch / park / handoff / finalise / deliver)
	// can be traced back to the update that produced it.
	ctx = contract.WithTraceID(ctx, contract.TraceID(strconv.FormatInt(u.UpdateID, 10)))
	log.Printf("pibot: %s", updateRecord(u))
	if err := b.HandleUpdate(ctx, u); err != nil {
		log.Printf("pibot: failed to handle telegram update %d: %v", u.UpdateID, err)
	}
}

// updateRecord renders the one journal line an incoming update gets: the update id the whole handler chain is traced
// by, the kind, and the payload that says what the reader actually did — the chat and the text of a message, the data
// behind a tap. An update used to be written twice, an "incoming" line and then a "raw" line naming the same update
// again with its payload, which is how the update traffic in the journal came to say half of what it could.
func updateRecord(u *telegram.TelegramUpdate) string {
	switch {
	case u.Callback != nil:
		return fmt.Sprintf("telegram update id=%d kind=callback chat=%d data=%q", u.UpdateID, u.Callback.Chat.ID, u.Callback.Data)
	case u.Message != nil:
		return fmt.Sprintf("telegram update id=%d kind=message chat=%d text=%q", u.UpdateID, u.Message.Chat.ID, u.Message.Text)
	case u.EditedMessage != nil:
		return fmt.Sprintf("telegram update id=%d kind=edited_message chat=%d text=%q", u.UpdateID, u.EditedMessage.Chat.ID, u.EditedMessage.Text)
	case u.ChannelPost != nil:
		return fmt.Sprintf("telegram update id=%d kind=channel_post chat=%d text=%q", u.UpdateID, u.ChannelPost.Chat.ID, u.ChannelPost.Text)
	default:
		return fmt.Sprintf("telegram update id=%d kind=unknown", u.UpdateID)
	}
}

// Run wires the bot from what the root hands it and runs it: the transport, the orchestration and
// the run record all arrive built (row 16.10 raised the first two in the root, row 5.2's run slice
// the third), and Run serves the Telegram update loop until ctx is cancelled.
func Run(ctx context.Context, cfg *Settings, tg telegram.Transport, store SettingsStore, runs *manager.RunLedgerStore, host centreSide) (*Bot, error) {
	b, err := New(cfg, tg, store, runs, host)
	if err != nil {
		return nil, err
	}
	// Boot notification: send the service status to the configured user.
	// Fire it in the background so the polling loop can start immediately,
	// minimising the boot window where the first message could be missed.
	if cfg.TelegramAllowedUserID > 0 {
		go func() {
			if err := b.sendBootStatus(ctx); err != nil {
				log.Printf("pibot: boot status notification failed: %v", err)
			}
		}()
	}
	return b, nil
}

// beginRunSettlement states the second half of this chat's delivery window to the centre: the run is no
// longer in flight, and its answer is still being delivered while its record in the ledger is still
// open. Every path that reports a run's end goes through this, so a drain waiting for unsettled runs
// waits for what the centre holds, and the resume director drives no second agent into a chat whose
// answer is still in the water.
func (b *Bot) beginRunSettlement(chatID int64) {
	conv := contract.ConversationIDFromInt64(chatID)
	b.deliveryWindows.Set(conv, false)
	b.deliveryWindows.Settle(conv, true)
}

// endRunSettlement closes the window once the answer is delivered and the run's record is closed.
func (b *Bot) endRunSettlement(chatID int64) {
	b.deliveryWindows.Settle(contract.ConversationIDFromInt64(chatID), false)
}

// finishDrain is what the poll loop does once a drain has been requested. The loop has already
// stopped fetching updates, and the updates Telegram had queued for those polls stay unacknowledged,
// so the process that starts next receives them.
//
// Everything else about a drain - the window, the order that window is spent in, what counts as
// unsettled, when a run's turn is asked to end, when an answer is given up on - belongs to the centre
// (internal/manager/drain.go). What belongs here sits on the other side of each seam: the sentences a
// chat reads, implemented as manager.DrainChat below, and the adapter sessions this bridge owns.
func (b *Bot) finishDrain(ctx context.Context) error {
	var err error
	if drain := b.drainState(); drain != nil {
		err = drain.Finish(ctx)
	}
	// The sessions are closed after the delivery decision, whatever it was.
	if b.agentWired() {
		b.prompts.CloseRuns(ctx)
	}
	return err
}

// drainCutLedgerReason is the reason the bridge leaves in its own record when the drain ends a run: it
// is the fact a later start reads back to tell the agent of that session that its run was ended by a
// restart (row 12.8), and the word "restarted" in it is what marks the note as one that owes a notice.
const drainCutLedgerReason = "the daemon restarted while this run was working"

// markDrainCut records that the drain is the one ending this chat's run, so the outcome line that
// run ends with can name the restart instead of an unexplained interruption. The durable half is what
// outlives this process: a run the drain ended is closed in the record, so without this note nothing in
// the next start would know the agent of that session was left mid-turn.
func (b *Bot) markDrainCut(chatID int64) {
	b.drainMu.Lock()
	defer b.drainMu.Unlock()
	if b.drainCutChats == nil {
		b.drainCutChats = map[int64]bool{}
	}
	b.drainCutChats[chatID] = true
	if b.runs != nil {
		b.runs.MarkStopNote(chatRef(chatID), drainCutLedgerReason)
		// Row 2.1 of openspec/changes/a-cut-run-comes-back-on-its-own. The note tells the next process
		// what happened to the agent of that session; this marker is the other half - the conversation itself
		// is owed its continuation. It is not an open run: a drain that counts an open record as unsettled
		// would wait on the very run it ended (internal/manager/drain.go:363).
		if ref := b.runs.MarkResumeOwed(chatRef(chatID), drainCutLedgerReason); !ref {
			log.Printf("bot: drain cut chat=%d has no session reference yet: the next process names the give-up rather than guessing a session", chatID)
		}
	}
}

// takeDrainCut consumes that mark: the run ending now is the one the restart cut, and the next run
// in this chat must not be told about a restart it never saw.
func (b *Bot) takeDrainCut(chatID int64) bool {
	b.drainMu.Lock()
	defer b.drainMu.Unlock()
	if b.drainCutChats == nil {
		return false
	}
	cut := b.drainCutChats[chatID]
	delete(b.drainCutChats, chatID)
	return cut
}

// AbandonDelivery, the centre's last resort rendered in this bridge's words, lives in drain.go.

// Run polls Telegram for updates and dispatches them. Once a drain has been
// requested the loop stops fetching: the updates Telegram had already queued stay
// unacknowledged, so the process that starts next receives them instead of this one
// swallowing them.
func (b *Bot) Run(ctx context.Context) error {
	offset := b.loadPollOffset()
	b.warmMenusAtStartup(ctx)
	// The reboot notice for the last working session of every remembered chat belongs here, at the start of
	// the bridge, together with the reconciliation of the runs the ledger still holds open - and neither is
	// wired, which is a defect rather than a decision: measured on 2026-11-03, every call site of
	// ReconcileRuns in this tree is a test, so the restart notice the specs describe has never had a start to
	// fire on, and no `run closed with no answer` line had ever been logged in the live journal before
	// 16:21:29 that day. Wiring them is owed with two measured walls taken into account, recorded in row 12.9
	// of layered-module-architecture: the bridge may not import internal/agent/pi, so the sentence has to be
	// spoken by the centre through a port method, and a startup announcement made inside Run collided with
	// three drain tests that exercise Run (TestDrainWaitsUntilTheRunThatReportedItsEndIsRecorded,
	// TestDrainStaysUntilTheRunItAskedTheManagerToEndIsRecorded, TestDrainGivesUpAtTheTimeoutAndAnnouncesTheCut,
	// all green again once the wiring came out).

	// The side that reads Telegram and the side that works on what was read are two sides with a queue between
	// them. Before this split they were one side, and the measured cost of that is in the journal of 2026-11-02:
	// a run held the loop for 122 seconds (49 polls, the longest gap 19:21:54 to 19:23:56, no poll failed), the
	// eight presses the reader made during it were fetched only after the run ended, and every answer the daemon
	// then sent to those presses was refused as too old - eight taps with no reaction at all, which is what the
	// reader described as pressing every button because nothing answered a press. Reading on its own side means a
	// press is fetched and acknowledged while a run is still working, and one working side keeps the order the
	// presses arrived in, so two taps of one chat are still worked in that order.
	//
	// The poll offset belongs to the working side, not to the reader: an update becomes acknowledged to Telegram
	// only once this daemon has done the work behind it, so an update sitting in the queue when a shutdown
	// arrives is read again by the next start instead of being lost.
	// Three working sides, because upstream may not hold itself:
	//   - the prompt side carries what a chat asks the agent to do - a reader's text, an attachment, a command
	//     the reader installed in his settings folder himself - and it is the side a run can hold;
	//   - the answers side carries what the chat is answering: a press on a control this daemon put in front of
	//     it, or a message that is the answer to an open text question. A run that opened a question can only
	//     end once one of those answers is worked out, so an answer that shares a worker with the run it is
	//     waiting for is a stand-off - and the journal of 2026-11-02 shows the reader breaking it by restarting
	//     the service;
	//   - the controls side carries every command the bridge answers out of the same switch a reader's text
	//     falls through to (this file, HandleUpdate): /stop, /reboot, /restart, /status, /compact,
	//     /start and the rest of them. It is a lane of its own because the prompt side sits inside the send
	//     that waits for a run to answer, so a control on that side waits behind the work it is naming - which
	//     is the shape the reader was in on 2026-11-06 when he pressed for a stop five times and the run kept
	//     going for 4 min 18.7 s more (research.md of emergency-stop-for-runs, "The live wedge"). A control
	//     that ends a run, or asks the run's state, is not allowed to wait for it. The same chat may therefore
	// see its control overtake its own text - the Master named that requirement on 2026-11-06, and the reader
	// texts of one chat keep their arrival order among themselves on the prompt side (row 4.3 of
	// reader-text-steers-the-run).
	//
	// The poll offset belongs to the working sides and not to the reader: an update becomes acknowledged to
	// Telegram only once this daemon has done the work behind it, which with several sides means one prefix of
	// finished work rather than the last update either side happened to finish (pollLedger).
	prompts := make(chan *telegram.TelegramUpdate, updateQueueDepth)
	answers := make(chan *telegram.TelegramUpdate, updateQueueDepth)
	controls := make(chan *telegram.TelegramUpdate, updateQueueDepth)
	ledger := newPollLedger(b.loadPollOffset(), b.savePollOffset)
	var workers sync.WaitGroup
	workers.Add(3)
	for _, lane := range []chan *telegram.TelegramUpdate{prompts, answers, controls} {
		go func(q chan *telegram.TelegramUpdate) {
			defer workers.Done()
			b.workQueuedUpdates(ctx, q, ledger)
		}(lane)
	}
	defer func() {
		close(prompts)
		close(answers)
		close(controls)
		workers.Wait()
	}()

	failures := 0
	// The poll is sent on a context of its own, which is the one the drain can end. Everything the loop
	// decides about shutdown still reads the context it was handed, so a release asked for by a drain is
	// not mistaken for the process being told to stop.
	pollCtx, cancelPoll := context.WithCancel(ctx)
	defer cancelPoll()
	b.armPollCancel(cancelPoll)
	defer b.armPollCancel(nil)
	for {
		if b.isDraining() {
			return b.finishDrain(ctx)
		}
		updates, err := b.tg.GetUpdates(pollCtx, offset, 10, 30, nil)
		if err != nil {
			if ctx.Err() != nil {
				log.Printf("pibot: shutdown context cancelled, exiting poll loop")
				return nil
			}
			if pollCtx.Err() != nil && b.isDraining() {
				// The drain released this park on purpose. Nothing went wrong, no update was acknowledged,
				// and the window starts counting now rather than when the bound of a fetch runs out.
				log.Printf("pibot: a drain began while a poll was in flight; the poll is let go and the drain starts now")
				return b.finishDrain(ctx)
			}
			// One poll that did not work is one request that did not work. Telegram answers 409
			// when another consumer of the same bot token starts polling - which is exactly the
			// overlap between a process being replaced and the one replacing it - and three daemons
			// died with this on 2026-11-01 because this loop handed the error to main, which
			// panicked. The offset is left alone, so nothing already acknowledged is re-consumed.
			failures++
			wait := b.pollRetryWait(failures)
			log.Printf("pibot: poll failed: %s; retrying in %s (failure %d)", pollFailureReason(err), wait, failures)
			select {
			case <-ctx.Done():
				log.Printf("pibot: shutdown while waiting to poll again, exiting poll loop")
				return nil
			case <-time.After(wait):
			}
			continue
		}
		failures = 0
		if ctx.Err() != nil {
			log.Printf("pibot: shutdown context cancelled, skipping batch")
			return nil
		}
		switch b.dispatchBatch(ctx, pollCtx, updates, ledger, prompts, answers, controls, &offset) {
		case dispatchDrained:
			// A hand-off ended because a drain released it: the reader asked for his daemon back, and the
			// window starts here.
			return b.finishDrain(ctx)
		case dispatchStopped:
			// A shutdown ended it. Nothing was acknowledged for that update, and the loop has always ended
			// quietly on a stop signal.
			return nil
		}
	}
}

// updateQueueDepth is how many fetched updates the working side may have in front of it. Telegram delivers at
// most 100 updates in one poll, so a queue this wide is one generous batch: past it the reader waits, which is
// backpressure the journal names out loud rather than an unbounded pile this daemon cannot see.
const updateQueueDepth = 128

// queueRoomNoticeAfter is how long the reader waits in silence for room in the queue before it says in the
// journal that the working side is still busy. A reader who pressed a control deserves to find in the log why
// the answer took as long as it did.
const queueRoomNoticeAfter = 2 * time.Second

// enqueueQueuedUpdate hands one fetched update to the working side. It reports false when the wait ended
// before the update could be handed over, in which case that update was never acknowledged to Telegram and
// the next start reads it again - and it names which ending it was, because the two look the same from the
// channel and mean different things to the reader.
//
// shutdown is the process being told to stop. release is a drain ending the wait early, and it exists
// because a send on a channel is a park that no fetch context ends: the drain had said the loop stops
// fetching, and the loop was not fetching - it was handing an update to a side whose worker was standing
// inside the very run the drain was trying to stand behind. Measured on 2026-11-07, that stand-off cost
// 21 s before the drain's window had even begun (row 12.14).
func enqueueQueuedUpdate(shutdown, release context.Context, queue chan<- *telegram.TelegramUpdate, u *telegram.TelegramUpdate) bool {
	// letGo names the park that ended. The check is not paranoia: a stop signal cancels the shutdown
	// context and, with it, the poll context derived from it, so both are ready at once and the select is
	// free to pick either - while the sentence the reader reads must describe the thing he asked for.
	letGo := func() bool {
		if shutdown.Err() != nil {
			log.Printf("pibot: shutdown context cancelled, skipping batch")
			return false
		}
		log.Printf("pibot: a drain began while an update was waiting for room in the queue, update id=%d stays unread for the next start", u.UpdateID)
		return false
	}
	select {
	case queue <- u:
		return true
	case <-release.Done():
		return letGo()
	case <-time.After(queueRoomNoticeAfter):
		log.Printf("pibot: the side that works on updates is still busy, update id=%d is waiting for room in the queue", u.UpdateID)
		select {
		case queue <- u:
			return true
		case <-release.Done():
			return letGo()
		case <-shutdown.Done():
			log.Printf("pibot: shutdown while waiting for room in the update queue, update id=%d stays unread for the next start", u.UpdateID)
			return false
		}
	case <-shutdown.Done():
		log.Printf("pibot: shutdown context cancelled, skipping batch")
		return false
	}
}

// workQueuedUpdates is one working side: it takes the updates it was given in the order it was given them,
// hands each one to the handler chain, and reports finished work to the ledger, which moves the poll offset
// only along the prefix of finished ids. Within one side, two presses of the same chat are worked in arrival
// order no matter when each press was acknowledged.
//
// Run starts three of these over three queues - prompts, answers, controls (their meanings are in Run). One
// side is one goroutine, so the order inside it is the order it was handed; between sides there is no order,
// and that is on purpose: the reader's control overtakes his own text by design, since a control that ends a
// run, or asks what the run is doing, may not wait for it (the Master named this on 2026-11-06, after five
// presses for a stop had been worked behind the run they were naming - 4 min 18.7 s of it). What the split
// may not do is reorder two reader texts of one chat among themselves, and they cannot: they share one side.
func (b *Bot) workQueuedUpdates(ctx context.Context, updates <-chan *telegram.TelegramUpdate, ledger *pollLedger) {
	for u := range updates {
		if u == nil {
			continue
		}
		if ctx.Err() != nil {
			log.Printf("pibot: shutdown before update id=%d was worked out; its id was never written as the poll offset, so the next start reads it again", u.UpdateID)
			continue
		}
		b.handleUpdate(ctx, u)
		ledger.worked(u.UpdateID)
	}
}

// dispatchResult says what handing a batch to the working sides ended with, so the poll loop can tell a drain
// releasing the hand-off from a stop signal ending the process without reading what the queues are doing.
type dispatchResult int

const (
	dispatchDone dispatchResult = iota
	dispatchDrained
	dispatchStopped
)

// dispatchBatch hands one fetched batch to the working sides in the order Telegram sent it. It is every
// decision the poll loop makes about an update before it waits for a worker: answer a press the moment it is
// read, name the side the update belongs to (laneOf), hand it over, and only then let the offset pass it. The
// offset is taken by pointer and written after the hand-off, because an update this daemon did not hand over
// is an update the next start has to read again.
func (b *Bot) dispatchBatch(shutdown, release context.Context, updates []telegram.TelegramUpdate, ledger *pollLedger, prompts, answers, controls chan<- *telegram.TelegramUpdate, offset *int64) dispatchResult {
	for i := range updates {
		u := updates[i]
		if u.Callback != nil && strings.HasPrefix(u.Callback.Data, DialogCallbackPrefix) {
			b.acknowledgePress(shutdown, u.Callback)
		}
		queue := prompts
		switch b.laneOf(&u) {
		case laneAnswers:
			queue = answers
		case laneControls:
			queue = controls
		}
		ledger.fetched(u.UpdateID)
		if !enqueueQueuedUpdate(shutdown, release, queue, &u) {
			// A drain that released the park is the reader asking for his daemon back, and the window starts
			// now; a shutdown that ended it is the process being told to stop, and has always ended the loop
			// quietly. They are told apart by the context still alive: the release context is a child of the
			// shutdown one, so a stop signal ends both.
			if shutdown.Err() == nil && b.isDraining() {
				return dispatchDrained
			}
			return dispatchStopped
		}
		if u.UpdateID > 0 {
			*offset = u.UpdateID + 1
		}
	}
	return dispatchDone
}

// updateLane names which working side an update belongs to. The three of them are the three things an update
// can be to this daemon: something the chat asks the agent to work on, something the chat is answering, and
// something the chat tells the bridge to do about a run in flight.
type updateLane int

const (
	lanePrompts updateLane = iota
	laneAnswers
	laneControls
)

func (l updateLane) String() string {
	switch l {
	case laneAnswers:
		return "answers"
	case laneControls:
		return "controls"
	default:
		return "prompts"
	}
}

// bridgeCommands names every command the bridge answers out of the same switch a reader's text falls through
// to (HandleUpdate, and its default branch is what sends a message to the agent). The list is not decoration:
// a command named here is recognised in the poll loop and worked on the controls side, and a command missing
// here waits behind whatever the prompt side is standing in. What a reader installs in his own settings folder
// is deliberately absent - the bridge has no business deciding the lane of a command it has never heard of,
// and pi answers it on the run's side either way (reader-text-steers-the-run, D7). The list is held against
// the dispatcher's own switch by TestTheCommandsTheBridgeAnswersAreTheCommandsTheLanesKnowAbout.
var bridgeCommands = map[string]bool{
	rebootCommandName: true,
	"start":           true,
	"new":             true,
	"detach":          true,
	"stop":            true,
	"compact":         true,
	"thinking":        true,
	"name":            true,
	"dir":             true,
	"files":           true,
	"logs":            true,
}

// bridgeControlOf names the command the bridge answers itself that this update carries, or "" when it carries
// none. It reads the same two grammars the dispatcher reads - the leading word of a message, whether it arrived
// as a message or as an edit of one, and the action word of a nav:action: press - and it asks nothing else:
// the allowlist, the private-chat check and the rest of the gates stay in the handlers, because this chooses a
// working side, not an action.
//
// Presses keep the narrow rule they have always had: only the emergency buttons leave the prompt side, because
// a press that opens a menu or switches a screen is worth doing no sooner than a run is worth waiting for, and
// two presses of one screen are read best in the order they were pressed.
func bridgeControlOf(u *telegram.TelegramUpdate) string {
	if u == nil {
		return ""
	}
	if u.Callback != nil {
		return emergencyControlOf(u)
	}
	text := ""
	if u.Message != nil {
		text = u.Message.Text
	} else if u.EditedMessage != nil {
		text = u.EditedMessage.Text
	}
	if cmd, _ := parseCommand(text); bridgeCommands[cmd] {
		return cmd
	}
	return ""
}

// laneOf names the working side an update is handed to, and it names it before the update is handed to any of
// them - which is the whole point of asking here rather than inside HandleUpdate: a control that has to queue
// up behind the handler chain to be recognised is a control that waited behind the work it is naming.
func (b *Bot) laneOf(u *telegram.TelegramUpdate) updateLane {
	if u == nil {
		return lanePrompts
	}
	switch {
	case bridgeControlOf(u) != "":
		return laneControls
	case b.controlAnswerUpdate(u):
		return laneAnswers
	default:
		return lanePrompts
	}
}

// controlAnswerUpdate reports that an update carries something a chat is answering rather than something it is
// asking for: a press on a control this daemon put in front of it, or a message that is the answer to an open
// text question. Those go to the answers side, because a run that opened a question can only end once one of
// those answers is worked out, and an answer may not queue behind the very run it is waiting for. A press on
// another kind of control - one that switches project or rebuilds a screen - can do work as long as a run can,
// so it stays on the prompt side, where it cannot delay an answer. What the prompt side does not get to hold
// any more is the bridge's own command: those are named in bridgeCommands, recognised in laneOf, and worked on
// the controls side (row 4.1 of reader-text-steers-the-run).
func (b *Bot) controlAnswerUpdate(u *telegram.TelegramUpdate) bool {
	if u == nil {
		return false
	}
	if u.Callback != nil {
		return strings.HasPrefix(u.Callback.Data, DialogCallbackPrefix)
	}
	if u.Message != nil {
		return b.chatHasOpenTextQuestion(u.Message.Chat.ID)
	}
	if u.EditedMessage != nil {
		return b.chatHasOpenTextQuestion(u.EditedMessage.Chat.ID)
	}
	return false
}

// emergencyControls names the two requests that end a run in flight, spelled as each of them is spelled
// in both of the shapes it arrives in: the command a reader types (`/stop`, `/reboot`) and the
// `nav:action:` word of the button he taps. One set rather than two, because they are one control in two
// grammars — and a lane rule that has to be kept in step by hand between the two is a rule one of them
// silently falls out of.
var emergencyControls = map[string]bool{"stop": true, "reboot": true}

// controlLaneUpdate reports that an update may not wait behind a run: it is either the answer a run is
// standing on, or a command the bridge answers itself. Which of the two working sides it goes to is laneOf's
// answer; this predicate stays because emergency-stop-for-runs row 3 states its rule as "never handed to the
// side that waits for the run", and that change's test reads the rule the way it was written.
//
// The rule was learned twice. The first time is an answer that shares a worker with the run it waits for: a
// stand-off, and the journal of 2026-11-02 shows the reader breaking it by restarting the service. The second
// is the reader's own stop, one layer down: the prompt side of this daemon sits parked inside the send that
// waits for a run to answer - a prompt is answered when the run that took it ends - so a /stop handed to that
// side is a stop queued behind the very run it was typed to end. That is the shape the reader of 2026-11-06
// was in when he pressed for a stop five times and the run kept going for 4 min 18.7 s more (research.md of
// emergency-stop-for-runs, "The live wedge"). A control that ends a run is not allowed to wait for it.
func (b *Bot) controlLaneUpdate(u *telegram.TelegramUpdate) bool {
	return b.laneOf(u) != lanePrompts
}

// emergencyControlOf answers which emergency control an update carries, or "" when it carries none. It
// reads both grammars: the leading command of a message, and the action word of a `nav:action:` press.
//
// The reading happens here, before the handler chain, and it is deliberately coarse: the allowlist and
// the private-chat checks stay where every other update keeps them, in the handlers. This chooses a
// working side, not an action, and a control from a stranger costs nothing beyond an update that arrives
// on the fast side and is dropped there.
func emergencyControlOf(u *telegram.TelegramUpdate) string {
	if u == nil {
		return ""
	}
	switch {
	case u.Message != nil:
		if cmd, _ := parseCommand(u.Message.Text); emergencyControls[cmd] {
			return cmd
		}
	case u.EditedMessage != nil:
		if cmd, _ := parseCommand(u.EditedMessage.Text); emergencyControls[cmd] {
			return cmd
		}
	case u.Callback != nil:
		if data, ok := strings.CutPrefix(u.Callback.Data, "nav:action:"); ok {
			action, _ := splitCallbackData(data)
			if emergencyControls[action] {
				return action
			}
		}
	}
	return ""
}

// chatHasOpenTextQuestion asks the centre whether this chat has a text question open, which is what makes a
// plain message an answer rather than a new prompt (row 3.3). A harness that does not carry the dialog door
// simply means this daemon answers nothing, and that is reported as no open question rather than guessed.
func (b *Bot) chatHasOpenTextQuestion(chatID int64) bool {
	door := b.dialogs
	if door == nil {
		return false
	}
	return door.OpenQuestionCount(chatRef(chatID)) > 0
}

// acknowledgePress tells Telegram that a press on a control was seen, at the moment it was fetched. It says only
// that: no text, and no claim that the tap answered anything. It never stands in for the word the reader sees on
// the question message - the mark of an accepted answer, or the reason the tap answered nothing - which the
// working side writes afterwards. It is done on the reading side precisely so a press cannot be made to wait
// behind run work: the spinner on the reader own device ends when the press is seen, not when the work in front
// of it ends.
func (b *Bot) acknowledgePress(ctx context.Context, cb *telegram.TelegramCallbackQuery) {
	if cb == nil || cb.ID == "" {
		return
	}
	if err := b.tg.AnswerCallbackQuery(ctx, cb.ID); err != nil {
		log.Printf("pibot: could not acknowledge the press on control id=%q: %v", cb.ID, err)
	}
}

// pollRetryCeiling is the longest the poll loop waits before polling again. A bridge that cannot
// reach Telegram polls slowly rather than hammering the API, and a long outage is bounded by
// Telegram's own rule that queued updates are kept for 24 hours at most.
const pollRetryCeiling = 15 * time.Second

// pollRetryWait is how long the poll loop waits after a failed poll: the base delay doubled per
// consecutive failure up to the ceiling. Tests lower the base so a retry is visible at once.
func (b *Bot) pollRetryWait(failure int) time.Duration {
	base := b.pollRetryDelay
	if base <= 0 {
		base = time.Second
	}
	wait := base
	for i := 1; i < failure && wait < pollRetryCeiling; i++ {
		wait *= 2
	}
	if wait > pollRetryCeiling {
		wait = pollRetryCeiling
	}
	return wait
}

// pollFailureReason says what a failed poll means in terms whoever reads the journal can act on.
// Telegram's 409 is not a network fault: something else consumes this bot's updates, and the two
// 409 descriptions ask for different things - stop the other poller, or delete the webhook holding
// the updates. Any other failure keeps its own detail.
func pollFailureReason(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	if strings.Contains(msg, "error_code=409") || strings.Contains(msg, "Conflict:") {
		if strings.Contains(msg, "webhook") {
			return "Telegram refused the poll because a webhook holds this bot's updates (409); delete the webhook before polling"
		}
		return "Telegram refused the poll because another consumer polls this bot (409); check whether a second pibot is running by hand and stop it, otherwise this is the overlap between the process being replaced and the one replacing it"
	}
	return msg
}

// pollOffsetFile returns the path to the poll offset state file.
func (b *Bot) pollOffsetFile() string {
	dir := filepath.Dir(b.cfg.StateFile)
	return filepath.Join(dir, "pibot-poll.json")
}

// loadPollOffset reads the last processed Telegram update id from the state
// file so the bot can resume polling after a restart.
// loadPollOffset reads the last processed Telegram update id from the state file so the
// bot can resume polling after a restart. The file and its shape belong to the transport;
// see PollOffsetStore.
func (b *Bot) loadPollOffset() int64 {
	return telegram.NewPollOffsetStore(b.pollOffsetFile()).Load()
}

// savePollOffset persists the last processed Telegram update id so the bot
// can resume polling from the correct point after a restart.
// savePollOffset persists the last processed Telegram update id so the bot can resume
// polling from the correct point after a restart. The write itself lives in the transport.
func (b *Bot) savePollOffset(offset int64) {
	telegram.NewPollOffsetStore(b.pollOffsetFile()).Save(offset)
}

// ledgerDraftRef names the draft this chat's run streamed into as the delivery the
// ledger records. The bridge holds the draft id, which is Telegram's identity for the
// draft it made; naming it in the ledger's own vocabulary is the centre's rule, so this
// layer hands the id over and asks the record what a draft is called there.
func (b *Bot) ledgerDraftRef(chatID int64) contract.DeliveryRef {
	b.draftMu.Lock()
	defer b.draftMu.Unlock()
	if d := b.drafts[chatID]; d != nil {
		return manager.DraftDelivery(d.DraftID)
	}
	return ""
}

// questionMemory is the half of the dialog door this bridge uses for a question its previous process
// left unanswered: it tells the centre which of this bridge's messages a question's controls rode on, and
// it asks the centre for the question this chat still has open. It is named here rather than as a member
// of pi.DialogDoor because re-asking is not an act of answering: a bridge that is not given this door
// leaves the older question exactly where it is, and the daemon says so in its own log instead of asking
// twice.
type questionMemory interface {
	MarkQuestionShown(chatID int64, token string, onMessage string)
	TakeQuestionForReask(chatID int64) (manager.ReaskedDialog, bool)
}

// reaskOpenQuestion puts the question a previous run left unanswered back in front of the reader, at the
// start of this chat's next run (row 4.4 of stale-question-controls-and-late-callback-answers). Three
// facts are held here: the question is asked again with the same words and the same options in the same
// order, on the handle the centre issued for it, so a tap still standing on the older message resolves
// it; the older message loses its controls at this moment, because nothing is waiting behind them any
// more; and a re-ask this bridge could not deliver is named in the journal rather than left silent.
//
// The centre hands each open question once, so a chat holding one stale question is asked it one more
// time and not once per message it left behind.
func (b *Bot) reaskOpenQuestion(ctx context.Context, chatID int64) {
	door := b.dialogs
	if door == nil {
		return
	}
	one, ok := door.TakeQuestionForReask(chatRef(chatID))
	if !ok {
		return
	}
	if one.OnMessage != "" {
		id, err := strconv.ParseInt(one.OnMessage, 10, 64)
		if err != nil || id == 0 {
			log.Printf("pibot: the re-ask for chat=%d names %q as the message its controls rode on, which this bridge cannot edit", chatID, one.OnMessage)
		} else {
			text := one.Prompt
			if reason := Sentence(QuestionClosed); reason != "" {
				text += "\n\n" + reason
			}
			if err := b.tg.EditMessageTextWithMarkup(ctx, chatID, id, text, "", ClearInlineKeyboard()); err != nil {
				log.Printf("pibot: the controls of the re-asked question in chat=%d could not be taken off message %d: %v", chatID, id, err)
			}
		}
	}
	log.Printf("pibot: chat=%d is asked its unanswered question again (token=%q): %q", chatID, one.Token, one.Prompt)
	b.renderQuestion(ctx, chatID, one.Token, one.Prompt, one.Options, one.Recommended)
}

// SendMarkup sends a plain MarkdownV2 message with an inline keyboard reply
// markup, silently: a menu the Master opened with his own tap must not ping him.
// Long text is chunked and every chunk carries the keyboard.
func (b *Bot) SendMarkup(ctx context.Context, chatID int64, text string, replyMarkup map[string]any) error {
	tgText := ToTelegram(text)
	chunks := Chunk(tgText, telegram.MessageTextMaxLen)
	for _, c := range chunks {
		logDelivery(chatID, "sendMessage", false, plainContentRecord(c))
		if _, err := b.tg.SendMessageWithMarkup(ctx, chatID, c, "MarkdownV2", true, replyMarkup); err != nil {
			return err
		}
	}
	return nil
}

// startMenuText is the pure half of the start screen's text: the project the chat is bound to,
// named by its short name beside the full path, or the fact that the chat is bound to no project.
// The command help list that stood here until 2026-12-09 left the screen at the reader's word
// (the-start-menu-points-at-the-project-and-hides-management): the commands stand in Telegram's own
// command menu, which the bridge sets with their descriptions.
func startMenuText(project string) string {
	if project == "" {
		return "Project: none"
	}
	return "Project: " + ProjectName(project) + " (" + project + ")"
}

// StartScreenRows returns the rows for the Telegram start screen menu.
func (b *Bot) StartScreenRows(chatID int64) []Row {
	dir := b.CurrentProject(chatID)
	if dir == "" {
		dir = b.cfg.WorkingDir
	}
	rows := []Row{
		Row{Button{Text: Sentence(MenuNewSession), CallbackData: NewActionCallback(b.dirKeys().KeyFor(dir)), StylePrimary: true}},
		Row{Button{Text: Sentence(MenuProjects), CallbackData: ProjectsListCallback(), StylePrimary: true}},
		Row{Button{Text: Sentence(MenuSettings), CallbackData: ForwardCallback(ScreenDetail, ""), StylePrimary: true}},
		// The management control stands where the Last working session button and the two emergency
		// controls stood until 2026-12-09: the reader hid the emergency controls in a management
		// submenu and took the last-session button off the screen (the-start-menu-points-at-the-
		// project-and-hides-management). One control per row, the column the reader chose.
		Row{Button{Text: Sentence(MenuManagement), CallbackData: ForwardCallback(ScreenManagement, ""), StylePrimary: true}},
	}
	return rows
}

// StartScreenKeyboard builds the start-screen inline keyboard for the given chat.
func (b *Bot) StartScreenKeyboard(chatID int64) map[string]any {
	rows := b.StartScreenRows(chatID)
	return b.keyboard(rows)
}

// SendProjectList sends the inline keyboard directory browser for the given root.
// Projects are listed one per row (a vertical column); each registers itself as
// the current project on selection.
func (b *Bot) SendProjectList(ctx context.Context, chatID int64, root string, page int, cb *telegram.TelegramCallbackQuery) error {
	// Row 1.1 of the-new-project-directory-selection-starts-at-working-dir: the root new projects are browsed
	// from is the working directory the bridge works in - the reader's word of 2026-12-10: «the directory choice of
	// a new project must start from the pibot's working directory». The retired project-root setting stands in
	// the resolution nowhere.
	if root == "" {
		root = b.cfg.WorkingDir
	}
	// The merged working set is the source of truth: project directories that
	// have a pi session, plus any project registered through the overlay. It is read
	// through the declared project port (row 3.4), not through the fat reader.
	dirs := b.mergedProjectDirs(ctx)
	// An empty list is still this screen: the words change and the rows are the two controls the screen
	// always carries. It used to answer a second message beside the screen it then sent as well, which put
	// the same screen in the chat twice.
	text := selectProjectText
	if len(dirs) == 0 {
		text = "No projects yet. Add one!"
	}
	// The projects screen browses a directory too, and its add-project control acts on that root: the root it
	// browses from is named on the screen (row 1.3 of
	// the-directory-picker-walks-deeper-and-names-where-it-is).
	text = text + "\n" + directoryHereLine(root)
	return b.drawMenuScreen(ctx, cb, chatID, text, b.projectListRows(root, dirs, page), DirectoryMaxRows)
}

// dirBrowserOwnRows counts the rows the project-choice browser spends on controls of its own: make a project of
// this directory, make a new directory, go up to the parent, back to the projects. It is stated so the page size
// comes from the same arithmetic the file listing uses, and the browser stops putting a directory's whole tail on
// one keyboard (row 1.2 of one-directory-screen-for-files-and-projects).
const dirBrowserOwnRows = 4

// directoryHereLine names, on the screen itself, the directory a directory screen lists: the folder mark its
// buttons already carry, and the full path. Row 1.3 of
// the-directory-picker-walks-deeper-and-names-where-it-is, on the reader's word of 2026-11-20 «the current directory is nowhere
// visible»: a page range like "1-24 of 40" counts entries of a directory the body never named, and a
// walk that shows no position is a walk the reader cannot place. The path needs no wording of its own - it reads
// the same in any chat language.
func directoryHereLine(dir string) string {
	return Folder(dir)
}

// SendDirBrowser sends the directory browser for the given root, listing
// subdirectories so the user can select an existing project directory, choose
// the current directory as project root, create a new directory, or go up the
// directory tree. The browser uses unified nav callbacks: dir:<abs> to select,
// choose:<root> to set current dir as project root, create-newdir:<parent> to
// ask for a new dir name, up:<parent> to browse the parent directory, and back
// to the projects browser.
func (b *Bot) SendDirBrowser(ctx context.Context, chatID int64, root string, cb *telegram.TelegramCallbackQuery) error {
	return b.SendDirBrowserPage(ctx, chatID, root, 1, cb)
}

// SendDirBrowserPage answers the same browser at a chosen page. The walk it draws with is the one the file listing
// walks (directoryEntries in file_listing.go): the same directories, the same order, the same keys, and the page
// cut by the same screen rule - the browser's own rows counted in, which is why a browser over a wide directory
// now pages instead of putting sixteen controls on a keyboard that carries ten.
func (b *Bot) SendDirBrowserPage(ctx context.Context, chatID int64, root string, page int, cb *telegram.TelegramCallbackQuery) error {
	// Row 1.1 of the-new-project-directory-selection-starts-at-working-dir: the picker stands over the working
	// directory the bridge works in when no root is named - the reader's word of 2026-12-10: «we bind it to
	// workingDir». The retired project-root setting stands in the resolution nowhere.
	if root == "" {
		root = b.cfg.WorkingDir
	}
	entries, err := directoryEntries(root)
	if err != nil {
		logDelivery(chatID, "sendMessage", false, plainContentRecord(Failure(FailedReadDirectory, err.Error())))
		if _, err := b.tg.SendMessage(ctx, chatID, Failure(FailedReadDirectory, err.Error()), "", true, 0); err != nil {
			return err
		}
		return nil
	}
	// The browser answers the directories of the one walk (row 1.1 of
	// the-directory-screens-sort-alphabetically-and-follow-symlinks): the same alphabetical order the file
	// listing uses, with the files left out of its answer - the reader's own description of the merge (his word of
	// 2026-11-19). A link to a directory is a directory of this walk, because the walk classifies by where the
	// entry resolves, so the browser offers it and its press walks into where the link leads.
	dirs := []directoryEntry{}
	for _, e := range entries {
		if e.isDir {
			dirs = append(dirs, e)
		}
	}
	// Every directory this browser offers is named by a key first (row 12.5): the button carries the key,
	// and the press resolves back through the same mapping to the directory the menu was rendered from.
	keys := b.dirKeys()
	// The way up is offered only where a parent directory exists, and the page is cut with the rows the screen
	// really spends: at the filesystem root there is no parent, so no row is spent on one (row 1.4 of
	// the-directory-picker-walks-deeper-and-names-where-it-is).
	parent := filepath.Dir(root)
	ownRows := dirBrowserOwnRows
	if parent == root {
		ownRows = dirBrowserOwnRows - 1
	}
	p, perPage := DirectoryPagination(len(dirs), page, ownRows)
	start := min((p.Page-1)*perPage, len(dirs))
	end := min(start+perPage, len(dirs))
	rows := []Row{}
	for _, e := range dirs[start:end] {
		rows = append(rows, Row{Button{Text: Folder(filepath.Base(e.path)), CallbackData: DirActionCallback(keys.KeyFor(e.path)), StylePrimary: false}})
	}
	rows = append(rows, Row{Button{Text: Sentence(DirChoose), CallbackData: ChooseDirActionCallback(keys.KeyFor(root)), StylePrimary: true}})
	rows = append(rows, Row{Button{Text: Sentence(DirCreate), CallbackData: CreateNewDirActionCallback(keys.KeyFor(root)), StylePrimary: true}})
	if parent != root {
		// Row 1.4 of the-directory-picker-walks-deeper-and-names-where-it-is: the way up is offered where a parent
		// directory exists, and nowhere else. At the filesystem root filepath.Dir("/") is "/", so the control the
		// picker carried there answered the directory the reader was already on - a dead button wearing the label of
		// a way out.
		rows = append(rows, Row{Button{Text: Sentence(DirUp), CallbackData: UpDirActionCallback(keys.KeyFor(parent)), StylePrimary: true}})
	}
	rows = append(rows, Row{Button{Text: Sentence(BackShort), CallbackData: BackCallback(ScreenProjects), StylePrimary: true}})
	text := selectDirText
	if p.HasPagination() {
		// The heading names which entries of the directory this browser shows and how many it holds in all, the
		// way a file listing names them: a browser that names no total cannot be told apart from one that lost a
		// tail. The page control names its directory by the key this bridge issued for it, as a directory control
		// does, so a press lands on the directory the reader is walking.
		text = fmt.Sprintf("%s %d-%d of %d", text, start+1, end, len(dirs))
		rows = append(rows, PaginationRows(p, func(pg int) string {
			return PageCallback(ScreenDirBrowser, keys.KeyFor(root), pg)
		}, nil)...)
	}
	// Row 1.3 of the-directory-picker-walks-deeper-and-names-where-it-is: the screen says which directory it
	// lists, beside the range it names when it paginates.
	text = text + "\n" + directoryHereLine(root)
	// The picker is drawn against the directory budget (layout.go), the same column a file listing is drawn on.
	return b.drawMenuScreen(ctx, cb, chatID, text, rows, DirectoryMaxRows)
}

// projectListRows builds the project selector menu rows: one project per
// row, an "Add project" row and a "back" row that returns to the start menu.
func (b *Bot) projectListRows(root string, dirs []string, page int) []Row {
	// The page size comes from the rows this screen's own controls leave it (pagination.go), not from a number
	// written into the pagination code. Row 1.2 of the-directory-picker-walks-deeper-and-names-where-it-is: the
	// reader's page was too small. Row 1.4 of the same change adds the way up to this screen, and the count moves
	// with it: at the filesystem root there is no parent, so no row is spent on one.
	parent := filepath.Dir(root)
	ownRows := projectListOwnRows
	if parent == root {
		ownRows = projectListOwnRows - 1
	}
	p, perPage := ProjectListPagination(len(dirs), page, ownRows)
	start := 0
	end := len(dirs)
	if p.TotalPages > 1 {
		start = min((p.Page-1)*perPage, len(dirs))
		end = min(start+perPage, len(dirs))
	}
	rows := []Row{}
	for i, d := range dirs[start:end] {
		name := filepath.Base(d)
		rows = append(rows, Row{Button{Text: Folder(name), CallbackData: ProjectSessionsCallback(start + i), StylePrimary: false}})
	}
	rows = append(rows, Row{Button{Text: Sentence(ProjectAdd), CallbackData: AddActionCallback(b.dirKeys().KeyFor(root)), StylePrimary: true}})
	if parent != root {
		// Row 1.4 of the-directory-picker-walks-deeper-and-names-where-it-is, the reader's «the way-up button is not
		// present everywhere»: the projects screen browses a directory and carried no way out of it. Its
		// way up draws the picker over the parent of the root it browses from, which is the screen that can keep
		// walking.
		rows = append(rows, Row{Button{Text: Sentence(DirUp), CallbackData: UpDirActionCallback(b.dirKeys().KeyFor(parent)), StylePrimary: true}})
	}
	if p.HasPagination() {
		pageCb := func(pg int) string { return PageCallback(ScreenProjects, "", pg) }
		rows = append(rows, PaginationRows(p, pageCb, nil)...)
	}
	rows = append(rows, Row{Button{Text: Sentence(BackShort), CallbackData: BackCallback(ScreenStart), StylePrimary: true}})
	return rows
}

// HandleNewFolderCallback creates a new project folder under the given parent
// directory and registers it for the chat.
func (b *Bot) HandleNewFolderCallback(ctx context.Context, cb *telegram.TelegramCallbackQuery, parent string) error {
	// Row 1.2 of the-new-project-directory-selection-starts-at-working-dir: a folder made with no parent named
	// is made under the working directory the bridge works in - the reader's word of 2026-12-10: «we bind it to
	// workingDir».
	if parent == "" {
		parent = b.cfg.WorkingDir
	}
	if parent == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Sentence(FailedParentDirectoryNoReason), "", nil)
		}
		parent = home
	}
	name := "project-" + fmt.Sprintf("%d", time.Now().UnixNano())
	newDir := filepath.Join(parent, name)
	if err := os.Mkdir(newDir, 0o755); err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Failure(FailedCreateProjectFolder, err.Error()), "", nil)
	}
	if err := b.RegisterProject(ctx, cb.Message.Chat.ID, newDir); err != nil {
		return err
	}
	if err := b.sessions.ReattachChatSession(ctx, chatRef(cb.Message.Chat.ID), newDir); err != nil {
		return err
	}
	if err := b.applyMenuCommands(ctx, cb.Message.Chat.ID); err != nil {
		return err
	}
	return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Project registered: "+newDir, "", nil)
}

// HandleCreateNewDirCallback asks the user for a directory name and creates a
// new directory under the given parent once they reply.
func (b *Bot) HandleCreateNewDirCallback(ctx context.Context, cb *telegram.TelegramCallbackQuery, parent string) error {
	// Row 1.2 of the-new-project-directory-selection-starts-at-working-dir: a directory asked for with no parent
	// named waits for its name under the working directory - the reader's word of 2026-12-10: «we bind it to
	// workingDir».
	if parent == "" {
		parent = b.cfg.WorkingDir
	}
	if parent == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Sentence(FailedParentDirectoryNoReason), "", nil)
		}
		parent = home
	}
	b.pendingDirMu.Lock()
	b.pendingDirName[cb.Message.Chat.ID] = parent
	b.pendingDirMu.Unlock()
	return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Enter the directory name to create:", "", nil)
}

// HandleCallbackQuery handles inline keyboard callbacks.
func (b *Bot) HandleCallbackQuery(ctx context.Context, cb *telegram.TelegramCallbackQuery) error {
	if cb == nil {
		return nil
	}
	chatID := int64(0)
	if cb.Message != nil {
		chatID = cb.Message.Chat.ID
	}
	log.Printf("pibot: callback received id=%q data=%q chatID=%d", cb.ID, cb.Data, chatID)
	if b.cfg.TelegramAllowedUserID > 0 && (cb.From == nil || cb.From.ID != b.cfg.TelegramAllowedUserID) {
		return nil
	}
	if cb.Message == nil || cb.Message.Chat.Type != "private" {
		return nil
	}
	if b.cfg.TelegramAllowedUserID <= 0 && cb.From != nil {
		if err := b.registerAllowedUserFrom(cb.From.ID); err != nil {
			return err
		}
	}
	action, arg := splitCallbackData(cb.Data)
	log.Printf("pibot: callback action=%q arg=%q data=%q", action, arg, cb.Data)
	if strings.HasPrefix(cb.Data, DialogCallbackPrefix) {
		return b.HandleDialogCallback(ctx, cb)
	}
	if strings.HasPrefix(cb.Data, "nav:") {
		log.Printf("pibot: routing nav callback to HandleNavCallback data=%q", cb.Data)
		return b.HandleNavCallback(ctx, cb)
	}
	userID := int64(0)
	if cb.From != nil {
		userID = cb.From.ID
	}
	log.Printf("pibot: callback action=%q arg=%q chatID=%d userID=%d", action, arg, cb.Message.Chat.ID, userID)
	if err := b.tg.AnswerCallbackQuery(ctx, cb.ID); err != nil {
		log.Printf("pibot: failed to answer callback action=%q arg=%q id=%q: %v", action, arg, cb.ID, err)
	}
	switch action {
	case "dir":
		if err := b.sessions.RememberChatSession(chatRef(cb.Message.Chat.ID), arg); err != nil {
			return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Failure(FailedRegisterProject, err.Error()), "", nil)
		}
		return b.SendSessionList(ctx, cb.Message.Chat.ID, arg, 1, cb)
	case "back":
		if arg == "menu" {
			return b.editToStartMenu(ctx, cb)
		}
		return b.editToProjectList(ctx, cb, b.projectRoot())
	case "new":
		if err := b.sessions.NewChatSession(ctx, chatRef(cb.Message.Chat.ID), arg); err != nil {
			return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Failure(FailedCreateSession, err.Error()), "", nil)
		}
		if err := b.applyMenuCommands(ctx, cb.Message.Chat.ID); err != nil {
			return err
		}
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "New session created.", "", nil)
	case "projects":
		return b.SendProjectList(ctx, cb.Message.Chat.ID, arg, 1, cb)
	case "last":
		dir := b.sessions.ChatWorkingDir(chatRef(cb.Message.Chat.ID))
		if dir == "" {
			dir = b.cfg.WorkingDir
		}
		if err := b.sessions.StartChatSession(ctx, chatRef(cb.Message.Chat.ID), dir); err != nil {
			return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Failure(FailedStartSession, err.Error()), "", nil)
		}
		if err := b.applyMenuCommands(ctx, cb.Message.Chat.ID); err != nil {
			return err
		}
		if label := b.sessionLabelForPath(b.catalog.ChatSessionPath(chatRef(cb.Message.Chat.ID))); label != "" {
			if sendErr := b.Send(ctx, cb.Message.Chat.ID, label); sendErr != nil {
				return sendErr
			}
		}
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Last working session started.", "", nil)
	case "add":
		return b.SendProjectList(ctx, cb.Message.Chat.ID, arg, 1, cb)
	case "session":
		return b.startSession(ctx, cb, arg)
	case "page":
		dir, pgArg := splitTrailing(arg)
		page, err := strconv.Atoi(pgArg)
		if err != nil {
			return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Invalid page.", "", nil)
		}
		return b.SendSessionList(ctx, cb.Message.Chat.ID, dir, page, cb)
	case "manage":
		return b.SendManageMenu(ctx, cb.Message.Chat.ID, arg, cb)
	case "delete-all":
		return b.confirmDelete(ctx, cb, arg)
	case "confirm-delete":
		return b.doDelete(ctx, cb, arg)
	case "confirm-delete-project":
		return b.doDeleteProject(ctx, cb, arg)
	case "newfolder":
		return b.HandleNewFolderCallback(ctx, cb, arg)
	case "detail":
		return b.handleDetailCallback(ctx, cb, arg)
	case "thinking":
		return b.handleThinkingCallback(ctx, cb, arg)
	case "stop":
		return b.stopRun(ctx, cb.Message.Chat.ID)
	case "agentcmd":
		return b.runAgentCommand(ctx, cb, arg)
	default:
		return nil
	}
}

// HandleNavCallback routes a unified navigation callback (nav:back, nav:forward, nav:page).
func (b *Bot) HandleNavCallback(ctx context.Context, cb *telegram.TelegramCallbackQuery) error {
	log.Printf("pibot: HandleNavCallback data=%q chat=%d msgID=%d", cb.Data, cb.Message.Chat.ID, cb.Message.ID)
	if err := b.tg.AnswerCallbackQuery(ctx, cb.ID); err != nil {
		log.Printf("pibot: failed to answer nav callback id=%q: %v", cb.ID, err)
	}
	n := ParseNavCallback(cb.Data)
	log.Printf("pibot: parsed nav action=%q screen=%q id=%q page=%d", n.Action, n.Screen, n.ID, n.Page)
	switch n.Action {
	case NavBack:
		if n.Screen == ScreenProjects {
			return b.editToProjectList(ctx, cb, b.projectRoot())
		}
		if n.Screen == ScreenDetail {
			// A submenu's back row names the screen the control sits in; a press that answered with a
			// different screen would take the reader somewhere he did not ask to go.
			return b.editToDetailMenu(ctx, cb)
		}
		return b.editToStartMenu(ctx, cb)
	case NavForward:
		switch n.Screen {
		case ScreenProjects:
			return b.SendProjectList(ctx, cb.Message.Chat.ID, n.ID, 1, cb)
		case ScreenSessions:
			return b.SendSessionList(ctx, cb.Message.Chat.ID, n.ID, 1, cb)
		case ScreenManage:
			return b.SendManageMenu(ctx, cb.Message.Chat.ID, n.ID, cb)
		case ScreenManagement:
			return b.SendManagementMenu(ctx, cb.Message.Chat.ID, cb)
		case ScreenDetail:
			return b.SendDetailMenu(ctx, cb.Message.Chat.ID, cb)
		}
	case NavPage:
		if n.Screen == ScreenFileListing {
			// The page control of a file listing names its directory by the key this bridge issued for it, the same
			// mapping a directory control of that listing carries: a page of a directory no listing ever showed is
			// refused, not read.
			dir, ok := b.dirKeys().Resolve(n.ID)
			if !ok {
				return b.refuseUnofferedDirKey(ctx, cb, n.ID)
			}
			return b.SendFileListingPage(ctx, cb.Message.Chat.ID, dir, n.Page, cb)
		}
		if n.Screen == ScreenDirBrowser {
			// The page control of the project browser names its directory by the key this bridge issued for it, the
			// same mapping its directory controls carry: a page of a directory no browser ever showed is refused,
			// not read (row 1.2 of one-directory-screen-for-files-and-projects).
			dir, ok := b.dirKeys().Resolve(n.ID)
			if !ok {
				return b.refuseUnofferedDirKey(ctx, cb, n.ID)
			}
			return b.SendDirBrowserPage(ctx, cb.Message.Chat.ID, dir, n.Page, cb)
		}
		if n.Screen == ScreenProjects {
			return b.SendProjectList(ctx, cb.Message.Chat.ID, n.ID, n.Page, cb)
		}
		return b.SendSessionList(ctx, cb.Message.Chat.ID, n.ID, n.Page, cb)
	case NavActionC:
		return b.HandleNavAction(ctx, cb, n)
	}
	return nil
}

// HandleNavAction routes a unified nav:action callback (new, last, add, delete-all, detail).
func (b *Bot) HandleNavAction(ctx context.Context, cb *telegram.TelegramCallbackQuery, n NavCallback) error {
	switch n.Screen {
	case "new":
		// Row 12.5: the key a directory control carries is resolved back here, through the same mapping
		// that handed the menu its keys. A key this bridge never handed out is a press to refuse.
		dir, ok := b.dirKeys().Resolve(n.ID)
		if !ok {
			return b.refuseUnofferedDirKey(ctx, cb, n.ID)
		}
		if err := b.sessions.NewChatSession(ctx, chatRef(cb.Message.Chat.ID), dir); err != nil {
			return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Failure(FailedCreateSession, err.Error()), "", nil)
		}
		if err := b.applyMenuCommands(ctx, cb.Message.Chat.ID); err != nil {
			return err
		}
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "New session created.", "", nil)
	case "last":
		dir := b.sessions.ChatWorkingDir(chatRef(cb.Message.Chat.ID))
		if dir == "" {
			dir = b.cfg.WorkingDir
		}
		if err := b.sessions.StartChatSession(ctx, chatRef(cb.Message.Chat.ID), dir); err != nil {
			return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Failure(FailedStartSession, err.Error()), "", nil)
		}
		if err := b.applyMenuCommands(ctx, cb.Message.Chat.ID); err != nil {
			return err
		}
		if label := b.sessionLabelForPath(b.catalog.ChatSessionPath(chatRef(cb.Message.Chat.ID))); label != "" {
			if sendErr := b.Send(ctx, cb.Message.Chat.ID, label); sendErr != nil {
				return sendErr
			}
		}
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Last working session started.", "", nil)
	case "add":
		root, ok := b.dirKeys().Resolve(n.ID)
		if !ok {
			return b.refuseUnofferedDirKey(ctx, cb, n.ID)
		}
		return b.SendDirBrowser(ctx, cb.Message.Chat.ID, root, cb)
	case "dir":
		// Row 1.1 of the-directory-picker-walks-deeper-and-names-where-it-is: a directory control continues the
		// walk. The reader's word of 2026-11-20 is that the picker stopped one level deep and offered only a new
		// session, because this press registered the directory and drew its session list. Making a project of a
		// directory is the choose control below, which names the directory the screen stands in; a control that
		// names a directory to look at is not a control that registers it.
		dir, ok := b.dirKeys().Resolve(n.ID)
		if !ok {
			return b.refuseUnofferedDirKey(ctx, cb, n.ID)
		}
		return b.SendDirBrowser(ctx, cb.Message.Chat.ID, dir, cb)
	case "newfolder":
		parent, ok := b.dirKeys().Resolve(n.ID)
		if !ok {
			return b.refuseUnofferedDirKey(ctx, cb, n.ID)
		}
		return b.HandleNewFolderCallback(ctx, cb, parent)
	case "choose":
		root, ok := b.dirKeys().Resolve(n.ID)
		if !ok {
			return b.refuseUnofferedDirKey(ctx, cb, n.ID)
		}
		if err := b.sessions.RememberChatSession(chatRef(cb.Message.Chat.ID), root); err != nil {
			return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Failure(FailedRegisterProject, err.Error()), "", nil)
		}
		return b.SendSessionList(ctx, cb.Message.Chat.ID, root, 1, cb)
	case "create-newdir":
		parent, ok := b.dirKeys().Resolve(n.ID)
		if !ok {
			return b.refuseUnofferedDirKey(ctx, cb, n.ID)
		}
		return b.HandleCreateNewDirCallback(ctx, cb, parent)
	case "up":
		parent, ok := b.dirKeys().Resolve(n.ID)
		if !ok {
			return b.refuseUnofferedDirKey(ctx, cb, n.ID)
		}
		return b.SendDirBrowser(ctx, cb.Message.Chat.ID, parent, cb)
	case "files":
		// A press on a directory control of a file listing opens that directory (row 2.1). The key is resolved
		// through the same mapping that handed the listing its keys, so a directory no listing ever showed is
		// refused here rather than opened.
		dir, ok := b.dirKeys().Resolve(n.ID)
		if !ok {
			return b.refuseUnofferedDirKey(ctx, cb, n.ID)
		}
		// The reader's tap «through any links» of 2026-12-09 lets a press walk a link that leads outside the project;
		// the one directory boundary that stays is the project's own above: a key another screen issued for a
		// directory above this chat's project is refused here, so a listing never reaches above a directory the chat
		// never chose. The file screen offers no control for a directory above the project (offeredEntry), so this
		// refusal answers a key the listing never handed out (row 1.1 of
		// the-directory-screens-sort-alphabetically-and-follow-symlinks).
		if root := b.CurrentProject(cb.Message.Chat.ID); root != "" {
			resolvedRoot := resolvedOf(root)
			resolvedDir := resolvedOf(dir)
			if liesAbove(resolvedRoot, resolvedDir) {
				log.Printf("pibot: file listing press for %q refused: it lies above the project %q that chat %d works in (key %q)", resolvedDir, resolvedRoot, cb.Message.Chat.ID, n.ID)
				return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Sentence(FileListingOutsideProject), "", nil)
			}
		}
		return b.SendFileListing(ctx, cb.Message.Chat.ID, dir, cb)
	case "file":
		// A press on a file control of a file listing brings that file (row 3.1). The key resolves through the
		// mapping that issued it, so a key this bridge never handed out is refused before any file is read.
		return b.sendFileFromKey(ctx, cb, n.ID)
	case "fileput":
		// A press on the control under a document the chat sent writes that document into the project directory
		// the chat works in (row 4.2). The key resolves through the memory that offered the control, so a key never
		// handed out - or handed out to another chat - is refused before any byte is downloaded or written.
		return b.landDocumentFromKey(ctx, cb, n.ID)
	case "sessions":
		return b.startSession(ctx, cb, n.ID)
	case "delete-all":
		return b.confirmDelete(ctx, cb, n.ID)
	case "delete-project":
		return b.confirmDeleteProject(ctx, cb, n.ID)
	case "detail":
		return b.handleDetailCallback(ctx, cb, n.ID)
	case "statusline-menu":
		return b.SendStatuslineMenu(ctx, cb.Message.Chat.ID, cb)
	case "cadence-menu":
		return b.SendCadenceMenu(ctx, cb.Message.Chat.ID, cb)
	case "cadence-set":
		return b.handleCadenceSet(ctx, cb, n.ID)
	case "harness-menu":
		return b.SendHarnessMenu(ctx, cb.Message.Chat.ID, cb)
	case "harness-set":
		return b.handleHarnessSet(ctx, cb, n.ID)
	// The switch control of the statusline submenu: the state it names is the state it does not currently hold,
	// so the mark on it and the value it stores agree.
	case "statusline-toggle":
		chatID := cb.Message.Chat.ID
		settings, _ := b.statusSettings(ctx, chatID)
		next := !settings.Enabled
		if err := b.statusline.SetStatusEnabled(ctx, chatRef(chatID), next); err != nil {
			return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Failure(FailedStatuslineOption, err.Error()), "", nil)
		}
		return b.SendStatuslineMenu(ctx, chatID, cb)
	case "statusline-option":
		return b.handleStatuslineOption(ctx, cb, n.ID)
	case "statusline-submenu":
		return b.SendStatuslineElementMenu(ctx, cb.Message.Chat.ID, n.ID, cb)
	case "statusline-position":
		return b.handleStatuslinePosition(ctx, cb, n.Element, n.Value)
	case "statusline-visibility":
		return b.handleStatuslineVisibility(ctx, cb, n.Element, n.Value)
	// The two emergency controls of the start screen (emergency-stop-for-runs row 8). They are handled
	// here because a start-screen button is a `nav:action:` press, and each tap twin has to reach the same
	// handler its command does: which shape the reader's request arrived in is not a fact the stop or the
	// restart cares about, and a second implementation of either is two chances to drift apart. The bare
	// `stop` press above stays where it is — it is the control on a streamed answer's own message, not the
	// start screen's, and it has reached this handler since before this change.
	case "stop":
		return b.stopRun(ctx, cb.Message.Chat.ID)
	case "reboot":
		return b.handleRebootCommand(ctx, cb.Message.Chat.ID)
	case "update":
		return b.handleUpdatePress(ctx, cb.Message.Chat.ID)
	}
	return nil
}

// runAgentCommand routes an agent command invocation back through the agent
// prompt flow for the currently selected agent. The command text is re-dispatched
// as the agent prompt so the harness executes the invocation (extension command,
// skill template and so on).
func (b *Bot) runAgentCommand(ctx context.Context, cb *telegram.TelegramCallbackQuery, name string) error {
	// Denormalize the Telegram-safe command name back to the harness-accurate
	// command name (e.g. skill:openspec-pipeline) before dispatching.
	if original, ok := b.agentCommandLookup[name]; ok {
		name = original
	}
	cmd, _ := parseCommand("/" + name)
	if cmd == "" {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Unknown agent command.", "", nil)
	}
	return b.sendAgentPrompt(ctx, cb.Message.Chat.ID, "/"+cmd)
}

// sendAgentPrompt routes raw agent command text to the agent prompt flow for
// the chat: the text is dispatched as the agent prompt so the harness executes
// the command.
func (b *Bot) sendAgentPrompt(ctx context.Context, chatID int64, text string) error {
	return b.HandlePrompt(ctx, &telegram.TelegramMessage{Chat: telegram.TelegramChat{ID: chatID, Type: "private"}, Text: text})
}

// projectRoot returns the working directory the bridge works in, falling back to the
// user's home directory. Row 1.2 of the-new-project-directory-selection-starts-at-working-dir: the root the
// project browser is redrawn over is the working directory, and the retired project-root setting stands in it
// nowhere.
func (b *Bot) projectRoot() string {
	root := b.cfg.WorkingDir
	if root == "" {
		if home, err := os.UserHomeDir(); err == nil {
			root = home
		}
	}
	return root
}

// resolveProjectID maps a projects-list numeric index back to a full project path.
// If the argument is already a path (starts with "/"), it is returned unchanged.
func (b *Bot) resolveProjectID(id string) string {
	if strings.HasPrefix(id, "/") {
		return id
	}
	idx, err := strconv.Atoi(id)
	if err != nil || idx < 0 {
		return id
	}
	// A callback path carries no context of its own yet - threading it through the
	// press paths is the run-bookkeeping move of row 5.4 - so the port is asked with
	// an explicit TODO rather than with the reader's still-open request hidden.
	dirs := b.mergedProjectDirs(context.TODO())
	if idx >= 0 && idx < len(dirs) {
		return dirs[idx]
	}
	return id
}

// projectIndex returns the numeric index of a project path in the merged list,
// or -1 if it is not present.
func (b *Bot) projectIndex(projectDir string) int {
	dirs := b.mergedProjectDirs(context.TODO())
	for i, d := range dirs {
		if d == projectDir {
			return i
		}
	}
	return -1
}

// projectDirs reads the directories the agent knows through the declared project port,
// agent.ProjectSource. This call is row 3.4's boundary: the bridge asks the capability
// the abstraction names instead of the ten-method reader it was handed, and a chat wired
// without the capability is offered nothing while the journal says why - a silent empty
// project list is otherwise indistinguishable from an agent that knows no projects.
func (b *Bot) projectDirs(ctx context.Context) []string {
	if b.projects == nil {
		logProjectPortAbsent("Projects")
		return nil
	}
	metas, err := b.projects.ProjectList(ctx)
	if err != nil {
		log.Printf("bot: project port Projects: %v", err)
		return nil
	}
	return projectDirNames(metas)
}

// mergedProjectDirs is the same read for the merged working set: the directories the
// agent's own store holds plus the directories a conversation is bound to.
func (b *Bot) mergedProjectDirs(ctx context.Context) []string {
	if b.projects == nil {
		logProjectPortAbsent("MergedProjects")
		return nil
	}
	metas, err := b.projects.MergedProjectList(ctx)
	if err != nil {
		log.Printf("bot: project port MergedProjects: %v", err)
		return nil
	}
	return projectDirNames(metas)
}

// projectDirNames unwraps the port's values to the directories the interface layer keys
// its rows by. The port carries a directory and nothing else, which is exactly what this
// side may say about a project: the label a reader reads is internal/ui/telegram's wording
// built from the directory, not a name the agent handed over.
func projectDirNames(metas []agent.ProjectMeta) []string {
	out := make([]string, 0, len(metas))
	for _, meta := range metas {
		out = append(out, meta.Dir)
	}
	return out
}

// logProjectPortAbsent says out loud that a project read was refused because no project
// capability was wired for this bridge: an absent capability is named, so a missing port
// is not diagnosed as a bug in the agent.
func logProjectPortAbsent(method string) {
	log.Printf("bot: project read %s refused: no project port wired", method)
}

// splitTrailing splits "left:right" on the last colon, returning left and right.
func splitTrailing(data string) (string, string) {
	if idx := strings.LastIndex(data, ":"); idx >= 0 {
		return data[:idx], data[idx+1:]
	}
	return data, ""
}

// editToDetailMenu and editToStartMenu are the two back rows of the settings screens: the reader pressed a
// control on a submenu and asked for the screen above it. Both go out through the same funnel the screens
// themselves use (change every-menu-redrawn-in-its-message, decision 3), which is what puts the screen he asked
// for on the message he pressed on rather than in front of it - the ladder of rich edit, plain edit, and a
// message of its own is the funnel's, not something each back path has to remember to do.
func (b *Bot) editToDetailMenu(ctx context.Context, cb *telegram.TelegramCallbackQuery) error {
	return b.SendDetailMenu(ctx, cb.Message.Chat.ID, cb)
}

func (b *Bot) editToStartMenu(ctx context.Context, cb *telegram.TelegramCallbackQuery) error {
	return b.drawMenuScreen(ctx, cb, cb.Message.Chat.ID, startMenuText(b.CurrentProject(cb.Message.Chat.ID)), b.StartScreenRows(cb.Message.Chat.ID))
}

// handleDetailCallback routes the start-screen settings menu. "menu" reopens the
// top-level detail menu; a bare stream name opens that stream's level submenu;
// "<stream>:<level>" applies the chosen level and re-renders the submenu.
func (b *Bot) handleDetailCallback(ctx context.Context, cb *telegram.TelegramCallbackQuery, arg string) error {
	chatID := cb.Message.Chat.ID
	switch arg {
	case "menu":
		return b.SendDetailMenu(ctx, chatID, cb)
	case detailStreamThinking, detailStreamToolAction:
		return b.SendDetailLevelMenu(ctx, chatID, arg, cb)
	}
	stream, levelArg := splitTrailing(arg)
	level, ok := manager.DetailLevelFromString(levelArg)
	if !ok {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Invalid option.", "", nil)
	}
	if b.verbosity == nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Failure(FailedSetDetailLevel, "no centre was handed to this bridge, so no stream level can be set"), "", nil)
	}
	if err := b.verbosity.SetDetail(ctx, chatRef(chatID), stream, string(level)); err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Failure(FailedSetDetailLevel, err.Error()), "", nil)
	}
	return b.SendDetailLevelMenu(ctx, chatID, stream, cb)
}

// detailLevels asks what this conversation can be made to show, stream by stream. The daemon's bridge is
// handed the centre by the composition root, and this is one of the asks the centre answers today - from
// the verbosity store it owns, in the centre's own stream and level names. The answer is turned back into
// the shape this layer renders with, because the wording of the menu stays here.
//
// A bridge assembled by hand - a test's bridge, which sets its fields directly - is given this door the same
// way it is given any other: there is no second route to the verbosity store, because the store is the centre's.
func (b *Bot) detailLevels(ctx context.Context, chatID int64) (manager.DetailLevels, error) {
	if b.verbosity == nil {
		return manager.DetailLevels{}, fmt.Errorf("no centre was handed to this bridge, so its stream levels cannot be read")
	}
	rows, err := b.verbosity.Details(ctx, chatRef(chatID))
	if err != nil {
		return manager.DetailLevels{}, err
	}
	levels := *manager.DefaultDetailLevels()
	for _, row := range rows {
		parsed, ok := manager.DetailLevelFromString(row.Active)
		if !ok {
			return manager.DetailLevels{}, fmt.Errorf("the centre answered stream %q with a level it does not name: %q", row.Stream, row.Active)
		}
		switch row.Stream {
		case manager.StreamThinking:
			levels.Thinking = parsed
		case manager.StreamToolAction:
			levels.ToolAction = parsed
		}
	}
	return levels, nil
}

// SendStatuslineMenu shows the statusline submenu with element submenus. The press that led here, when there
// was one, names the message this screen is redrawn on (every-menu-redrawn-in-its-message, decision 1).
func (b *Bot) SendStatuslineMenu(ctx context.Context, chatID int64, cb *telegram.TelegramCallbackQuery) error {
	settings, _ := b.statusSettings(ctx, chatID)
	return b.drawMenuScreen(ctx, cb, chatID, StatusLineMenu(settings.Enabled), b.statuslineMenuRows(settings.Enabled))
}

// SendStatuslineElementMenu shows an element submenu with position and visibility toggles.
func (b *Bot) SendStatuslineElementMenu(ctx context.Context, chatID int64, element string, cb *telegram.TelegramCallbackQuery) error {
	settings, _ := b.statusSettings(ctx, chatID)
	visible := statusElementVisible(settings, element)
	position := statusElementPosition(settings, element)
	// The position line names the position the centre reported. The word "header" wins over the
	// alternative in exactly the way it does today, including for a position the daemon left
	// unnamed, because that is what a reader sees today and this move promises no change.
	positionLabel := Sentence(PositionFooter)
	if position == "header" {
		positionLabel = Sentence(PositionHeader)
	}
	text := ElementHeader(element) + "\n" +
		Labelled(PositionLabel, positionLabel) + "\n" +
		Toggle(StatusLineVisibility, visible)
	return b.drawMenuScreen(ctx, cb, chatID, text, b.statuslineElementMenuRows(element, position, visible))
}

// statuslineElementMenuKeyboard builds the statusline element submenu keyboard: the two positions as a choice
// group, the visibility switch, plus a back button. Each control names what a press does to the element, and
// the mark on it says where the element stands now - the same shape the delivery submenu and the question menu
// use, so a reader who sees a filled box knows which control he is already on.
func (b *Bot) statuslineElementMenuRows(element string, position string, visible bool) []Row {
	rows := []Row{}
	for _, option := range []struct {
		value string
		word  string
	}{
		{"footer", Sentence(PositionButtonFooter)},
		{"header", Sentence(PositionButtonHeader)},
	} {
		rows = append(rows, Row{Button{
			Text:         MarkedControl(option.word, position == option.value),
			CallbackData: StatuslinePositionActionCallback(element, option.value),
			StylePrimary: true,
		}})
	}
	// The visibility switch is one control, not a group: it carries the state the element is in, and the value
	// it names is the state a press puts the element into.
	visValue := "on"
	if visible {
		visValue = "off"
	}
	rows = append(rows, Row{Button{
		Text:         MarkedControl(Sentence(StatusLineVisibility), visible),
		CallbackData: StatuslineVisibilityActionCallback(element, visValue),
		StylePrimary: true,
	}})
	rows = append(rows, Row{Button{Text: Sentence(BackShort), CallbackData: BackCallback(ScreenDetail), StylePrimary: true}})
	return rows
}

// statuslineMenuKeyboard builds the statusline submenu keyboard: the enabled switch, element submenu buttons,
// plus a back button. The switch carries its state as a mark and changes that state when it is pressed: it used
// to carry the submenu's own key, so a press re-opened the screen and the state its label named never moved.
func (b *Bot) statuslineMenuRows(enabled bool) []Row {
	rows := []Row{
		Row{Button{Text: MarkedControl(Sentence(StatusLineEnabled), enabled), CallbackData: StatuslineEnabledActionCallback(), StylePrimary: true}},
		Row{Button{Text: Sentence(StatusLineElementState), CallbackData: StatuslineSubmenuActionCallback("state"), StylePrimary: true}},
		Row{Button{Text: Sentence(StatusLineElementProject), CallbackData: StatuslineSubmenuActionCallback("project"), StylePrimary: true}},
		Row{Button{Text: Sentence(StatusLineElementContext), CallbackData: StatuslineSubmenuActionCallback("context"), StylePrimary: true}},
		Row{Button{Text: Sentence(StatusLineElementTokens), CallbackData: StatuslineSubmenuActionCallback("tokens"), StylePrimary: true}},
		Row{Button{Text: Sentence(StatusLineElementSession), CallbackData: StatuslineSubmenuActionCallback("session"), StylePrimary: true}},
		Row{Button{Text: Sentence(StatusLineElementChange), CallbackData: StatuslineSubmenuActionCallback("change"), StylePrimary: true}},
		Row{Button{Text: Sentence(StatusLineElementProgress), CallbackData: StatuslineSubmenuActionCallback("progress"), StylePrimary: true}},
		Row{Button{Text: Sentence(StatusLineElementPublished), CallbackData: StatuslineSubmenuActionCallback("published"), StylePrimary: true}},
		Row{Button{Text: Sentence(BackShort), CallbackData: BackCallback(ScreenDetail), StylePrimary: true}},
	}
	return rows
}

// handleStatuslineOption toggles a statusline detail option for the chat.
func (b *Bot) handleStatuslineOption(ctx context.Context, cb *telegram.TelegramCallbackQuery, option string) error {
	chatID := cb.Message.Chat.ID
	settings, _ := b.statusSettings(ctx, chatID)
	current := statusElementVisible(settings, option)
	if err := b.statusline.SetStatusElementVisibility(ctx, chatRef(chatID), option, !current); err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Failure(FailedStatuslineOption, err.Error()), "", nil)
	}
	return b.SendStatuslineMenu(ctx, chatID, cb)
}

// handleStatuslinePosition puts the element into the position the pressed control names. A control of a choice
// group names a value, so a press of the control naming the position the element already holds changes nothing:
// the flip-this-if-already-held rule made a press mean the opposite of the word on the control.
func (b *Bot) handleStatuslinePosition(ctx context.Context, cb *telegram.TelegramCallbackQuery, element string, position string) error {
	chatID := cb.Message.Chat.ID
	if position != "header" && position != "footer" {
		log.Printf("pibot: statusline element %q position press chat %d named no position: %q", element, chatID, position)
		return b.SendStatuslineElementMenu(ctx, chatID, element, cb)
	}
	if err := b.statusline.SetStatusElementPosition(ctx, chatRef(chatID), element, position); err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Failure(FailedStatuslinePosition, err.Error()), "", nil)
	}
	return b.SendStatuslineElementMenu(ctx, chatID, element, cb)
}

// handleStatuslineVisibility puts the element into the visibility the pressed control names - the state on the
// other side of the one its mark shows. A value naming neither state is reported, not absorbed.
func (b *Bot) handleStatuslineVisibility(ctx context.Context, cb *telegram.TelegramCallbackQuery, element string, visibleStr string) error {
	chatID := cb.Message.Chat.ID
	var next bool
	switch visibleStr {
	case "on":
		next = true
	case "off":
		next = false
	default:
		log.Printf("pibot: statusline element %q visibility press chat %d named no state: %q", element, chatID, visibleStr)
		return b.SendStatuslineElementMenu(ctx, chatID, element, cb)
	}
	if err := b.statusline.SetStatusElementVisibility(ctx, chatRef(chatID), element, next); err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Failure(FailedStatuslineVisibility, err.Error()), "", nil)
	}
	return b.SendStatuslineElementMenu(ctx, chatID, element, cb)
}

// SendDetailMenu shows the top-level detail-levels settings menu with the
// current thinking and tool-action levels, the statusline submenu, and a row
// of stream links.
// SendDetailMenu shows the chat's detail menu: the two stream levels, the statusline, the delivery
// cadence, and the way back.
func (b *Bot) SendDetailMenu(ctx context.Context, chatID int64, cb *telegram.TelegramCallbackQuery) error {
	levels, err := b.detailLevels(ctx, chatID)
	if err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Failure(FailedReadDetailLevels, err.Error()), "", nil)
	}
	settings, _ := b.statusSettings(ctx, chatID)
	enabled := settings.Enabled
	cadence := b.cadenceCode(chatID)
	// The words a reader of this menu reads are the interface's, so they are asked for by code and not
	// spelled here.
	text := DetailMenuHeader(detailLevelCode(levels.Thinking), detailLevelCode(levels.ToolAction), enabled, cadence)
	return b.drawMenuScreen(ctx, cb, chatID, text, b.detailMenuRows(levels))
}

// detailMenuKeyboard builds the top-level settings keyboard: one row per stream showing its current level,
// the statusline submenu, the delivery submenu, and the way back. Every row of this column carries one control
// (change every-menu-redrawn-in-its-message, row 2.3); the two streams used to share a row.
func (b *Bot) detailMenuRows(levels manager.DetailLevels) []Row {
	rows := []Row{
		Row{Button{Text: StreamLevelLabel(DetailStreamThinking, detailLevelCode(levels.Thinking)), CallbackData: DetailActionCallback(detailStreamThinking), StylePrimary: false}},
		Row{Button{Text: StreamLevelLabel(DetailStreamToolsShort, detailLevelCode(levels.ToolAction)), CallbackData: DetailActionCallback(detailStreamToolAction), StylePrimary: false}},
		Row{Button{Text: Sentence(StatusLineSubmenu), CallbackData: StatuslineActionCallback(), StylePrimary: true}},
		Row{Button{Text: Sentence(CadenceSubmenu), CallbackData: CadenceActionCallback(), StylePrimary: true}},
		Row{Button{Text: Sentence(HarnessSubmenu), CallbackData: HarnessActionCallback(), StylePrimary: true}},
		Row{Button{Text: Sentence(BackShort), CallbackData: BackCallback(ScreenStart), StylePrimary: true}},
	}
	return rows
}

// SendCadenceMenu shows the delivery submenu: both cadences, the one this chat holds marked.
func (b *Bot) SendCadenceMenu(ctx context.Context, chatID int64, cb *telegram.TelegramCallbackQuery) error {
	cadence := b.cadenceCode(chatID)
	return b.drawMenuScreen(ctx, cb, chatID, CadenceMenu(cadence), b.cadenceMenuRows(cadence))
}

// cadenceCode asks the centre which delivery cadence this chat holds and answers it with the word this
// interface has for that choice. The answer is read from the same place the delivery path reads it, so the
// menu cannot promise a cadence the stream is not keeping.
func (b *Bot) cadenceCode(chatID int64) Code {
	want := manager.CadenceDefault
	if b.cadence != nil {
		if got, err := b.cadence.DeliveryCadence(chatRef(chatID)); err == nil {
			want = got
		} else {
			log.Printf("bot: cadence menu chat %d could not ask the centre which cadence this chat holds: %v", chatID, err)
		}
	}
	return cadenceWord(want)
}

// cadenceChoice is one row of the delivery submenu: this interface's word for the choice and the value the
// tap sends back to the centre.
type cadenceChoice struct {
	code Code
	mode string
}

// cadenceChoices lists the submenu's rows in the order the centre lists its cadences. The menu and its
// plain text walk this one list, so a window the centre adds - the 15-second window the reader asked for on
// 2026-12-03 - is offered by the control and named in the submenu's own text without a second list having
// to be told about it.
func cadenceChoices() []cadenceChoice {
	cadences := manager.Cadences()
	choices := make([]cadenceChoice, 0, len(cadences))
	for _, cadence := range cadences {
		choices = append(choices, cadenceChoice{code: cadenceWord(cadence), mode: string(cadence)})
	}
	return choices
}

// cadenceWord is this interface's wording entry for a cadence the centre holds. A cadence the wording
// table names no word for reads as the cadence a chat gets when it chose nothing, which is the same way the
// centre answers a cadence it cannot name.
func cadenceWord(cadence manager.Cadence) Code {
	switch cadence {
	case manager.CadenceWindows15:
		return CadenceWindows15
	case manager.CadenceWindows:
		return CadenceWindows
	default:
		return CadenceEachBlock
	}
}

// cadenceMenuKeyboard is the delivery submenu: one row per cadence, each carrying the cadence the tap
// puts the chat into, plus a back button to this same submenu.
func (b *Bot) cadenceMenuRows(current Code) []Row {
	options := cadenceChoices()
	rows := make([]Row, 0, len(options)+1)
	for _, option := range options {
		text := MarkedControl(Sentence(option.code), option.code == current)
		rows = append(rows, Row{Button{Text: text, CallbackData: CadenceSetActionCallback(option.mode), StylePrimary: true}})
	}
	// The way back leaves the submenu for the chat's detail menu, where this control sits - the same row
	// the statusline submenu carries. A tap is what marks a choice; a back button that re-sent the screen
	// the reader is standing on would be a button that does nothing.
	rows = append(rows, Row{Button{Text: Sentence(BackShort), CallbackData: BackCallback(ScreenDetail), StylePrimary: true}})
	return rows
}

// handleCadenceSet stores the cadence the reader tapped, and re-shows the submenu so the mark moves to
// the choice now held. A value naming no cadence is not absorbed into the default: the submenu is sent
// again - the one place where the two real choices can be seen - and the log keeps what arrived.
func (b *Bot) handleCadenceSet(ctx context.Context, cb *telegram.TelegramCallbackQuery, mode string) error {
	chatID := cb.Message.Chat.ID
	if b.cadence == nil {
		log.Printf("bot: delivery cadence press chat %d, but this bridge holds no cadence settings to change", chatID)
		return b.SendCadenceMenu(ctx, chatID, cb)
	}
	if _, ok := manager.ParseCadence(mode); !ok {
		log.Printf("bot: delivery cadence press chat %d named no cadence: %q", chatID, mode)
		return b.SendCadenceMenu(ctx, chatID, cb)
	}
	if err := b.cadence.SetDeliveryCadence(ctx, chatRef(chatID), mode); err != nil {
		log.Printf("bot: delivery cadence press chat %d: %v", chatID, err)
		return b.SendCadenceMenu(ctx, chatID, cb)
	}
	return b.SendCadenceMenu(ctx, chatID, cb)
}

// SendHarnessMenu shows the harness submenu: the harnesses this machine has, the one the daemon is set
// to start marked, and the note that a restart applies the selection (row 3.2 of
// pibot-selects-its-agent-harness). The press that led here, when there was one, names the message this
// screen is redrawn on.
func (b *Bot) SendHarnessMenu(ctx context.Context, chatID int64, cb *telegram.TelegramCallbackQuery) error {
	return b.drawMenuScreen(ctx, cb, chatID, HarnessMenu(b.cfg.Harness, b.cfg.Harnesses), b.harnessMenuRows())
}

// harnessMenuRows builds the harness submenu: one row per harness this machine has, each carrying the
// harness name the tap writes into the settings, plus the way back to the settings menu.
func (b *Bot) harnessMenuRows() []Row {
	rows := make([]Row, 0, len(b.cfg.Harnesses)+1)
	for _, h := range b.cfg.Harnesses {
		rows = append(rows, Row{Button{Text: MarkedControl(h, h == b.cfg.Harness), CallbackData: HarnessSetActionCallback(h), StylePrimary: true}})
	}
	rows = append(rows, Row{Button{Text: Sentence(BackShort), CallbackData: BackCallback(ScreenDetail), StylePrimary: true}})
	return rows
}

// handleHarnessSet writes the harness the reader tapped into the settings and re-shows the submenu so the
// mark moves to the choice now held. A name this machine does not have is not absorbed: the submenu is
// sent again and the log keeps what arrived. The selection applies on the next start - the submenu's own
// line says so - because the daemon starts its CLI at launch.
func (b *Bot) handleHarnessSet(ctx context.Context, cb *telegram.TelegramCallbackQuery, harness string) error {
	chatID := cb.Message.Chat.ID
	if !b.harnessInstalled(harness) {
		log.Printf("bot: harness press chat %d named a harness this machine does not have: %q", chatID, harness)
		return b.SendHarnessMenu(ctx, chatID, cb)
	}
	if b.store == nil {
		log.Printf("bot: harness press chat %d, but this bridge holds no settings store to write the selection to", chatID)
		return b.SendHarnessMenu(ctx, chatID, cb)
	}
	if err := b.store.KeepHarness(harness); err != nil {
		log.Printf("bot: harness press chat %d: %v", chatID, err)
		return b.SendHarnessMenu(ctx, chatID, cb)
	}
	b.cfg.Harness = harness
	return b.SendHarnessMenu(ctx, chatID, cb)
}

// harnessInstalled says whether the harness a tap named is one this machine has - the list the submenu
// was drawn from. A name outside it is refused rather than written, the way a value naming no cadence is.
func (b *Bot) harnessInstalled(harness string) bool {
	for _, h := range b.cfg.Harnesses {
		if h == harness {
			return true
		}
	}
	return false
}

// handleThinkingCommand answers /thinking: with no argument it draws the reasoning-level screen of the
// conversation's live agent, and with a named level it puts the conversation on that level and confirms
// in words. The refusal of either ask names what stands in the way.
func (b *Bot) handleThinkingCommand(ctx context.Context, chatID int64, args []string) error {
	if len(args) > 0 {
		return b.setThinkingLevelByName(ctx, chatID, args[0])
	}
	return b.SendThinkingMenu(ctx, chatID, nil)
}

// setThinkingLevelByName puts the conversation on the named level. A level the model does not accept
// is refused with the accepted levels named, because the refusal arrives in the centre's or the agent's
// own words and the reader can pick from them.
func (b *Bot) setThinkingLevelByName(ctx context.Context, chatID int64, level string) error {
	if b.thinking == nil {
		return b.Send(ctx, chatID, Failure(FailedSetThinkingLevel, "no centre was handed to this bridge, so no reasoning level can be set"))
	}
	if err := b.thinking.SetThinkingLevel(ctx, chatRef(chatID), level); err != nil {
		return b.Send(ctx, chatID, Failure(FailedSetThinkingLevel, err.Error()))
	}
	return b.Send(ctx, chatID, "Reasoning level set to "+level+".")
}

// SendThinkingMenu draws the reasoning-level screen: one control per level the conversation's model
// accepts, the held one marked, and the way back to the start menu. A press redraws the message the
// control was pressed on with the mark moved.
func (b *Bot) SendThinkingMenu(ctx context.Context, chatID int64, cb *telegram.TelegramCallbackQuery) error {
	if b.thinking == nil {
		return b.refuseThinkingAsk(ctx, chatID, cb, "no centre was handed to this bridge, so the reasoning levels cannot be read")
	}
	choice, err := b.thinking.ThinkingChoice(ctx, chatRef(chatID))
	if err != nil {
		return b.refuseThinkingAsk(ctx, chatID, cb, err.Error())
	}
	levels := make([]string, 0, len(choice.Levels))
	for _, l := range choice.Levels {
		levels = append(levels, string(l))
	}
	return b.drawMenuScreen(ctx, cb, chatID, ThinkingMenu(levels, string(choice.Held)), b.thinkingMenuRows(levels, string(choice.Held)))
}

// refuseThinkingAsk answers a reader who asked for the reasoning levels and got a refusal: the reason
// arrives in one message, in the shape the ask was made - a redraw of the pressed message, or a message
// of its own for a typed command.
func (b *Bot) refuseThinkingAsk(ctx context.Context, chatID int64, cb *telegram.TelegramCallbackQuery, reason string) error {
	failure := Failure(FailedSetThinkingLevel, reason)
	if cb == nil || cb.Message == nil {
		return b.Send(ctx, chatID, failure)
	}
	return b.tg.EditMessageTextWithMarkup(ctx, chatID, cb.Message.ID, failure, "", nil)
}

// thinkingMenuRows builds the reasoning-level screen: one row per level the model accepts, each carrying
// the level's own name the tap puts on the conversation, the held one marked, plus the way back.
func (b *Bot) thinkingMenuRows(levels []string, held string) []Row {
	rows := make([]Row, 0, len(levels)+1)
	for _, l := range levels {
		rows = append(rows, Row{Button{Text: MarkedControl(l, l == held), CallbackData: ThinkingSetActionCallback(l), StylePrimary: true}})
	}
	rows = append(rows, Row{Button{Text: Sentence(BackShort), CallbackData: BackCallback(ScreenStart), StylePrimary: true}})
	return rows
}

// handleThinkingCallback puts the conversation on the tapped level and redraws the screen the control
// was drawn on, so the mark moves to the level now held. A refusal redraws the pressed message with the
// reason named, and the level stays where it was.
func (b *Bot) handleThinkingCallback(ctx context.Context, cb *telegram.TelegramCallbackQuery, level string) error {
	chatID := cb.Message.Chat.ID
	if b.thinking == nil {
		return b.refuseThinkingAsk(ctx, chatID, cb, "no centre was handed to this bridge, so no reasoning level can be set")
	}
	if err := b.thinking.SetThinkingLevel(ctx, chatRef(chatID), level); err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, chatID, cb.Message.ID, Failure(FailedSetThinkingLevel, err.Error()), "", nil)
	}
	return b.SendThinkingMenu(ctx, chatID, cb)
}

// SendDetailLevelMenu shows the level submenu for a single stream, offering
// off/summary/full with the current level marked.
func (b *Bot) SendDetailLevelMenu(ctx context.Context, chatID int64, stream string, cb *telegram.TelegramCallbackQuery) error {
	levels, err := b.detailLevels(ctx, chatID)
	if err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Failure(FailedReadDetailLevels, err.Error()), "", nil)
	}
	current := levels.ToolAction
	if stream == detailStreamThinking {
		current = levels.Thinking
	}
	return b.drawMenuScreen(ctx, cb, chatID, DetailStreamHeader(detailStreamCode(stream), detailLevelCode(current)), b.detailLevelRows(stream, current))
}

// detailLevelKeyboard builds the off/summary/full selector for one stream.
// replyMarkup shows a keyboard only when there are rows to show, and shows it through the same funnel
// keyboard uses. A nil result means "no markup at all", which is what the rich-message edit paths need
// to tell apart from an empty keyboard.
func (b *Bot) replyMarkup(rows []Row, budget ...int) map[string]any {
	if len(rows) == 0 {
		return nil
	}
	return b.keyboard(rows, budget...)
}

// keyboard is the only way this bridge turns rows into a Telegram reply markup. It goes through the
// interface adapter's funnel, which looks at Telegram's callback byte limit for every button and at this
// project's own row limits for the keyboard. What it finds is logged: a button whose key Telegram will
// not deliver is a button the reader can press and get nothing from, and until the key mapping lands
// that is the only place the fact appears.
// The budget travels to the funnel: a directory screen states DirectoryMaxRows, a menu says nothing and gets the
// ten rows of a menu (layout.go).
func (b *Bot) keyboard(rows []Row, budget ...int) map[string]any {
	payload, reports := Assemble(rows, telegram.CheckCallbackKey, budget...)
	for _, r := range reports {
		log.Printf("pibot: keyboard %s: %s — %s", r.Kind, r.Subject, r.Reason)
	}
	return payload
}

// detailLevelKeyboard builds the detail-level picker for one stream: off, summary and full each on their own
// row, the way back on a row of its own. It used to assemble a Telegram inline keyboard by hand — map literals
// for text, callback_data and inline_keyboard, the key spelled out with Sprintf and the label spelled in Russian
// here — which put the wire shape in two places and the second one in the centre. The keys and the assembly
// belong to the interface adapter now.
func (b *Bot) detailLevelRows(stream string, current manager.DetailLevel) []Row {
	rows := []Row{}
	for _, l := range []manager.DetailLevel{manager.DetailOff, manager.DetailSummary, manager.DetailFull} {
		code := detailLevelCode(l)
		label := MarkedControl(Sentence(code), l == current)
		rows = append(rows, Row{Button{Text: label, CallbackData: DetailLevelCallback(stream, string(l)), StylePrimary: false}})
	}
	rows = append(rows, Row{Button{Text: Sentence(BackToMenu), CallbackData: DetailBackCallback(), StylePrimary: false}})
	return rows
}

// detailLevelCode names the wording the interface table carries for one detail level. The centre
// owns which levels exist and what a callback carries; the word a reader sees is looked up, never
// spelled here.
func detailLevelCode(l manager.DetailLevel) Code {
	switch l {
	case manager.DetailSummary:
		return DetailLevelSummary
	case manager.DetailFull:
		return DetailLevelFull
	default:
		return DetailLevelOff
	}
}

// detailStreamCode names the wording carried for one stream. The stream itself is the centre's fact;
// the name a chat reads for it is the interface's.
func detailStreamCode(stream string) Code {
	if stream == detailStreamToolAction {
		return DetailStreamToolActions
	}
	return DetailStreamThinking
}

// editToProjectList rewrites the current message back to the project selector.
func (b *Bot) editToProjectList(ctx context.Context, cb *telegram.TelegramCallbackQuery, root string) error {
	dirs := b.projectDirs(ctx)
	rows := b.projectListRows(root, dirs, 1)
	blocks := []map[string]any{RichBlockParagraph(ProseRichText(selectProjectText))}
	richMessage := map[string]any{"blocks": blocks}
	replyMarkup := map[string]any{}
	if len(rows) > 0 {
		if markup := b.replyMarkup(rows); markup != nil {
			replyMarkup = markup
		}
	}
	return b.tg.EditMessageTextRich(ctx, cb.Message.Chat.ID, cb.Message.ID, richMessage, replyMarkup)
}

// SendSessionList sends the paginated session list for a project as a new
// message. Sessions are ordered most-recent-first; the active session is marked.
func (b *Bot) SendSessionList(ctx context.Context, chatID int64, projectDirOrIndex string, page int, cb *telegram.TelegramCallbackQuery) error {
	if b.sessionCapabilityAbsent(ctx, chatID) {
		return nil
	}
	projectDir := b.resolveProjectID(projectDirOrIndex)
	entries, err := b.catalogRead.SessionRecords(ctx, projectDir)
	if err != nil {
		logDelivery(chatID, "sendMessage", false, plainContentRecord(Failure(FailedLoadSessions, err.Error())))
		if _, err := b.tg.SendMessage(ctx, chatID, Failure(FailedLoadSessions, err.Error()), "", true, 0); err != nil {
			return err
		}
		return nil
	}
	// Most-recent-first is this listing's order rather than something the agent store promised: the
	// core port reports which sessions exist, and how a reader walks them is this interface's call.
	// The test that used to assert this order sat in the centre next to a listing entry type only this
	// screen used, and it moved here with the order (TestSessionsAreListedMostRecentFirstAndCurrentFirst
	// in session_listing_order_test.go, in this package).
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].LastActiveAt.After(entries[j].LastActiveAt) })
	name := filepath.Base(projectDir)
	if name == "" {
		name = projectDir
	}
	// The sessions screen carries no control per agent command (change every-menu-redrawn-in-its-message,
	// row 4.1, the Master's word on 2026-11-14): what the agent reports is registered in Telegram's own command
	// menu and stays typable, and the rows those controls used to take are the sessions' own.
	if len(entries) == 0 {
		// The empty list is this screen with its two own controls, not a notice beside a screen: one
		// message either way, and the press that led here is the message it is drawn on.
		return b.drawMenuScreen(ctx, cb, chatID, "No sessions in "+name+" yet. Create one!", []Row{
			Row{Button{Text: Sentence(SessionNew), CallbackData: NewActionCallback(b.dirKeys().KeyFor(projectDir)), StylePrimary: true}},
			Row{Button{Text: Sentence(BackShort), CallbackData: BackCallback(ScreenProjects), StylePrimary: true}},
		})
	}
	rows := b.sessionListRows(projectDir, entries, page)
	// Row 13.1, closed the way the Master chose on 2026-11-03, ended its second life on 2026-11-14: the command
	// block was glued under this list once and killed it in the live journal (Bad Request: message is too long at
	// 17:48:43 and 17:49:49, both on nav:forward:sessions:2, with 48 commands); the bounded version that replaced
	// it put a control per command on the screen. The screen no longer carries those controls at all - the
	// commands live in Telegram's command list, with their descriptions, and the reader types them. The sessions
	// and their navigation are the whole screen.
	return b.drawMenuScreen(ctx, cb, chatID, "Sessions in "+name+":", rows)
}

// agentCommandRows minted one control per agent command on the sessions screen. Row 4.1 of
// every-menu-redrawn-in-its-message took that screen away at the Master's word (2026-11-14), and the commands
// are offered by the Telegram command menu instead. The route a press on an older keyboard takes - the
// `agentcmd:` key a message drawn before this change still carries - stays in HandleCallbackQuery, and
// agentCommandLookup is filled where the menu itself is resolved, in menuCommands.

// sessionListKeyboard builds the sessions screen: New session, the session entries, the paging controls when
// the list runs over, the control that opens the project management submenu, and the way back - one control per
// row, the column the reader chose. The page size is what the screen's own controls leave room for inside the
// row budget (decision 4 of the same change): three rows belong to the screen before any paging - New session,
// Manage, Back - and two more join once the list paginates, Prev and Next.
//
// The management control is on the screen whether the list paginates or not: the capability's own words are
// "available from every session-list page", and a one-page list is a session-list page. It used to be minted
// only on a paginated screen.
func (b *Bot) sessionListRows(projectDir string, entries []agent.SessionMeta, page int) []Row {
	// The page size is the interface layer's answer, not a number this screen invents: the rows the budget has
	// left after the screen spends its own controls, and two rows less once Prev and Next join. tui names both
	// numbers and the test of row 4.2 quotes them.
	p, perPage := SessionListPagination(len(entries), page)
	start := 0
	end := len(entries)
	if p.TotalPages > 1 {
		start = (p.Page - 1) * perPage
		if start > len(entries) {
			start = len(entries)
		}
		end = start + perPage
		if end > len(entries) {
			end = len(entries)
		}
	}
	rows := []Row{Row{Button{Text: Sentence(SessionNew), CallbackData: NewActionCallback(b.dirKeys().KeyFor(projectDir)), StylePrimary: true}}}
	for _, e := range entries[start:end] {
		label := sessionLabel(e)
		rows = append(rows, Row{Button{Text: label, CallbackData: SessionActionCallback(b.sessionKeys().KeyFor(string(e.Ref), projectDir)), StylePrimary: false}})
	}
	if p.HasPagination() {
		dirs := b.mergedProjectDirs(context.TODO())
		idxStr := ""
		for i, d := range dirs {
			if d == projectDir {
				idxStr = strconv.Itoa(i)
				break
			}
		}
		pageCb := func(pg int) string { return PageCallback(ScreenSessions, idxStr, pg) }
		if p.Page > 1 {
			rows = append(rows, Row{Button{Text: Sentence(PagerPrev), CallbackData: pageCb(p.Page - 1), StylePrimary: false}})
		}
		if p.Page < p.TotalPages {
			rows = append(rows, Row{Button{Text: Sentence(PagerNext), CallbackData: pageCb(p.Page + 1), StylePrimary: false}})
		}
	}
	rows = append(rows, Row{Button{Text: Sentence(PagerManage), CallbackData: ManageActionCallback(b.projectIndex(projectDir)), StylePrimary: true}})
	rows = append(rows, Row{Button{Text: Sentence(BackShort), CallbackData: BackCallback(ScreenProjects), StylePrimary: true}})
	return rows
}

var monthAbbrev = []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}

// sessionLabel renders a human-readable session button label: the time of the
// last message plus, when available, the truncated first user message. The
// active session is marked with the busy indicator.
// sessionLabel renders one session button out of what the core reports about that session: the time it
// last moved, then the agent's own name for it, or the first thing a user said when it has no name. The
// fields are agent.SessionMeta's, because the listing reaches the core port now - which half of a session
// is worth a line, and in what order the two halves read, is this interface's wording.
func sessionLabel(e agent.SessionMeta) string {
	label := "🕐 " + sessionTimeLabel(e.LastActiveAt)
	// The agent's own rule, kept: a session that was named is shown by that name, and
	// the first message is what an unnamed one is shown by.
	title := e.FirstPrompt
	if e.Name != "" {
		title = e.Name
	}
	if title := manager.TruncateContent(title, 44, "…"); title != "" {
		label += " — " + title
	}
	if e.Current {
		label += " ⏳"
	}
	return label
}

// sessionCapabilityAbsent is row 5.5's rule on an ask a reader made: a capability this daemon was never
// wired with is refused where the press stands, with its reason named once in chat and once in the log,
// rather than a button that does nothing or a crash nobody can read. The shape is the one the resume and
// the restart refusals already use (TestAHarnessWithoutTheResumeCapabilityIsRefusedWithItsReasonAnnouncedOnce,
// TestAHarnessWithoutTheRestartCapabilityIsRefusedWithItsReason), and it takes nothing else with it: the
// ports this daemon was wired for keep answering.
func (b *Bot) sessionCapabilityAbsent(ctx context.Context, chatID int64) bool {
	if b.catalogRead != nil {
		return false
	}
	reason := "the agent session catalog is not wired into this bridge"
	log.Printf("pibot: chat %d: ask refused: %s", chatID, reason)
	_, err := b.tg.SendMessage(ctx, chatID, Failure(FailedSessionCapabilityAbsent, reason), "", true, 0)
	if err != nil {
		logDelivery(chatID, "sendMessage", false, plainContentRecord(Failure(FailedSessionCapabilityAbsent, reason)))
	}
	return true
}

func (b *Bot) sessionLabelForPath(path string) string {
	if path == "" {
		return ""
	}
	// A label is not an ask a reader made: with no session catalog wired this says nothing at all, rather
	// than announcing a refusal in the middle of a screen the reader is already looking at.
	if b.catalogRead == nil {
		return ""
	}
	// One session, asked by the identity the store gave it. A record this centre does not hold answers
	// with a refusal rather than a blank, and a button label that cannot be composed is no reason to
	// tell the reader about it.
	meta, err := b.catalogRead.SessionRecord(context.TODO(), agent.SessionRef(path))
	if err != nil {
		return ""
	}
	// A session a record says nothing about - no name, no first message, no recorded activity - has no
	// label this path can send: the clock alone would reach the reader as a line that says nothing. A
	// button keeps the clock because a button has to carry some text; a chat message does not.
	if meta.Name == "" && meta.FirstPrompt == "" && meta.LastActiveAt.IsZero() {
		return ""
	}
	return sessionLabel(meta)
}

// sessionTimeLabel formats a session's last-activity time for a button label:
// "24 Oct 06:50" within the current year, or "24 Oct 2025" otherwise.
func sessionTimeLabel(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	lt := t.Local()
	now := time.Now()
	if lt.Year() == now.Year() {
		return fmt.Sprintf("%02d %s %02d:%02d", lt.Day(), monthAbbrev[lt.Month()-1], lt.Hour(), lt.Minute())
	}
	return fmt.Sprintf("%02d %s %d", lt.Day(), monthAbbrev[lt.Month()-1], lt.Year())
}

// startSession attaches the chat to the project and switches to the named
// session file, then confirms on the current message.
func (b *Bot) startSession(ctx context.Context, cb *telegram.TelegramCallbackQuery, arg string) error {
	sessionPath, dir, ok := b.sessionKeys().Resolve(arg)
	if !ok {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Could not determine session. Select a session from the list.", "", nil)
	}
	// The refusal lands before the chat is reattached and the session switched: a bridge that cannot read
	// a session does not move a reader onto one first and explain afterwards.
	if b.sessionCapabilityAbsent(ctx, cb.Message.Chat.ID) {
		return nil
	}
	if err := b.sessions.ReattachChatSession(ctx, chatRef(cb.Message.Chat.ID), dir); err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Failure(FailedAttachToProject, err.Error()), "", nil)
	}
	if err := b.sessions.MoveChatToSession(ctx, chatRef(cb.Message.Chat.ID), sessionPath); err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Failure(FailedOpenSession, err.Error()), "", nil)
	}
	exchanges, err := b.catalogRead.SessionExchanges(ctx, agent.SessionRef(sessionPath), 2)
	if err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Failure(FailedLoadSessionAnswers, err.Error()), "", nil)
	}
	// The pair is laid out here, in this interface's own words: the store reports a question and an
	// answer as two values, and another interface may lay the same pair out another way.
	var summary strings.Builder
	for _, exchange := range exchanges {
		summary.WriteString(SessionExchangePair(exchange.Question, exchange.Answer))
		summary.WriteString("\n\n")
	}
	if sendErr := b.Send(ctx, cb.Message.Chat.ID, strings.TrimSpace(summary.String())); sendErr != nil {
		return sendErr
	}
	if label := b.sessionLabelForPath(sessionPath); label != "" {
		if sendErr := b.Send(ctx, cb.Message.Chat.ID, label); sendErr != nil {
			return sendErr
		}
	}
	if err := b.applyMenuCommands(ctx, cb.Message.Chat.ID); err != nil {
		return err
	}
	return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Session opened.", "", nil)
}

// managementMenuRows builds the management submenu of the start screen: the two emergency
// controls and the way back, one control per row. The callbacks are the ones their handlers have
// always taken - only the screen that offers them changed (the-start-menu-points-at-the-project-
// and-hides-management, the reader's word of 2026-12-09).
func (b *Bot) managementMenuRows() []Row {
	return []Row{
		Row{Button{Text: Sentence(MenuUpdate), CallbackData: UpdateActionCallback(), StylePrimary: false}},
		Row{Button{Text: Sentence(MenuStopRun), CallbackData: StopActionCallback(), StylePrimary: false}},
		Row{Button{Text: Sentence(MenuRebootNow), CallbackData: RebootActionCallback(), StylePrimary: false}},
		Row{Button{Text: Sentence(BackShort), CallbackData: BackCallback(ScreenManagement), StylePrimary: true}},
	}
}

// SendManagementMenu draws the management submenu of the start screen.
func (b *Bot) SendManagementMenu(ctx context.Context, chatID int64, cb *telegram.TelegramCallbackQuery) error {
	return b.drawMenuScreen(ctx, cb, chatID, "Management:", b.managementMenuRows())
}

// manageMenuKeyboard builds the project management menu keyboard.
func (b *Bot) manageMenuRows(index int) []Row {
	rows := []Row{
		Row{Button{Text: Sentence(SessionsDeleteAll), CallbackData: DeleteAllActionCallback(index), StylePrimary: false}},
		Row{Button{Text: Sentence(DeleteProject), CallbackData: DeleteProjectActionCallback(index), StylePrimary: false}},
		Row{Button{Text: Sentence(BackShort), CallbackData: BackCallback(ScreenProjects), StylePrimary: true}},
	}
	return rows
}

// SendManageMenu sends the project management menu.
func (b *Bot) SendManageMenu(ctx context.Context, chatID int64, projectDirOrIndex string, cb *telegram.TelegramCallbackQuery) error {
	projectDir := b.resolveProjectID(projectDirOrIndex)
	name := filepath.Base(projectDir)
	if name == "" {
		name = projectDir
	}
	return b.drawMenuScreen(ctx, cb, chatID, "Manage project "+name+":", b.manageMenuRows(b.projectIndex(projectDir)))
}

// confirmDelete opens the delete confirmation dialog.
func (b *Bot) confirmDelete(ctx context.Context, cb *telegram.TelegramCallbackQuery, projectDir string) error {
	rows := []Row{
		{Button{Text: Sentence(ConfirmDelete), CallbackData: ConfirmDeleteCallback(projectDir), StylePrimary: true}},
		{Button{Text: Sentence(Cancel), CallbackData: BackToProjectsCallback(), StylePrimary: false}},
	}
	return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Sentence(ConfirmDeleteSessions), "", b.keyboard(rows))
}

// doDelete removes completed sessions and confirms on the current message.
func (b *Bot) doDelete(ctx context.Context, cb *telegram.TelegramCallbackQuery, projectDirOrIndex string) error {
	projectDir := b.resolveProjectID(projectDirOrIndex)
	// Which sessions are finished is the centre's answer rather than something this bridge works out of
	// a listing and hands back (row 3.4 of layered-module-architecture): the centre holds the
	// conversations, so it keeps the sessions they are on out of the removal.
	removed, err := b.catalog.ClearFinishedSessions(projectDir)
	if err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Failure(FailedDeleteSessions, err.Error()), "MarkdownV2", nil)
	}
	log.Printf("pibot: completed sessions removed from %s: %d", projectDir, removed)
	// The word is the answer this press gives (decision 2), and it goes on the message the reader pressed
	// on. The controls it leaves are the submenu he was standing on, so the rows are that screen's rows.
	return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Completed sessions deleted.", "", b.replyMarkup(b.manageMenuRows(b.projectIndex(projectDir))))
}

// confirmDeleteProject asks the second, explicit confirmation the whole deletion requires (row 3.1 of
// delete-a-project-with-its-sessions): the question names both losses - every session record of the
// project is removed and the chats that worked in it are unbound - and says the folder on disk is kept.
// It edits the message the press was made on, the way the deletion of the finished sessions asks.
func (b *Bot) confirmDeleteProject(ctx context.Context, cb *telegram.TelegramCallbackQuery, projectDir string) error {
	rows := []Row{
		{Button{Text: Sentence(ConfirmDeleteProject), CallbackData: ConfirmDeleteProjectCallback(projectDir), StylePrimary: true}},
		{Button{Text: Sentence(Cancel), CallbackData: BackToProjectsCallback(), StylePrimary: false}},
	}
	return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Sentence(ConfirmDeleteProjectText), "", b.keyboard(rows))
}

// doDeleteProject carries out the confirmed whole deletion: the centre removes the project with every
// session record of it and unbinds the chats that worked in it - the centre's door, not a listing this
// bridge works out of. The answer word goes on the message the reader pressed on, and the control it
// leaves is the way back to the projects browser, because the manage submenu would name a project that
// no longer exists.
func (b *Bot) doDeleteProject(ctx context.Context, cb *telegram.TelegramCallbackQuery, projectDirOrIndex string) error {
	projectDir := b.resolveProjectID(projectDirOrIndex)
	removed, err := b.catalog.DeleteProject(projectDir)
	if err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Failure(FailedDeleteProject, err.Error()), "MarkdownV2", nil)
	}
	log.Printf("pibot: project %s deleted with %d session record(s)", projectDir, removed)
	// The reader asked on 2026-12-05 that the return to the project list happen on its own: the
	// browser is drawn on the message the deletion was confirmed on, the way the Back control drew it,
	// and the browser without the deleted project is the confirmation itself.
	return b.editToProjectList(ctx, cb, b.projectRoot())
}

// RegisterProject stores the project directory for a chat.
func (b *Bot) RegisterProject(ctx context.Context, chatID int64, dir string) error {
	return b.sessions.RememberChatSession(chatRef(chatID), dir)
}

// CurrentProject returns the registered project directory for a chat.
func (b *Bot) CurrentProject(chatID int64) string {
	if !b.agentWired() {
		return ""
	}
	return b.sessions.ChatWorkingDir(chatRef(chatID))
}

// splitCallbackData splits a callback payload into action and argument.
func splitCallbackData(data string) (string, string) {
	if idx := strings.Index(data, ":"); idx >= 0 {
		return data[:idx], data[idx+1:]
	}
	return data, ""
}

// registerAllowedUserFrom records the first seen Telegram user as the only
// allowed user when no explicit allowlist is configured. Remembering it in the
// runtime file is what makes it survive a restart, and only the configuration the
// daemon loaded from that file may write it there. A refusal that is the guard
// working - a configuration with no file of its own - is logged and does not abort
// the update: the value is still held for this process, and an update is never
// dropped over a write that was never allowed to happen.
func (b *Bot) registerAllowedUserFrom(userID int64) error {
	if b.cfg == nil || b.cfg.TelegramAllowedUserID > 0 {
		return nil
	}
	b.cfg.TelegramAllowedUserID = userID
	// Row 16.14 of layered-module-architecture: the settings file belongs to the wiring. The bridge
	// states the id it learned and asks for the write; a settings set that came from no file is logged
	// and the update still stands, which is what the same refusal meant before.
	if b.store == nil {
		log.Printf("pibot: allowed user %d remembered for this process only: %v", userID, ErrNoSettingsFile)
		return nil
	}
	if err := b.store.KeepAllowedUser(userID); err != nil {
		if errors.Is(err, ErrNoSettingsFile) {
			log.Printf("pibot: allowed user %d remembered for this process only: %v", userID, err)
			return nil
		}
		return err
	}
	return nil
}

// HandleStoppedGeneration handles the update about a user asking the bot to stop
// the generation of a streamed rich message draft - the stop button Telegram shows
// on a draft the bot streamed with can_stop. The request is resolved through the
// draft the bot chose an identifier for, because the reported chat identity is not
// always the chat the draft lives in, and only then is the run aborted through the
// same path /stop and the inline stop button take.
func (b *Bot) HandleStoppedGeneration(ctx context.Context, sg *telegram.MessageGenerationStopped) error {
	if sg == nil {
		return nil
	}
	chatID, ok := b.resolveStoppedChat(sg)
	if !ok {
		log.Printf("bot: stopped_message_generation (chat %d, draft %d) matches no tracked run; ignoring", sg.Chat.ID, sg.DraftID)
		return nil
	}
	// Agent runs only happen in private chats, like every other entry point. The
	// update carries no sender identity: it can only concern a draft this bot
	// streamed, which belongs to the chat whose run is being stopped.
	if sg.Chat.Type != "" && sg.Chat.Type != "private" {
		log.Printf("bot: stopped_message_generation ignored for non-private chat %d", chatID)
		return nil
	}
	b.lastChat = chatID
	return b.stopRun(ctx, chatID)
}

// resolveStoppedChat maps a stop request to the chat whose run owns the draft. It
// prefers the draft id the bot itself chose; then the reported chat when that chat
// has a tracked draft; then the only tracked draft when exactly one run is
// streaming, which covers the documented case where the update reports an identity
// that is not the chat the draft lives in. An unresolvable request touches no run.
func (b *Bot) resolveStoppedChat(sg *telegram.MessageGenerationStopped) (int64, bool) {
	b.draftMu.Lock()
	defer b.draftMu.Unlock()
	if sg.DraftID != 0 {
		for chatID, ds := range b.drafts {
			id, err := strconv.ParseInt(ds.DraftID, 10, 64)
			if err == nil && id == sg.DraftID {
				return chatID, true
			}
		}
	}
	if _, ok := b.drafts[sg.Chat.ID]; ok {
		return sg.Chat.ID, true
	}
	if len(b.drafts) == 1 {
		for chatID := range b.drafts {
			return chatID, true
		}
	}
	return 0, false
}

// markRunStopped records that the user stopped the run of a chat.
func (b *Bot) markRunStopped(chatID int64) {
	b.draftMu.Lock()
	if b.stoppedChats == nil {
		b.stoppedChats = map[int64]bool{}
	}
	b.stoppedChats[chatID] = true
	b.draftMu.Unlock()
}

// preserveStoppedRun delivers, silently, the run content the user had already seen in the draft but
// that no real message carries yet: the interim blocks still waiting in the 30-second buffer and the
// answer the draft is holding. The draft is dropped because sending any message makes it disappear
// anyway, which also keeps the aborted run's closing delivery from repeating what was just preserved.
//
// It answers whether anything of the draft actually reached the chat. The stop notice needs that fact:
// a reader who was watching a half-written answer has to be told it became a message, and a reader who
// was watching nothing must not be told about a draft that never existed.
func (b *Bot) preserveStoppedRun(ctx context.Context, chatID int64) (kept bool) {
	b.sendBufferIfActive(ctx, chatID)
	// In per-block cadence the 30-second buffer above holds nothing, so the streamed blocks of the run
	// reach the chat through the draft they were streamed in - which is what the reader's stop owes him:
	// the content he had already seen, kept.
	if b.chatWantsEachBlock(chatID) && b.deliverOpenDraft(ctx, chatID) {
		kept = true
	}
	b.draftMu.Lock()
	held := ""
	if ds := b.drafts[chatID]; ds != nil {
		held = ds.HeldAnswer
		delete(b.drafts, chatID)
	}
	b.draftMu.Unlock()
	if strings.TrimSpace(held) != "" {
		b.sendAnswerBlocks(ctx, chatID, held, false)
		return true
	}
	return kept
}

// stopRun is the single path every stop request takes, whoever asked for it: the
// /stop command, the inline stop button, or the stop button Telegram shows on a
// streamed rich message draft. It preserves what the user already saw, asks the agent to end the run,
// re-registers the contextual command set for the chat, and tells the chat that owns the run which of
// the four things its stop turned out to be.
//
// That line is the reason this change exists. A stop used to answer every request with one sentence
// claiming the work was stopping, and the reader of 2026-11-06 07:08 watched that line arrive five
// times while a run stood still for 4 min 18.7 s. What a stop may state is what this bridge holds: what
// it asked for, and what came back.
func (b *Bot) stopRun(ctx context.Context, chatID int64) error {
	// The run's own closing delivery arrives silently: the acknowledgement below is
	// this run's one notifying message.
	b.markRunStopped(chatID)
	// Row 2.2 of openspec/changes/a-cut-run-comes-back-on-its-own: a stop is the reader taking this
	// conversation out of the centre's hands. A continuation this bridge still owed from an earlier cut is
	// cancelled here, not spent later on work he has just told it to leave alone.
	if b.runs != nil && b.runs.ClearResumeOwed(chatRef(chatID)) {
		log.Printf("bot: stopRun chat=%d cancelled the continuation this conversation was owed", chatID)
	}
	// A draft disappears once the bot sends any message, so anything the user had
	// already seen in it becomes a real message before the abort.
	kept := b.preserveStoppedRun(ctx, chatID)

	fact := contract.RunStopFact{Outcome: contract.RunStopNothingInFlight, AnswerKept: kept}
	if b.agentWired() {
		cut := b.prompts.CutRun(ctx, chatRef(chatID), "the reader stopped the run")
		fact.Outcome = cut.Outcome
		fact.ParkedQuestions = cut.ParkedDialogs
		fact.Reason = cut.Reason
		if cut.Err != nil {
			// The journal keeps the agent's own reason, the chat gets the interface's sentence about it.
			// Two channels, one fact: the log is for whoever reads this daemon, the line is for its reader.
			log.Printf("bot: chat %d asked to stop its run, and the cut came back %s: %v", chatID, cut.Outcome, cut.Err)
		}
	} else {
		log.Printf("bot: chat %d asked to stop its run, and this bridge drives no agent to stop", chatID)
	}
	// The run may have registered agent commands through setMyCommands; restore the
	// contextual menu even when re-registration fails, because the reader still has to
	// be told what his stop did.
	if err := b.applyMenuCommands(ctx, chatID); err != nil {
		log.Printf("bot: stopRun re-register menu chat %d: %v", chatID, err)
	}

	notice := StopNotice(fact)
	if notice == "" {
		// An outcome this table has no word for is reported as the gap it is rather than papered over
		// with a sentence this interface never chose: the reader is owed the truth, and the log names the
		// outcome the table cannot spell.
		log.Printf("bot: chat %d: the stop outcome %q has no wording in the interface table", chatID, fact.Outcome)
		return fmt.Errorf("the interface has no wording for the stop outcome %q", fact.Outcome)
	}
	// SendNotifying: the run's one notifying message, so the reader always gets told
	// what his stop did — including the case where it stopped nothing.
	if loss := b.takeLossNotice(chatID); loss != "" {
		// The acknowledgement is this run's notifying message, so the loss line rides it and adds no second
		// notification (row 2.3 of name-what-a-refused-delivery-lost).
		notice = strings.TrimRight(notice, "\n") + "\n" + loss
	}
	return b.SendNotifying(ctx, chatID, notice, 0)
}

// statusLineFor builds the chat's statusline as its two regions. Both are empty
// when the chat's statusline is disabled or has nothing to render. Every element
// keeps the position its owner chose in the settings menu; only the shape of the
// region that carries them is fixed here: the header is a plain paragraph, never
// a heading block, because a small statusline line must not outshout the content
// under it, and the state label carries its state word, not a bare emoji.
// statusElementNames is the machine's own element order, in the strings this function addresses elements by.
// It is built from the manager's canonical list rather than spelled out here, because a list kept twice is a
// list where a new element can be left out of the line while its settings row appears - which is exactly the
// part the reader would notice first.
func statusElementNames() []string {
	held := manager.StatusElements()
	names := make([]string, 0, len(held))
	for _, el := range held {
		names = append(names, string(el))
	}
	return names
}

func statusLineFor(ctx context.Context, b *Bot, chatID int64) StatusLineParts {
	var parts StatusLineParts
	if !b.agentWired() {
		return parts
	}
	settings, answered := b.statusSettings(ctx, chatID)
	if !answered || !settings.Enabled {
		return parts
	}
	state, err := b.prompts.RunState(ctx, chatRef(chatID))
	if err != nil || state == "" {
		state = "idle"
	}
	project := b.sessions.ChatWorkingDir(chatRef(chatID))
	name := ProjectName(project)
	if name == "" {
		name = project
	}

	// Parts are any: a run state the settings name a custom emoji for travels as a custom emoji run,
	// every other part is plain text (row 2.2 of telegram-rich-surfaces).
	headerParts := []any{}
	footerParts := []any{}

	// The work state is asked for once per message, and only if this chat shows an element that needs it. It
	// is never carried over from the previous message: a row closed mid-run moves the figure on the next
	// block, and a figure the reader was told twice is a figure they stop believing. A project whose planning
	// state cannot be read costs these two elements and nothing else, and the line says so in the log rather
	// than drawing a number it did not read.
	var workRead *manager.WorkChange
	workAsked := false
	changeWork := func() *manager.WorkChange {
		if workAsked {
			return workRead
		}
		workAsked = true
		if b.work == nil {
			log.Printf("pibot: chat %d shows a status line part about the project's work and this bridge holds no work door; the two parts stay out of the line", chatID)
			return nil
		}
		answer, err := b.work.ChatWork(ctx, chatRef(chatID))
		if err != nil {
			log.Printf("pibot: the planning state of chat %d's project could not be read, so its status line carries no change part: %v", chatID, err)
			return nil
		}
		if answer.None || answer.Several || answer.Change.Name == "" {
			// Several open changes with nothing naming one: no change is this chat's work until the record
			// says which one, and a status line that guessed would be a claim about work that is not happening.
			return nil
		}
		workRead = &answer.Change
		return workRead
	}

	for _, element := range statusElementNames() {
		visible := statusElementVisible(settings, element)
		if !visible {
			continue
		}
		pos := statusElementPosition(settings, element)
		// part is any: plain text for every element but the state cue, which the settings may name a
		// custom emoji for (row 2.2 of telegram-rich-surfaces).
		var part any
		switch element {
		case "state":
			if visible {
				// The icon alone. The reader asked for the word to go on 2026-11-10 («remove the verbal status from the status
				// as well; icons and time are quite enough»): this line sits under every
				// message of a run, so a state it spells out is a state read twice. The /status answer
				// keeps its words - a command the reader asked by name answers in words. The settings
				// may name a custom emoji for the state: the cue then travels as that sticker, carrying
				// the plain emoji as its alternative text (row 2.2 of telegram-rich-surfaces).
				part = any(StatusEmoji(state))
				if b.cfg != nil && b.cfg.StatusCueEmoji[state] != "" {
					part = map[string]any{
						"type":             "custom_emoji",
						"custom_emoji_id":  b.cfg.StatusCueEmoji[state],
						"alternative_text": StatusEmoji(state),
					}
				}
			}
		case "project":
			if visible && name != "" {
				part = name
			}
		case "context":
			ctxTokens, ctxWindow, ctxPercent, usageErr := b.usage.SessionUsage(chatRef(chatID))
			if usageErr != nil {
				log.Printf("pibot: the centre could not answer chat %d's context window, so the status line carries no context part: %v", chatID, usageErr)
			}
			if visible && ctxWindow > 0 {
				if ctxPercent > 0 {
					part = fmt.Sprintf("%.0f%% ctx", ctxPercent)
				} else if ctxTokens > 0 {
					part = strconv.Itoa(ctxTokens) + "/" + strconv.Itoa(ctxWindow) + "ctx"
				}
			}
		case "tokens":
			inTok, outTok, total, tokenErr := b.usage.SessionTokenUse(chatRef(chatID))
			if tokenErr != nil {
				log.Printf("pibot: the centre could not answer chat %d's token figures, so the status line carries no token part: %v", chatID, tokenErr)
			}
			if visible && total > 0 {
				if inTok > 0 && outTok > 0 {
					part = strconv.Itoa(inTok) + ":" + strconv.Itoa(outTok) + "tok"
				} else {
					part = strconv.Itoa(total) + "tok"
				}
			}
		case "session":
			part = b.catalog.ChatSessionTitle(chatRef(chatID))
		case "change":
			if change := changeWork(); change != nil {
				part = change.Name
			}
		case "progress":
			// A change with no checklist answers its name and no share: "0/0 rows" is not a figure a reader
			// can act on, and it is not a share of anything.
			if change := changeWork(); change != nil && change.HasChecklist && change.Total > 0 {
				part = StatusLineProgress(change.Closed, change.Total)
			}
		case "published":
			// What an extension published for this chat, read when the message is composed. Every key the chat
			// holds is joined into one part in the order the keys sort: a reader configuring this element cannot
			// name the keys an extension chose, so one element is the setting he can actually reach.
			if b.published != nil {
				held, publishedErr := b.published.PublishedStatus(ctx, chatRef(chatID))
				if publishedErr != nil {
					log.Printf("pibot: the centre could not answer chat %d's published status, so the status line carries no published part: %v", chatID, publishedErr)
				}
				if len(held) > 0 {
					texts := make([]string, 0, len(held))
					for _, one := range held {
						texts = append(texts, one.Text)
					}
					part = strings.Join(texts, " - ")
				}
			}
		}
		// An element that stayed unset is nil; an element whose text is empty adds nothing.
		if part == nil {
			continue
		}
		if text, isText := part.(string); isText && text == "" {
			continue
		}
		if pos == "header" {
			headerParts = append(headerParts, part)
		} else {
			footerParts = append(footerParts, part)
		}
	}

	if len(headerParts) > 0 {
		parts.Header = []map[string]any{
			RichBlockParagraph(statusPartsRich(headerParts)),
			RichBlockDivider(),
		}
	}
	// The run's own word about the reader's last message (rows 3.1-3.2 of reader-text-steers-the-run, and D5
	// there: the reader is told once, in the run's own line). The centre answered which of the two happened;
	// this package owns the word for it, and nothing is said when the chat has nothing in flight. The footer
	// is never created for the sake of this word either - a chat that put every element in its header keeps
	// having no footer, which is what its own settings say (statusline-element-placement).
	if len(footerParts) > 0 {
		if arrival := b.prompts.LastPromptArrival(ctx, chatRef(chatID)); arrival != manager.ArrivalNone {
			footerParts = append(footerParts, StatuslineArrival(arrival == manager.ArrivalJoined))
		}
	}
	if len(footerParts) > 0 {
		parts.Footer = []map[string]any{RichBlockFooter(statusPartsRich(footerParts))}
	}
	return parts
}

// statusPartsRich joins the parts of one statusline region into rich text: all-text parts join as plain
// text as today, and a part that is a run - a custom emoji cue the settings name - rides as a run in the
// sequence with the separator between parts (row 2.2 of telegram-rich-surfaces).
func statusPartsRich(parts []any) any {
	allText := true
	for _, p := range parts {
		if _, ok := p.(string); !ok {
			allText = false
			break
		}
	}
	if allText {
		texts := make([]string, 0, len(parts))
		for _, p := range parts {
			texts = append(texts, p.(string))
		}
		return RichText(strings.Join(texts, " · "))
	}
	seq := make([]any, 0, len(parts)*2)
	for i, p := range parts {
		if i > 0 {
			seq = append(seq, " · ")
		}
		seq = append(seq, p)
	}
	return seq
}

// serviceStatusMessage builds the boot report the service sends its user when it comes up
// (change the-boot-report-carries-service-version): the service version, the working directory,
// and the current project with its path - and nothing else. The project is the one the reader's
// chat is bound to, the reading the bindings already answer for every other report of this
// bridge; a chat bound to no project is told none, and no project is invented for the report.
func (b *Bot) serviceStatusMessage() string {
	project := ""
	if b.agentWired() {
		project = b.sessions.ChatWorkingDir(chatRef(b.cfg.TelegramAllowedUserID))
	}
	return serviceStatusText(build.Version, b.cfg.WorkingDir, project)
}

// serviceStatusText is the pure half of the boot report: the version, the working directory and
// the project path arrive as they are, and the report leaves as text. A version no build stamped
// ("dev") is said as the report's own fact that it carries no stamp - the Go toolchain's version
// is never named as the service's, which is what the report carried before this change.
func serviceStatusText(version, workingDir, project string) string {
	versionLine := version
	if version == "" || version == "dev" {
		versionLine = "none (unstamped build)"
	}
	projectLine := "Project: none"
	if project != "" {
		projectLine = "Project: " + ProjectName(project) + " (" + project + ")"
	}
	return fmt.Sprintf("🤖 pibot service online\nVersion: %s\nWorking dir: %s\n%s",
		versionLine, workingDir, projectLine)
}

// sendBootStatus sends the service status message to the configured user. It is
// called once after the bot service initializes on boot; it skips when no user
// is registered (telegramAllowedUserId == 0).
func (b *Bot) sendBootStatus(ctx context.Context) error {
	return b.SendStatus(ctx)
}

// SendStatus sends the service status message to the configured user. It is
// called on boot and before systemd-triggered shutdown; it skips when no user
// is registered (telegramAllowedUserId == 0).
func (b *Bot) SendStatus(ctx context.Context) error {
	if b.cfg.TelegramAllowedUserID <= 0 {
		return nil
	}
	msg := b.serviceStatusMessage()
	return b.Send(ctx, b.cfg.TelegramAllowedUserID, msg)
}

func (b *Bot) HandleUpdate(ctx context.Context, u *telegram.TelegramUpdate) error {
	if u == nil {
		return nil
	}
	if u.Callback != nil {
		return b.HandleCallbackQuery(ctx, u.Callback)
	}
	if u.StoppedGeneration != nil {
		return b.HandleStoppedGeneration(ctx, u.StoppedGeneration)
	}
	msg := u.Message
	if msg == nil {
		msg = u.EditedMessage
	}
	if msg == nil {
		return nil
	}
	if b.cfg.TelegramAllowedUserID > 0 && (msg.From == nil || msg.From.ID != b.cfg.TelegramAllowedUserID) {
		return nil
	}
	if msg.Chat.Type != "private" {
		return nil
	}
	if b.cfg.TelegramAllowedUserID <= 0 && msg.From != nil {
		if err := b.registerAllowedUserFrom(msg.From.ID); err != nil {
			return err
		}
	}
	b.draftMu.Lock()
	known := b.lastChat != 0
	b.lastChat = msg.Chat.ID
	b.draftMu.Unlock()
	if !known {
		// No chat seen yet: defer contextual command registration until the
		// first message arrives.
		if err := b.applyMenuCommands(ctx, msg.Chat.ID); err != nil {
			return err
		}
	}
	// Handle pending dir name for "create new dir" before command parsing.
	b.pendingDirMu.Lock()
	parent := b.pendingDirName[msg.Chat.ID]
	delete(b.pendingDirName, msg.Chat.ID)
	b.pendingDirMu.Unlock()
	if parent != "" {
		name := strings.TrimSpace(msg.Text)
		if name == "" {
			return b.Send(ctx, msg.Chat.ID, "Please provide a directory name.")
		}
		newDir := filepath.Join(parent, name)
		if err := os.Mkdir(newDir, 0o755); err != nil {
			return b.Send(ctx, msg.Chat.ID, Failure(FailedCreateDirectory, err.Error()))
		}
		if err := b.RegisterProject(ctx, msg.Chat.ID, newDir); err != nil {
			return b.Send(ctx, msg.Chat.ID, Failure(FailedRegisterProject, err.Error()))
		}
		if err := b.sessions.ReattachChatSession(ctx, chatRef(msg.Chat.ID), newDir); err != nil {
			return b.Send(ctx, msg.Chat.ID, Failure(FailedReattach, err.Error()))
		}
		if err := b.applyMenuCommands(ctx, msg.Chat.ID); err != nil {
			return err
		}
		return b.Send(ctx, msg.Chat.ID, "Project registered: "+newDir)
	}
	cmd, args := parseCommand(msg.Text)
	switch cmd {
	case rebootCommandName:
		// The emergency restart door, handled here by the bridge: a run must not be able to bring its
		// own host down. /reboot cuts the run in flight and asks the door in the same pass.
		return b.handleRebootCommand(ctx, msg.Chat.ID)
	case "start":
		text := startMenuText(b.CurrentProject(msg.Chat.ID))
		err := b.SendRichMenu(ctx, msg.Chat.ID, text, b.StartScreenRows(msg.Chat.ID))
		if err != nil {
			log.Printf("pibot: /start SendRichMenu ERROR: %v", err)
			return b.Send(ctx, msg.Chat.ID, text+"\n[ERROR: "+err.Error()+"]")
		}
		return nil
	case "new":
		dir := b.CurrentProject(msg.Chat.ID)
		if dir == "" {
			dir = b.cfg.WorkingDir
		}
		if err := b.sessions.NewChatSession(ctx, chatRef(msg.Chat.ID), dir); err != nil {
			return b.Send(ctx, msg.Chat.ID, Failure(FailedCreateNewSession, err.Error()))
		}
		if err := b.applyMenuCommands(ctx, msg.Chat.ID); err != nil {
			return err
		}
		return b.Send(ctx, msg.Chat.ID, "New session created.")
	case "detach":
		if err := b.Detach(ctx, msg.Chat.ID); err != nil {
			return err
		}
		return b.Send(ctx, msg.Chat.ID, "Session detached.")
	case "stop":
		return b.stopRun(ctx, msg.Chat.ID)
	case "compact":
		if err := b.prompts.CompactRun(ctx, chatRef(msg.Chat.ID), "Compact context"); err != nil {
			return err
		}
		return b.Send(ctx, msg.Chat.ID, "Compaction started.")
	case "thinking":
		return b.handleThinkingCommand(ctx, msg.Chat.ID, args)
	case "name":
		// Row 13.4, the reader door of the naming rule the Master picked («give names to the sessions, which the agent
		// names»). A session button is built by sessionLabel as a time plus the first message of that session cut
		// to 44 characters, and a first message in this project is so often harness text (the measured journal
		// window carried 🏁 27 times and 🧠 20 times) that the reader reads emoji instead of a session. A name is
		// what fixes it: the record already carries one (session_info entries, read back by parseSessionMeta), the
		// label already prefers it, and only the door was missing. The name is put on the session by the agent that
		// is live in it - the centre refuses to write a name into a finished record - and "-" is the word that
		// clears one, because an empty argument is what the reader needs to ask what the name is.
		if len(args) == 0 {
			if current := b.naming.ChatSessionName(chatRef(msg.Chat.ID)); current != "" {
				return b.Send(ctx, msg.Chat.ID, "This session is named: "+current+"\n/name <name> renames it, /name - clears the name.")
			}
			return b.Send(ctx, msg.Chat.ID, "This session has no name. /name <name> gives it one, /name - clears it.")
		}
		asked := strings.Join(args, " ")
		if asked == "-" {
			asked = ""
		}
		if _, err := b.naming.NameChatSession(ctx, chatRef(msg.Chat.ID), asked); err != nil {
			return b.Send(ctx, msg.Chat.ID, "Cannot name this session: "+err.Error())
		}
		if asked == "" {
			return b.Send(ctx, msg.Chat.ID, "Session name cleared.")
		}
		return b.Send(ctx, msg.Chat.ID, "Session named: "+asked)
	case "dir":
		if len(args) == 0 {
			return b.Send(ctx, msg.Chat.ID, "Usage: /dir <path>")
		}
		if err := b.sessions.SetChatSessionDir(ctx, chatRef(msg.Chat.ID), args[0]); err != nil {
			return err
		}
		return b.Send(ctx, msg.Chat.ID, "Working directory changed.")
	case "files":
		// The reader's door to his own project (row 2.1 of files-travel-between-the-chat-and-the-project). It
		// is the bridge's own command, so it is answered here and never handed to a run. A chat working in no
		// project is answered with that fact (row 2.3), which is the one thing about its state the reader can act on.
		dir := b.CurrentProject(msg.Chat.ID)
		if dir == "" {
			return b.Send(ctx, msg.Chat.ID, Sentence(FileNoProject))
		}
		return b.SendFileListing(ctx, msg.Chat.ID, dir, nil)
	case "logs":
		return b.HandleLogs(ctx, msg)
	default:
		return b.HandlePrompt(ctx, msg)
	}
}

// HandleLogs answers /logs with the tail of the pibot log file.
func (b *Bot) HandleLogs(ctx context.Context, msg *telegram.TelegramMessage) error {
	const maxLines = 50
	data, err := os.ReadFile(b.cfg.LogFile)
	if err != nil {
		return b.Send(ctx, msg.Chat.ID, Failure(FailedReadLogFile, err.Error()))
	}
	lines := strings.Split(string(data), "\n")
	var kept []string
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.TrimSpace(lines[i]) == "" {
			continue
		}
		kept = append([]string{lines[i]}, kept...)
		if len(kept) >= maxLines {
			break
		}
	}
	if len(kept) == 0 {
		return b.Send(ctx, msg.Chat.ID, "Log file is empty.")
	}
	return b.Send(ctx, msg.Chat.ID, strings.Join(kept, "\n"))
}

func parseCommand(text string) (string, []string) {
	text = strings.TrimSpace(text)
	if !strings.HasPrefix(text, "/") {
		return "", nil
	}
	parts := strings.SplitN(text, " ", 2)
	name := strings.TrimPrefix(strings.SplitN(parts[0], "@", 2)[0], "/")
	if len(parts) < 2 {
		return name, nil
	}
	return name, strings.Split(parts[1], ",")
}

func (b *Bot) HandlePrompt(ctx context.Context, msg *telegram.TelegramMessage) error {
	text := msg.Text
	if strings.TrimSpace(text) == "" {
		text = msg.Caption
	}
	if strings.TrimSpace(text) == "" {
		return b.Send(ctx, msg.Chat.ID, "Empty message. Send text or photo.")
	}
	images, attachments := b.Extract(ctx, msg)
	if msg.ReplyToMessage != nil {
		rtImages, rtAttachments := b.Extract(ctx, msg.ReplyToMessage)
		images = append(images, rtImages...)
		attachments = append(attachments, rtAttachments...)
		quote := b.ReplyQuote(msg.ReplyToMessage)
		if quote != "" {
			text += quote
		}
	}
	// Which project this prompt runs in is the centre's decision, made from the bindings it holds and the
	// deployment default the root stated: the bridge used to carry its own copy of that default, and this is
	// the site that stopped carrying it (row 1.4 of the-bridge-asks-the-centre-where-it-asks-the-orchestration).
	// A message the chat sends while a text question is open is the answer to that question, not a new
	// prompt (row 3.3). This is checked before the run is opened on the record, so a chat is never
	// recorded as having a run that no prompt ever started.
	if b.takeTextQuestionAnswer(ctx, msg.Chat.ID, text, len(images) > 0 || len(attachments) > 0) {
		return nil
	}
	// The reader's words travel to the agent side exactly as he wrote them (row 2.2 of
	// the-bridge-stops-translating-in-both-directions): this bridge runs no translation service, and no step at
	// this door rewrites his prose or a command or a lone word.
	// The run is on the record before the prompt leaves the bridge: from this moment
	// there is a durable fact that this chat has a run which has not reported its end,
	// which is what lets a restarted bridge act on it instead of guessing.
	b.runs.OpenRun(chatRef(msg.Chat.ID), b.catalog.ChatSessionPath(chatRef(msg.Chat.ID)))

	manager.Trace(ctx, msg.Chat.ID, "dispatch", text)
	// The id of the message is recorded before the prompt leaves, and stands until a newer message of his
	// replaces it: whether the text joined the run in flight or the centre's park, it reached this bridge,
	// and that is the rule he named (design decision 3).
	b.noteReaderMessage(msg.Chat.ID, msg.ID)
	if err := b.prompts.SendPrompt(ctx, chatRef(msg.Chat.ID), text, images, attachments); err != nil {
		b.runs.CloseRun(chatRef(msg.Chat.ID))
		return b.Send(ctx, msg.Chat.ID, Failure(FailedSendPrompt, err.Error()))
	}
	// Name the session the harness runs this chat in. The bridge carries it as an
	// opaque reference and never opens the file it points at.
	b.runs.SetSession(chatRef(msg.Chat.ID), b.catalog.ChatSessionPath(chatRef(msg.Chat.ID)))
	return nil
}

// ReplyQuote builds the quoted text block for a replied-to message.
// - Has text: "\n\n```\n" + text + "\n```\n", preserving newlines.
// - Has photo: "\n\n> [quoted photo]".
// - Has document: "\n\n> [quoted document: <filename>]".
// Returns "" when there is no quote to add.
func (b *Bot) ReplyQuote(msg *telegram.TelegramMessage) string {
	if msg.Text != "" {
		return "\n\n```\n" + msg.Text + "\n```\n"
	}
	if len(msg.Photo) > 0 {
		return "\n\n> [quoted photo]"
	}
	if msg.Document != nil {
		name := msg.Document.FileName
		if name == "" {
			name = "document"
		}
		return "\n\n> [quoted document: " + name + "]"
	}
	return ""
}

func (b *Bot) Extract(ctx context.Context, msg *telegram.TelegramMessage) ([]agent.Image, []string) {
	var images []agent.Image
	var attachments []string
	if len(msg.Photo) > 0 {
		size := msg.Photo[0]
		for _, p := range msg.Photo {
			if p.FileID != "" {
				size = p
			}
		}
		path := filepath.Join(b.cfg.TempDir, "photos", size.FileID+".jpg")
		switch data, readErr := func() ([]byte, error) {
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				return nil, err
			}
			if err := b.tg.DownloadFile(ctx, size.FileID, path); err != nil {
				return nil, err
			}
			return os.ReadFile(path)
		}(); {
		case readErr != nil:
			// The photo is lost, and it is lost alone. Answering here with an early return used to drop the
			// document of the same message too, and to drop it in silence (row 5.1 of
			// files-travel-between-the-chat-and-the-project).
			b.nameLostAttachment(ctx, msg.Chat.ID, "photo", size.FileID, "", path, readErr)
		default:
			// The bytes travel as the generalized agent's own image; which shape the agent's protocol wants is
			// that side's affair (row 16.5 of layered-module-architecture).
			images = append(images, agent.Image{Bytes: data, MimeType: "image/jpeg"})
			attachments = append(attachments, path)
		}
	}
	if msg.Document != nil && msg.Document.FileID != "" {
		// The temporary file carries the name the sender wrote, so the agent and the reader meet the
		// document under the name they already know (row 4.1). Only its last element is taken: a sender can
		// write "../x" into a file_name, and this name lands inside the bridge's own tree. The fileID names
		// the directory above it, so two messages whose sender wrote the same name keep two files. What makes
		// a name into one usable file name is row 4.3's question.
		name := filepath.Base(msg.Document.FileName)
		if name == "." || name == "/" || name == "" {
			ext := "bin"
			if msg.Document.MimeType != "" {
				ext = strings.ReplaceAll(msg.Document.MimeType, "/", "_")
			}
			name = msg.Document.FileID + "." + ext
		}
		path := filepath.Join(b.cfg.TempDir, "attachments", msg.Document.FileID, name)
		// One control goes under the document itself, before this download is tried (row 4.2 of
		// files-travel-between-the-chat-and-the-project). Whether the file the reader sent joins his project is his
		// decision, and a control that appears only when the download happened would leave him a document he cannot
		// place whenever it did not: the press downloads the document again and names the reason if it fails.
		key := b.landingDocs().KeyFor(LandingDoc{chatID: msg.Chat.ID, fileID: msg.Document.FileID, written: msg.Document.FileName})
		b.offerDocumentLanding(ctx, msg, key, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			b.nameLostAttachment(ctx, msg.Chat.ID, "document", msg.Document.FileID, name, path, err)
		} else if err := b.tg.DownloadFile(ctx, msg.Document.FileID, path); err != nil {
			b.nameLostAttachment(ctx, msg.Chat.ID, "document", msg.Document.FileID, name, path, err)
		} else {
			attachments = append(attachments, path)
		}
	}
	return images, attachments
}

// nameLostAttachment tells the chat which attachment did not arrive, and writes the same fact where the chat can
// be read back later. Row 5.1 of files-travel-between-the-chat-and-the-project. The reason travels in the words
// the transport gave, because a file refused for its size and a file lost on the way are different facts for the
// reader, and different facts in the journal.
//
// The naming happens here rather than in the caller of Extract, because a lost attachment is not a fact a caller
// can act on: telling the reader is the action, and the words he is told in belong to this layer. The journal
// line carries the size of the path and the fileID beside the name, which is what a later reading of the chat
// needs to tell one lost attachment from another.
func (b *Bot) nameLostAttachment(ctx context.Context, chatID int64, kind, fileID, name, path string, cause error) {
	var sentence string
	if kind == "photo" {
		sentence = fmt.Sprintf(Sentence(FilePhotoLost), cause.Error())
	} else {
		sentence = fmt.Sprintf(Sentence(FileDocumentLost), name, cause.Error())
	}
	log.Printf("pibot: attachment lost chat=%d kind=%s fileid=%q name=%q path=%q: %v", chatID, kind, fileID, name, path, cause)
	if err := b.Send(ctx, chatID, sentence); err != nil {
		log.Printf("pibot: the loss of attachment %q (kind %s) was never told to chat %d: %v", name, kind, chatID, err)
	}
}

// StreamStartHandler creates the Telegram rich-message draft for a run. It
// records the draft state and shows a "thinking" placeholder so the chat knows
// the agent is working. The draft id is unique per run.
//
// Drafts only work in private chats, so this path is private-only by
// construction: the message handler rejects non-private chats before a run is
// ever started, and the nil/zero chat id below is a defensive guard.
func (b *Bot) StreamStartHandler(ctx context.Context, chatID int64) {
	if chatID <= 0 {
		return
	}
	b.draftMu.Lock()
	if b.drafts == nil {
		b.drafts = map[int64]*Draft{}
	}
	blocks := statusLineFor(ctx, b, chatID).Compose([]map[string]any{ThinkingBlock()})
	ds := &Draft{DraftID: b.newDraftID(), Blocks: blocks, LastUpdated: time.Now()}
	b.drafts[chatID] = ds
	// A fresh run follows the normal notification policy again.
	delete(b.stoppedChats, chatID)
	b.draftMu.Unlock()
	// A new run's account of what its transport refused starts clean, before its first block arrives.
	b.clearLoss(chatID)

	// A run in flight is a fact the centre holds from the moment the run starts, and the buffer
	// window is the bridge's own cadence: two different things, stated in two different places.
	b.deliveryWindows.Set(contract.ConversationIDFromInt64(chatID), true)
	b.bufferMu.Lock()
	if b.bufferStates == nil {
		b.bufferStates = map[int64]*BufferWindow{}
	}
	b.bufferStates[chatID] = &BufferWindow{WindowStart: time.Now(), Deliveries: NewInterimDelivery()}
	b.bufferMu.Unlock()

	// A run starting is the moment the agent is certainly there with its tools and
	// skills known, which is later than the contextual menu was first registered.
	// Re-apply the menu here so the agent's commands reach Telegram instead of the
	// menu staying at the set it resolved before any agent process existed. The
	// resolved-list dedupe in applyMenuCommands keeps this from re-registering an
	// identical menu on every run.
	if err := b.applyMenuCommands(ctx, chatID); err != nil {
		log.Printf("bot: stream start menu chat %d: %v", chatID, err)
	}

	// Show the typing indicator while the agent processes, before the first
	// stream block or draft is emitted. It is cleared in StreamUpdateHandler
	// when the first block is delivered, and in StreamFinaliseHandler /
	// StreamErrorHandler when the run completes or errors.
	if err := b.tg.SendChatAction(ctx, chatID, "typing"); err != nil {
		log.Printf("bot: sendChatAction typing start chat %d: %v", chatID, err)
	}

	if err := b.saveDraft(ctx, chatID, ds, true); err != nil {
		log.Printf("bot: sendRichMessageDraft start chat %d: %v", chatID, err)
	}
}

// StreamUpdateHandler delivers one interim stream block to the chat as its own
// rich message, immediately and silently: the block is finalised (thinking) or
// emitted (tool action, heading) and sent right away through sendRichMessage with
// notifications disabled, so the user sees each thought and each tool as it happens
// without a notification. The final answer is delivered separately by
// StreamFinaliseHandler as the notifying final message.
// openRunRecordForStream writes the run journal's open-run record for a chat whose run the output bus just
// announced, when no door has written one. The session reference is filled in from the catalog when it is known
// and left empty otherwise; SetSession names it later, which is what that method exists for.
func (b *Bot) openRunRecordForStream(chatID int64) {
	if b.runs == nil || b.runs.Path() == "" {
		return
	}
	if b.runs.HasOpenRun(chatRef(chatID)) {
		return
	}
	sessionRef := ""
	if b.catalog != nil {
		sessionRef = b.catalog.ChatSessionPath(chatRef(chatID))
	}
	b.runs.OpenRun(chatRef(chatID), sessionRef)
	log.Printf("bot: the run journal opens a record for chat %d at its run start: no door wrote one (session=%q)", chatID, sessionRef)
}

// reopenLiveView opens a draft again for a chat whose run the journal still counts as open, so that a block or an
// ending of a run that is working is never dropped on the assumption that its draft was closed by a finalise. A
// chat with no open record keeps the reading the old comment stated: its run finalised, and this event is late.
func (b *Bot) reopenLiveView(ctx context.Context, chatID int64, what string) bool {
	// The journal is asked directly and not through chatHoldsAnOpenRun: that helper answers "open" when this
	// bridge was handed no journal at all, which is a fair answer for the replay pass and a wrong one here -
	// with no record to read, a late event stays the late event it always was.
	if b.runs == nil || b.runs.Path() == "" || !b.runs.HasOpenRun(chatRef(chatID)) {
		return false
	}
	log.Printf("bot: %s arrives for chat %d with no open draft while the journal counts its run open: the live view is opened again", what, chatID)
	b.StreamStartHandler(ctx, chatID)
	b.draftMu.Lock()
	open := b.drafts[chatID] != nil
	b.draftMu.Unlock()
	return open
}

// StreamGrowthHandler shows the growth of an open thought in the chat's live draft: the raw text the
// centre carried rides the draft as the thinking block's own rendering while the block is still being
// written. The growth mints nothing the history owes - no buffer block, no batch block, no delivery
// ordinal - and the finished block replaces the tail when it arrives. The centre has already asked the
// detail level whether this chat is shown reasoning at all: a growth that crosses here is a growth the
// reader is owed.
func (b *Bot) StreamGrowthHandler(ctx context.Context, chatID int64, text string) {
	if strings.TrimSpace(text) == "" {
		return
	}
	b.draftMu.Lock()
	ds := b.drafts[chatID]
	b.draftMu.Unlock()
	if ds == nil {
		if !b.reopenLiveView(ctx, chatID, "the growth of a thought") {
			return
		}
		b.draftMu.Lock()
		ds = b.drafts[chatID]
		b.draftMu.Unlock()
		if ds == nil {
			return
		}
	}
	rendered, ok := StreamBlock("thinking", text, richTextLimit)
	if !ok {
		return
	}
	b.draftMu.Lock()
	if nd := b.drafts[chatID]; nd != nil {
		nd.Growth = rendered
		nd.LastUpdated = time.Now()
		ds = nd
	}
	b.draftMu.Unlock()
	if err := b.saveDraft(ctx, chatID, ds, true); err != nil {
		log.Printf("bot: saveDraft growth chat %d: %v", chatID, err)
	}
}

func (b *Bot) StreamUpdateHandler(ctx context.Context, chatID int64, block *contract.Block) {
	if block == nil {
		return
	}
	b.draftMu.Lock()
	ds := b.drafts[chatID]
	held := ""
	if ds != nil {
		held = ds.HeldAnswer
	}
	b.draftMu.Unlock()
	if ds == nil {
		// The comment that stood here read "Ignore updates after the run already finalised (draft gone)". That
		// is the case only when no run of this chat is open: measured 2026-11-16, blocks went on arriving for a
		// live run from 11:47:38 to 11:52:47 with its draft closed, and no send of any kind followed them.
		if !b.reopenLiveView(ctx, chatID, "a block of the run") {
			return
		}
		b.draftMu.Lock()
		ds = b.drafts[chatID]
		if ds != nil {
			held = ds.HeldAnswer
		}
		b.draftMu.Unlock()
		if ds == nil {
			return
		}
	}
	// How this chat wants its run delivered is read once, at the door the block arrives at. A tap on the
	// setting therefore takes effect with the next block, and a run in flight is never renegotiated in
	// the middle of what it is delivering.
	eachBlock := b.chatWantsEachBlock(chatID)
	var stream map[string]any
	var ok bool
	// harnessWhole is set when an answer-kind block is nothing but a harness tool call written as
	// text. It is working text and must never be held or delivered as an answer.
	harnessWhole := false
	if block.Kind == contract.BlockAnswer {
		harnessWhole = harnessCallIsWhole(strings.TrimSpace(block.Text))
	}
	// proseStream is the buffer's exclusion decision: it is made from the content
	// KIND the manager produced, which is known before anything is rendered, and
	// never from the rendered text of a block.
	proseStream := false
	switch block.Kind {
	case contract.BlockToolCall:
		stream, ok = ToolStreamBlock(block)
	case contract.BlockThinking, contract.BlockHeading, contract.BlockReport:
		tag, text := StreamTagForBlock(block)
		if tag == "" {
			ok = false
			stream = nil
		} else {
			stream, ok = StreamBlock(tag, text, richTextLimit)
		}
	case contract.BlockAnswer:
		answerText := strings.TrimSpace(block.Text)
		switch {
		case answerText == "":
			ok = false
			stream = nil
		case harnessWhole:
			// The harness sometimes writes a tool call into the streamed text instead of
			// reporting it as a tool-call event. It is working text, never an answer: as
			// prose it reached the reader as a 💬 paragraph of tags with a status footer,
			// which read as the run finalising in the middle of a run - the defect the
			// Master reported repeatedly, last on 2026-11-03 ("again a tool_call as
			// finalization", wire message 16986). It is shown as an action instead.
			stream, ok = harnessCallActionBlock(answerText), true
		default:
			if stripped, named := harnessCallStrip(answerText); named {
				// A call written inside a paragraph: the reader is never shown the tags,
				// and the naming is recorded in the log so the action is not invisible.
				log.Printf("bot: harness tool call written inside prose chat %d: %s", chatID, strings.Join(harnessCallNames(answerText), ", "))
				stream, ok = ProseStreamBlock(stripped), true
				proseStream = true
			} else {
				stream, ok = ProseStreamBlock(answerText), true
				proseStream = true
			}
		}
	}
	if !ok || stream == nil {
		// Fallback: prose/paragraph-style blocks that are not thinking/tool/report
		// heading still carry agent text. As far as the vocabulary is concerned they
		// are prose, so they get the prose marker from the same mint point and
		// stream to the draft.
		text := strings.TrimSpace(block.Text)
		if text != "" {
			stream, ok = ProseStreamBlock(text), true
			proseStream = true
		}
	}
	if !ok || stream == nil {
		return
	}
	if block.Kind == contract.BlockAnswer && !harnessWhole {
		// An answer is only proven to be mid-run when the agent answers AGAIN
		// later in the same run. So the previously held answer is released now —
		// stop the draft stream, flush the buffer, deliver the held answer
		// silently — and the newest answer becomes the held one. The held answer
		// is what finalise delivers as the run's single notifying final message,
		// which keeps the run's final answer out of every interim message and
		// removes the duplicate final message.
		text := strings.TrimSpace(block.Text)
		if text == "" {
			return
		}
		if held != "" {
			// The same answer text arriving twice is one answer the engine handed twice - the
			// completed block and the message that closed the turn - not a second answer that
			// proved the first one mid-run. Released as interim it would be followed by a final
			// delivery the suppression then reads as already delivered, and the chat keeps an
			// interim message holding working blocks as the run's last word. It stays held, so
			// the run closes with its answer as the run's own notifying message.
			if strings.TrimSpace(held) == text {
				return
			}
			b.closeAndRestartDraft(ctx, chatID)
			b.sendBufferIfActive(ctx, chatID)
			b.sendAnswerBlocks(ctx, chatID, held, false)
		}
		b.draftMu.Lock()
		if nd := b.drafts[chatID]; nd != nil {
			nd.HeldAnswer = text
			if held != "" {
				nd.LiveAnswer = held
			}
		}
		b.draftMu.Unlock()
		return
	}
	// Stream all blocks in ONE message: append the block to the draft and update
	// the draft incrementally so the user sees the run accumulate in a single
	// message. The final answer is delivered separately by StreamFinaliseHandler.
	//
	// A block boundary in per-block cadence: everything the live draft carried becomes the reader's
	// message, and this block opens the next one. The blocks that never make a boundary are the ones the
	// draft already holds a place for - a call reporting what it returned, and a call made by a call the
	// draft shows, which belongs inside that call's block instead of beside it.
	if eachBlock && !ds.FillsACallTheDraftShows(block) && !ds.JoinsACallTheDraftShows(block) && ds.CarriesSomething() && ds.PastFloor(time.Now()) {
		if nds := b.closeDraftForNextBlock(ctx, chatID, ds); nds == nil {
			return
		} else {
			ds = nds
		}
	}
	// A tool call is the one block that may arrive twice - once while it is open, once when it
	// reports what came back - and the second delivery takes the place of the first rather than
	// joining the message beside it: one call is one line for the reader, and the only handle that
	// says which line belongs to which call is the handle the call was reported under.
	// Where this call block went decides whether it is a block of the message: a call that fills its
	// own line or sits inside the call that made it is not one, and neither the draft count nor the
	// buffer copy treats it as one.
	// The finished thinking block takes the growth tail's place: the draft shows the thought once,
	// not the raw growth and the decorated block side by side, and the tail owed the history
	// nothing - its accumulator was never touched (decision 4 of
	// the-growing-thought-reaches-the-draft-before-it-finishes). Every door that closes a draft
	// replaces or removes the draft object the tail lives in, so the tail travels no further than
	// the draft that carried it.
	if block.Kind == contract.BlockThinking {
		ds.Growth = nil
	}
	place := ds.PlaceCall(block, stream)
	if place == callOpensBlock {
		ds.Blocks = append(ds.Blocks, stream)
		ds.NoteBlock(time.Now())
	}
	// Re-apply the statusline: strip the statusline structure it placed before
	// (the leading header run plus every footer block it left behind) and put the
	// current one back in its place. Blocks the agent authored are kept untouched
	// wherever they sit, and the message keeps one footer, not one per block.
	ds.Blocks = statusLineFor(ctx, b, chatID).Refresh(ds.Blocks)
	ds.LastUpdated = time.Now()

	// Stream the draft incrementally so private chats see the run grow in a single
	// message in real time.
	if err := b.saveDraft(ctx, chatID, ds, true); err != nil {
		log.Printf("bot: saveDraft interim chat %d: %v", chatID, err)
	}

	// Accumulate a copy of the interim block into the buffer state so the
	// 30-second buffer message can collect all interim blocks and send them
	// together in ONE rich message. Start the 30-second window when the first
	// buffer message is added.
	b.deliveryWindows.Set(contract.ConversationIDFromInt64(chatID), true)
	// The two 30-second accumulators run only for the cadence they exist for. In per-block cadence every
	// block is already delivered as a message of its own, so an accumulator filling beside it would be a
	// second copy of the same content waiting to be sent.
	if !eachBlock {
		b.bufferMu.Lock()
		if bs := b.bufferStates[chatID]; bs != nil {
			// The run's account learns about the block here, where the bridge holds both the block and the
			// rendering of it, and before either copy is put where a delivery door will find it.
			if bs.Deliveries != nil {
				bs.Deliveries.Note(block, stream)
			}
			if len(bs.Blocks) == 0 && stream != nil {
				bs.WindowStart = time.Now()
			}
			if stream != nil && !proseStream && place == callOpensBlock {
				// The buffer collects the interim blocks the draft stream does not deliver
				// by itself: thinking, tool actions, reports and section anchors. Prose
				// paragraphs are excluded by their content KIND, which is known before
				// anything is rendered, so the decision still holds when a paragraph
				// renders as rich text runs instead of a plain string.
				bs.Blocks = append(bs.Blocks, stream)
			}
		}
		b.bufferMu.Unlock()
		// Background 30-second batch safety net: accumulate the block so a grouped
		// summary can be sent if the chat is closed and the real-time stream is
		// hidden from the user. Batches may duplicate the real-time stream.
		b.addBatchBlock(chatID, block)
	}
}

// StreamFinaliseHandler finalizes the run: the final answer produced by the
// agent is delivered as the run's final notifying rich message via
// sendRichMessage (disable_notification=false), after the interim stream blocks
// were already delivered immediately and silently by StreamUpdateHandler as
// their own messages. The stored state is cleared so the next run starts fresh.
//
// stopReason is the cause the centre reported for this ending, not a word the bridge decodes into its own
// categories: for an ending the agent adapter measured it is the shared kind name
// (contract.RunEndingCallNotExecuted, contract.RunEndingWithoutAnswerWords). design.md decision D8 keeps
// this signature as it is and lets the cause the event carries bring the name across.
func (b *Bot) StreamFinaliseHandler(ctx context.Context, chatID int64, text, stopReason string) {
	// The cadence is read before any lock is held: the question goes to the centre, and a lock held while
	// asking would make this path's lock order depend on the centre never calling back into the bridge.
	eachBlock := b.chatWantsEachBlock(chatID)
	b.draftMu.Lock()
	ds := b.drafts[chatID]
	if ds == nil {
		// The comment that stood here read "Draft gone: the run already finalised; ignore late events", and it
		// hid an answer from the reader: measured 2026-11-16 at 11:52:47, `emit run_end chat=123456789 draft="1"
		// stop="stop"` carried the run's whole answer and no send followed it anywhere in the journal, because
		// the draft that would have delivered it had been closed at 11:47:09 by the pass that keeps a run
		// visible. A run the journal counts as open still has its answer owed, so the live view is opened again
		// and this ending pays it through the door every finalise uses.
		b.draftMu.Unlock()
		if !b.reopenLiveView(ctx, chatID, "the ending of a run") {
			return
		}
		b.draftMu.Lock()
		if ds = b.drafts[chatID]; ds == nil {
			b.draftMu.Unlock()
			return
		}
	}
	answerText := ""
	answerText = text
	// The answer carried on the run-end outcome is the last answer the agent
	// streamed, which is the same answer the bot is still holding. Prefer the
	// run-end text and fall back to the held answer when the run carried none.
	LiveAnswer := ds.LiveAnswer
	HeldAnswer := ds.HeldAnswer
	// A run the user stopped already acknowledged through the stop path, so this
	// closing delivery arrives silently and the acknowledgement stays the run's one
	// notifying message.
	userStopped := b.stoppedChats[chatID]
	delete(b.stoppedChats, chatID)
	if strings.TrimSpace(answerText) == "" {
		answerText = HeldAnswer
	}
	// What kind of ending this is decides which message is allowed to notify.
	outcome := classifyRunStop(stopReason, answerText)
	stopped := userStopped || outcome == outcomeStopped

	// Track whether interim content was accumulated in the batch before sending.
	b.batchMu.Lock()
	hasInterimBatch := b.batches[chatID] != nil && len(b.batches[chatID].Blocks) > 0
	b.batchMu.Unlock()
	// Close the stream: flush the 30-second batch safety net first so interim
	// content is delivered (silently) before the final answer. The batch only
	// flushes when interim content existed and the chat is inactive; an
	// answer-only batch or an active chat would duplicate the final answer
	// sent via SendRich. The draft must still be present when flushing so the
	// batch safety net can tell the chat is active and skip sending.
	if hasInterimBatch {
		b.draftMu.Unlock()
		b.flushBatch(ctx, chatID)
		b.draftMu.Lock()
	}
	// Send any buffered interim blocks as a final buffer message, then close
	// the stream (draft) even when the run finalises with the final answer.
	b.sendBufferIfActive(ctx, chatID)
	// In per-block cadence the interim blocks are not in the buffer above - they are in the draft, and
	// the draft is a preview the transport keeps for no longer than the bridge is pushing it. What the
	// run streamed therefore leaves the chat here, silently, before the run's one notifying message.
	var streamed []map[string]any
	if eachBlock {
		if live := b.drafts[chatID]; live != nil && live.CarriesSomething() {
			streamed = live.Blocks
		}
	}
	delete(b.drafts, chatID)
	b.draftMu.Unlock()
	if len(streamed) > 0 {
		b.deliverDraftBlocks(ctx, chatID, streamed)
	}
	// What this run's transport refused twice is told once, and told inside the last message the run sends -
	// its answer, or the line that closes a run which wrote no answer: rows 2.2 and 2.4 of
	// name-what-a-refused-delivery-lost. Taking the notice empties the chat's account, so a run speaks about
	// its losses once and the next run starts clean.
	loss := b.takeLossNotice(chatID)
	lossRidden := loss == ""
	withLoss := func(text string) string {
		if loss == "" {
			return text
		}
		lossRidden = true
		return strings.TrimRight(text, "\n") + "\n" + loss
	}
	defer func() {
		if !lossRidden {
			// A stopped run was already spoken for by its acknowledgement, and a run whose notifying message
			// was itself refused has no message left to carry the line. Either way the journal keeps the fact.
			log.Printf("bot: the loss of chat %d had no message to ride this time; it stays in the journal", chatID)
		}
	}()
	// Held text that is NOT the final answer was interim after all: deliver it
	// silently before the run's one notifying final message.
	if HeldAnswer != "" && strings.TrimSpace(HeldAnswer) != strings.TrimSpace(answerText) {
		b.sendAnswerBlocks(ctx, chatID, HeldAnswer, false)
	}
	callAsTextTool := ""
	if harnessCallIsWhole(answerText) {
		// Tool-call markup is not something the reader is served, so it is stripped here and the run closes
		// with the line written for a run that left no answer. Row 8.1: this is a stripping rule only. Which
		// ending happened is the name the centre sent on the cause, and the closing line is chosen from that,
		// not from this second reading of the text.
		if name := contract.CallAsTextToolName(answerText); name != "" {
			callAsTextTool = name
			log.Printf("bot: run-end text was harness tool-call markup chat %d tool=%s, treated as no answer", chatID, name)
		} else {
			log.Printf("bot: run-end text was harness tool-call markup chat %d, treated as no answer", chatID)
		}
		answerText = ""
	}
	// An answer of prose with a request written into it is the same fact as the ending above, in a
	// different shape: the markup never reaches the reader (sendAnswerBlocks strips it on the way),
	// and the reader is told that the request never ran. The name is read here, before the strip, so
	// the line can name the tool the bridge refuses to invent; and the strip is asked of the same
	// recognizer the streaming path uses, so this package reads one rule and not two.
	strippedCallNames := []string(nil)
	if strings.TrimSpace(answerText) != "" {
		if stripped, names := harnessCallStripFromAnswer(answerText); len(names) > 0 && strings.TrimSpace(stripped) != "" {
			strippedCallNames = names
		}
	}
	if answerText != "" && !answerAlreadyDelivered(answerText, LiveAnswer) {
		if outcome == outcomeNormal {
			b.sendAnswerBlocks(ctx, chatID, withLoss(answerText), !stopped)
		} else {
			// A run that was stopped or cut short still gets its accumulated part as visible
			// content, silently: the notifying message is reserved for the outcome line, so a
			// partial answer is never read as a finished one.
			b.sendAnswerBlocks(ctx, chatID, stripSynthesizedStopMarker(answerText), false)
		}
	}
	if (outcome == outcomeNormal || outcome == outcomeCallNotExecuted) && strings.TrimSpace(answerText) == "" && !b.centreHoldsAQuestion(chatID) {
		// A run that ended the way a finished run ends and carried no answer at all
		// still has to close with words of its own. Without this line the last thing the
		// reader saw was the leftover window dump of working blocks - a tool action read
		// as the run's finale, the bug the Master reported on 2026-11-03: "reading this
		// skill goes as the run's finale for some reason, it is a bug".
		//
		// centreHoldsAQuestion holds this line back while the reader is being asked something they
		// still owe an answer to, because that line says a run left nothing to read and the reader is
		// standing in front of a question of that very run (row 7.3 of
		// openspec/changes/carry-agent-questions-to-the-interface, scenario "A question arrives while its
		// run is closing"). The centre already refuses to ask the agent for the words it never wrote in
		// this shape, and the interface refuses to say it out loud.
		if err := b.SendNotifying(ctx, chatID, withLoss(closingNoticeFor(outcome, callAsTextTool)), b.replyToReaderMessage(chatID)); err != nil {
			log.Printf("bot: no-answer closing line chat %d: %v", chatID, err)
		}
	}
	if len(strippedCallNames) > 0 {
		// The answer above the line is the run's one notifying message, so this line arrives silently
		// and only says what the answer cannot: a request sat in it, and nothing was executed.
		b.sendAnswerBlocks(ctx, chatID, CallWrittenAsAnswerNotice(strippedCallNames[0]), false)
	}
	if outcome == outcomeInterrupted {
		// The one message that must interrupt the Master: the answer he waits for is not
		// coming, and that has to be said plainly. A run the drain ended also gets told what cut
		// it, because the Master is watching the reinstall that caused it.
		notice := b.interruptionNoticeFor(chatID, stopReason)
		if err := b.SendNotifying(ctx, chatID, withLoss(notice), b.replyToReaderMessage(chatID)); err != nil {
			log.Printf("bot: interruption notice chat %d: %v", chatID, err)
		}
	}
}

// runOutcome is how the bridge classifies why a run ended, in the agent's own
// vocabulary. The distinction decides which message may notify: only a finished answer
// is delivered as the run's notifying final message.
type runOutcome int

const (
	// outcomeNormal: the agent finished its answer.
	outcomeNormal runOutcome = iota
	// outcomeStopped: the user stopped this run.
	outcomeStopped
	// outcomeInterrupted: the stream ended before the answer did, whatever the reason.
	outcomeInterrupted
	// outcomeCallNotExecuted: the run wrote its request to the reader as text, so the bridge
	// executed nothing and no answer was ever awaited (row 2.4 of
	// openspec/changes/carry-agent-questions-to-the-interface). The line written for a run with no
	// answer words tells a reader there was nothing to answer, and this ending had something to answer.
	outcomeCallNotExecuted
)

// harnessCallOpen, harnessCallClose and harnessFuncMark are the tags the agent harness
// writes into streamed text when it records a tool call as text rather than as an event.
const (
	harnessCallOpen  = "<tool_call>"
	harnessCallClose = "</tool_call>"
	harnessFuncMark  = "<function="
)

// harnessCallIsWhole reports that agent text carries a harness tool call and nothing else:
// every line of it is a tag line of the call.
func harnessCallIsWhole(text string) bool {
	if !strings.Contains(text, harnessCallOpen) || !strings.Contains(text, harnessFuncMark) {
		return false
	}
	return strings.TrimSpace(harnessCallStripTags(text)) == ""
}

// harnessTagLines keeps only the lines that are not harness tags.
// harnessTagLines was dropped: the strip that matters is the span from a call opener to
// its closer, and a line-only filter mistook an argument value for prose.

// harnessCallNames lists the functions a piece of harness markup names, in the order they
// appear.
func harnessCallNames(text string) []string {
	var names []string
	rest := text
	for {
		i := strings.Index(rest, harnessFuncMark)
		if i < 0 {
			return names
		}
		rest = rest[i+len(harnessFuncMark):]
		end := strings.IndexAny(rest, "> \t\n")
		if end < 0 {
			return names
		}
		if name := strings.TrimSpace(rest[:end]); name != "" {
			names = append(names, name)
		}
	}
}

// harnessCallStrip removes harness call markup from prose and reports that it found some.
func harnessCallStrip(text string) (string, bool) {
	stripped := harnessCallStripTags(text)
	if strings.TrimSpace(stripped) == strings.TrimSpace(text) {
		return text, false
	}
	return strings.TrimSpace(stripped), true
}

// harnessCallStripTags drops the call's tag spans, leaving any prose the agent wrote around
// them. Spans are cut from a call opener to its closer, and any leftover standalone tag.
func harnessCallStripTags(text string) string {
	var out strings.Builder
	rest := text
	for {
		start := strings.Index(rest, harnessCallOpen)
		if start < 0 {
			out.WriteString(rest)
			break
		}
		out.WriteString(rest[:start])
		end := strings.Index(rest[start:], harnessCallClose)
		if end < 0 {
			// An opener with no closer: everything from it on is harness bookkeeping.
			break
		}
		rest = rest[start+end+len(harnessCallClose):]
	}
	return out.String()
}

// harnessCallActionBlock renders a text-shaped tool call the way a reported one is rendered:
// a named working block, open in the live stream and folded in a history copy. An unnamed
// call is refused rather than shown as a wall of tags.
func harnessCallActionBlock(text string) map[string]any {
	names := harnessCallNames(text)
	if len(names) == 0 {
		return nil
	}
	summary := ToolSummaryPrefix + strings.Join(names, ", ")
	args := strings.TrimSpace(harnessCallStripTags(text))
	if args == "" {
		args = summary
	}
	return map[string]any{
		"type":    "details",
		"summary": summary,
		"blocks":  []map[string]any{{"type": "paragraph", "text": ProseRichText(ToTelegram(args))}},
		"is_open": true,
	}
}

// sessionKeys returns this bridge's session key mapping, created on first use: the Bot is built
// in several places, including tests that build a Bot literal rather than calling a constructor,
// and the mapping has to be the same one that handed a menu its keys and the one that resolves the
// press back.
func (b *Bot) sessionKeys() *SessionKeys {
	b.sessionKeyMu.Lock()
	defer b.sessionKeyMu.Unlock()
	if b.sessionKeyMap == nil {
		b.sessionKeyMap = NewSessionKeys()
	}
	return b.sessionKeyMap
}

// dirKeys returns this bridge's directory key mapping, created on first use for the same reason the
// session mapping is created lazily: a Bot is built in several places including tests that build a Bot
// literal, and the map that handed a menu its keys has to be the map that resolves the press back.
func (b *Bot) dirKeys() *DirKeys {
	b.dirKeyMu.Lock()
	defer b.dirKeyMu.Unlock()
	if b.dirKeyMap == nil {
		b.dirKeyMap = NewDirKeys()
	}
	return b.dirKeyMap
}

// fileKeys is this bridge's mapping for the file controls of a file listing (row 2.1). It is minted on the
// first listing rather than at startup, the same way dirKeys is: most chats never ask for a file, and the
// mapping's only job is to remember the entries this bridge actually showed.
func (b *Bot) fileKeys() *FileKeys {
	b.fileKeyMu.Lock()
	defer b.fileKeyMu.Unlock()
	if b.fileKeyMap == nil {
		b.fileKeyMap = NewFileKeys()
	}
	return b.fileKeyMap
}

// refuseUnofferedDirKey answers a press whose directory key this bridge never handed out (row 12.5). The
// reader is told in the words this interface owns what was refused, the journal names the key, and the
// directory is not registered: while a directory control carried a path, whatever a client put in the
// press became this chat's project, including a directory no menu ever offered.
func (b *Bot) refuseUnofferedDirKey(ctx context.Context, cb *telegram.TelegramCallbackQuery, key string) error {
	log.Printf("pibot: directory key %q is not one this bridge handed out: press refused chat=%d data=%q", key, cb.Message.Chat.ID, cb.Data)
	return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, Sentence(FailedUnofferedDirectoryKey), "", nil)
}

// closingNoticeFor picks which closing line the reader gets, from the ending the bridge measured.
// The words belong to the wording table (internal/ui/telegram/wording.go): the bridge names the Code
// and spells no sentence here (rows 2.4 and 3.4 of
// openspec/changes/carry-agent-questions-to-the-interface).
func closingNoticeFor(outcome runOutcome, callAsTextTool string) string {
	if outcome == outcomeCallNotExecuted {
		return CallNotExecutedNotice(callAsTextTool)
	}
	return Sentence(RunClosedWithoutAnswer)
}

// interruptionNotice is the plain outcome line for an interrupted run: one short
// sentence, no formatting markers, and it carries the interruption notification.
var interruptionNotice = Sentence(RunInterrupted)

// undeclaredDeathNotice is the outcome line of a run whose agent process died and whose own record holds
// no statement about how the run ended. The generic interruption line stays for every other interrupted
// run: this one names the death, because that is the fact the reader acts on (row 4.1 of
// run-ending-policy-belongs-to-the-extension).
var undeclaredDeathNotice = Sentence(RunDiedWithoutStatement)

// drainInterruptionNotice is the outcome line of a run the drain ended by asking the manager to
// finish it. It names the daemon restart, because a chat that is watching a reinstall happen is
// not served by an unexplained interruption.
var drainInterruptionNotice = Sentence(DaemonRestarted)

// synthesizedStopMarker is the system line the agent harness writes into the streamed
// text when it cut the run. It is harness bookkeeping, not answer text, so it never
// reaches the Master as part of an answer.
var synthesizedStopMarker = Sentence(GenerationStopped)

// interruptionNoticeFor chooses the one line an interrupted run sends, from the cause the centre passed:
// the sentence of a death the agent side never stated, the line of a run the drain cut, or the generic
// interruption for everything else. The outcome kind is not consulted here beyond being interrupted: what
// moves for the named death is the words only (row 4.1 of run-ending-policy-belongs-to-the-extension). The
// drain claim is consumed once, by this function, so a caller that asks twice would lose it.
func (b *Bot) interruptionNoticeFor(chatID int64, stopReason string) string {
	if b.takeDrainCut(chatID) {
		return drainInterruptionNotice
	}
	if strings.TrimSpace(stopReason) == contract.RunEndingUndeclaredDeath {
		return undeclaredDeathNotice
	}
	return interruptionNotice
}

// classifyRunStop decides what kind of ending this is from the cause the centre reported. Row 8.1 of
// openspec/changes/carry-agent-questions-to-the-interface: the two endings the agent adapter measures
// (contract.RunEndingCallNotExecuted, contract.RunEndingWithoutAnswerWords) arrive here on the cause the
// run-end event already carries, and this package reads the name instead of measuring the ending again from
// the text. Two readers of one ending is how the agent and the manager came to disagree about the same run
// on 2026-11-05 (the Master, Telegram message 18822), and AGENTS.md allows one place to name it.
//
// What is left to read here is a cause the adapter does not name. "stop" is what the live agent reports for
// every finished run, so that is the normal case; a stop the agent itself announced is a stop; and any
// reason the bridge cannot recognise - including no reason at all, which is what a dead stream leaves
// behind - is an interruption, never a finished answer. The harness line for a generation the agent cut
// stays a text rule on purpose: it is a sentence the harness writes into the answer text, not an ending the
// adapter could measure, and what it decides is whether that text may notify.
func classifyRunStop(cause, text string) runOutcome {
	switch strings.TrimSpace(cause) {
	case contract.RunEndingCallNotExecuted:
		return outcomeCallNotExecuted
	case contract.RunEndingWithoutAnswerWords:
		// A finished-looking ending that left no answer words. The reader still gets the closing line, and
		// which one is chosen from the emptiness of the answer, not from a second guess at this ending.
		return outcomeNormal
	}
	if strings.Contains(text, synthesizedStopMarker) {
		return outcomeStopped
	}
	switch strings.ToLower(strings.TrimSpace(cause)) {
	case "stop", "end_turn", "end", "completed", "finalized", "eos":
		return outcomeNormal
	case "user_stopped", "stopped":
		return outcomeStopped
	default:
		return outcomeInterrupted
	}
}

// stripSynthesizedStopMarker removes the harness stop line from answer content.
func stripSynthesizedStopMarker(text string) string {
	if !strings.Contains(text, synthesizedStopMarker) {
		return text
	}
	kept := make([]string, 0, 4)
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, synthesizedStopMarker) {
			continue
		}
		kept = append(kept, line)
	}
	return strings.TrimSpace(strings.Join(kept, "\n"))
}

// answerAlreadyDelivered reports whether the run-end answer text is text the user
// already received as a live mid-run answer message. The manager surfaces the last
// streamed answer text on the run-end outcome, so without this check an answer
// streamed mid-run would be sent again as the final message.
func answerAlreadyDelivered(answerText, LiveAnswer string) bool {
	if LiveAnswer == "" {
		return false
	}
	return strings.TrimSpace(answerText) == strings.TrimSpace(LiveAnswer)
}

// richTextLimit is the max rendered rich-text length of one paragraph block
// before the content is split into several blocks without truncating. The
// budget is derived from the prose marker: len(ProseMarker) bytes are held
// free so that the marker a common paragraph message carries can never push a
// delivered block past Telegram's 4096-byte limit.
const richTextLimit = telegram.MessageTextMaxLen - len(ProseMarker)

// StreamErrorHandler sends a plain-text error message for a failed run. The
// error is distinct from the streamed rich-message draft: the user gets a plain
// notification instead of a half-finished stream, and the stored draft is
// cleared so the next run starts fresh.
func (b *Bot) StreamErrorHandler(ctx context.Context, chatID int64, text string) {
	b.draftMu.Lock()
	held := ""
	if ds := b.drafts[chatID]; ds != nil {
		held = ds.HeldAnswer
	}
	delete(b.drafts, chatID)
	stopped := b.stoppedChats[chatID]
	delete(b.stoppedChats, chatID)
	b.draftMu.Unlock()
	// An answer the run already streamed must not be lost because the run
	// errored: deliver it silently, then let the error be the notifying message.
	if held != "" {
		b.sendAnswerBlocks(ctx, chatID, held, false)
	}
	if text == "" {
		return
	}
	// On a run the user stopped, the stop acknowledgement already notified, so this
	// closing delivery arrives without a notification. On a live run the error is the
	// message that ends the run, so it notifies.
	var err error
	if stopped {
		err = b.Send(ctx, chatID, "Agent error: "+text)
	} else {
		err = b.SendNotifying(ctx, chatID, "Agent error: "+text, 0)
	}
	if err != nil {
		log.Printf("bot: agent error delivery chat %d: %v", chatID, err)
	}
}

// saveDraft pushes the partial rich message (blocks so far) as a draft.
// canStop shows the stop button while the run is in flight. A push whose content
// is identical to the previous one is skipped, so the draft is not resent for
// nothing.
func (b *Bot) saveDraft(ctx context.Context, chatID int64, ds *Draft, canStop bool) error {
	blocks := ds.Blocks
	if ds.Growth != nil {
		// The growth of an open thought rides the draft below its content and above the footer the
		// statusline laid: the tail is working text on its way to becoming a block, and the draft keeps
		// one footer at the end. The tail is not one of the draft's Blocks, so the strip-and-recompose
		// reads the content as it stands and the tail joins it in the push only.
		blocks = statusLineFor(ctx, b, chatID).Refresh(append(StripStatusLine(ds.Blocks), ds.Growth))
	}
	// The draft carries text only: the photo and collage blocks the draft method refuses as
	// new files are taken out, so the draft is not refused and stalls. The picture rides the
	// delivered message through the upload pipeline instead.
	blocks = WithoutMediaBlocks(blocks)
	h := DraftBlocksContent(blocks)
	if h == ds.LastDraftHash {
		// Identical content since last send; skip to avoid duplicate draft delivery.
		return nil
	}
	ds.LastDraftHash = h
	DraftID, err := strconv.ParseInt(ds.DraftID, 10, 64)
	if err != nil {
		return err
	}
	_, err = b.tg.SendRichMessageDraft(ctx, chatID, DraftID, RichMessage(blocks), canStop)
	return err
}

// chatCadence asks the centre which delivery cadence this chat holds. A centre that answers no cadence
// question at all gets the default the centre states for a chat that chose nothing, which is each block as
// a message of its own: a bridge that answered "windows" to a missing door would be answering a question
// nobody asked it. Every window question this bridge asks - how long, and whether at all - starts here, so
// the cadence a chat holds is read from one place.
func (b *Bot) chatCadence(chatID int64) manager.Cadence {
	want := manager.CadenceDefault
	if b.cadence != nil {
		if got, err := b.cadence.DeliveryCadence(chatRef(chatID)); err == nil {
			want = got
		} else {
			log.Printf("bot: delivery chat %d could not ask the centre which cadence this chat holds, so each block goes as its own message: %v", chatID, err)
		}
	}
	return want
}

// chatWantsEachBlock answers how this chat wants the stream of its run delivered.
func (b *Bot) chatWantsEachBlock(chatID int64) bool {
	return b.chatCadence(chatID) == manager.CadenceEachBlock
}

// chatDeliveryWindow answers how long a window of this chat runs: the length of the window the cadence this
// chat holds gathers with - 15 seconds for the window the reader asked for on 2026-12-03, 30 for the one the
// bridge grew first. A cadence that gathers no window leaves this bridge's standing interval, because the
// live-draft replay and the batch's guard against duplicating the stream still have to be paced for a chat
// that chose per-block delivery, and that pace is the one it has always had.
func (b *Bot) chatDeliveryWindow(chatID int64) time.Duration {
	if window, gathers := b.chatCadence(chatID).Window(); gathers {
		return window
	}
	return time.Duration(batchFlushInterval) * time.Second
}

// deliverOpenDraft turns the chat's live draft into a real message, sent without notification, and
// answers whether there was anything of the run in it to deliver.
//
// This is the step that makes a streamed block a message. The transport keeps no draft the bridge stops
// pushing: a draft dropped without delivery takes its content with it, which is the fact the stop path
// already states when it promises the reader keeps what he had seen. Every door that closes a draft in
// per-block cadence goes through here - the block boundary, the mid-run answer, the run's closing, the
// reader's stop - because in that cadence nothing accumulates in the 30-second buffer that carries these
// blocks in window cadence. The draft itself is left standing: who ends it is the caller's decision.
func (b *Bot) deliverOpenDraft(ctx context.Context, chatID int64) bool {
	b.draftMu.Lock()
	ds := b.drafts[chatID]
	if ds == nil || !ds.CarriesSomething() {
		b.draftMu.Unlock()
		return false
	}
	blocks := ds.Blocks
	b.draftMu.Unlock()
	return b.deliverDraftBlocks(ctx, chatID, blocks)
}

// richDeliveryAttempts is how many times a message of a run is offered to the transport before the bridge
// calls it lost: one refusal is not yet a lost message, and the transport's own 429 loop has spent its
// attempts long before an error reaches this door (D2 of name-what-a-refused-delivery-lost).
const richDeliveryAttempts = 2

// deliverDraftBlocks sends what a draft held as one silent rich message, with the statusline this chat
// is configured for laid over it: exactly one header run and one footer, however many times the draft was
// refreshed before.
//
// It is also the one door every path that closes a draft goes through - the block boundary, the mid-run
// answer, the buffer window, the reader's stop and the run's closing all reach the send here - so the
// retry and the loss account live in the door, and no path carries its own half-built version of them.
// What the door answers is the transport's own verdict, not its intention to send: true only when the
// transport took the message (D1 of name-what-a-refused-delivery-lost).
func (b *Bot) deliverDraftBlocks(ctx context.Context, chatID int64, blocks []map[string]any) bool {
	if len(blocks) == 0 {
		return false
	}
	// What leaves this door enters the chat's history, and the reader's rule of 2026-11-03 says the history
	// carries the run's thinking and tool expanders folded while the live view keeps them open. The fold copies
	// each working block rather than closing it in place (CollapseWorkingBlocks in render_blocks.go), so the
	// draft the reader is watching is untouched, and a path that already folded its blocks - the accumulation
	// window - folds to the same result a second time (working-blocks-arrive-folded-in-the-chat row 1.1).
	message := statusLineFor(ctx, b, chatID).Refresh(CollapseWorkingBlocksIn(blocks))
	offered, err := b.sendRichContent(ctx, chatID, message, false, false, 0)
	if err != nil {
		b.noteLostDelivery(chatID, offered, err)
		return false
	}
	// The account is told about the blocks the door held, not about the folded copies the transport was
	// shown: the fold copies each working block, and the copies are not what the accumulators hold.
	b.noteInterimDelivered(chatID, blocks)
	return true
}

// sendRichContent turns the run's content into a rich message and sends it, and when the transport refuses
// that message the same content is offered a second time with the statusline structure taken off - the header
// run up to and including its divider, and every footer block. What the bridge laid over the content is what
// it is willing to give up; the blocks the run produced are never part of what is given up, which is why the
// strip asks whether a header was laid at all: since row 5.2 of render-agent-markdown-whole-in-telegram the run
// can draw a horizontal rule of its own, and a rule the run wrote is content like any other block (D2 of
// a-refused-message-gives-up-its-decoration, read again on 2026-11-16).
//
// It answers with the payload the transport was shown last, so that a loss speaks of content and not of a
// decoration the reader has in every other message of the run (D5).
func (b *Bot) sendRichContent(ctx context.Context, chatID int64, blocks []map[string]any, notify, mint bool, replyTo int64) ([]map[string]any, error) {
	if len(blocks) == 0 {
		return blocks, nil
	}
	// A block only a draft may carry is taken out before the first offer. Telegram gives the
	// "thinking" block to sendRichMessageDraft alone - "may be used only in sendRichMessageDraft,
	// therefore it can't be received in messages" (InputRichBlockThinking) - and the working marker
	// rides in the placeholder draft until that draft becomes the run's first message, which is the
	// refusal the journal of 2026-11-10 named by its kinds without naming its cause. The draft keeps
	// its marker; what stops carrying it is the message.
	kept, dropped, rewritten := WithoutDraftOnlyBlocks(blocks, richTextLimit)
	if dropped+rewritten > 0 {
		blocks = kept
		log.Printf("bot: draft-only block taken out of a delivered message chat %d: dropped=%d rewritten=%d kinds=%s",
			chatID, dropped, rewritten, strings.Join(blockKinds(blocks), ","))
	}
	// The payload is counted before it is offered, against Telegram's own budgets for one rich message, and an
	// answer bigger than one message goes out as several in the order it was written. The budgets are what force
	// the split; the bridge never guesses at a refusal (Decision 12 of render-agent-markdown-whole-in-telegram).
	// The draft path is not split: a draft is one message the reader watches being written, and an answer that
	// will not fit it is closed and delivered as the split message instead.
	// The bridge fetches and uploads each photo itself, so the message carries a file_id Telegram need not
	// fetch, and a photo whose image cannot reach Telegram is dropped here (rows 1.3, 1.4, 1.5).
	blocks = uploadPhotoBlocks(ctx, b.tg, chatID, blocks)
	parts := richPayloadParts(blocks)
	if len(parts) == 1 {
		return b.offerRich(ctx, chatID, blocks, notify, mint, replyTo)
	}
	log.Printf("bot: rich payload split to fit Telegram's budgets chat %d: blocks=%d chars=%d parts=%d",
		chatID, countRichPayloadBlocks(blocks), countRichPayloadChars(blocks), len(parts))
	var shown []map[string]any
	for i, part := range parts {
		if n := countRichPayloadBlocks(part); n > telegram.RichMessageMaxBlocks {
			// A block with nothing inside it to divide - one enormous list item, one table wider than the budget
			// in rows - is carried rather than dropped, and the journal says which part the transport may refuse.
			log.Printf("bot: rich part still over Telegram's block budget chat %d: part=%d of %d blocks=%d",
				chatID, i+1, len(parts), n)
		}
		// The delivery record is minted on the part that opens the answer: that is the message a later redraw of
		// this delivery reaches for.
		offered, err := b.offerRich(ctx, chatID, part, notify, mint && i == 0, replyTo)
		shown = offered
		if err != nil {
			return shown, err
		}
	}
	return shown, nil
}

// offerRich offers one payload to the transport and, when that payload is refused, offers the same payload a
// second time with the bridge's own decoration taken off. It answers with the payload the transport was shown
// last, so that a loss speaks of content and not of a decoration the reader has in every other message of the run
// (D5 of a-refused-message-gives-up-its-decoration).
func (b *Bot) offerRich(ctx context.Context, chatID int64, blocks []map[string]any, notify, mint bool, replyTo int64) ([]map[string]any, error) {
	err := b.sendRichOnce(ctx, chatID, blocks, notify, mint, replyTo)
	if err == nil {
		return blocks, nil
	}
	// An image the transport cannot fetch refuses the whole rich message ("failed to get HTTP URL
	// content"), and the decoration strip below does not touch it - the image is content the run produced,
	// not a decoration the bridge laid over it. Give the unfetchable image up so the rest of the answer
	// reaches the reader (2026-12-15: an article refused whole over one shields.io badge).
	if isPhotoFetchRefusal(err) {
		if without := WithoutPhotoBlocks(blocks); len(without) < len(blocks) {
			log.Printf("bot: rich delivery refused chat %d over an unfetchable image, offering the answer without it: error=%v", chatID, err)
			err = b.sendRichOnce(ctx, chatID, without, notify, mint, replyTo)
			blocks = without
			if err == nil {
				return blocks, nil
			}
		}
	}
	// The reply is as much the bridge's own addition to a send as its statusline decoration is, and the
	// transport refuses a reply to a message id it does not hold ("message to reply not found"). What the
	// reader is owed is the answer, not the quote, so the second offer goes without the reply and the journal
	// names that as what the refusal cost (answers-reply-to-the-readers-message row 2.1).
	secondReplyTo := replyTo
	if replyTo != 0 {
		log.Printf("bot: rich delivery refused chat %d, giving up the reply to message %d on the second offer: taken_off=reply error=%v", chatID, replyTo, err)
		secondReplyTo = 0
	}
	bare := StripStatusLineWhen(blocks, len(statusLineFor(ctx, b, chatID).Header) > 0)
	if takenOff := kindsTakenOff(blocks, bare); len(takenOff) > 0 {
		log.Printf("bot: rich delivery refused chat %d, offering the same content without its statusline decoration: kinds_offered=%s taken_off=%s error=%v",
			chatID, strings.Join(blockKinds(blocks), ","), strings.Join(takenOff, ","), err)
		if err := b.sendRichOnce(ctx, chatID, bare, notify, mint, secondReplyTo); err != nil {
			return bare, err
		}
		log.Printf("bot: undecorated message taken chat %d: the decoration the transport would not take was %s", chatID, strings.Join(takenOff, ","))
		return bare, nil
	}
	// Nothing of the bridge's own making to give up, so the second knock offers the payload unchanged: a
	// failure that was only temporary still gets its second chance, and the sentence a run tells about a loss
	// speaks of two offers and must be able to mean it (D4).
	log.Printf("bot: rich delivery refused chat %d, offering it once more: %v", chatID, err)
	return blocks, b.sendRichOnce(ctx, chatID, blocks, notify, mint, secondReplyTo)
}

// isPhotoFetchRefusal reports whether the transport refused a rich message because it could not fetch one
// of the image addresses the payload carries ("failed to get HTTP URL content"). Such an image refuses the
// whole message, so the bridge gives the image up and keeps the words (2026-12-15 article loss).
func isPhotoFetchRefusal(err error) bool {
	var apiErr *telegram.APIError
	if errors.As(err, &apiErr) {
		return strings.Contains(apiErr.Description, "failed to get HTTP URL content")
	}
	return false
}

// WithoutPhotoBlocks returns the payload with its image blocks taken out. Telegram fetches an image at send
// time and refuses the whole rich message when it cannot reach the address; the image is given up so the
// rest of the answer still lands.
func WithoutPhotoBlocks(blocks []map[string]any) []map[string]any {
	kept := make([]map[string]any, 0, len(blocks))
	for _, block := range blocks {
		if kind, _ := block["type"].(string); kind == "photo" {
			continue
		}
		kept = append(kept, block)
	}
	return kept
}

// sendRichOnce is the one transport call a rich message makes, recorded with the outcome it came back as.
func (b *Bot) sendRichOnce(ctx context.Context, chatID int64, blocks []map[string]any, notify, mint bool, replyTo int64) error {
	richMessage := map[string]any{"blocks": blocks}
	// A wall of bare links travels with automatic entity detection skipped, so the addresses reach the
	// reader unaltered instead of under an 'Open this link?' alert each (row 2.3 of
	// telegram-rich-surfaces). An ordinary answer beside its links keeps detection.
	if dominatedByBareLinks(blocks) {
		richMessage["skip_entity_detection"] = true
	}
	resp, err := b.tg.SendRichMessage(ctx, chatID, richMessage, !notify, nil, replyTo)
	logRichDelivery(chatID, "sendRichMessage", notify, err, richContentRecord(blocks))
	if err == nil && mint {
		b.runs.RecordDelivery(chatRef(chatID), b.delivery.Mint(telegram.MessageIDOf(resp)))
	}
	return err
}

// kindsTakenOff names the block kinds the second offer no longer carries: the decoration the bridge laid over
// the message of its own accord, which is what a refusal of RICH_MESSAGE_BLOCK_UNSUPPORTED is about. The
// journal carries them, so the kind the final-message method will not take becomes a read fact.
func kindsTakenOff(before, after []map[string]any) []string {
	held := map[string]bool{}
	for _, kind := range blockKinds(after) {
		held[kind] = true
	}
	var out []string
	for _, kind := range blockKinds(before) {
		if !held[kind] {
			out = append(out, kind)
		}
	}
	return out
}

// lostTally is what one chat's run lost to a transport that refused it: how many messages, and which kinds
// of block they held between them.
type lostTally struct {
	messages int
	kinds    []string
}

func (t *lostTally) add(blocks []map[string]any) {
	t.messages++
	for _, kind := range blockKinds(blocks) {
		held := false
		for _, seen := range t.kinds {
			if seen == kind {
				held = true
				break
			}
		}
		if !held {
			t.kinds = append(t.kinds, kind)
		}
	}
}

// blockKinds names the kinds of rich block a payload held, top level and nested, in the order the payload
// shows them. A refusal says that a block is unsupported and never says which one, so the bridge records
// the shapes it offered: the next refusal reads against something concrete instead of a mystery.
func blockKinds(blocks []map[string]any) []string {
	var out []string
	var walk func([]map[string]any)
	walk = func(bs []map[string]any) {
		for _, block := range bs {
			kind, _ := block["type"].(string)
			trimmed := strings.TrimSpace(kind)
			if trimmed != "" {
				held := false
				for _, seen := range out {
					if seen == trimmed {
						held = true
						break
					}
				}
				if !held {
					out = append(out, trimmed)
				}
			}
			for _, key := range []string{"blocks", "items", "content"} {
				if nested, ok := block[key].([]map[string]any); ok {
					walk(nested)
				}
			}
		}
	}
	walk(blocks)
	return out
}

// noteLostDelivery keeps a refused message as a fact of the run and writes the one journal record of it:
// what the transport refused, which kinds of block the payload held, and the sentence the reader will be
// given once the run reaches its last message.
func (b *Bot) noteLostDelivery(chatID int64, blocks []map[string]any, cause error) {
	b.lostMu.Lock()
	tally := b.lostDeliveries[chatID]
	if tally == nil {
		tally = &lostTally{}
		if b.lostDeliveries == nil {
			b.lostDeliveries = map[int64]*lostTally{}
		}
		b.lostDeliveries[chatID] = tally
	}
	tally.add(blocks)
	messages, kinds := tally.messages, append([]string(nil), tally.kinds...)
	b.lostMu.Unlock()
	log.Printf("bot: rich delivery refused chat %d after %d attempts: kinds=%s error=%v - the reader is told once, in the run's own last message: %s",
		chatID, richDeliveryAttempts, strings.Join(kinds, ","), cause, LostDeliveriesNotice(messages, kinds))
}

// takeLossNotice is the line the run's last message carries about what the chat did not get, and empty
// when the run lost nothing. It empties the account: a run tells its reader about a loss once, and the
// next run starts with a clean account.
func (b *Bot) takeLossNotice(chatID int64) string {
	b.lostMu.Lock()
	tally := b.lostDeliveries[chatID]
	delete(b.lostDeliveries, chatID)
	b.lostMu.Unlock()
	if tally == nil || tally.messages == 0 {
		return ""
	}
	return LostDeliveriesNotice(tally.messages, tally.kinds)
}

// clearLoss starts a run's account clean. A draft left over from an earlier run can still be open when a
// new run begins, and a loss the reader was already told about is not told to him twice.
func (b *Bot) clearLoss(chatID int64) {
	b.lostMu.Lock()
	delete(b.lostDeliveries, chatID)
	b.lostMu.Unlock()
}

// endDraftAndOpenNext is the one place a chat's live draft is ended mid-run and the next one opened, and
// it is one step in one order: what the closed draft carried reaches the chat as a message sent without
// notification, the closed draft's id is dropped for good, and the next draft is standing before the
// delivery is in the water.
//
// The swap happens under the lock before anything is sent: the chat's messages therefore land in the order
// the reader saw them, and a run that closes while a delivery is on its way finds a fresh draft rather
// than the one it would have delivered a second time.
//
// withWorkingMarker opens the next draft the way a run's start opens its first one - with a working marker
// the reader watches while the next block is on its way, pushed at once. Without it the new draft is not
// pushed until its first block arrives, which is what a block boundary wants: a marker message at every
// boundary would be a message the run never produced. deliverClosed says whether what the draft carried is
// delivered here: per-block cadence delivers, because in it nothing accumulates in the 30-second buffer
// that carries these blocks in window cadence, and in window cadence the caller has already sent them as
// its window message. The transport keeps no draft the bridge stops pushing: a draft closed without
// delivery takes its content with it, which is the fact the stop path already states when it promises the
// reader keeps what he had seen.
//
// A draft that never carried a block of the run is kept rather than swapped where no marker is asked for:
// what it streams is the run's working marker, already a message in the chat, and walking away from it
// would leave a line saying "thinking" standing there after the run moved past it.
//
// A nil answer means the chat's live draft is no longer the one ds was streamed into - a stop, a finalise
// or a question took the chat while the block was on its way - and the caller streams nothing.
func (b *Bot) endDraftAndOpenNext(ctx context.Context, chatID int64, ds *Draft, withWorkingMarker, deliverClosed bool) *Draft {
	now := time.Now()
	b.draftMu.Lock()
	cur := b.drafts[chatID]
	if ds != nil && cur != ds {
		b.draftMu.Unlock()
		log.Printf("bot: close draft chat %d: the live draft is no longer the one this block was streamed into", chatID)
		return nil
	}
	if cur == nil && !withWorkingMarker {
		b.draftMu.Unlock()
		return nil
	}
	var closed []map[string]any
	closedID := ""
	if cur != nil {
		closedID = cur.DraftID
	}
	if cur != nil && cur.CarriesSomething() {
		closed = cur.Blocks
	}
	if !withWorkingMarker && len(closed) == 0 {
		b.draftMu.Unlock()
		return cur
	}
	if b.drafts == nil {
		b.drafts = map[int64]*Draft{}
	}
	next := &Draft{DraftID: b.newDraftID(), LastUpdated: now}
	if withWorkingMarker {
		next.Blocks = statusLineFor(ctx, b, chatID).Compose([]map[string]any{ThinkingBlock()})
	}
	b.drafts[chatID] = next
	b.draftMu.Unlock()

	// The journal keeps the mint itself, not only the traffic around it: "how many drafts this run went
	// through" is a fact about the bridge's own decisions, and a live row that had to infer it from the
	// order of deliveries would be reading the bridge's mind from its footprints. And the closing answers
	// with what its one send came back as - the door below is called once, not twice per closing.
	outcome := "nothing-to-send"
	if len(closed) > 0 && deliverClosed {
		if b.deliverDraftBlocks(ctx, chatID, closed) {
			outcome = "taken"
		} else {
			outcome = "refused"
		}
	}
	// The record of a closing answers with what the send came back as, and a refusal names the kinds of
	// block the payload held: a line claiming delivery over a transport that answered 400 is two records of
	// one fact disagreeing, which is what this line exists to prevent (D5 of name-what-a-refused-delivery-lost).
	refused := ""
	if outcome == "refused" {
		refused = " kinds=" + strings.Join(blockKinds(closed), ",")
	}
	log.Printf("bot: draft closed chat %d: %q -> %q outcome=%s blocks=%d marker=%t%s", chatID, closedID, next.DraftID, outcome, len(closed), withWorkingMarker, refused)
	if withWorkingMarker {
		if err := b.saveDraft(ctx, chatID, next, true); err != nil {
			log.Printf("bot: saveDraft restart chat %d: %v", chatID, err)
		}
	}
	return next
}

// closeDraftForNextBlock is a block boundary in per-block cadence: what the live draft carried becomes the
// reader's message, its id is dropped for good, and the block that made the boundary streams into the
// draft that follows it.
//
// A call that has not reported is the exception the reader's run depends on. Its line says the call is
// running, and a message already sent cannot be edited again: delivering that line would leave a running
// call frozen in the chat's history, and the answer it brings would arrive as a second block in another
// message. So the line waits - it is carried into the draft that follows, where the result fills the same
// place when it comes. A draft whose blocks are all such waiting lines has nothing finished to make a
// message of, and the message the reader is watching keeps its id.
func (b *Bot) closeDraftForNextBlock(ctx context.Context, chatID int64, ds *Draft) *Draft {
	b.draftMu.Lock()
	onlyWaiting := ds.CarriesOnlyWaitingCalls()
	var carried []waitingCallLine
	if !onlyWaiting {
		carried = ds.TakeWaitingCallLines()
	}
	b.draftMu.Unlock()
	if onlyWaiting {
		log.Printf("bot: block boundary chat %d found only a call still running in the draft: the message keeps its id %q", chatID, ds.DraftID)
		return ds
	}
	next := b.endDraftAndOpenNext(ctx, chatID, ds, false, true)
	if next == nil {
		return nil
	}
	if len(carried) > 0 {
		b.draftMu.Lock()
		next.CarryWaitingCallLines(carried, ds, time.Now())
		b.draftMu.Unlock()
		next.Blocks = statusLineFor(ctx, b, chatID).Refresh(next.Blocks)
		if err := b.saveDraft(ctx, chatID, next, true); err != nil {
			log.Printf("bot: saveDraft carrying an unfinished call chat %d: %v", chatID, err)
		}
	}
	return next
}

// Detach clears the chat's session routing while keeping the agent instance
// alive until the agent settles and the idle timeout elapses.
func (b *Bot) Detach(ctx context.Context, chatID int64) error {
	if err := b.sessions.ReleaseChatSession(ctx, chatRef(chatID)); err != nil {
		return err
	}
	return b.applyMenuCommands(ctx, chatID)
}

// SendRich sends a rich formatted message via the sendRichMessage API.
func (b *Bot) SendRich(ctx context.Context, chatID int64, richMessage map[string]any, disableNotification bool) error {
	resp, err := b.tg.SendRichMessage(ctx, chatID, richMessage, disableNotification, nil, 0)
	logRichDelivery(chatID, "sendRichMessage", !disableNotification, err, richMessageContentRecord(richMessage))
	if err == nil {
		b.runs.RecordDelivery(chatRef(chatID), b.delivery.Mint(telegram.MessageIDOf(resp)))
	}
	return err
}

// renderAgentReport says out loud what the agent side reported about itself (row 4.11): the
// concept reaches this interface as a kind plus values, the sentence comes from this package's
// own table, and a concept the table has no word for is named in the daemon's log instead of
// invented into a message. A notice that is the whole message is shown as an open paragraph,
// not folded into a collapsed report footer - a collapsed group is how a report sits among a
// run's other blocks, and a word the chat has to read cannot hide behind a fold. It is
// delivered without a notification: it is news about what the agent did, not an answer the chat
// is waiting behind.
func (b *Bot) renderAgentReport(ctx context.Context, chatID int64, block *contract.Block) {
	if block == nil {
		return
	}
	line := ReportLine(block.Report)
	if line == "" {
		if block.Report.Kind != "" {
			// The concept is known and this interface declines it: the agent's own status line is not
			// relayed as a report message (the ruling is recorded in internal/ui/telegram/wording.go,
			// and row 12.2 is where agent status is meant to reach a reader at all). Said out loud,
			// because a decline the journal cannot tell apart from a missing word is indistinguishable
			// from a bug.
			log.Printf("pibot: chat %d: this interface declines to relay the agent's report %q as a message", chatID, block.Report.Kind)
			return
		}
		log.Printf("pibot: chat %d: the agent side reported %q and this interface has no word for it", chatID, block.Report.Kind)
		return
	}
	// A rich block carries its text as written. The rich API reads no MarkdownV2 inside a block
	// (reference/telegram/core_telegram_org_bots_api_types_richblockparagraph.md, and the same fact this line used
	// to ignore is written in internal/ui/telegram/rich_inline.go:11), so an escape here guards no marker - it puts a
	// backslash in front of the reader. The MarkdownV2 doors (Send, SendNotifying, SendMarkup, the menu screens) are
	// where an escape has something to guard, and they keep it.
	rm := map[string]any{"blocks": []map[string]any{{"type": "paragraph", "text": line}}}
	if err := b.SendRich(ctx, chatID, rm, true); err != nil {
		log.Printf("bot: sendRichMessage agent report chat %d: %v", chatID, err)
	}
}

// SendRichMenu sends a menu (start screen or project list) as a rich message with
// rich-text buttons, silently and with the same inline keyboard attached.
func (b *Bot) SendRichMenu(ctx context.Context, chatID int64, text string, rows []Row, budget ...int) error {
	blocks := RichBlocksFromMarkdown(text, true, richTextLimit)
	if len(blocks) == 0 {
		blocks = []map[string]any{RichBlockParagraph(ProseRichText(strings.TrimSpace(text)))}
	}
	richMessage := map[string]any{"blocks": blocks}

	replyMarkup := map[string]any{}
	if len(rows) > 0 {
		if markup := b.replyMarkup(rows, budget...); markup != nil {
			replyMarkup = markup
		}
	}

	_, err := b.tg.SendRichMessage(ctx, chatID, richMessage, true, replyMarkup, 0)
	logRichDelivery(chatID, "sendRichMessage", false, err, richMessageContentRecord(richMessage))
	return err
}

// logRichDelivery names the chat, the send method, the notification mode and the outcome of one rich
// delivery, so that "exactly one notifying message per interaction" is checkable in the logs and so that no
// record of a send claims the chat was given what the transport refused. The outcome is the transport's own
// answer, read after the call: a record written before it states an intention, and that is the lie this
// change ends (rows 1.1 and 1.2 of name-what-a-refused-delivery-lost).
// content is what the send carried, worded by richContentRecord or plainContentRecord: the characters the
// reader was shown, their leading words, and a stamp over the whole. Row 6.19 added it because a record that
// names only that a send happened cannot answer whether the same sentence went out twice.
func logRichDelivery(chatID int64, method string, notify bool, cause error, content string) {
	mode := "false"
	if notify {
		mode = "true"
	}
	outcome := "taken"
	if cause != nil {
		outcome = "refused: " + cause.Error()
	}
	log.Printf("bot: send chat %d method=%s notify=%s outcome=%s %s", chatID, method, mode, outcome, content)
}

// logDelivery is the record a plain reply leaves: the chat, the method and the notification mode. It is
// written as the send is made rather than after it, which is the state the record was in before this change
// and the state it stays in for replies - a plain reply carries no interim content of a run, and the
// transport's own record answers a refused call (D7 of name-what-a-refused-delivery-lost names this).
// content names what this send carried, in the same shape logRichDelivery records (row 6.19).
func logDelivery(chatID int64, method string, notify bool, content string) {
	mode := "false"
	if notify {
		mode = "true"
	}
	log.Printf("bot: delivered chat %d method=%s notify=%s %s", chatID, method, mode, content)
}

// SendNotifying delivers a plain reply with notifications enabled. It is reserved
// for the message that ends a run - the stop acknowledgement and the agent error
// that caught a live run - because every other bot message arrives silently.
// SendNotifying delivers a notifying plain message. replyTo names the reader's message this line answers, and
// 0 names none: the closing line of a run that left no answer words is what answers him, so it carries a reply,
// while a notice about a restart, a drain or an agent error answers no message of his (row 1.1).
func (b *Bot) SendNotifying(ctx context.Context, chatID int64, text string, replyTo int64) error {
	tgText := ToTelegram(text)
	chunks := Chunk(tgText, telegram.MessageTextMaxLen)
	for _, c := range chunks {
		logDelivery(chatID, "sendMessage", true, plainContentRecord(c))
		resp, err := b.tg.SendMessage(ctx, chatID, c, "MarkdownV2", false, replyTo)
		if err != nil {
			return err
		}
		b.runs.RecordDelivery(chatRef(chatID), b.delivery.Mint(telegram.MessageIDOf(resp)))
	}
	return nil
}

// Send delivers a plain reply silently: interface replies, command answers, menus
// and failure strings must not interrupt the Master. Only the message that ends a
// run notifies, and that delivery goes through SendNotifying.
func (b *Bot) Send(ctx context.Context, chatID int64, text string) error {
	tgText := ToTelegram(text)
	chunks := Chunk(tgText, telegram.MessageTextMaxLen)
	for _, c := range chunks {
		logDelivery(chatID, "sendMessage", false, plainContentRecord(c))
		if _, err := b.tg.SendMessage(ctx, chatID, c, "MarkdownV2", true, 0); err != nil {
			return err
		}
	}
	return nil
}

// chatIDOfEvent translates the shared conversation identity of an output-bus event back
// to the Telegram chat id this bridge keys its state by. A conversation identity that is
// not a Telegram chat id is a defect in whoever produced the event: it is logged and
// reported as unusable, never guessed at.
func chatIDOfEvent(ev contract.Event) (int64, bool) {
	id, ok := ev.Conversation.Int64()
	if !ok {
		log.Printf("bot: output event carries an unusable conversation identity %q", ev.Conversation)
		return 0, false
	}
	return id, true
}
