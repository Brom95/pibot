package bot

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/format"
	"github.com/brom/pibot/internal/manager"
	"github.com/brom/pibot/internal/pi"
	"github.com/brom/pibot/internal/telegram"
	tui "github.com/brom/pibot/internal/ui/telegram"
)

type Bot struct {
	// questionMessages maps a chat to the questions this bridge rendered into it and never resolved, keyed by
	// the answer handle, each entry naming the message the controls rode on (row 3.4 of
	// stale-question-controls-and-late-callback-answers). A question the reader answered drops out of this map,
	// so what stays in it is exactly what a run left hanging.
	questionMsgMu    sync.Mutex
	questionMessages map[int64]map[string]questionRecord
	cfg              *config.Config
	tg               telegram.Transport
	// The agent side is held as the capabilities this bridge actually asks through (internal/pi/ports.go),
	// not as one seam with every member the centre happens to have: row 3.5 removed the Harness
	// interface, so a test can be given a stand-in for exactly the capabilities it exercises, and a
	// capability no call site ever reached cannot keep hiding as a member of a god-seam.
	prompts  pi.PromptRunner
	sessions pi.ChatSessionBinder
	catalog  pi.SessionCatalogReader
	// catalogRead is the same centre value asked a different way: which sessions a project holds,
	// what one session is, and what a finished session holds are capabilities the core already
	// declares (agent.SessionCatalog), so the bridge asks them through the core's port instead of a
	// copy declared in the centre's own vocabulary - which is what row 14.3 measured as the coupling,
	// and why the reader port's ListSessions, SessionEntryByPath and LastQAEntries members are gone.
	catalogRead agent.SessionCatalog
	// naming is the reader door for session names (row 13.4): the centre puts a name on the session this
	// chat works in through the agent that is live in it, and sessionLabel shows that name in the button.
	// Row 14.3 slice 1 tried to ask this door through the core instead and measured the blockers, recorded in
	// rows 14.3 and 14.5: the door is keyed by a chat, the chat-to-session registry lives with the
	// orchestration this centre holds, and the abstraction refuses transport words in its method names.
	naming pi.SessionNamer
	// sessionKeyMap is this bridge's own mapping between a session file and the short key a session
	// button carries. It lives here rather than behind the agent seam because the reason it exists is
	// a Telegram fact - callback_data carries at most 64 bytes, a session record path is far longer -
	// and the Master put that functionality in the Telegram module on 2026-11-03. The types it works
	// with are the Telegram interface module's own.
	sessionKeyMap *tui.SessionKeys
	sessionKeyMu  sync.Mutex
	// dirKeyMap is this bridge's mapping between a directory and the short key a directory button carries
	// (row 12.5). The reason it exists is the same Telegram fact the session keys were created for: a
	// button carries at most 64 bytes of callback_data, and a live project path glued onto
	// nav:action:choose: measured 95 bytes in the journal of 2026-11-03 20:24:40, which Telegram refused to
	// deliver. The Master put that functionality in the Telegram module the same day, so the map lives in
	// internal/ui/telegram and this side only holds the instance.
	dirKeyMap *tui.DirKeys
	dirKeyMu  sync.Mutex
	// projects is the abstraction's own project port (agent.ProjectSource), the route row
	// 3.4 asks a project read to travel: the bridge asks the declared capability, not the
	// ten-method reader it happens to hold.
	projects   agent.ProjectSource
	verbosity  pi.VerbositySettings
	statusline pi.StatuslineSettings
	usage      pi.UsageReader
	commands   pi.CommandWarmer
	// notices is the centre's door for telling an agent that its session was restarted mid-run (row 12.7):
	// the bridge reports which conversations its own records say were cut, and the centre carries the notice
	// once, in the agent adapter's words, never as a chat message.
	notices pi.RestartNoticeCarrier
	// The two capabilities this bridge used to discover by asserting on the whole centre. Row 5.1
	// already stated the rule that a declared capability is not discovered by a dynamic probe; these are
	// fields now, and nil states that the capability is absent, which the asks answer with a reason
	// rather than with a fallback that pretends the capability was asked for.
	dialogs  pi.DialogDoor
	resumer  agent.Resumer
	drafts   map[int64]*draftState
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
	batches map[int64]*batchState
	batchMu sync.Mutex
	// pendingDirName holds chatID -> parent dir when waiting for a dir name
	// for a new directory creation.
	pendingDirName map[int64]string
	pendingDirMu   sync.Mutex
	// bufferStates holds per-chat buffer state for the ~30-second buffer
	// message: the time the last stream block arrived and whether a run is active.
	bufferStates map[int64]*bufferState
	bufferMu     sync.Mutex
	// stoppedChats marks chats whose run the user stopped, so that run's own
	// closing delivery arrives silently and the stop acknowledgement stays the
	// run's single notifying message. Guarded by draftMu.
	stoppedChats map[int64]bool
	// runs is the centre's durable run record (manager.RunLedgerStore): the ledger of
	// open runs, the last message delivered per chat, the resume budgets and the stop
	// reasons, kept in one document so a process that died mid-run can be reconciled from
	// disk rather than from memory that no longer exists. The bridge holds a pointer to it
	// and no rule of its own about it; the record's rules and its writer are the centre's.
	runs *manager.RunLedgerStore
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
	// restartProjectDir is the directory this deployment recorded for a rebuild, empty when it
	// recorded none. It is what /restart rebuilds in, never the bridge's working directory.
	restartProjectDir string
	// restartDoor is what performs a restart, and it is handed to the bridge rather than built by
	// it: a bridge that held the spawner would be a bridge able to escape its own service unit. The
	// centre's held request is issued through this door and no other.
	restartDoor agent.RestartDoor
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
	// deliveryWindows is the centre's delivery-window fact, stated by this bridge wherever its
	// own delivery state changes (syncDeliveryWindowLocked): while a chat has an answer being
	// written, the centre drives no resume into it.
	deliveryWindows manager.DeliveryWindows
}

// bufferState holds buffer progress state for a chat: the start time of the
// current 30-second accumulation window, whether a run is currently active,
// and the interim blocks accumulated so far for the buffer message.
type bufferState struct {
	windowStart time.Time
	active      bool
	// settling means the run reported its end but the bridge has not finished with it: the
	// answer is still being delivered and the run's record in the ledger is still open. A drain
	// that ignores this lets the process exit mid-finalisation, and the record it leaves open is
	// what makes the next process resume a chat whose run already ended.
	settling bool
	blocks   []map[string]any
}

// batchState holds a 30-second batch accumulator for the safety-net grouping:
// the accumulated blocks and the time the batch's first block arrived.
type batchState struct {
	blocks []*contract.Block
	start  time.Time
}

// draftState holds the running rich-message draft for a chat: the Telegram
// draft id and the blocks accumulated so far. It is recreated per run.
type draftState struct {
	draftID string
	blocks  []map[string]any
	// liveAnswer holds the trimmed text of an earlier mid-run answer that was
	// already delivered live as its own message. The manager carries the last
	// streamed answer text onto the run-end outcome, so finalise compares
	// against it and skips re-sending text the user already has.
	liveAnswer string
	// heldAnswer holds the newest answer text that has NOT been delivered yet.
	// Only a LATER answer block proves the held text was mid-run; otherwise the
	// held text is the run's final answer, delivered as the run's one notifying
	// final message instead of as a silent mid-run message.
	heldAnswer string
	// lastDraftHash tracks the last-sent draft content hash to avoid sending
	// identical draft content twice.
	lastDraftHash string
	// lastUpdated tracks when the draft was last pushed so we can relaunch it
	// every 30 seconds to re-notify the user if they left the chat.
	lastUpdated time.Time
}

const (
	startMenuText     = "# Help\n\n## Commands\n\n**/start** - start menu\n**/new** - new session\n**/stop** - stop\n**/status** - status\n**/compact** - compaction\n**/dir** \u003cpath\u003e - working directory\n**/info** - working dir and binary version\n**/logs** - logs tail"
	selectProjectText = "Select project:"
	selectDirText     = "Select or create project directory:"
	sessionsPerPage   = 8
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
	if b.sessions.LastDir(chatID) != "" {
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
		if !b.commands.HasAgentCommands(chatID) {
			if err := b.commands.RefreshAgentCommands(ctx, chatID); err != nil {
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
	// menuCommands and tui.ComposeMenu: the interface's own commands first, no agent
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
	setErr := b.tg.SetMyCommands(ctx, resolved)
	if setErr == nil {
		b.lastMenuCommands = signature
		log.Printf("pibot: menu registered chat=%d total=%d bot=%d agent=%d", chatID, len(resolved), botCount, agentCount)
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

// narrowMenuToDeclared re-offers the interface's own declared commands after a wider menu
// was refused or could not be fitted. Telegram registers a whole list or none of it, so a
// refusal leaves nothing registered: without this the reader keeps whatever menu happened to
// be registered before this state existed. Measured live on 2026-11-03 at 08:29:37, where
// total=59 bot=11 agent=48 was refused outright and the reader was left with the 11-command
// menu the previous registration had set.
func (b *Bot) narrowMenuToDeclared(ctx context.Context, chatID int64, commands []telegram.Command, botCount, agentCount int, refusedBy string) error {
	fallback := telegram.DedupeCommands(commands)
	if err := b.tg.SetMyCommands(ctx, fallback); err != nil {
		return fmt.Errorf("menu narrowed to %d declared commands and Telegram refused that too: %w", len(fallback), err)
	}
	b.lastMenuCommands = menuCommandSignature(fallback)
	log.Printf("pibot: menu narrowed chat=%d total=%d bot=%d agent=0 after %s refused %d agent command(s)", chatID, len(fallback), botCount, refusedBy, agentCount)
	return nil
}

// menuCommandSignature is the Telegram interface layer identity of a resolved menu
// (tui.Signature): each command name and each description with its own length, in
// registration order, so no command text can forge another command boundary.
func menuCommandSignature(commands []telegram.Command) string {
	return tui.Signature(toMenuEntries(commands))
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
	// agent side is the Telegram interface layer's decision, in tui.ComposeMenu.
	var presented []tui.Presentation
	if b.commandSet(chatID) == commandSetSession {
		// Row 13.2, measured against the live get_commands answer for this project rather than assumed: of 50
		// commands the agent reports, 33 come from packages installed in the reader own agent environment
		// (blackhole*, goal*, sisyphus, fusion*, bg/tasks/jobs/logs/kill, codemode, claude-cache, search-config),
		// 14 belong to this project (8 skills, 6 opsx prompt templates), 2 are the agent own top-level extension
		// commands and 1 is a single user skill. The list the reader sees when he types / was being filled to
		// total=60 bot=11 agent=49 with shortened=12 descriptions; the package-carried half is held out of it and
		// said out loud in the journal, while the sessions screen still carries the whole bounded block.
		offered, heldBack := offerableAgentCommands(b.agentCommands(ctx, chatID))
		if heldBack > 0 {
			log.Printf("pibot: menu curated chat=%d: %d agent command(s) carried by packages in the reader own agent environment are held out of the Telegram command list and stay on the sessions screen", chatID, heldBack)
		}
		presented = presentAgentCommands(offered)
	}
	if b.agentCommandLookup == nil {
		b.agentCommandLookup = map[string]string{}
	}
	return fromMenuEntries(tui.ComposeMenu(toMenuEntries(base), presented, b.agentCommandLookup, botMenuRules))
}

// agentCommands returns the commands the currently selected agent exposes via
// the manager. Failures degrade to no agent commands so the fixed set still
// works.
func (b *Bot) agentCommands(ctx context.Context, chatID int64) []pi.AgentCommand {
	if !b.agentWired() {
		return nil
	}
	cmds, err := b.commands.AgentCommands(ctx, chatID)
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
type agentCommandPresentation = tui.Presentation

func telegramCommandName(name string) string { return tui.CommandName(name, botMenuRules) }

func uniqueCommandName(name string, used map[string]bool) string {
	return tui.UniqueCommandName(name, used, botMenuRules)
}

// offerableAgentCommands splits what the agent offers into what the Telegram command list may advertise and
// what belongs to the reader own agent environment: a command carried by a package the reader installed is
// not a command this bridge can be driven by, and holding it out of the Telegram offer is what the reader
// asked for when he said the list is filled with nonsense. It is not taken away from him - the sessions
// screen still renders the full bounded command block and its keyboard controls (row 13.1, row 13.2).
func offerableAgentCommands(commands []pi.AgentCommand) ([]pi.AgentCommand, int) {
	offered := make([]pi.AgentCommand, 0, len(commands))
	heldBack := 0
	for _, c := range commands {
		if c.Origin == "package" {
			heldBack++
			continue
		}
		offered = append(offered, c)
	}
	return offered, heldBack
}

func presentAgentCommands(commands []pi.AgentCommand) []agentCommandPresentation {
	inputs := make([]tui.AgentCommandInput, 0, len(commands))
	for _, c := range commands {
		inputs = append(inputs, tui.AgentCommandInput{Name: c.Name, Description: c.Description, Source: c.Source})
	}
	return tui.PresentAgentCommands(inputs, botMenuRules)
}

func telegramCommandDescription(description string) string {
	return tui.CommandDescription(description, botMenuRules)
}

func shortenDescriptionTo(description string, limit int) string {
	return tui.ShortenDescriptionTo(description, limit, botMenuRules)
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
var botMenuRules = tui.Rules{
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
func toMenuEntries(commands []telegram.Command) []tui.Entry {
	entries := make([]tui.Entry, 0, len(commands))
	for _, c := range commands {
		entries = append(entries, tui.Entry{Command: c.Command, Description: c.Description})
	}
	return entries
}

func fromMenuEntries(entries []tui.Entry) []telegram.Command {
	commands := make([]telegram.Command, 0, len(entries))
	for _, e := range entries {
		commands = append(commands, telegram.Command{Command: e.Command, Description: e.Description})
	}
	return commands
}

func fitMenuDescriptions(commands []telegram.Command) ([]telegram.Command, int, int, bool) {
	fitted, shortened, ceiling, fits := tui.FitDescriptions(toMenuEntries(commands), botMenuRules)
	return fromMenuEntries(fitted), shortened, ceiling, fits
}

func descriptionTotal(commands []telegram.Command) int {
	return tui.DescriptionTotal(toMenuEntries(commands), botMenuRules)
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

// streamTagForBlock maps a universal block onto its stream tag and text.
func streamTagForBlock(b *contract.Block) (string, string) {
	if b == nil {
		return "", ""
	}
	switch b.Kind {
	case contract.BlockToolCall:
		text := strings.TrimSpace(b.Text)
		if text == "" {
			text = b.ToolName
			if b.Summary != "" {
				text = b.ToolName + ": " + b.Summary
			}
		}
		return "preformatted", text
	case contract.BlockThinking:
		return "thinking", b.Text
	case contract.BlockAnswer:
		return "paragraph", b.Text
	case contract.BlockHeading:
		return "heading", b.Text
	case contract.BlockReport:
		// The concept travels, the words are this interface's own: the bridge asks the wording table to
		// say what happened and reads no sentence out of the agent adapter. A concept this interface
		// declines to show (the agent's own status line) stops here rather than falling through to the
		// raw text the adapter handed over. A report rehydrated from a stream tag carries already-worded
		// content and no concept - the tag round trip cannot carry a concept - so that text is shown as
		// it stands, which is named as the limit of the interim path.
		line := tui.ReportLine(b.Report)
		if line == "" {
			if b.Report.Kind != "" {
				return "", ""
			}
			line = b.Text
		}
		return "report", line
	}
	return "", ""
}

// thinkingHeading is the heading text of a rendered thinking block; the thinking
// content itself is carried as the block's body (nested content blocks). The
// heading carries the thinking emoji so the reasoning trail reads as a
// distinct, expandable thought.
const thinkingHeading = "🧠 Thinking"

// toolSummaryPrefix marks a rendered tool action block inside a details block,
// so thinking blocks can be told apart from tool action blocks.
const toolSummaryPrefix = "🔧 "

// The content marker vocabulary maps every universal content kind to exactly
// one marker: prose "💬 ", thinking "🧠 Thinking", tool action "🔧 ", report
// "📋 Report" and section anchor "🔖 ". A marker is minted by these constants
// and by markProse / markSection below and is never retyped inline by a delivery
// path, so the same kind reads the same way in the draft, the buffer message,
// the final answer and the batch safety net. Each glyph is a single code point
// with no variation selector: proseMarker is 5 bytes, which is the room the
// rich-text budget reserves for it.
const (
	// proseMarker marks a common (prose) paragraph message.
	proseMarker = "💬 "
	// sectionMarker marks a run's section anchor, which is a body-size
	// paragraph rather than a heading block.
	sectionMarker = "🔖 "
	// reportSummary is the details summary of a report block.
	reportSummary = "📋 Report"
)

// contentMarkers lists every vocabulary marker. It is the single place that
// knows what "already marked" means, so a block can never end up carrying two
// markers of the same or of two different kinds.
var contentMarkers = []string{reportSummary, thinkingHeading, proseMarker, sectionMarker, toolSummaryPrefix}

// hasContentMarker reports whether text already starts with a vocabulary
// marker, which is how the prefix helpers stay idempotent.
func hasContentMarker(text string) bool {
	for _, marker := range contentMarkers {
		if strings.HasPrefix(text, marker) {
			return true
		}
	}
	return false
}

// markProse prepends the prose marker to prose text exactly once. Text that
// already carries any vocabulary marker is returned untouched, so a paragraph
// that passes through several delivery stages is marked once, and a paragraph
// that is not prose (a section anchor, for example) is never given the prose
// marker.
func markProse(text string) string {
	if strings.TrimSpace(text) == "" || hasContentMarker(text) {
		return text
	}
	return proseMarker + text
}

// markSection prepends the section marker to a run's section anchor text. Like
// markProse it is idempotent, so an anchor that reaches another delivery stage
// is not marked twice.
func markSection(text string) string {
	if strings.TrimSpace(text) == "" || hasContentMarker(text) {
		return text
	}
	return sectionMarker + text
}

// markProseBlock applies the prose marker to a rendered paragraph block, plain
// or rich text, and reports whether it marked anything. It is the recognition
// predicate and the mint point in one: a block that already carries a
// vocabulary marker keeps the kind it was minted with, so the sites that only
// have a rendered block (replayed buffer state, for example) decide what is
// prose by reading the marker constants instead of a literal, and no block ever
// ends up carrying two markers.
func markProseBlock(block map[string]any) bool {
	if block == nil || block["type"] != "paragraph" {
		return false
	}
	switch v := block["text"].(type) {
	case string:
		if hasContentMarker(v) {
			return false
		}
		block["text"] = proseMarker + v
		return true
	case []any:
		if len(v) == 0 {
			return false
		}
		if plain, ok := v[0].(string); ok {
			if hasContentMarker(plain) {
				return false
			}
			v[0] = proseMarker + plain
			return true
		}
		// Rich text that opens with a styled run: the marker goes in front of
		// it as its own plain run.
		block["text"] = append([]any{proseMarker}, v...)
		return true
	}
	return false
}

// markProseMessage marks a common message. When every block of a rendered
// message is a paragraph the message is common prose, so its first paragraph
// carries the prose marker and the rest of the paragraphs are the continuation
// of the same prose. A document-style message (headings, lists, code, tables)
// keeps the structure the agent wrote and is not force-marked.
func markProseMessage(blocks []map[string]any) {
	for _, block := range blocks {
		if block == nil || block["type"] != "paragraph" {
			return
		}
	}
	for _, block := range blocks {
		if markProseBlock(block) {
			return
		}
	}
}

// proseStreamBlock renders interim prose as a marked paragraph stream block.
// It is the one place the draft's prose paragraph is minted, so every prose
// paragraph the stream carries arrives marked and no delivery stage has to add
// the marker itself.
func proseStreamBlock(text string) map[string]any {
	return map[string]any{"type": "paragraph", "text": proseRichText(format.ToTelegram(markProse(text)))}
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

func New(cfg *config.Config) (*Bot, error) {
	if cfg.TelegramBotToken == "" {
		return nil, fmt.Errorf("telegram bot token is not configured")
	}
	tg := telegram.New(cfg.TelegramBotToken)
	pm := pi.NewManager(cfg.PiCLIPath, cfg.PiArgs, cfg.WorkingDir, cfg.MaxSessions)
	pm.SetStateFile(cfg.StateFile)
	b := &Bot{cfg: cfg, tg: tg, prompts: pm, sessions: pm, catalog: pm, catalogRead: pm, naming: pm, projects: pm, verbosity: pm, statusline: pm, usage: pm, commands: pm, dialogs: pm, resumer: pm, notices: pm, drafts: map[int64]*draftState{}, batches: map[int64]*batchState{}, pendingDirName: map[int64]string{}, bufferStates: map[int64]*bufferState{}, stoppedChats: map[int64]bool{}}
	b.runs = newRunLedger(b.runLedgerFile())
	b.runs.Load()
	ctx := context.Background()
	// A failed deleteWebhook (e.g. a transient Telegram API error) must not take
	// the whole bridge down: the update loop polls getUpdates, so a blip here
	// only means the cleanup step did not complete and should be retried later.
	if err := tg.DeleteWebhook(ctx, false); err != nil {
		log.Printf("pibot: deleteWebhook failed: %v", err)
	}
	if err := pm.Init(ctx); err != nil {
		return nil, err
	}
	// The wake-up notice for every conversation this centre remembers travels inside the startup command warm
	// (internal/pi warm_commands.go), which is the loop that already raises that session: the Master asked for
	// the notice twice on 2026-11-03 («Уведомлять сессию нужно независимо от того, закончен ран или нет») and
	// then proposed making it part of the warm («Почему бы не сделать это уведомление частью прогрева?»).
	// A separate announcement goroutine beside the warm was measured colliding with it on one freshly started
	// process (rows 12.11-12.12), and the sentence stays the centre own because the bridge may not speak
	// agent-facing words - TestPackageDependencyArrows refused an import of internal/agent/pi here twice.
	// Subscribe the run stream to the manager's output bus. The manager publishes
	// run_start / run_block / run_end per run; the ui maps the universal run output
	// onto the Telegram rich-message drafts: the draft is created at run_start,
	// appended on each interim block, and finalised at run_end so the answer is
	// one message with the reasoning ahead of it.
	b.streamCh = make(chan contract.Event, 32)
	pm.OutputBus().Subscribe(b.streamCh)
	go b.streamLoop(context.Background())

	// Start the batch safety-net ticker.
	b.startBatchTicker(ctx)

	return b, nil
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
		b.StreamStartHandler(ctx, chatID)
		// A question the previous process left unanswered is asked again here, once, before this run is
		// allowed to leave it behind again (row 4.4 of stale-question-controls-and-late-callback-answers).
		b.reaskOpenQuestion(ctx, chatID)
	case contract.RunBlock:
		b.StreamUpdateHandler(ctx, chatID, ev.Block)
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
		// A restart the operator asked for is issued here, after this run's record closed:
		// the restart never overtakes the answer it was waiting behind, and it never travels
		// through the drain window.
		b.firePendingRestart(ctx, chatID)
	case contract.RunError:
		// A run that failed leaves its questions open just as a finished one does: the controls come off here
		// too, because nothing is waiting behind them either way.
		b.clearQuestionsLeftOpen(ctx, chatID)
		b.StreamErrorHandler(ctx, chatID, ev.Text)
	case contract.QuestionAsked:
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
	}
}

// batchFlushInterval is the fixed batch window length in seconds for the safety-net.
const batchFlushInterval = 30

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
		}
	}()
}

// replayLiveDrafts re-sends the draft of every run that is still live and has gone quiet
// longer than the window. A run draft is a chat-composer draft rather than a chat message, so
// a reader who leaves the chat and comes back has nothing on screen until a draft is sent
// again: the Master ruled on 2026-11-03 that the bridge re-sends it on a timer so he can
// attach to a long run («Стрим будет перезапускаться время от времени, чтобы я мог
// подключиться к нему?»). saveDraft would refuse the identical content, so the replay clears
// the hash guard it compares against and sends the current content as it stands.
func (b *Bot) replayLiveDrafts(ctx context.Context) {
	interval := time.Duration(batchFlushInterval) * time.Second
	type replayTarget struct {
		chatID  int64
		draftID int64
		blocks  []map[string]any
	}
	var targets []replayTarget
	b.draftMu.Lock()
	now := time.Now()
	for chatID, ds := range b.drafts {
		if ds == nil || len(ds.blocks) == 0 {
			continue
		}
		if now.Sub(ds.lastUpdated) < interval {
			continue
		}
		draftID, err := strconv.ParseInt(ds.draftID, 10, 64)
		if err != nil {
			continue
		}
		ds.lastDraftHash = ""
		ds.lastUpdated = now
		targets = append(targets, replayTarget{chatID: chatID, draftID: draftID, blocks: append([]map[string]any(nil), ds.blocks...)})
	}
	b.draftMu.Unlock()
	for _, t := range targets {
		if _, err := b.tg.SendRichMessageDraft(ctx, t.chatID, t.draftID, richMessage(t.blocks), true); err != nil {
			log.Printf("bot: draft replay chat %d: %v", t.chatID, err)
		}
	}
}

// emitBufferMessages sends a new separated buffer message every 30 seconds for
// active runs, so the user sees progress even if the draft path is silent or
// the chat is not private. The buffer message contains all accumulated interim
// blocks from the current 30-second window, rendered with header and footer
// statusline blocks, paragraph blocks prefixed with 💬, delivered via
// sendRichMessage with notifications enabled; the buffer state is reset and the
// draft stream is closed and restarted so a new buffer stream and new draft
// start fresh.
func (b *Bot) emitBufferMessages(ctx context.Context) {
	now := time.Now()
	b.bufferMu.Lock()
	toEmit := make([]int64, 0)
	for id, bs := range b.bufferStates {
		if bs == nil || !bs.active || bs.windowStart.IsZero() {
			continue
		}
		if now.Sub(bs.windowStart) >= time.Duration(batchFlushInterval)*time.Second {
			toEmit = append(toEmit, id)
		}
	}
	copies := make(map[int64]*bufferState, len(b.bufferStates))
	for id, bs := range b.bufferStates {
		copies[id] = bs
	}
	b.bufferMu.Unlock()

	for _, id := range toEmit {
		b.bufferMu.Lock()
		bs := b.bufferStates[id]
		// Don't send an empty buffer: only emit when there are accumulated interim blocks.
		if bs == nil || len(bs.blocks) == 0 {
			b.bufferMu.Unlock()
			continue
		}
		// Snapshot the blocks and reset immediately under the lock so any block
		// arriving during the send goes to the new buffer, not a wiped one.
		blocksCopy := make([]map[string]any, len(bs.blocks))
		for i, blk := range bs.blocks {
			blocksCopy[i] = blk
		}
		bs.blocks = []map[string]any{}
		bs.windowStart = now
		bs.active = true
		b.syncDeliveryWindowLocked(id)
		b.bufferMu.Unlock()

		// An unmarked buffer paragraph is prose, so it gets the prose marker. A
		// block that already carries a vocabulary marker (a section anchor, for
		// example) keeps the kind it was minted with and is never given a second
		// marker; thinking/tool/report blocks are untouched.
		content := make([]map[string]any, 0, len(blocksCopy))
		for _, blk := range blocksCopy {
			markProseBlock(blk)
			// The window message is the history copy of the working text, and the Master
			// ruled on 2026-11-03 that this copy arrives collapsed: the open thinking and
			// tool blocks belong to the live stream, while what the reader scrolls back
			// through keeps them folded.
			content = append(content, collapseWorkingBlocks(blk))
		}
		blocks := statusLineFor(ctx, b, id).compose(content)
		if err := b.SendRich(ctx, id, richMessage(blocks), true); err != nil {
			log.Printf("bot: emitBufferMessages chat %d: %v", id, err)
			continue
		}
		// Close the current draft stream and start a new one, matching the
		// buffer reset so the next 30s collects fresh blocks into a new stream.
		b.closeAndRestartDraft(ctx, id)
	}
}

// sendAnswerBlocks formats and sends a final-answer message: the prose marker
// for a common (pure prose) answer, header/footer statusline, and a notifying
// send. Used notify selects the delivery mode: the run's final answer notifies,
// every interim answer is sent with disable_notification=true.
func (b *Bot) sendAnswerBlocks(ctx context.Context, chatID int64, answerText string, notify bool) {
	blocks := richBlocksFromMarkdown(answerText, true)
	// The prose marker applies to a common message only: an answer the agent wrote
	// as a document (heading, list, code, table) keeps its structure.
	markProseMessage(blocks)
	if len(blocks) > 0 {
		blocks = statusLineFor(ctx, b, chatID).compose(blocks)
		if err := b.SendRich(ctx, chatID, richMessage(blocks), !notify); err != nil {
			log.Printf("bot: sendAnswer chat %d: %v", chatID, err)
		}
	}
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
	if bs != nil && len(bs.blocks) > 0 {
		blocksCopy = make([]map[string]any, len(bs.blocks))
		for i, blk := range bs.blocks {
			blocksCopy[i] = blk
		}
		bs.blocks = []map[string]any{}
		bs.windowStart = time.Now()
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
		markProseBlock(blk)
		// The same history rule as the window dump: working text arrives folded here,
		// open only in the live draft.
		content = append(content, collapseWorkingBlocks(blk))
	}
	blocks := statusLineFor(ctx, b, chatID).compose(content)
	// Buffer content is interim: it arrives silently, never as a notification.
	if err := b.SendRich(ctx, chatID, richMessage(blocks), true); err != nil {
		log.Printf("bot: sendBufferIfActive chat %d: %v", chatID, err)
	}
}

// closeAndRestartDraft drops the current draft stream and starts a fresh draft
// stream with a thinking block so the next buffer interval accumulates into a
// new draft while the buffer message has already been sent.
func (b *Bot) closeAndRestartDraft(ctx context.Context, chatID int64) {
	b.draftMu.Lock()
	delete(b.drafts, chatID)
	b.draftMu.Unlock()

	// Start a new draft stream with a fresh thinking block.
	b.draftMu.Lock()
	if b.drafts == nil {
		b.drafts = map[int64]*draftState{}
	}
	blocks := statusLineFor(ctx, b, chatID).compose([]map[string]any{thinkingBlock()})
	ns := &draftState{draftID: b.newDraftID(), blocks: blocks, lastUpdated: time.Now()}
	b.drafts[chatID] = ns
	b.draftMu.Unlock()

	if err := b.saveDraft(ctx, chatID, ns, true); err != nil {
		log.Printf("bot: saveDraft restart chat %d: %v", chatID, err)
	}
}

// flushExpiredBatches checks every active batch and flushes those whose 30-second
// window has elapsed since their first block arrived.
func (b *Bot) flushExpiredBatches(ctx context.Context) {
	now := time.Now()
	b.batchMu.Lock()
	chatIDs := make([]int64, 0, len(b.batches))
	for id := range b.batches {
		chatIDs = append(chatIDs, id)
	}
	toFlush := make([]int64, 0)
	for _, id := range chatIDs {
		bt := b.batches[id]
		if bt != nil && now.Sub(bt.start) >= time.Duration(batchFlushInterval)*time.Second {
			toFlush = append(toFlush, id)
		}
	}
	b.batchMu.Unlock()

	for _, id := range toFlush {
		b.flushBatch(ctx, id)
	}
}

// addBatchBlock appends a stream block to the current 30-second batch for a chat,
// starting a new batch if none is active.
func (b *Bot) addBatchBlock(chatID int64, block *contract.Block) {
	b.batchMu.Lock()
	if b.batches == nil {
		b.batches = map[int64]*batchState{}
	}
	bt := b.batches[chatID]
	now := time.Now()
	if bt == nil {
		bt = &batchState{blocks: []*contract.Block{}, start: now}
		b.batches[chatID] = bt
	}
	bt.blocks = append(bt.blocks, block)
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
// run own words as though they followed the question. The draft message is finished with the content it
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
	blocks := ds.blocks
	held := ds.heldAnswer
	b.drafts[chatID] = &draftState{draftID: b.newDraftID(), lastUpdated: time.Now()}
	b.draftMu.Unlock()
	if len(blocks) > 0 {
		if err := b.finalizeDraft(ctx, chatID, blocks, true); err != nil {
			log.Printf("bot: closing the stream of chat %d before a question: %v", chatID, err)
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
	if bt == nil || len(bt.blocks) == 0 {
		return
	}
	// Skip batch delivery if the chat is active: the real-time stream already
	// delivered the draft incrementally and StreamFinaliseHandler sends the
	// final answer, so the batch would only duplicate content.
	b.draftMu.Lock()
	active := false
	if ds := b.drafts[chatID]; ds != nil && !ds.lastUpdated.IsZero() {
		active = time.Since(ds.lastUpdated) < time.Duration(batchFlushInterval)*time.Second
	}
	b.draftMu.Unlock()
	if active {
		return
	}

	blocks := make([]map[string]any, 0, len(bt.blocks))
	for _, block := range bt.blocks {
		stream, ok := b.renderBatchBlock(block)
		if !ok || stream == nil {
			continue
		}
		blocks = append(blocks, stream)
	}
	if len(blocks) == 0 {
		return
	}
	// Statusline header run, then the batch's stream blocks, then the footer.
	blocks = statusLineFor(ctx, b, chatID).compose(blocks)
	if err := b.finalizeDraft(ctx, chatID, blocks, true); err != nil {
		log.Printf("bot: sendRichMessage batch chat %d: %v", chatID, err)
	} else {
		if err := b.tg.SendChatAction(ctx, chatID, "typing"); err != nil {
			log.Printf("bot: sendChatAction typing batch chat %d: %v", chatID, err)
		}
	}
}

// renderBatchBlock converts a stream block into a rich block for batch rendering.
func (b *Bot) renderBatchBlock(block *contract.Block) (map[string]any, bool) {
	if block == nil {
		return nil, false
	}
	switch block.Kind {
	case contract.BlockToolCall:
		return toolStreamBlock(block)
	case contract.BlockThinking, contract.BlockHeading:
		tag, text := streamTagForBlock(block)
		if tag == "" {
			return nil, false
		}
		return streamBlock(tag, text)
	case contract.BlockReport:
		line := tui.ReportLine(block.Report)
		if line == "" {
			// A concept this interface declines to show stops here: falling through to the block's own
			// text is exactly how the agent's mangled status line would reach the reader as a footer.
			if block.Report.Kind != "" {
				return nil, false
			}
			// A report with no concept behind it reached this path through the tag round trip, which
			// cannot carry a concept: it already holds wording, so it is shown rather than dropped. A
			// report with neither a concept nor anything to say is not shown as an empty line.
			line = block.Text
		}
		if line == "" {
			return nil, false
		}
		return reportFooterBlock(format.ToTelegram(line)), true
	case contract.BlockAnswer:
		text := strings.TrimSpace(block.Text)
		if text == "" {
			return nil, false
		}
		// Batch prose is the same content kind as streamed prose, so it is marked
		// by the same helper: no delivery path writes the marker literal itself.
		return map[string]any{"type": "paragraph", "text": proseRichText(format.ToTelegram(markProse(text)))}, true
	}
	return nil, false
}

// handleUpdate processes a single Telegram update, logging incoming events and
// handler failures instead of letting them terminate the bot's update loop.
func (b *Bot) handleUpdate(ctx context.Context, u *telegram.TelegramUpdate) {
	if u == nil {
		return
	}
	// The Telegram update id is the delivery correlation id of the prompt that
	// this update carries: it is minted here, on the way into the handler chain,
	// so every downstream stage (dispatch / park / handoff / finalise / deliver)
	// can be traced back to the update that produced it.
	ctx = contract.WithTraceID(ctx, contract.TraceID(strconv.FormatInt(u.UpdateID, 10)))
	kind := "unknown"
	if u.Callback != nil {
		kind = "callback"
	} else if u.Message != nil {
		kind = "message"
	} else if u.EditedMessage != nil {
		kind = "edited_message"
	} else if u.ChannelPost != nil {
		kind = "channel_post"
	}
	log.Printf("pibot: incoming telegram update id=%d kind=%s", u.UpdateID, kind)
	switch {
	case u.Callback != nil:
		log.Printf("pibot: raw update id=%d kind=callback data=%q", u.UpdateID, u.Callback.Data)
	case u.Message != nil:
		log.Printf("pibot: raw update id=%d kind=message chatID=%d text=%q", u.UpdateID, u.Message.Chat.ID, u.Message.Text)
	case u.EditedMessage != nil:
		log.Printf("pibot: raw update id=%d kind=edited_message chatID=%d text=%q", u.UpdateID, u.EditedMessage.Chat.ID, u.EditedMessage.Text)
	case u.ChannelPost != nil:
		log.Printf("pibot: raw update id=%d kind=channel_post chatID=%d text=%q", u.UpdateID, u.ChannelPost.Chat.ID, u.ChannelPost.Text)
	}
	if err := b.HandleUpdate(ctx, u); err != nil {
		log.Printf("pibot: failed to handle telegram update %d: %v", u.UpdateID, err)
	}
}

// Run wires the bot from config and runs it: it builds the transport and the
// manager, connects the manager output bus to the run stream, and serves the
// Telegram update loop until ctx is cancelled.
func Run(ctx context.Context, cfg *config.Config) (*Bot, error) {
	b, err := New(cfg)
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

// syncDeliveryWindowLocked states this chat's delivery window to the centre: an answer is being
// written for it, or it is not. The window is the bridge's own buffer state read out loud - a run still
// in flight, or one whose end was reported while its answer is still being delivered, keeps the window
// open; a delivery that finished, or one a drain abandoned, closes it. The resume director reads that
// fact instead of asking this bridge whether it is busy, which is the question the design no longer
// allows the centre to ask (research.md §9).
//
// b.bufferMu must be held.
func (b *Bot) syncDeliveryWindowLocked(chatID int64) {
	bs := b.bufferStates[chatID]
	b.deliveryWindows.Set(contract.ConversationIDFromInt64(chatID), bs != nil && (bs.active || bs.settling))
}

// beginRunSettlement marks the moment a run stops being in flight without being finished: its
// answer is still being delivered and its record in the ledger is still open. Every path that
// reports a run's end goes through this, so a drain waiting for unsettled runs is waiting for what
// the bridge itself declared, not for a flag a caller happens to set.
func (b *Bot) beginRunSettlement(chatID int64) {
	b.bufferMu.Lock()
	defer b.bufferMu.Unlock()
	if bs := b.bufferStates[chatID]; bs != nil {
		bs.active = false
		bs.settling = true
		// The window stays open: the run reported its end, and its answer is still being
		// written. That stretch is exactly where a resume must not drive a second agent in.
		b.syncDeliveryWindowLocked(chatID)
	}
}

// endRunSettlement clears the mark once the answer is delivered and the run's record is closed.
func (b *Bot) endRunSettlement(chatID int64) {
	b.bufferMu.Lock()
	defer b.bufferMu.Unlock()
	if bs := b.bufferStates[chatID]; bs != nil {
		bs.settling = false
		b.syncDeliveryWindowLocked(chatID)
	}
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
		b.prompts.CloseAll(ctx)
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
	// Two working sides, because upstream may not hold itself: the prompt side carries what a chat asks for, and
	// the control side carries the answers to questions this daemon already put in front of that chat. A run that
	// opened a question can only end once one of those answers is worked out, so an answer that shares a worker
	// with the run it is waiting for is a stand-off - and the journal of 2026-11-02 shows the reader breaking it
	// by restarting the service.
	//
	// The poll offset belongs to the working sides and not to the reader: an update becomes acknowledged to
	// Telegram only once this daemon has done the work behind it, which with two sides means one prefix of
	// finished work rather than the last update either side happened to finish (pollLedger).
	prompts := make(chan *telegram.TelegramUpdate, updateQueueDepth)
	answers := make(chan *telegram.TelegramUpdate, updateQueueDepth)
	ledger := newPollLedger(b.loadPollOffset(), b.savePollOffset)
	var workers sync.WaitGroup
	workers.Add(2)
	go func() {
		defer workers.Done()
		b.workQueuedUpdates(ctx, prompts, ledger)
	}()
	go func() {
		defer workers.Done()
		b.workQueuedUpdates(ctx, answers, ledger)
	}()
	defer func() {
		close(prompts)
		close(answers)
		workers.Wait()
	}()

	failures := 0
	for {
		if b.isDraining() {
			return b.finishDrain(ctx)
		}
		updates, err := b.tg.GetUpdates(ctx, offset, 10, 30, nil)
		if err != nil {
			if ctx.Err() != nil {
				log.Printf("pibot: shutdown context cancelled, exiting poll loop")
				return nil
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
		for i := range updates {
			u := updates[i]
			if u.Callback != nil && strings.HasPrefix(u.Callback.Data, tui.DialogCallbackPrefix) {
				b.acknowledgePress(ctx, u.Callback)
			}
			queue := prompts
			if b.controlAnswerUpdate(&u) {
				queue = answers
			}
			ledger.fetched(u.UpdateID)
			if !enqueueQueuedUpdate(ctx, queue, &u) {
				return nil
			}
			if u.UpdateID > 0 {
				offset = u.UpdateID + 1
			}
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

// enqueueQueuedUpdate hands one fetched update to the working side. It reports false when the shutdown arrived
// before the update could be handed over, in which case that update was never acknowledged to Telegram and the
// next start reads it again.
func enqueueQueuedUpdate(ctx context.Context, queue chan<- *telegram.TelegramUpdate, u *telegram.TelegramUpdate) bool {
	select {
	case queue <- u:
		return true
	case <-time.After(queueRoomNoticeAfter):
		log.Printf("pibot: the side that works on updates is still busy, update id=%d is waiting for room in the queue", u.UpdateID)
		select {
		case queue <- u:
			return true
		case <-ctx.Done():
			log.Printf("pibot: shutdown while waiting for room in the update queue, update id=%d stays unread for the next start", u.UpdateID)
			return false
		}
	case <-ctx.Done():
		log.Printf("pibot: shutdown context cancelled, skipping batch")
		return false
	}
}

// workQueuedUpdates is one working side: it takes the updates it was given in the order it was given them,
// hands each one to the handler chain, and reports finished work to the ledger, which moves the poll offset
// only along the prefix of finished ids. Within one side, two presses of the same chat are worked in arrival
// order no matter when each press was acknowledged.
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

// controlAnswerUpdate reports that an update carries something a chat is answering rather than something it is
// asking for: a press on a control this daemon put in front of it, or a message that is the answer to an open
// text question. Those go to a working side of their own, because a run that opened a question can only end once
// its answer is worked out, and an answer may not queue behind the very run it is waiting for. A press on another
// kind of control - one that switches project or rebuilds a screen - can do work as long as a run can, so it
// stays on the prompt side, where it cannot delay an answer.
func (b *Bot) controlAnswerUpdate(u *telegram.TelegramUpdate) bool {
	if u == nil {
		return false
	}
	if u.Callback != nil {
		return strings.HasPrefix(u.Callback.Data, tui.DialogCallbackPrefix)
	}
	if u.Message != nil {
		return b.chatHasOpenTextQuestion(u.Message.Chat.ID)
	}
	if u.EditedMessage != nil {
		return b.chatHasOpenTextQuestion(u.EditedMessage.Chat.ID)
	}
	return false
}

// chatHasOpenTextQuestion asks the centre whether this chat has a text question open, which is what makes a
// plain message an answer rather than a new prompt (row 3.3). A harness that does not carry the dialog door
// simply means this daemon answers nothing, and that is reported as no open question rather than guessed.
func (b *Bot) chatHasOpenTextQuestion(chatID int64) bool {
	door := b.dialogs
	if door == nil {
		return false
	}
	return door.OpenTextQuestionCount(chatID) > 0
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
		return manager.DraftDelivery(d.draftID)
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
	door, ok := b.dialogs.(questionMemory)
	if !ok || door == nil {
		return
	}
	one, ok := door.TakeQuestionForReask(chatID)
	if !ok {
		return
	}
	if one.OnMessage != "" {
		id, err := strconv.ParseInt(one.OnMessage, 10, 64)
		if err != nil || id == 0 {
			log.Printf("pibot: the re-ask for chat=%d names %q as the message its controls rode on, which this bridge cannot edit", chatID, one.OnMessage)
		} else {
			text := one.Prompt
			if reason := tui.Sentence(tui.QuestionClosed); reason != "" {
				text += "\n\n" + reason
			}
			if err := b.tg.EditMessageTextWithMarkup(ctx, chatID, id, text, "", tui.ClearInlineKeyboard()); err != nil {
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
	tgText := format.ToTelegram(text)
	chunks := format.Chunk(tgText, telegram.MessageTextMaxLen)
	for _, c := range chunks {
		logDelivery(chatID, "sendMessage", false)
		if _, err := b.tg.SendMessageWithMarkup(ctx, chatID, c, "MarkdownV2", true, replyMarkup); err != nil {
			return err
		}
	}
	return nil
}

// StartScreenRows returns the rows for the Telegram start screen menu.
func (b *Bot) StartScreenRows(chatID int64) []tui.Row {
	dir := b.CurrentProject(chatID)
	if dir == "" {
		dir = b.cfg.WorkingDir
	}
	rows := []tui.Row{
		tui.Row{tui.Button{Text: tui.Sentence(tui.MenuNewSession), CallbackData: tui.NewActionCallback(b.dirKeys().KeyFor(dir)), StylePrimary: true}},
		tui.Row{tui.Button{Text: tui.Sentence(tui.MenuProjects), CallbackData: tui.ProjectsListCallback(), StylePrimary: true}},
		tui.Row{tui.Button{Text: tui.Sentence(tui.MenuLastSession), CallbackData: tui.LastActionCallback(), StylePrimary: true}},
		tui.Row{tui.Button{Text: tui.Sentence(tui.MenuSettings), CallbackData: tui.ForwardCallback(tui.ScreenDetail, ""), StylePrimary: true}},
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
func (b *Bot) SendProjectList(ctx context.Context, chatID int64, root string, page int) error {
	if root == "" {
		root = b.cfg.TelegramProjectRoot
		if root == "" {
			root = b.cfg.WorkingDir
		}
	}
	// The merged working set is the source of truth: project directories that
	// have a pi session, plus any project registered through the overlay. It is read
	// through the declared project port (row 3.4), not through the fat reader.
	dirs := b.mergedProjectDirs(ctx)
	if len(dirs) == 0 {
		keyboard := b.keyboard([]tui.Row{
			tui.Row{tui.Button{Text: tui.Sentence(tui.ProjectAdd), CallbackData: tui.AddActionCallback(b.dirKeys().KeyFor(root)), StylePrimary: true}},
			tui.Row{tui.Button{Text: tui.Sentence(tui.BackShort), CallbackData: tui.BackCallback(tui.ScreenStart), StylePrimary: true}},
		})
		logDelivery(chatID, "sendMessage", false)
		if _, err := b.tg.SendMessageWithMarkup(ctx, chatID, "No projects yet. Add one!", "", true, keyboard); err != nil {
			return err
		}
	}
	return b.SendRichMenu(ctx, chatID, selectProjectText, b.projectListRows(root, dirs, page))
}

// SendDirBrowser sends the directory browser for the given root, listing
// subdirectories so the user can select an existing project directory, choose
// the current directory as project root, create a new directory, or go up the
// directory tree. The browser uses unified nav callbacks: dir:<abs> to select,
// choose:<root> to set current dir as project root, create-newdir:<parent> to
// ask for a new dir name, up:<parent> to browse the parent directory, and back
// to the projects browser.
func (b *Bot) SendDirBrowser(ctx context.Context, chatID int64, root string) error {
	if root == "" {
		root = b.cfg.TelegramProjectRoot
		if root == "" {
			root = b.cfg.WorkingDir
		}
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		logDelivery(chatID, "sendMessage", false)
		if _, err := b.tg.SendMessage(ctx, chatID, tui.Failure(tui.FailedReadDirectory, err.Error()), "", true); err != nil {
			return err
		}
		return nil
	}
	dirs := []string{}
	for _, e := range entries {
		if e.Type().IsDir() {
			dirs = append(dirs, filepath.Join(root, e.Name()))
		}
	}
	sortDirs(dirs)
	// Every directory this browser offers is named by a key first (row 12.5): the button carries the key,
	// and the press resolves back through the same mapping to the directory the menu was rendered from.
	keys := b.dirKeys()
	rows := []tui.Row{}
	for _, d := range dirs {
		name := filepath.Base(d)
		rows = append(rows, tui.Row{tui.Button{Text: tui.Folder(name), CallbackData: tui.DirActionCallback(keys.KeyFor(d)), StylePrimary: false}})
	}
	rows = append(rows, tui.Row{tui.Button{Text: tui.Sentence(tui.DirChoose), CallbackData: tui.ChooseDirActionCallback(keys.KeyFor(root)), StylePrimary: true}})
	rows = append(rows, tui.Row{tui.Button{Text: tui.Sentence(tui.DirCreate), CallbackData: tui.CreateNewDirActionCallback(keys.KeyFor(root)), StylePrimary: true}})
	parent := filepath.Dir(root)
	rows = append(rows, tui.Row{tui.Button{Text: tui.Sentence(tui.DirUp), CallbackData: tui.UpDirActionCallback(keys.KeyFor(parent)), StylePrimary: true}})
	rows = append(rows, tui.Row{tui.Button{Text: tui.Sentence(tui.BackShort), CallbackData: tui.BackCallback(tui.ScreenProjects), StylePrimary: true}})
	return b.SendRichMenu(ctx, chatID, selectDirText, rows)
}

// sortDirs sorts a list of directory paths lexicographically by their base name.
func sortDirs(dirs []string) {
	sort.Slice(dirs, func(i int, j int) bool {
		return filepath.Base(dirs[i]) < filepath.Base(dirs[j])
	})
}

// projectListRows builds the project selector menu rows: one project per
// row, an "Add project" row and a "back" row that returns to the start menu.
func (b *Bot) projectListRows(root string, dirs []string, page int) []tui.Row {
	p := tui.GeneralPagination(len(dirs), page)
	start := 0
	end := len(dirs)
	if p.TotalPages > 1 {
		start = (p.Page - 1) * 5
		if start > len(dirs) {
			start = len(dirs)
		}
		end = start + 5
		if end > len(dirs) {
			end = len(dirs)
		}
	}
	rows := []tui.Row{}
	for i, d := range dirs[start:end] {
		name := filepath.Base(d)
		rows = append(rows, tui.Row{tui.Button{Text: tui.Folder(name), CallbackData: tui.ProjectSessionsCallback(start + i), StylePrimary: false}})
	}
	rows = append(rows, tui.Row{tui.Button{Text: tui.Sentence(tui.ProjectAdd), CallbackData: tui.AddActionCallback(b.dirKeys().KeyFor(root)), StylePrimary: true}})
	if p.HasPagination() {
		pageCb := func(pg int) string { return tui.PageCallback(tui.ScreenProjects, "", pg) }
		rows = append(rows, tui.PaginationRow(p, pageCb, nil))
	}
	rows = append(rows, tui.Row{tui.Button{Text: tui.Sentence(tui.BackShort), CallbackData: tui.BackCallback(tui.ScreenStart), StylePrimary: true}})
	return rows
}

// HandleProjectCommand answers /project subcommands.
func (b *Bot) HandleProjectCommand(ctx context.Context, msg *telegram.TelegramMessage) error {
	cmd, args := parseCommand(msg.Text)
	if cmd != "project" {
		return nil
	}
	switch {
	case len(args) == 0:
		return b.Send(ctx, msg.Chat.ID, "Commands: /project new - create project")
	case len(args) > 0 && args[0] == "new":
		root := b.cfg.TelegramProjectRoot
		if root == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return b.Send(ctx, msg.Chat.ID, tui.Sentence(tui.FailedHomeDirectoryNoReason))
			}
			root = home
		}
		return b.SendProjectList(ctx, msg.Chat.ID, root, 1)
	case len(args) > 0 && args[0] == "default":
		_ = b.sessions.SetRegistered(msg.Chat.ID, "")
		return b.Send(ctx, msg.Chat.ID, "Project disconnected. Using default working directory.")
	}
	return b.Send(ctx, msg.Chat.ID, "Commands: /project new - create project")
}

// HandleNewFolderCallback creates a new project folder under the given parent
// directory and registers it for the chat.
func (b *Bot) HandleNewFolderCallback(ctx context.Context, cb *telegram.TelegramCallbackQuery, parent string) error {
	if parent == "" {
		parent = b.cfg.TelegramProjectRoot
	}
	if parent == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, tui.Sentence(tui.FailedParentDirectoryNoReason), "", nil)
		}
		parent = home
	}
	name := "project-" + fmt.Sprintf("%d", time.Now().UnixNano())
	newDir := filepath.Join(parent, name)
	if err := os.Mkdir(newDir, 0o755); err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, tui.Failure(tui.FailedCreateProjectFolder, err.Error()), "", nil)
	}
	if err := b.RegisterProject(ctx, cb.Message.Chat.ID, newDir); err != nil {
		return err
	}
	if _, err := b.sessions.Reattach(ctx, cb.Message.Chat.ID, newDir); err != nil {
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
	if parent == "" {
		parent = b.cfg.TelegramProjectRoot
	}
	if parent == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, tui.Sentence(tui.FailedParentDirectoryNoReason), "", nil)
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
	if strings.HasPrefix(cb.Data, tui.DialogCallbackPrefix) {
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
		if err := b.sessions.SetRegistered(cb.Message.Chat.ID, arg); err != nil {
			return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, tui.Failure(tui.FailedRegisterProject, err.Error()), "", nil)
		}
		return b.SendSessionList(ctx, cb.Message.Chat.ID, arg, 1)
	case "back":
		if arg == "menu" {
			return b.editToStartMenu(ctx, cb)
		}
		return b.editToProjectList(ctx, cb, b.projectRoot())
	case "new":
		if _, err := b.sessions.Create(ctx, cb.Message.Chat.ID, arg); err != nil {
			return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, tui.Failure(tui.FailedCreateSession, err.Error()), "", nil)
		}
		if err := b.applyMenuCommands(ctx, cb.Message.Chat.ID); err != nil {
			return err
		}
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "New session created.", "", nil)
	case "projects":
		return b.SendProjectList(ctx, cb.Message.Chat.ID, arg, 1)
	case "last":
		dir := b.sessions.LastDir(cb.Message.Chat.ID)
		if dir == "" {
			dir = b.cfg.WorkingDir
		}
		if _, err := b.sessions.GetOrCreate(ctx, cb.Message.Chat.ID, dir); err != nil {
			return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, tui.Failure(tui.FailedStartSession, err.Error()), "", nil)
		}
		if err := b.applyMenuCommands(ctx, cb.Message.Chat.ID); err != nil {
			return err
		}
		if label := b.sessionLabelForPath(b.catalog.LastSession(cb.Message.Chat.ID)); label != "" {
			if sendErr := b.Send(ctx, cb.Message.Chat.ID, label); sendErr != nil {
				return sendErr
			}
		}
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Last working session started.", "", nil)
	case "add":
		return b.SendProjectList(ctx, cb.Message.Chat.ID, arg, 1)
	case "session":
		return b.startSession(ctx, cb, arg)
	case "page":
		dir, pgArg := splitTrailing(arg)
		page, err := strconv.Atoi(pgArg)
		if err != nil {
			return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Invalid page.", "", nil)
		}
		return b.SendSessionList(ctx, cb.Message.Chat.ID, dir, page)
	case "manage":
		return b.SendManageMenu(ctx, cb.Message.Chat.ID, arg)
	case "delete-all":
		return b.confirmDelete(ctx, cb, arg)
	case "confirm-delete":
		return b.doDelete(ctx, cb, arg)
	case "newfolder":
		return b.HandleNewFolderCallback(ctx, cb, arg)
	case "detail":
		return b.handleDetailCallback(ctx, cb, arg)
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
	n := tui.ParseNavCallback(cb.Data)
	log.Printf("pibot: parsed nav action=%q screen=%q id=%q page=%d", n.Action, n.Screen, n.ID, n.Page)
	switch n.Action {
	case tui.NavBack:
		if n.Screen == tui.ScreenProjects {
			return b.editToProjectList(ctx, cb, b.projectRoot())
		}
		return b.editToStartMenu(ctx, cb)
	case tui.NavForward:
		switch n.Screen {
		case tui.ScreenProjects:
			return b.SendProjectList(ctx, cb.Message.Chat.ID, n.ID, 1)
		case tui.ScreenSessions:
			return b.SendSessionList(ctx, cb.Message.Chat.ID, n.ID, 1)
		case tui.ScreenManage:
			return b.SendManageMenu(ctx, cb.Message.Chat.ID, n.ID)
		case tui.ScreenDetail:
			return b.SendDetailMenu(ctx, cb.Message.Chat.ID)
		}
	case tui.NavPage:
		if n.Screen == tui.ScreenProjects {
			return b.SendProjectList(ctx, cb.Message.Chat.ID, n.ID, n.Page)
		}
		return b.SendSessionList(ctx, cb.Message.Chat.ID, n.ID, n.Page)
	case tui.NavActionC:
		return b.HandleNavAction(ctx, cb, n)
	}
	return nil
}

// HandleNavAction routes a unified nav:action callback (new, last, add, delete-all, detail).
func (b *Bot) HandleNavAction(ctx context.Context, cb *telegram.TelegramCallbackQuery, n tui.NavCallback) error {
	switch n.Screen {
	case "new":
		// Row 12.5: the key a directory control carries is resolved back here, through the same mapping
		// that handed the menu its keys. A key this bridge never handed out is a press to refuse.
		dir, ok := b.dirKeys().Resolve(n.ID)
		if !ok {
			return b.refuseUnofferedDirKey(ctx, cb, n.ID)
		}
		if _, err := b.sessions.Create(ctx, cb.Message.Chat.ID, dir); err != nil {
			return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, tui.Failure(tui.FailedCreateSession, err.Error()), "", nil)
		}
		if err := b.applyMenuCommands(ctx, cb.Message.Chat.ID); err != nil {
			return err
		}
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "New session created.", "", nil)
	case "last":
		dir := b.sessions.LastDir(cb.Message.Chat.ID)
		if dir == "" {
			dir = b.cfg.WorkingDir
		}
		if _, err := b.sessions.GetOrCreate(ctx, cb.Message.Chat.ID, dir); err != nil {
			return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, tui.Failure(tui.FailedStartSession, err.Error()), "", nil)
		}
		if err := b.applyMenuCommands(ctx, cb.Message.Chat.ID); err != nil {
			return err
		}
		if label := b.sessionLabelForPath(b.catalog.LastSession(cb.Message.Chat.ID)); label != "" {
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
		return b.SendDirBrowser(ctx, cb.Message.Chat.ID, root)
	case "dir":
		dir, ok := b.dirKeys().Resolve(n.ID)
		if !ok {
			return b.refuseUnofferedDirKey(ctx, cb, n.ID)
		}
		if err := b.sessions.SetRegistered(cb.Message.Chat.ID, dir); err != nil {
			return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, tui.Failure(tui.FailedRegisterProject, err.Error()), "", nil)
		}
		return b.SendSessionList(ctx, cb.Message.Chat.ID, dir, 1)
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
		if err := b.sessions.SetRegistered(cb.Message.Chat.ID, root); err != nil {
			return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, tui.Failure(tui.FailedRegisterProject, err.Error()), "", nil)
		}
		return b.SendSessionList(ctx, cb.Message.Chat.ID, root, 1)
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
		return b.SendDirBrowser(ctx, cb.Message.Chat.ID, parent)
	case "sessions":
		return b.startSession(ctx, cb, n.ID)
	case "delete-all":
		return b.confirmDelete(ctx, cb, n.ID)
	case "detail":
		return b.handleDetailCallback(ctx, cb, n.ID)
	case "statusline-menu":
		return b.SendStatuslineMenu(ctx, cb.Message.Chat.ID)
	case "statusline-option":
		return b.handleStatuslineOption(ctx, cb, n.ID)
	case "statusline-submenu":
		return b.SendStatuslineElementMenu(ctx, cb.Message.Chat.ID, n.ID)
	case "statusline-position":
		return b.handleStatuslinePosition(ctx, cb, n.Element, n.Value)
	case "statusline-visibility":
		return b.handleStatuslineVisibility(ctx, cb, n.Element, n.Value)
	}
	return nil
}

// runAgentCommand routes an agent command invocation back through the agent
// prompt flow for the currently selected agent. The command text is re-dispatched
// as the agent prompt so the harness executes the invocation (extension command,
// skill template and so on).
func (b *Bot) runAgentCommand(ctx context.Context, cb *telegram.TelegramCallbackQuery, name string) error {
	// Denormalize the Telegram-safe command name back to the harness-accurate
	// command name (e.g. skill:log-diagnosis) before dispatching.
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

// projectRoot returns the configured project root directory, falling back to the
// user's home directory.
func (b *Bot) projectRoot() string {
	root := b.cfg.TelegramProjectRoot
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
	metas, err := b.projects.Projects(ctx)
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
	metas, err := b.projects.MergedProjects(ctx)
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

// editToStartMenu rewrites the current message back to the start menu.
func (b *Bot) editToStartMenu(ctx context.Context, cb *telegram.TelegramCallbackQuery) error {
	rows := b.StartScreenRows(cb.Message.Chat.ID)
	blocks := []map[string]any{telegram.RichBlockParagraph(proseRichText(startMenuText))}
	richMessage := map[string]any{"blocks": blocks}
	replyMarkup := map[string]any{}
	if len(rows) > 0 {
		if markup := b.replyMarkup(rows); markup != nil {
			replyMarkup = markup
		}
	}
	return b.tg.EditMessageTextRich(ctx, cb.Message.Chat.ID, cb.Message.ID, richMessage, replyMarkup)
}

// handleDetailCallback routes the start-screen settings menu. "menu" reopens the
// top-level detail menu; a bare stream name opens that stream's level submenu;
// "<stream>:<level>" applies the chosen level and re-renders the submenu.
func (b *Bot) handleDetailCallback(ctx context.Context, cb *telegram.TelegramCallbackQuery, arg string) error {
	chatID := cb.Message.Chat.ID
	switch arg {
	case "menu":
		return b.SendDetailMenu(ctx, chatID)
	case detailStreamThinking, detailStreamToolAction:
		return b.SendDetailLevelMenu(ctx, chatID, arg)
	}
	stream, levelArg := splitTrailing(arg)
	level, ok := pi.DetailLevelFromString(levelArg)
	if !ok {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Invalid option.", "", nil)
	}
	b.verbosity.SetDetailLevel(chatID, stream, level)
	return b.SendDetailLevelMenu(ctx, chatID, stream)
}

// SendStatuslineMenu shows the statusline submenu with element submenus.
func (b *Bot) SendStatuslineMenu(ctx context.Context, chatID int64) error {
	enabled := b.statusline.StatusLineEnabled(chatID)
	text := tui.StatusLineMenu(enabled)
	return b.SendMarkup(ctx, chatID, text, b.statuslineMenuKeyboard(enabled))
}

// SendStatuslineElementMenu shows an element submenu with position and visibility toggles.
func (b *Bot) SendStatuslineElementMenu(ctx context.Context, chatID int64, element string) error {
	visible := b.statusline.StatusLineVisibility(chatID, element)
	position := b.statusline.StatusLinePosition(chatID, element)
	// The position line names the position the centre reported. The word "header" wins over the
	// alternative in exactly the way it does today, including for a position the daemon left
	// unnamed, because that is what a reader sees today and this move promises no change.
	positionLabel := tui.Sentence(tui.PositionFooter)
	if position == "header" {
		positionLabel = tui.Sentence(tui.PositionHeader)
	}
	text := tui.ElementHeader(element) + "\n" +
		tui.Labelled(tui.PositionLabel, positionLabel) + "\n" +
		tui.Toggle(tui.StatusLineVisibility, visible)
	return b.SendMarkup(ctx, chatID, text, b.statuslineElementMenuKeyboard(element, position, visible))
}

// statuslineElementMenuKeyboard builds the statusline element submenu keyboard: the
// position toggle, the visibility toggle, plus a back button.
func (b *Bot) statuslineElementMenuKeyboard(element string, position string, visible bool) map[string]any {
	posButton := tui.Toggle(tui.PositionButtonFooter, false)
	posCallback := tui.StatuslinePositionActionCallback(element, "header")
	if position == "header" {
		posButton = tui.Toggle(tui.PositionButtonHeader, true)
		posCallback = tui.StatuslinePositionActionCallback(element, "footer")
	}
	visButton := tui.Toggle(tui.StatusLineVisibility, visible)
	visCallback := tui.StatuslineVisibilityActionCallback(element, "off")
	if visible {
		visCallback = tui.StatuslineVisibilityActionCallback(element, "on")
	}
	rows := []tui.Row{
		tui.Row{tui.Button{Text: posButton, CallbackData: posCallback, StylePrimary: true}},
		tui.Row{tui.Button{Text: visButton, CallbackData: visCallback, StylePrimary: true}},
		tui.Row{tui.Button{Text: tui.Sentence(tui.BackShort), CallbackData: tui.StatuslineActionCallback(), StylePrimary: true}},
	}
	return b.keyboard(rows)
}

// statuslineMenuKeyboard builds the statusline submenu keyboard: the enabled
// toggle, element submenu buttons, plus a back button.
func (b *Bot) statuslineMenuKeyboard(enabled bool) map[string]any {
	rows := []tui.Row{
		tui.Row{tui.Button{Text: tui.Toggle(tui.StatusLineEnabled, enabled), CallbackData: tui.StatuslineActionCallback(), StylePrimary: true}},
		tui.Row{tui.Button{Text: tui.Sentence(tui.StatusLineElementState), CallbackData: tui.StatuslineSubmenuActionCallback("state"), StylePrimary: true}},
		tui.Row{tui.Button{Text: tui.Sentence(tui.StatusLineElementProject), CallbackData: tui.StatuslineSubmenuActionCallback("project"), StylePrimary: true}},
		tui.Row{tui.Button{Text: tui.Sentence(tui.StatusLineElementContext), CallbackData: tui.StatuslineSubmenuActionCallback("context"), StylePrimary: true}},
		tui.Row{tui.Button{Text: tui.Sentence(tui.StatusLineElementTokens), CallbackData: tui.StatuslineSubmenuActionCallback("tokens"), StylePrimary: true}},
		tui.Row{tui.Button{Text: tui.Sentence(tui.StatusLineElementSession), CallbackData: tui.StatuslineSubmenuActionCallback("session"), StylePrimary: true}},
		tui.Row{tui.Button{Text: tui.Sentence(tui.BackShort), CallbackData: tui.BackCallback(tui.ScreenDetail), StylePrimary: true}},
	}
	return b.keyboard(rows)
}

// handleStatuslineOption toggles a statusline detail option for the chat.
func (b *Bot) handleStatuslineOption(ctx context.Context, cb *telegram.TelegramCallbackQuery, option string) error {
	chatID := cb.Message.Chat.ID
	current := b.statusline.StatusLineOption(chatID, option)
	if err := b.statusline.SetStatusLineOption(chatID, option, !current); err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, tui.Failure(tui.FailedStatuslineOption, err.Error()), "", nil)
	}
	return b.SendStatuslineMenu(ctx, chatID)
}

// handleStatuslinePosition toggles a statusline element's position for the chat.
func (b *Bot) handleStatuslinePosition(ctx context.Context, cb *telegram.TelegramCallbackQuery, element string, position string) error {
	chatID := cb.Message.Chat.ID
	current := b.statusline.StatusLinePosition(chatID, element)
	next := position
	if current == position {
		next = "footer"
		if position == "footer" {
			next = "header"
		}
	}
	if err := b.statusline.SetStatusLinePosition(chatID, element, next); err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, tui.Failure(tui.FailedStatuslinePosition, err.Error()), "", nil)
	}
	return b.SendStatuslineElementMenu(ctx, chatID, element)
}

// handleStatuslineVisibility toggles a statusline element's visibility for the chat.
func (b *Bot) handleStatuslineVisibility(ctx context.Context, cb *telegram.TelegramCallbackQuery, element string, visibleStr string) error {
	chatID := cb.Message.Chat.ID
	current := b.statusline.StatusLineVisibility(chatID, element)
	next := current
	if visibleStr == "on" {
		next = !current
	} else {
		next = !current
	}
	if err := b.statusline.SetStatusLineVisibility(chatID, element, next); err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, tui.Failure(tui.FailedStatuslineVisibility, err.Error()), "", nil)
	}
	return b.SendStatuslineElementMenu(ctx, chatID, element)
}

// SendDetailMenu shows the top-level detail-levels settings menu with the
// current thinking and tool-action levels, the statusline submenu, and a row
// of stream links.
func (b *Bot) SendDetailMenu(ctx context.Context, chatID int64) error {
	levels := b.verbosity.DetailLevels(chatID)
	enabled := b.statusline.StatusLineEnabled(chatID)
	// The words a reader of this menu reads are the interface's, so they are asked for by code and not
	// spelled here.
	text := tui.DetailMenuHeader(detailLevelCode(levels.Thinking), detailLevelCode(levels.ToolAction), enabled)
	return b.SendMarkup(ctx, chatID, text, b.detailMenuKeyboard(levels))
}

// detailMenuKeyboard builds the top-level settings keyboard: one link per
// stream showing its current level, the statusline submenu, plus a back button.
func (b *Bot) detailMenuKeyboard(levels pi.DetailLevels) map[string]any {
	rows := []tui.Row{
		tui.Row{
			tui.Button{Text: tui.StreamLevelLabel(tui.DetailStreamThinking, detailLevelCode(levels.Thinking)), CallbackData: tui.DetailActionCallback(detailStreamThinking), StylePrimary: false},
			tui.Button{Text: tui.StreamLevelLabel(tui.DetailStreamToolsShort, detailLevelCode(levels.ToolAction)), CallbackData: tui.DetailActionCallback(detailStreamToolAction), StylePrimary: false},
		},
		tui.Row{tui.Button{Text: tui.Sentence(tui.StatusLineSubmenu), CallbackData: tui.StatuslineActionCallback(), StylePrimary: true}},
		tui.Row{tui.Button{Text: tui.Sentence(tui.BackShort), CallbackData: tui.BackCallback(tui.ScreenStart), StylePrimary: true}},
	}
	return b.keyboard(rows)
}

// SendDetailLevelMenu shows the level submenu for a single stream, offering
// off/summary/full with the current level marked.
func (b *Bot) SendDetailLevelMenu(ctx context.Context, chatID int64, stream string) error {
	levels := b.verbosity.DetailLevels(chatID)
	current := levels.ToolAction
	if stream == detailStreamThinking {
		current = levels.Thinking
	}
	return b.SendMarkup(ctx, chatID, tui.DetailStreamHeader(detailStreamCode(stream), detailLevelCode(current)), b.detailLevelKeyboard(stream, current))
}

// detailLevelKeyboard builds the off/summary/full selector for one stream.
// replyMarkup shows a keyboard only when there are rows to show, and shows it through the same funnel
// keyboard uses. A nil result means "no markup at all", which is what the rich-message edit paths need
// to tell apart from an empty keyboard.
func (b *Bot) replyMarkup(rows []tui.Row) map[string]any {
	if len(rows) == 0 {
		return nil
	}
	return b.keyboard(rows)
}

// keyboard is the only way this bridge turns rows into a Telegram reply markup. It goes through the
// interface adapter's funnel, which looks at Telegram's callback byte limit for every button and at this
// project's own row limits for the keyboard. What it finds is logged: a button whose key Telegram will
// not deliver is a button the reader can press and get nothing from, and until the key mapping lands
// that is the only place the fact appears.
func (b *Bot) keyboard(rows []tui.Row) map[string]any {
	payload, reports := tui.Assemble(rows, telegram.CheckCallbackKey)
	for _, r := range reports {
		log.Printf("pibot: keyboard %s: %s — %s", r.Kind, r.Subject, r.Reason)
	}
	return payload
}

// detailLevelKeyboard builds the detail-level picker for one stream. It used to assemble a Telegram
// inline keyboard by hand — map literals for text, callback_data and inline_keyboard, the key spelled
// out with Sprintf and the label spelled in Russian here — which put the wire shape in two places and
// the second one in the centre. The keys and the assembly belong to the interface adapter now.
func (b *Bot) detailLevelKeyboard(stream string, current pi.DetailLevel) map[string]any {
	row := tui.Row{}
	for _, l := range []pi.DetailLevel{pi.DetailOff, pi.DetailSummary, pi.DetailFull} {
		code := detailLevelCode(l)
		label := tui.Sentence(code)
		if l == current {
			label = tui.Marked(code)
		}
		row = append(row, tui.Button{Text: label, CallbackData: tui.DetailLevelCallback(stream, string(l)), StylePrimary: false})
	}
	row = append(row, tui.Button{Text: tui.Sentence(tui.BackToMenu), CallbackData: tui.DetailBackCallback(), StylePrimary: false})
	return b.keyboard([]tui.Row{row})
}

// detailLevelCode names the wording the interface table carries for one detail level. The centre
// owns which levels exist and what a callback carries; the word a reader sees is looked up, never
// spelled here.
func detailLevelCode(l pi.DetailLevel) tui.Code {
	switch l {
	case pi.DetailSummary:
		return tui.DetailLevelSummary
	case pi.DetailFull:
		return tui.DetailLevelFull
	default:
		return tui.DetailLevelOff
	}
}

// detailStreamCode names the wording carried for one stream. The stream itself is the centre's fact;
// the name a chat reads for it is the interface's.
func detailStreamCode(stream string) tui.Code {
	if stream == detailStreamToolAction {
		return tui.DetailStreamToolActions
	}
	return tui.DetailStreamThinking
}

// editToProjectList rewrites the current message back to the project selector.
func (b *Bot) editToProjectList(ctx context.Context, cb *telegram.TelegramCallbackQuery, root string) error {
	dirs := b.projectDirs(ctx)
	rows := b.projectListRows(root, dirs, 1)
	blocks := []map[string]any{telegram.RichBlockParagraph(proseRichText(selectProjectText))}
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
func (b *Bot) SendSessionList(ctx context.Context, chatID int64, projectDirOrIndex string, page int) error {
	if b.sessionCapabilityAbsent(ctx, chatID) {
		return nil
	}
	projectDir := b.resolveProjectID(projectDirOrIndex)
	entries, err := b.catalogRead.Sessions(ctx, projectDir)
	if err != nil {
		logDelivery(chatID, "sendMessage", false)
		if _, err := b.tg.SendMessage(ctx, chatID, tui.Failure(tui.FailedLoadSessions, err.Error()), "", true); err != nil {
			return err
		}
		return nil
	}
	// Most-recent-first is this listing's order rather than something the agent store promised: the
	// core port reports which sessions exist, and how a reader walks them is this interface's call.
	// The test that used to assert this order sat in the centre next to a listing entry type only this
	// screen used, and it moved here with the order (TestSessionsAreListedMostRecentFirstAndCurrentFirst
	// in internal/bot/session_listing_order_test.go).
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].LastActiveAt.After(entries[j].LastActiveAt) })
	name := filepath.Base(projectDir)
	if name == "" {
		name = projectDir
	}
	// The selected agent's commands belong on the sessions screen only as controls: the keyboard carries
	// one per command, and the command descriptions are no longer shown here (row 13.1, closed by removal on
	// the Master's choice) - they live in the Telegram command list, curated in row 13.2.
	commands := b.agentCommands(ctx, chatID)
	if len(entries) == 0 {
		keyboard := b.keyboard([]tui.Row{
			tui.Row{tui.Button{Text: tui.Sentence(tui.SessionNew), CallbackData: tui.NewActionCallback(b.dirKeys().KeyFor(projectDir)), StylePrimary: true}},
			tui.Row{tui.Button{Text: tui.Sentence(tui.BackShort), CallbackData: tui.BackCallback(tui.ScreenProjects), StylePrimary: true}},
		})
		logDelivery(chatID, "sendMessage", false)
		if _, err := b.tg.SendMessageWithMarkup(ctx, chatID, "No sessions in "+name+" yet. Create one!", "", true, keyboard); err != nil {
			return err
		}
	}
	keyboard := b.sessionListKeyboard(projectDir, entries, page, commands)
	// Row 13.1, closed the way the Master chose on 2026-11-03: the agent command block no longer rides this
	// screen at all. It is what killed the screen in the live journal (Bad Request: message is too long at
	// 17:48:43 and 17:49:49, both on nav:forward:sessions:2) when 48 commands were glued underneath the list,
	// and the bounded version of it measured sendable but still crowded. The sessions and their navigation are
	// the whole screen now; descriptions of what the reader can type live in the Telegram command menu (13.2),
	// and every command stays pressable because the keyboard still carries one control per command.
	text := "Sessions in " + name + ":"
	logDelivery(chatID, "sendMessage", false)
	if _, err := b.tg.SendMessageWithMarkup(ctx, chatID, text, "", true, keyboard); err != nil {
		return err
	}
	return nil
}

// agentCommandRows packs the selected agent's commands into keyboard rows, packed
// per tui.MaxButtonsPerRow, and skips a command whose callback data would not fit
// Telegram's callback limit. Labels stay short - the command name - because the
// descriptions belong in the screen text, not on the buttons. It also records the
// Telegram-safe name -> agent command mapping so a press resolves back to the
// command the agent actually exposes.
func (b *Bot) agentCommandRows(commands []pi.AgentCommand) []tui.Row {
	if len(commands) == 0 {
		return nil
	}
	rows := []tui.Row{}
	row := tui.Row{}
	seen := map[string]bool{}
	for _, p := range presentAgentCommands(commands) {
		name := p.Name
		if name == "" || seen[name] {
			continue
		}
		callback := tui.AgentCommandCallback(name)
		if err := telegram.CheckCallbackKey(callback); err != nil {
			log.Printf("pibot: agent command key refused: %v", err)
			continue
		}
		seen[name] = true
		if b.agentCommandLookup == nil {
			b.agentCommandLookup = map[string]string{}
		}
		b.agentCommandLookup[name] = p.AgentName
		if len(row) >= tui.MaxButtonsPerRow {
			rows = append(rows, row)
			row = tui.Row{}
		}
		row = append(row, tui.Button{Text: tui.Command(name), CallbackData: callback, StylePrimary: false})
	}
	if len(row) > 0 {
		rows = append(rows, row)
	}
	return rows
}

// sessionListKeyboard builds the session list keyboard: a "New session" button, the
// selected agent's commands as inline controls, the session entries, and one
// controls row (Prev/Back/Manage/Next when paginated, a single Back otherwise).
// Session pagination shrinks to whatever the remaining row budget allows so the
// keyboard stays inside tui.MaxRows; if not even one session row would fit, the
// command controls are dropped rather than emitting a keyboard Telegram rejects.
func (b *Bot) sessionListKeyboard(projectDir string, entries []agent.SessionMeta, page int, commands []pi.AgentCommand) map[string]any {
	commandRows := b.agentCommandRows(commands)
	perPage := tui.MaxRows - 2 - len(commandRows)
	if perPage < 1 {
		commandRows = nil
		perPage = tui.MaxRows - 2
	}
	p := tui.PaginateSessions(len(entries), page, perPage)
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
	rows := []tui.Row{tui.Row{tui.Button{Text: tui.Sentence(tui.SessionNew), CallbackData: tui.NewActionCallback(b.dirKeys().KeyFor(projectDir)), StylePrimary: true}}}
	rows = append(rows, commandRows...)
	for _, e := range entries[start:end] {
		label := sessionLabel(e)
		rows = append(rows, tui.Row{tui.Button{Text: label, CallbackData: tui.SessionActionCallback(projectDir, b.sessionKeys().KeyFor(string(e.Ref), projectDir)), StylePrimary: false}})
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
		pageCb := func(pg int) string { return tui.PageCallback(tui.ScreenSessions, idxStr, pg) }
		controls := tui.Row{}
		if p.Page > 1 {
			controls = append(controls, tui.Button{Text: tui.Sentence(tui.PagerPrev), CallbackData: pageCb(p.Page - 1), StylePrimary: false})
		}
		controls = append(controls, tui.Button{Text: tui.Sentence(tui.BackShort), CallbackData: tui.BackCallback(tui.ScreenProjects), StylePrimary: true})
		controls = append(controls, tui.Button{Text: tui.Sentence(tui.PagerManage), CallbackData: tui.ManageActionCallback(b.projectIndex(projectDir)), StylePrimary: true})
		if p.Page < p.TotalPages {
			controls = append(controls, tui.Button{Text: tui.Sentence(tui.PagerNext), CallbackData: pageCb(p.Page + 1), StylePrimary: false})
		}
		rows = append(rows, controls)
	} else {
		rows = append(rows, tui.Row{tui.Button{Text: tui.Sentence(tui.BackShort), CallbackData: tui.BackCallback(tui.ScreenProjects), StylePrimary: true}})
	}
	return b.keyboard(rows)
}

var monthAbbrev = []string{"янг", "фг", "мар", "апр", "май", "юн", "юл", "авг", "сен", "окт", "ноя", "дек"}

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
	if title := format.TruncateContent(title, 44, "…"); title != "" {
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
	_, err := b.tg.SendMessage(ctx, chatID, tui.Failure(tui.FailedSessionCapabilityAbsent, reason), "", true)
	if err != nil {
		logDelivery(chatID, "sendMessage", false)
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
	meta, err := b.catalogRead.SessionByRef(context.TODO(), agent.SessionRef(path))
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
// "24 окт 06:50" within the current year, or "24 окт 2025" otherwise.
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
	if _, err := b.sessions.Reattach(ctx, cb.Message.Chat.ID, dir); err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, tui.Failure(tui.FailedAttachToProject, err.Error()), "", nil)
	}
	if err := b.sessions.SwitchSession(ctx, cb.Message.Chat.ID, sessionPath); err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, tui.Failure(tui.FailedOpenSession, err.Error()), "", nil)
	}
	exchanges, err := b.catalogRead.History(ctx, agent.SessionRef(sessionPath), 2)
	if err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, tui.Failure(tui.FailedLoadSessionAnswers, err.Error()), "", nil)
	}
	// The pair is laid out here, in this interface's own words: the store reports a question and an
	// answer as two values, and another interface may lay the same pair out another way.
	var summary strings.Builder
	for _, exchange := range exchanges {
		summary.WriteString(tui.SessionExchangePair(exchange.Question, exchange.Answer))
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

// manageMenuKeyboard builds the project management menu keyboard.
func (b *Bot) manageMenuKeyboard(index int) map[string]any {
	rows := []tui.Row{
		tui.Row{tui.Button{Text: tui.Sentence(tui.SessionsDeleteAll), CallbackData: tui.DeleteAllActionCallback(index), StylePrimary: false}},
		tui.Row{tui.Button{Text: tui.Sentence(tui.BackShort), CallbackData: tui.BackCallback(tui.ScreenProjects), StylePrimary: true}},
	}
	return b.keyboard(rows)
}

// SendManageMenu sends the project management menu.
func (b *Bot) SendManageMenu(ctx context.Context, chatID int64, projectDirOrIndex string) error {
	projectDir := b.resolveProjectID(projectDirOrIndex)
	name := filepath.Base(projectDir)
	if name == "" {
		name = projectDir
	}
	logDelivery(chatID, "sendMessage", false)
	if _, err := b.tg.SendMessageWithMarkup(ctx, chatID, "Manage project "+name+":", "", true, b.manageMenuKeyboard(b.projectIndex(projectDir))); err != nil {
		return err
	}
	return nil
}

// confirmDelete opens the delete confirmation dialog.
func (b *Bot) confirmDelete(ctx context.Context, cb *telegram.TelegramCallbackQuery, projectDir string) error {
	rows := []tui.Row{
		{tui.Button{Text: tui.Sentence(tui.ConfirmDelete), CallbackData: tui.ConfirmDeleteCallback(projectDir), StylePrimary: true}},
		{tui.Button{Text: tui.Sentence(tui.Cancel), CallbackData: tui.BackToProjectsCallback(), StylePrimary: false}},
	}
	return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Удалить все завершённые сессии проекта? Активные сессии сохранятся.", "", b.keyboard(rows))
}

// doDelete removes completed sessions and confirms on the current message.
func (b *Bot) doDelete(ctx context.Context, cb *telegram.TelegramCallbackQuery, projectDirOrIndex string) error {
	projectDir := b.resolveProjectID(projectDirOrIndex)
	// Which sessions are finished is the centre's answer rather than something this bridge works out of
	// a listing and hands back (row 3.4 of layered-module-architecture): the centre holds the
	// conversations, so it keeps the sessions they are on out of the removal.
	removed, err := b.catalog.DeleteCompletedSessions(projectDir)
	if err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, tui.Failure(tui.FailedDeleteSessions, err.Error()), "MarkdownV2", nil)
	}
	log.Printf("pibot: completed sessions removed from %s: %d", projectDir, removed)
	return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Completed sessions deleted.", "", b.manageMenuKeyboard(b.projectIndex(projectDir)))
}

// RegisterProject stores the project directory for a chat.
func (b *Bot) RegisterProject(ctx context.Context, chatID int64, dir string) error {
	return b.sessions.SetRegistered(chatID, dir)
}

// CurrentProject returns the registered project directory for a chat.
func (b *Bot) CurrentProject(chatID int64) string {
	if !b.agentWired() {
		return ""
	}
	return b.sessions.LastDir(chatID)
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
	if err := config.Save(b.cfg); err != nil {
		if errors.Is(err, config.ErrNoConfigFile) {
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
			id, err := strconv.ParseInt(ds.draftID, 10, 64)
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

// preserveStoppedRun delivers, silently, the run content the user had already seen
// in the draft but that no real message carries yet: the interim blocks still
// waiting in the 30-second buffer and the answer the draft is holding. The draft is
// dropped because sending any message makes it disappear anyway, which also keeps
// the aborted run's closing delivery from repeating what was just preserved.
func (b *Bot) preserveStoppedRun(ctx context.Context, chatID int64) {
	b.sendBufferIfActive(ctx, chatID)
	b.draftMu.Lock()
	held := ""
	if ds := b.drafts[chatID]; ds != nil {
		held = ds.heldAnswer
		delete(b.drafts, chatID)
	}
	b.draftMu.Unlock()
	if strings.TrimSpace(held) != "" {
		b.sendAnswerBlocks(ctx, chatID, held, false)
	}
}

// stopRun is the single path every stop request takes, whoever asked for it: the
// /stop command, the inline stop button, or the stop button Telegram shows on a
// streamed rich message draft. It preserves what the user already saw, aborts the
// run, re-registers the contextual command set for the chat, and acknowledges in
// the chat that owns the run.
func (b *Bot) stopRun(ctx context.Context, chatID int64) error {
	// The run's own closing delivery arrives silently: the acknowledgement below is
	// this run's one notifying message.
	b.markRunStopped(chatID)
	// A draft disappears once the bot sends any message, so anything the user had
	// already seen in it becomes a real message before the abort.
	b.preserveStoppedRun(ctx, chatID)
	if b.agentWired() {
		if err := b.prompts.Abort(ctx, chatID); err != nil {
			return err
		}
	}
	// The run may have registered agent commands through setMyCommands; restore the
	// contextual menu even when re-registration fails, because the user still has to
	// be told the stop landed.
	if err := b.applyMenuCommands(ctx, chatID); err != nil {
		log.Printf("bot: stopRun re-register menu chat %d: %v", chatID, err)
	}
	// SendNotifying: the run's one notifying message, so the user always gets told
	// that the stop landed.
	return b.SendNotifying(ctx, chatID, "🛑 Stopping agent...")
}

// statusEmoji returns the emoji cue for a run state: running ⏳, idle ✅,
// stopped 🛑. The project cue is 📁 and is appended by statusLine.
func statusEmoji(state string) string {
	switch state {
	case "running":
		return "⏳"
	case "stopped":
		return "🛑"
	default:
		return "✅"
	}
}

// statusLine renders the compact one-line status: "<emoji> <state> · <project>",
// falling back to "<emoji> <state>" when no project is bound.
func statusLine(state string, project string) string {
	line := statusEmoji(state) + " " + state
	if project != "" {
		line += " · " + project
	}
	return line
}

// projectName extracts a short project name from a directory path (the last
// path component), used to keep the footer statusline compact.
func projectName(dir string) string {
	if dir == "" {
		return ""
	}
	name := strings.Trim(dir, "/")
	if idx := strings.LastIndex(name, "/"); idx >= 0 {
		name = name[idx+1:]
	}
	if name == "" {
		return dir
	}
	return name
}

// statusLineParts is one chat's statusline split into the two regions a rich
// message can carry: the header run that sits above the message body (one small
// plain paragraph plus the divider rule directly under it) and the footer block
// that sits below it. A region is empty when no enabled element is positioned
// there, and both are empty when the statusline is off or has nothing to show.
type statusLineParts struct {
	header []map[string]any
	footer []map[string]any
}

// empty reports whether the statusline contributes no block at all.
func (p statusLineParts) empty() bool {
	return len(p.header) == 0 && len(p.footer) == 0
}

// compose lays out "statusline header run, content, statusline footer". The
// content blocks are kept untouched and in their original order: compose never
// inspects their types, because no content block may be a statusline marker. It
// first folds the report footers the content accumulated, so a message carries
// one report footer however many report blocks it holds.
func (p statusLineParts) compose(content []map[string]any) []map[string]any {
	content = foldReportFooters(content)
	if p.empty() {
		return content
	}
	blocks := make([]map[string]any, 0, len(p.header)+len(content)+len(p.footer))
	blocks = append(blocks, p.header...)
	blocks = append(blocks, content...)
	blocks = append(blocks, p.footer...)
	return blocks
}

// refresh re-applies the statusline to blocks accumulated across updates: the
// statusline applied before is stripped and the current one is put back in its
// place, so a draft keeps one header run and one footer instead of stacking one
// pair per update. Agent-authored blocks survive untouched wherever they sit.
// When the statusline is off nothing is stripped at all, so no content block can
// be consumed as statusline marker.
func (p statusLineParts) refresh(blocks []map[string]any) []map[string]any {
	if p.empty() {
		return blocks
	}
	return p.compose(stripStatusLine(blocks))
}

// stripStatusLine removes the statusline structure from an accumulated block
// list. The header is the LEADING run of blocks up to and including the first
// divider; the footer is EVERY footer block, wherever it sits. A draft appends
// new content after the footer an earlier update put at the end, so that footer
// ends up in the middle of the accumulated list: trimming only the tail would
// strand it and the message would carry one footer per block instead of one
// footer per message. A list that does not begin with a statusline paragraph
// followed by its divider has no header run and its content is returned whole:
// content blocks never carry a divider or a footer block, so a heading, list,
// table or quote anywhere in the draft is content, never a statusline marker.
func stripStatusLine(blocks []map[string]any) []map[string]any {
	start := 0
	for i, blk := range blocks {
		if blk["type"] == "divider" {
			start = i + 1
			break
		}
		if i > 0 || blk["type"] != "paragraph" {
			break
		}
	}
	out := make([]map[string]any, 0, len(blocks)-start)
	for _, blk := range blocks[start:] {
		if blk["type"] == "footer" {
			continue
		}
		out = append(out, blk)
	}
	return out
}

// reportFooterBlock mints the report footer: one collapsible block labeled with
// the report marker, holding the report text as a body-size paragraph. The batch
// path and the interim stream path mint it here, so a report reads the same
// wherever it lands, and it is the only place that labels a report block.
func reportFooterBlock(richText any) map[string]any {
	return map[string]any{
		"type":    "details",
		"summary": reportSummary,
		"blocks":  []map[string]any{{"type": "paragraph", "text": richText}},
		"is_open": false,
	}
}

// isReportFooterBlock reports whether a rendered block is a report footer: the
// collapsible labeled with the report marker.
func isReportFooterBlock(block map[string]any) bool {
	if block == nil || block["type"] != "details" {
		return false
	}
	sum, _ := block["summary"].(string)
	return sum == reportSummary
}

// foldReportFooters keeps one report footer per message, not one per report
// block. A message can accumulate several report blocks - a compaction, a retry,
// a summarization - and each of them is minted as its own collapsible labeled
// with the report marker. The label belongs to the message: every report footer
// after the first folds its nested content into the first one, in delivery
// order, and gives up its own block.
//
// Folding never writes through a block map it was given: the same rendered block
// is shared by the draft and the buffer state, so the footer that receives the
// folded content is copied first. That also makes folding idempotent - composing
// the same list twice folds the same footer, never into itself.
func foldReportFooters(blocks []map[string]any) []map[string]any {
	if len(blocks) < 2 {
		return blocks
	}
	out := make([]map[string]any, 0, len(blocks))
	firstIdx := -1
	folded := false
	for _, blk := range blocks {
		if !isReportFooterBlock(blk) {
			out = append(out, blk)
			continue
		}
		if firstIdx < 0 {
			firstIdx = len(out)
			out = append(out, blk)
			continue
		}
		if !folded {
			out[firstIdx] = copyReportFooter(out[firstIdx])
			folded = true
		}
		dst := out[firstIdx]
		nested, _ := dst["blocks"].([]map[string]any)
		extra, _ := blk["blocks"].([]map[string]any)
		merged := make([]map[string]any, 0, len(nested)+len(extra))
		merged = append(merged, nested...)
		merged = append(merged, extra...)
		dst["blocks"] = merged
	}
	return out
}

// copyReportFooter duplicates a report footer block and its nested block slice,
// so folding writes to the copy instead of to a block map another message
// delivery still holds.
func copyReportFooter(block map[string]any) map[string]any {
	dup := make(map[string]any, len(block))
	for k, v := range block {
		dup[k] = v
	}
	if nested, ok := block["blocks"].([]map[string]any); ok {
		cp := make([]map[string]any, len(nested))
		copy(cp, nested)
		dup["blocks"] = cp
	}
	return dup
}

// statusLineFor builds the chat's statusline as its two regions. Both are empty
// when the chat's statusline is disabled or has nothing to render. Every element
// keeps the position its owner chose in the settings menu; only the shape of the
// region that carries them is fixed here: the header is a plain paragraph, never
// a heading block, because a small statusline line must not outshout the content
// under it, and the state label carries its state word, not a bare emoji.
func statusLineFor(ctx context.Context, b *Bot, chatID int64) statusLineParts {
	var parts statusLineParts
	if !b.agentWired() || !b.statusline.StatusLineEnabled(chatID) {
		return parts
	}
	state, err := b.prompts.State(ctx, chatID)
	if err != nil || state == "" {
		state = "idle"
	}
	project := b.sessions.LastDir(chatID)
	name := projectName(project)
	if name == "" {
		name = project
	}

	headerParts := []string{}
	footerParts := []string{}

	for _, element := range []string{"state", "project", "context", "tokens", "session"} {
		visible := b.statusline.StatusLineVisibility(chatID, element)
		if !visible {
			continue
		}
		pos := b.statusline.StatusLinePosition(chatID, element)
		part := ""
		switch element {
		case "state":
			if b.statusline.StatusLineOption(chatID, "state") {
				part = statusEmoji(state) + " " + state
			}
		case "project":
			if b.statusline.StatusLineOption(chatID, "project") && name != "" {
				part = name
			}
		case "context":
			ctxTokens, ctxWindow, ctxPercent := b.usage.SessionContextUsage(chatID)
			if b.statusline.StatusLineOption(chatID, "context") && ctxWindow > 0 {
				if ctxPercent > 0 {
					part = fmt.Sprintf("%.0f%% ctx", ctxPercent)
				} else if ctxTokens > 0 {
					part = strconv.Itoa(ctxTokens) + "/" + strconv.Itoa(ctxWindow) + "ctx"
				}
			}
		case "tokens":
			inTok, outTok, total := b.usage.SessionTokenStats(chatID)
			if b.statusline.StatusLineOption(chatID, "tokens") && total > 0 {
				if inTok > 0 && outTok > 0 {
					part = strconv.Itoa(inTok) + ":" + strconv.Itoa(outTok) + "tok"
				} else {
					part = strconv.Itoa(total) + "tok"
				}
			}
		case "session":
			part = b.catalog.SessionName(chatID)
		}
		if part == "" {
			continue
		}
		if pos == "header" {
			headerParts = append(headerParts, part)
		} else {
			footerParts = append(footerParts, part)
		}
	}

	if len(headerParts) > 0 {
		parts.header = []map[string]any{
			telegram.RichBlockParagraph(telegram.RichText(strings.Join(headerParts, " · "))),
			telegram.RichBlockDivider(),
		}
	}
	if len(footerParts) > 0 {
		parts.footer = []map[string]any{telegram.RichBlockFooter(telegram.RichText(strings.Join(footerParts, " · ")))}
	}
	return parts
}

// serviceStatusMessage builds the service status message shown on boot or
// before shutdown. It reports service online indicator, binary version, active
// session count relative to max, working directory, and current service state.
func (b *Bot) serviceStatusMessage() string {
	sessions := 0
	if b.agentWired() {
		sessions = b.sessions.SessionCount()
	}
	maxSessions := b.cfg.MaxSessions
	if maxSessions <= 0 {
		maxSessions = 8
	}
	return fmt.Sprintf("🤖 pibot service online\nVersion: %s\nSessions: %d active / %d max\nWorking dir: %s\nState: running\nHint: press /start twice",
		runtime.Version(), sessions, maxSessions, b.cfg.WorkingDir)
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

// rememberChat records the chat id of an incoming update as the last seen
// chat for contextual command registration (guarded by draftMu).
func (b *Bot) rememberChat(chatID int64) {
	b.draftMu.Lock()
	defer b.draftMu.Unlock()
	b.lastChat = chatID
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
			return b.Send(ctx, msg.Chat.ID, tui.Failure(tui.FailedCreateDirectory, err.Error()))
		}
		if err := b.RegisterProject(ctx, msg.Chat.ID, newDir); err != nil {
			return b.Send(ctx, msg.Chat.ID, tui.Failure(tui.FailedRegisterProject, err.Error()))
		}
		if _, err := b.sessions.Reattach(ctx, msg.Chat.ID, newDir); err != nil {
			return b.Send(ctx, msg.Chat.ID, tui.Failure(tui.FailedReattach, err.Error()))
		}
		if err := b.applyMenuCommands(ctx, msg.Chat.ID); err != nil {
			return err
		}
		return b.Send(ctx, msg.Chat.ID, "Project registered: "+newDir)
	}
	cmd, args := parseCommand(msg.Text)
	switch cmd {
	case restartCommandName:
		// The operator's door. It is handled here, by the bridge, and is never handed to
		// a run: what a run can reach does not include bringing down its own host.
		return b.handleRestartCommand(ctx, msg.Chat.ID)
	case "start", "help":
		err := b.SendRichMenu(ctx, msg.Chat.ID, startMenuText, b.StartScreenRows(msg.Chat.ID))
		if err != nil {
			log.Printf("pibot: /start SendRichMenu ERROR: %v", err)
			return b.Send(ctx, msg.Chat.ID, startMenuText+"\n[ERROR: "+err.Error()+"]")
		}
		return nil
	case "new":
		dir := b.CurrentProject(msg.Chat.ID)
		if dir == "" {
			dir = b.cfg.WorkingDir
		}
		if _, err := b.sessions.Create(ctx, msg.Chat.ID, dir); err != nil {
			return b.Send(ctx, msg.Chat.ID, tui.Failure(tui.FailedCreateNewSession, err.Error()))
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
	case "status":
		st, err := b.prompts.State(ctx, msg.Chat.ID)
		if err != nil {
			return err
		}
		return b.Send(ctx, msg.Chat.ID, statusLine(st, b.CurrentProject(msg.Chat.ID)))
	case "compact":
		if err := b.prompts.Compact(ctx, msg.Chat.ID, "Compact context"); err != nil {
			return err
		}
		return b.Send(ctx, msg.Chat.ID, "Compaction started.")
	case "name":
		// Row 13.4, the reader door of the naming rule the Master picked («Дать имена сессиям, которые назовёт
		// агент»). A session button is built by sessionLabel as a time plus the first message of that session cut
		// to 44 characters, and a first message in this project is so often harness text (the measured journal
		// window carried 🏁 27 times and 🧠 20 times) that the reader reads emoji instead of a session. A name is
		// what fixes it: the record already carries one (session_info entries, read back by parseSessionMeta), the
		// label already prefers it, and only the door was missing. The name is put on the session by the agent that
		// is live in it - the centre refuses to write a name into a finished record - and "-" is the word that
		// clears one, because an empty argument is what the reader needs to ask what the name is.
		if len(args) == 0 {
			if current := b.naming.ChatSessionName(msg.Chat.ID); current != "" {
				return b.Send(ctx, msg.Chat.ID, "This session is named: "+current+"\n/name <name> renames it, /name - clears the name.")
			}
			return b.Send(ctx, msg.Chat.ID, "This session has no name. /name <name> gives it one, /name - clears it.")
		}
		asked := strings.Join(args, " ")
		if asked == "-" {
			asked = ""
		}
		if _, err := b.naming.NameChatSession(ctx, msg.Chat.ID, asked); err != nil {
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
		if err := b.sessions.SetDir(ctx, msg.Chat.ID, args[0]); err != nil {
			return err
		}
		return b.Send(ctx, msg.Chat.ID, "Working directory changed.")
	case "project":
		return b.HandleProjectCommand(ctx, msg)
	case "info":
		return b.HandleInfo(ctx, msg)
	case "logs":
		return b.HandleLogs(ctx, msg)
	default:
		return b.HandlePrompt(ctx, msg)
	}
}

// HandleInfo answers /info with the working directory and binary version.
func (b *Bot) HandleInfo(ctx context.Context, msg *telegram.TelegramMessage) error {
	info := "Working dir: " + b.cfg.WorkingDir + "\nBinary version: " + runtime.Version()
	return b.Send(ctx, msg.Chat.ID, info)
}

// HandleLogs answers /logs with the tail of the pibot log file.
func (b *Bot) HandleLogs(ctx context.Context, msg *telegram.TelegramMessage) error {
	const maxLines = 50
	data, err := os.ReadFile(b.cfg.LogFile)
	if err != nil {
		return b.Send(ctx, msg.Chat.ID, tui.Failure(tui.FailedReadLogFile, err.Error()))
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
	dir := b.CurrentProject(msg.Chat.ID)
	if dir == "" {
		dir = b.cfg.WorkingDir
	}
	// A message the chat sends while a text question is open is the answer to that question, not a new
	// prompt (row 3.3). This is checked before the run is opened on the record, so a chat is never
	// recorded as having a run that no prompt ever started.
	if b.takeTextQuestionAnswer(ctx, msg.Chat.ID, text, len(images) > 0 || len(attachments) > 0) {
		return nil
	}
	// The run is on the record before the prompt leaves the bridge: from this moment
	// there is a durable fact that this chat has a run which has not reported its end,
	// which is what lets a restarted bridge act on it instead of guessing.
	b.runs.OpenRun(chatRef(msg.Chat.ID), b.catalog.LastSession(msg.Chat.ID))

	pi.Trace(ctx, msg.Chat.ID, "dispatch", text)
	if err := b.prompts.SendPrompt(ctx, msg.Chat.ID, dir, text, images, attachments); err != nil {
		b.runs.CloseRun(chatRef(msg.Chat.ID))
		// The record closed without a run ever starting, so this is the settle point this
		// chat has: a restart waiting for it is issued here.
		b.firePendingRestart(ctx, msg.Chat.ID)
		return b.Send(ctx, msg.Chat.ID, tui.Failure(tui.FailedSendPrompt, err.Error()))
	}
	// Name the session the harness runs this chat in. The bridge carries it as an
	// opaque reference and never opens the file it points at.
	b.runs.SetSession(chatRef(msg.Chat.ID), b.catalog.LastSession(msg.Chat.ID))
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

func (b *Bot) Extract(ctx context.Context, msg *telegram.TelegramMessage) ([]pi.ImageContent, []string) {
	var images []pi.ImageContent
	var attachments []string
	if len(msg.Photo) > 0 {
		size := msg.Photo[0]
		for _, p := range msg.Photo {
			if p.FileID != "" {
				size = p
			}
		}
		path := filepath.Join(b.cfg.TempDir, "photos", size.FileID+".jpg")
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return nil, nil
		}
		if err := b.tg.DownloadFile(ctx, size.FileID, path); err != nil {
			return nil, nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, nil
		}
		images = append(images, pi.ImageContent{Type: "image", Data: base64.StdEncoding.EncodeToString(data), MimeType: "image/jpeg"})
		attachments = append(attachments, path)
	}
	if msg.Document != nil && msg.Document.FileID != "" {
		ext := "bin"
		if msg.Document.MimeType != "" {
			ext = strings.ReplaceAll(msg.Document.MimeType, "/", "_")
		}
		path := filepath.Join(b.cfg.TempDir, "attachments", msg.Document.FileID+"."+ext)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return nil, nil
		}
		if err := b.tg.DownloadFile(ctx, msg.Document.FileID, path); err != nil {
			return nil, nil
		}
		attachments = append(attachments, path)
	}
	return images, attachments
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
		b.drafts = map[int64]*draftState{}
	}
	blocks := statusLineFor(ctx, b, chatID).compose([]map[string]any{thinkingBlock()})
	ds := &draftState{draftID: b.newDraftID(), blocks: blocks, lastUpdated: time.Now()}
	b.drafts[chatID] = ds
	// A fresh run follows the normal notification policy again.
	delete(b.stoppedChats, chatID)
	b.draftMu.Unlock()

	b.bufferMu.Lock()
	if b.bufferStates == nil {
		b.bufferStates = map[int64]*bufferState{}
	}
	b.bufferStates[chatID] = &bufferState{windowStart: time.Now(), active: true}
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
func (b *Bot) StreamUpdateHandler(ctx context.Context, chatID int64, block *contract.Block) {
	if block == nil {
		return
	}
	b.draftMu.Lock()
	ds := b.drafts[chatID]
	held := ""
	if ds != nil {
		held = ds.heldAnswer
	}
	b.draftMu.Unlock()
	if ds == nil {
		// Ignore updates after the run already finalised (draft gone).
		return
	}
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
		stream, ok = toolStreamBlock(block)
	case contract.BlockThinking, contract.BlockHeading, contract.BlockReport:
		tag, text := streamTagForBlock(block)
		if tag == "" {
			ok = false
			stream = nil
		} else {
			stream, ok = streamBlock(tag, text)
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
			// Master reported repeatedly, last on 2026-11-03 ("Снова tool_call как
			// файналищация", wire message 16986). It is shown as an action instead.
			stream, ok = harnessCallActionBlock(answerText), true
		default:
			if stripped, named := harnessCallStrip(answerText); named {
				// A call written inside a paragraph: the reader is never shown the tags,
				// and the naming is recorded in the log so the action is not invisible.
				log.Printf("bot: harness tool call written inside prose chat %d: %s", chatID, strings.Join(harnessCallNames(answerText), ", "))
				stream, ok = proseStreamBlock(stripped), true
				proseStream = true
			} else {
				stream, ok = proseStreamBlock(answerText), true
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
			stream, ok = proseStreamBlock(text), true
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
			nd.heldAnswer = text
			if held != "" {
				nd.liveAnswer = held
			}
		}
		b.draftMu.Unlock()
		return
	}
	// Stream all blocks in ONE message: append the block to the draft and update
	// the draft incrementally so the user sees the run accumulate in a single
	// message. The final answer is delivered separately by StreamFinaliseHandler.
	ds.blocks = append(ds.blocks, stream)
	// Re-apply the statusline: strip the statusline structure it placed before
	// (the leading header run plus every footer block it left behind) and put the
	// current one back in its place. Blocks the agent authored are kept untouched
	// wherever they sit, and the message keeps one footer, not one per block.
	ds.blocks = statusLineFor(ctx, b, chatID).refresh(ds.blocks)
	ds.lastUpdated = time.Now()

	// Stream the draft incrementally so private chats see the run grow in a single
	// message in real time.
	if err := b.saveDraft(ctx, chatID, ds, true); err != nil {
		log.Printf("bot: saveDraft interim chat %d: %v", chatID, err)
	}

	// Accumulate a copy of the interim block into the buffer state so the
	// 30-second buffer message can collect all interim blocks and send them
	// together in ONE rich message. Start the 30-second window when the first
	// buffer message is added.
	b.bufferMu.Lock()
	if bs := b.bufferStates[chatID]; bs != nil {
		bs.active = true
		b.syncDeliveryWindowLocked(chatID)
		if len(bs.blocks) == 0 && stream != nil {
			bs.windowStart = time.Now()
		}
		if stream != nil && !proseStream {
			// The buffer collects the interim blocks the draft stream does not deliver
			// by itself: thinking, tool actions, reports and section anchors. Prose
			// paragraphs are excluded by their content KIND, which is known before
			// anything is rendered, so the decision still holds when a paragraph
			// renders as rich text runs instead of a plain string.
			bs.blocks = append(bs.blocks, stream)
		}
	}
	b.bufferMu.Unlock()
	// Background 30-second batch safety net: accumulate the block so a grouped
	// summary can be sent if the chat is closed and the real-time stream is
	// hidden from the user. Batches may duplicate the real-time stream.
	b.addBatchBlock(chatID, block)
}

// StreamFinaliseHandler finalizes the run: the final answer produced by the
// agent is delivered as the run's final notifying rich message via
// sendRichMessage (disable_notification=false), after the interim stream blocks
// were already delivered immediately and silently by StreamUpdateHandler as
// their own messages. The stored state is cleared so the next run starts fresh.
func (b *Bot) StreamFinaliseHandler(ctx context.Context, chatID int64, text, stopReason string) {
	b.draftMu.Lock()
	ds := b.drafts[chatID]
	if ds == nil {
		// Draft gone: the run already finalised; ignore late events.
		b.draftMu.Unlock()
		return
	}
	answerText := ""
	answerText = text
	// The answer carried on the run-end outcome is the last answer the agent
	// streamed, which is the same answer the bot is still holding. Prefer the
	// run-end text and fall back to the held answer when the run carried none.
	liveAnswer := ds.liveAnswer
	heldAnswer := ds.heldAnswer
	// A run the user stopped already acknowledged through the stop path, so this
	// closing delivery arrives silently and the acknowledgement stays the run's one
	// notifying message.
	userStopped := b.stoppedChats[chatID]
	delete(b.stoppedChats, chatID)
	if strings.TrimSpace(answerText) == "" {
		answerText = heldAnswer
	}
	// What kind of ending this is decides which message is allowed to notify.
	outcome := classifyRunStop(stopReason, answerText)
	stopped := userStopped || outcome == outcomeStopped

	// Track whether interim content was accumulated in the batch before sending.
	b.batchMu.Lock()
	hasInterimBatch := b.batches[chatID] != nil && len(b.batches[chatID].blocks) > 0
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
	delete(b.drafts, chatID)
	b.draftMu.Unlock()
	// Held text that is NOT the final answer was interim after all: deliver it
	// silently before the run's one notifying final message.
	if heldAnswer != "" && strings.TrimSpace(heldAnswer) != strings.TrimSpace(answerText) {
		b.sendAnswerBlocks(ctx, chatID, heldAnswer, false)
	}
	if harnessCallIsWhole(answerText) {
		// A run whose run-end text is only harness tool-call markup carried no answer: the
		// tags are not something the reader is served, and the closing line written for a
		// run with no answer says what happened instead.
		log.Printf("bot: run-end text was harness tool-call markup chat %d, treated as no answer", chatID)
		answerText = ""
	}
	if answerText != "" && !answerAlreadyDelivered(answerText, liveAnswer) {
		if outcome == outcomeNormal {
			b.sendAnswerBlocks(ctx, chatID, answerText, !stopped)
		} else {
			// A run that was stopped or cut short still gets its accumulated part as visible
			// content, silently: the notifying message is reserved for the outcome line, so a
			// partial answer is never read as a finished one.
			b.sendAnswerBlocks(ctx, chatID, stripSynthesizedStopMarker(answerText), false)
		}
	}
	if outcome == outcomeNormal && strings.TrimSpace(answerText) == "" {
		// A run that ended the way a finished run ends and carried no answer at all
		// still has to close with words of its own. Without this line the last thing the
		// reader saw was the leftover window dump of working blocks - a tool action read
		// as the run's finale, the bug the Master reported on 2026-11-03: "Чтение этого
		// скила почему-то уходит у тебя как финал рана, это баг".
		if err := b.SendNotifying(ctx, chatID, noAnswerNotice); err != nil {
			log.Printf("bot: no-answer closing line chat %d: %v", chatID, err)
		}
	}
	if outcome == outcomeInterrupted {
		// The one message that must interrupt the Master: the answer he waits for is not
		// coming, and that has to be said plainly. A run the drain ended also gets told what cut
		// it, because the Master is watching the reinstall that caused it.
		notice := interruptionNotice
		if b.takeDrainCut(chatID) {
			notice = drainInterruptionNotice
		}
		if err := b.SendNotifying(ctx, chatID, notice); err != nil {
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

// isHarnessTagLine reports that a line is nothing but a harness tag, opening or closing.
func isHarnessTagLine(line string) bool {
	line = strings.TrimSpace(line)
	return strings.HasPrefix(line, "<") && strings.HasSuffix(line, ">")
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
	summary := toolSummaryPrefix + strings.Join(names, ", ")
	args := strings.TrimSpace(harnessCallStripTags(text))
	if args == "" {
		args = summary
	}
	return map[string]any{
		"type":    "details",
		"summary": summary,
		"blocks":  []map[string]any{{"type": "paragraph", "text": proseRichText(format.ToTelegram(args))}},
		"is_open": true,
	}
}

// sessionKeys returns this bridge's session key mapping, created on first use: the Bot is built
// in several places, including tests that build a Bot literal rather than calling a constructor,
// and the mapping has to be the same one that handed a menu its keys and the one that resolves the
// press back.
func (b *Bot) sessionKeys() *tui.SessionKeys {
	b.sessionKeyMu.Lock()
	defer b.sessionKeyMu.Unlock()
	if b.sessionKeyMap == nil {
		b.sessionKeyMap = tui.NewSessionKeys()
	}
	return b.sessionKeyMap
}

// dirKeys returns this bridge's directory key mapping, created on first use for the same reason the
// session mapping is created lazily: a Bot is built in several places including tests that build a Bot
// literal, and the map that handed a menu its keys has to be the map that resolves the press back.
func (b *Bot) dirKeys() *tui.DirKeys {
	b.dirKeyMu.Lock()
	defer b.dirKeyMu.Unlock()
	if b.dirKeyMap == nil {
		b.dirKeyMap = tui.NewDirKeys()
	}
	return b.dirKeyMap
}

// refuseUnofferedDirKey answers a press whose directory key this bridge never handed out (row 12.5). The
// reader is told in the words this interface owns what was refused, the journal names the key, and the
// directory is not registered: while a directory control carried a path, whatever a client put in the
// press became this chat's project, including a directory no menu ever offered.
func (b *Bot) refuseUnofferedDirKey(ctx context.Context, cb *telegram.TelegramCallbackQuery, key string) error {
	log.Printf("pibot: directory key %q is not one this bridge handed out: press refused chat=%d data=%q", key, cb.Message.Chat.ID, cb.Data)
	return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, tui.Sentence(tui.FailedUnofferedDirectoryKey), "", nil)
}

// noAnswerNotice is the outcome line of a run that ended without an answer: the closing
// words that keep a working-block dump from being read as the run's ending.
var noAnswerNotice = tui.Sentence(tui.RunClosedWithoutAnswer)

// collapseWorkingBlocks returns the history shape of a working block: a thinking or a
// tool expander arrives folded in a window message. The block is copied rather than
// mutated, because the very same map is standing open in the chat's live draft.
func collapseWorkingBlocks(blk map[string]any) map[string]any {
	if blk == nil {
		return nil
	}
	kind, _ := blk["type"].(string)
	summary, _ := blk["summary"].(string)
	working := kind == "details" && (strings.Contains(summary, thinkingHeading) || strings.Contains(summary, toolSummaryPrefix))
	if !working {
		if nested, ok := blk["blocks"].([]map[string]any); ok {
			blk["blocks"] = collapseWorkingBlocksIn(nested)
		}
		return blk
	}
	folded := make(map[string]any, len(blk))
	for k, v := range blk {
		folded[k] = v
	}
	folded["is_open"] = false
	if nested, ok := blk["blocks"].([]map[string]any); ok {
		folded["blocks"] = collapseWorkingBlocksIn(nested)
	}
	return folded
}

// collapseWorkingBlocksIn maps the collapse over a list of blocks.
func collapseWorkingBlocksIn(blocks []map[string]any) []map[string]any {
	out := make([]map[string]any, 0, len(blocks))
	for _, blk := range blocks {
		out = append(out, collapseWorkingBlocks(blk))
	}
	return out
}

// interruptionNotice is the plain outcome line for an interrupted run: one short
// sentence, no formatting markers, and it carries the interruption notification.
var interruptionNotice = tui.Sentence(tui.RunInterrupted)

// drainInterruptionNotice is the outcome line of a run the drain ended by asking the manager to
// finish it. It names the daemon restart, because a chat that is watching a reinstall happen is
// not served by an unexplained interruption.
var drainInterruptionNotice = tui.Sentence(tui.DaemonRestarted)

// synthesizedStopMarker is the system line the agent harness writes into the streamed
// text when it cut the run. It is harness bookkeeping, not answer text, so it never
// reaches the Master as part of an answer.
var synthesizedStopMarker = tui.Sentence(tui.GenerationStopped)

// classifyRunStop decides what kind of ending this is. "stop" is what the live agent
// reports for every finished run, so that is the normal case; a stop the agent itself
// announced is a stop; and any reason the bridge cannot recognise - including no reason
// at all, which is what a dead stream leaves behind - is an interruption, never a
// finished answer.
func classifyRunStop(stopReason, text string) runOutcome {
	if strings.Contains(text, synthesizedStopMarker) {
		return outcomeStopped
	}
	switch strings.ToLower(strings.TrimSpace(stopReason)) {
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
func answerAlreadyDelivered(answerText, liveAnswer string) bool {
	if liveAnswer == "" {
		return false
	}
	return strings.TrimSpace(answerText) == strings.TrimSpace(liveAnswer)
}

// richBlocksFromMarkdown converts markdown-ish assistant text (the final
// answer, and thinking content) into Telegram rich blocks. Fenced code regions
// become preformatted blocks carrying clean code text (with the fence language
// when detected); ATX headings become section heading blocks; markdown lists
// become list blocks; prose becomes paragraph blocks with Telegram markdown
// resolved (resolveProse). Block-level constructs survive instead of being
// stripped into plain text, and over-long prose is split into several paragraph
// blocks without truncating content, so plain answers are unaffected.
func richBlocksFromMarkdown(text string, resolveProse bool) []map[string]any {
	answerText := strings.TrimSpace(text)
	if answerText == "" {
		return nil
	}
	resolve := func(s string) string {
		if resolveProse {
			return format.ToTelegram(s)
		}
		return s
	}
	var blocks []map[string]any
	var prose strings.Builder
	flushProse := func() {
		paraText := strings.TrimSpace(prose.String())
		prose.Reset()
		if paraText == "" {
			return
		}
		if resolveProse {
			paraText = format.ToTelegram(paraText)
		}
		for _, chunk := range splitRichText(paraText, richTextLimit) {
			if chunk = strings.TrimSpace(chunk); chunk != "" {
				blocks = append(blocks, telegram.RichBlockParagraph(proseRichText(chunk)))
			}
		}
	}
	var list *tui.ListRun
	flushList := func() {
		if list == nil {
			return
		}
		if b := richListBlock(list, resolve); b != nil {
			blocks = append(blocks, b)
		}
		list = nil
	}
	var tableRows [][]string
	flushTable := func() {
		if len(tableRows) == 0 {
			return
		}
		rows := make([][]any, 0, len(tableRows))
		for i, row := range tableRows {
			cells := make([]any, 0, len(row))
			for _, c := range row {
				cell := map[string]any{"text": proseRichText(c)}
				if i == 0 {
					cell["is_header"] = true
				}
				cells = append(cells, cell)
			}
			rows = append(rows, cells)
		}
		blocks = append(blocks, telegram.RichBlockTable(rows))
		tableRows = nil
	}
	inFence := false
	lang := ""
	var code strings.Builder
	flushCode := func() {
		if inFence {
			flushProse()
			blocks = append(blocks, telegram.RichBlockPreformatted(lang, strings.TrimSpace(code.String())))
			code.Reset()
			inFence = false
		}
	}
	for _, line := range strings.Split(answerText, "\n") {
		trimmed := strings.TrimRight(line, " \t")
		if inFence {
			if isFenceEnd(trimmed) {
				flushCode()
			} else {
				code.WriteString(line)
				code.WriteString("\n")
			}
			continue
		}
		if isTableRowLine(trimmed) {
			flushProse()
			flushList()
			cells := splitTableRowCells(trimmed)
			if len(cells) >= 2 && !isTableSeparatorRow(cells) {
				tableRows = append(tableRows, cells)
			}
			continue
		}
		flushTable()
		if isFenceStart(trimmed) {
			inFence = true
			lang = fenceLanguage(trimmed)
			code.Reset()
			continue
		}
		if size := headingSize(trimmed); size > 0 {
			flushProse()
			flushList()
			blocks = append(blocks, telegram.RichBlockHeading(size, telegram.RichText(unescapeRichText(resolve(strings.TrimSpace(strings.TrimLeft(trimmed[size:], " \t")))))))
			continue
		}
		if item, ok := tui.ParseListItem(trimmed); ok {
			indent := item.Indent
			if list == nil || !list.Accepts(item, indent) {
				flushList()
				list = &tui.ListRun{Ordered: item.Ordered, BaseIndent: indent}
			}
			list.Add(item, indent)
			continue
		}
		flushList()
		if strings.TrimSpace(trimmed) == "" {
			// A blank line terminates the current markdown paragraph.
			flushProse()
			continue
		}
		prose.WriteString(line)
		prose.WriteString("\n")
	}
	flushCode()
	flushProse()
	flushTable()
	flushList()
	return blocks
}

// isTableRowLine reports whether a trimmed line is a markdown table row:
// it must start with a pipe. Table rows are detected outside code fences so
// that a final answer renders them as a native rich table block instead of
// leaking raw pipe markers into prose.
// isTableRowLine reports whether a line is a markdown table row. Table rows are detected outside
// code fences so that a final answer renders them as a native rich table block instead of leaking raw
// pipe markers into prose. The test itself is internal/format's, shared with the stripper.
func isTableRowLine(line string) bool { return format.IsTableRow(line) }

// splitTableRowCells splits one markdown table row into its trimmed cells,
// dropping the empty wrappers produced by the leading and trailing pipes. A
// row such as "| a | b |" yields [a b]; "| --- | :-- |" yields [--- :--].
// splitTableRowCells splits one markdown table row into its trimmed cells. The concept lives in
// internal/format now; the bridge reads the one utility instead of carrying its own copy of the pipe
// stripping.
func splitTableRowCells(line string) []string { return format.TableCells(line) }

// isTableSeparatorRow reports whether the cells form a GFM separator row:
// every cell holds only dashes and alignment colons (for example --- or :--).
func isTableSeparatorRow(cells []string) bool {
	if len(cells) == 0 {
		return false
	}
	for _, c := range cells {
		if c == "" {
			return false
		}
		for _, r := range c {
			if r != '-' && r != ':' && r != '_' {
				return false
			}
		}
	}
	return true
}

// headingSize reports the ATX markdown heading level (1-6) of a line, or 0
// when the line is not a heading. A heading marker must be followed by a space
// (or end of line) and carry non-empty content.
func headingSize(line string) int {
	level := 0
	i := 0
	for i < len(line) && line[i] == '#' && level < 6 {
		level++
		i++
	}
	if level == 0 || (i < len(line) && line[i] != ' ' && line[i] != '\t') || strings.TrimSpace(line[i:]) == "" {
		return 0
	}
	return level
}

// richTextLimit is the max rendered rich-text length of one paragraph block
// before the content is split into several blocks without truncating. The
// budget is derived from the prose marker: len(proseMarker) bytes are held
// free so that the marker a common paragraph message carries can never push a
// delivered block past Telegram's 4096-byte limit.
const richTextLimit = telegram.MessageTextMaxLen - len(proseMarker)

// splitRichText splits s into chunks of at most limit characters, preferring
// line boundaries, so over-long content becomes several blocks instead of one
// over-limit rich text.
func splitRichText(s string, limit int) []string {
	if limit <= 0 || len(s) <= limit {
		return []string{s}
	}
	var chunks []string
	for len(s) > limit {
		cut := limit
		if idx := strings.LastIndexByte(s[:limit], '\n'); idx >= 0 {
			cut = idx + 1
		}
		chunks = append(chunks, strings.TrimSpace(s[:cut]))
		s = s[cut:]
	}
	chunks = append(chunks, strings.TrimSpace(s))
	return chunks
}

// proseRichText converts resolved prose into rich text: plain runs stay plain
// strings and bold spans become bold rich text objects, so a final rich message
// carries rich text instead of markdown markers such as "*bold*".
func proseRichText(s string) any {
	// Single resolve + unescape pass over resolved prose: strip markdown that
	// has no rich-text equivalent (inline code, tables, leftovers) and convert
	// bold markers into bold rich text. The result carries no raw markdown.
	s = format.StripMarkdownTables(s)
	s = format.StripProseInline(s)
	s = format.NormalizeBoldMarkers(s)
	spans := format.BoldSpans(s)
	if len(spans) == 0 {
		// Escapes are removed last: while they are still in the text they mark which
		// characters are literals, so stripping cannot invent emphasis from them.
		return unescapeRichText(s)
	}
	runs := make([]any, 0, len(spans)*2+1)
	prev := 0
	for _, sp := range spans {
		if sp[0] > prev {
			runs = append(runs, unescapeRichText(format.StripProseInline(s[prev:sp[0]])))
		}
		content := unescapeRichText(format.StripProseInline(s[sp[0]+1 : sp[1]-1]))
		runs = append(runs, map[string]any{"type": "bold", "text": content})
		prev = sp[1]
	}
	if prev < len(s) {
		runs = append(runs, unescapeRichText(format.StripProseInline(s[prev:])))
	}
	if len(runs) == 1 {
		return runs[0]
	}
	return runs
}

// unescapeRichText strips markdown escape backslashes from plain rich text, so
// a final rich message carries literal characters instead of "\!"/"\*" markers.
func unescapeRichText(s string) string {
	if !strings.ContainsRune(s, '\\') {
		return s
	}
	runes := []rune(s)
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(runes); i++ {
		if runes[i] == '\\' && i+1 < len(runes) {
			i++
		}
		b.WriteRune(runes[i])
	}
	return b.String()
}

// richListBlock renders a finished list run as a Telegram rich list block. The run
// already holds the items, their style and their checkbox state: this is the one place
// that turns them into Telegram block dictionaries, and it stays in the bridge until 4.4
// moves the rendering itself, because these dictionaries are transport shapes.
func richListBlock(l *tui.ListRun, resolve func(string) string) map[string]any {
	if l == nil || len(l.Items) == 0 {
		return nil
	}
	items := make([]any, 0, len(l.Items))
	for i := range l.Items {
		if strings.TrimSpace(l.Items[i].Text) == "" {
			continue
		}
		item := map[string]any{
			"blocks": []map[string]any{telegram.RichBlockParagraph(proseRichText(resolve(l.Items[i].Text)))},
		}
		if l.Items[i].Task {
			item["has_checkbox"] = true
			item["is_checked"] = l.Items[i].Checked
		}
		if l.Ordered {
			item["type"] = "1"
			item["value"] = i + 1
		}
		items = append(items, item)
	}
	if len(items) == 0 {
		return nil
	}
	return telegram.RichBlockList(items)
}

// isFenceStart reports whether a line opens a code fence. Fences use a run of
// three or more backticks or tildes as the marker, optionally tagged with a
// language. A single backtick is inline code, not a fence start.
// isFenceStart reports whether a line opens a code fence. The rule is internal/format's, shared with
// the markdown stripper: a run of three or more backticks or tildes, optionally tagged with a
// language. A single backtick is inline code, not a fence start.
func isFenceStart(line string) bool { return format.IsFenceStart(line) }

// isFenceEnd reports whether a line closes a code fence: a bare run of fence
// marker characters (backticks and/or tildes).
func isFenceEnd(line string) bool {
	if line == "" {
		return false
	}
	for _, r := range line {
		if r != '`' && r != '~' {
			return false
		}
	}
	return true
}

// fenceLanguage extracts the optional language tag from a fence opening line.
func fenceLanguage(line string) string {
	s := strings.TrimSpace(line)
	s = strings.TrimLeft(s, "`~")
	return strings.TrimSpace(s)
}

// StreamErrorHandler sends a plain-text error message for a failed run. The
// error is distinct from the streamed rich-message draft: the user gets a plain
// notification instead of a half-finished stream, and the stored draft is
// cleared so the next run starts fresh.
func (b *Bot) StreamErrorHandler(ctx context.Context, chatID int64, text string) {
	b.draftMu.Lock()
	held := ""
	if ds := b.drafts[chatID]; ds != nil {
		held = ds.heldAnswer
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
		err = b.SendNotifying(ctx, chatID, "Agent error: "+text)
	}
	if err != nil {
		log.Printf("bot: agent error delivery chat %d: %v", chatID, err)
	}
}

// draftBlocksContent renders the draft's blocks into a single string used only
// to tell whether the draft content actually changed since the last push.
func draftBlocksContent(blocks []map[string]any) string {
	if len(blocks) == 0 {
		return ""
	}
	parts := make([]string, 0, len(blocks))
	for _, b := range blocks {
		parts = append(parts, blockContentKey(b))
	}
	return strings.Join(parts, "|")
}

// blockContentKey describes one block completely for the draft dedup: its type,
// its text (plain or rich runs), its summary, and every block nested under it.
// A collapsible whose summary or nested content changed is different draft
// content: describing only the type and the top-level text would call two
// thinking, tool or report blocks identical, and the draft would never be
// updated with what the agent produced.
func blockContentKey(block map[string]any) string {
	if block == nil {
		return "<nil>"
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%T:%v", block["type"], block["text"]))
	if sum, ok := block["summary"].(string); ok && sum != "" {
		sb.WriteString("|sum:")
		sb.WriteString(sum)
	}
	switch nested := block["blocks"].(type) {
	case []map[string]any:
		if len(nested) > 0 {
			sb.WriteString("|{")
			for _, n := range nested {
				sb.WriteString(blockContentKey(n))
			}
			sb.WriteString("}")
		}
	case []any:
		if len(nested) > 0 {
			sb.WriteString("|{")
			for _, n := range nested {
				if m, ok := n.(map[string]any); ok {
					sb.WriteString(blockContentKey(m))
				} else {
					sb.WriteString(fmt.Sprintf("%T:%v", n, n))
				}
			}
			sb.WriteString("}")
		}
	}
	return sb.String()
}

// saveDraft pushes the partial rich message (blocks so far) as a draft.
// canStop shows the stop button while the run is in flight. A push whose content
// is identical to the previous one is skipped, so the draft is not resent for
// nothing.
func (b *Bot) saveDraft(ctx context.Context, chatID int64, ds *draftState, canStop bool) error {
	h := draftBlocksContent(ds.blocks)
	if h == ds.lastDraftHash {
		// Identical content since last send; skip to avoid duplicate draft delivery.
		return nil
	}
	ds.lastDraftHash = h
	draftID, err := strconv.ParseInt(ds.draftID, 10, 64)
	if err != nil {
		return err
	}
	_, err = b.tg.SendRichMessageDraft(ctx, chatID, draftID, richMessage(ds.blocks), canStop)
	return err
}

// finalizeDraft finalises the run's final rich message via sendRichMessage. The
// final answer is delivered as rich blocks built from markdown (rich text:
// headings / lists / code / paragraphs); an empty block list means there is
// nothing to persist. disableNotification controls whether the final delivery
// notifies the user (the final answer notifies; streamed content is delivered silently).
func (b *Bot) finalizeDraft(ctx context.Context, chatID int64, blocks []map[string]any, disableNotification bool) error {
	if len(blocks) == 0 {
		return nil
	}
	logDelivery(chatID, "sendRichMessage", !disableNotification)
	_, err := b.tg.SendRichMessage(ctx, chatID, map[string]any{"blocks": blocks}, disableNotification, nil)
	return err
}

// richMessage builds the bare InputRichMessage content (blocks) from the
// accumulated blocks. The Telegram client places it directly as the rich_message
// field when sending, so no wrapper, version or draft_id may be added here.
func richMessage(blocks []map[string]any) map[string]any {
	return map[string]any{"blocks": blocks}
}

// thinkingBlock is the "thinking" placeholder shown at the start of a run. It
// renders an animated "Thinking..." placeholder in the draft and cannot appear
// in a regular message, so it is dropped on finalise.
func thinkingBlock() map[string]any {
	return map[string]any{"type": "thinking", "text": "Thinking..."}
}

// streamBlock renders an interim block for a stream tag. It returns false for an
// unknown tag or empty text. Block types follow the Telegram Bot API InputRichBlock
// shapes: "pre" for preformatted text, "blockquote" for streamed reasoning and
// "paragraph" for streamed text.
// toolDetailsBlock renders a tool action as a collapsible details block. The
// summary carries the one-line "🔧 <tool>: <summary>" header (the tool name
// plus its argument when known); the nested block holds the action text. The
// block is collapsed by default, so a run of tool actions reads as compact
// summaries until the user expands one.
func toolDetailsBlock(text string) (map[string]any, bool) {
	t := strings.TrimSpace(text)
	if t == "" {
		return nil, false
	}
	return map[string]any{
		"type":    "details",
		"summary": toolSummaryPrefix + t,
		"blocks":  []map[string]any{{"type": "paragraph", "text": proseRichText(format.ToTelegram(t))}},
	}, true
}

// toolStreamBlock renders a tool-call block as a collapsible details block. The
// collapsed summary carries the one-line tool-action header: the bare tool
// name, without the action arguments. The nested block carries the action
// payload as a multiline code block with JSON syntax when the action carries a
// raw tool-call JSON payload, falling back to the human-readable action text.
// The block is OPEN in the run stream, by the Master's ruling of 2026-11-03: a
// reader sees what the agent side did without expanding each action, and each
// action still travels as a block of its own rather than as answer prose.
func toolStreamBlock(b *contract.Block) (map[string]any, bool) {
	summary := strings.TrimSpace(b.ToolName)
	human := strings.TrimSpace(b.Text)
	if summary == "" {
		if looksLikeJSONPayload(human) {
			// A call this bridge cannot name has nothing to show it: naming it is all
			// the reader would get, and the payload it carried is not the agent speaking.
			return nil, false
		}
		summary = human
	}
	if summary == "" {
		return nil, false
	}
	nested := human
	if nested == "" || looksLikeJSONPayload(nested) {
		nested = summary
	}
	return map[string]any{
		"type":    "details",
		"summary": toolSummaryPrefix + summary,
		"blocks":  []map[string]any{{"type": "paragraph", "text": proseRichText(format.ToTelegram(nested))}},
		"is_open": true,
	}, true
}

// looksLikeJSONPayload reports that a block carries a tool-call argument payload
// rather than words the agent chose.
func looksLikeJSONPayload(text string) bool {
	trimmed := strings.TrimSpace(text)
	if !strings.HasPrefix(trimmed, "{") {
		return false
	}
	return json.Valid([]byte(trimmed))
}

// thinkingStreamBlock renders an interim thinking block as a collapsible details
// block: the summary carries the "Thinking" heading and the nested blocks hold
// the thinking content as the block body. The block is OPEN in the run stream:
// the Master's ruling of 2026-11-03 keeps the working text visible without a tap,
// while the block stays a block of its own so it is never read as answer prose.
func thinkingStreamBlock(text string) (map[string]any, bool) {
	t := strings.TrimSpace(text)
	if t == "" {
		return nil, false
	}
	blocks := richBlocksFromMarkdown(t, true)
	if len(blocks) == 0 {
		return nil, false
	}
	return map[string]any{
		"type":    "details",
		"summary": thinkingHeading,
		"blocks":  blocks,
		"is_open": true,
	}, true
}

// streamBlock renders an interim block for a stream tag. It returns false for an
// unknown tag or empty text.
//
// Block shapes follow the Telegram Bot API InputRichBlock types:
//   - "heading"     -> SectionHeading (size 2) as a visual anchor.
//   - "preformatted" -> Details: a collapsible tool action whose summary is the
//     "🔧 <tool>: <summary>" one-line header and whose nested block carries the
//     action text.
//   - "thinking"    -> Details: a collapsible thinking block whose summary is the
//     "Thinking" heading and whose nested block carries the thinking content.
//   - "paragraph"  -> Paragraph: streamed answer text.
func streamBlock(tag, text string) (map[string]any, bool) {
	t := strings.TrimSpace(text)
	if t == "" {
		return nil, false
	}
	switch tag {
	case "heading":
		// A run's section anchor is content, not chrome: it is minted as a
		// body-size paragraph carrying the section marker instead of a Telegram
		// heading block. A heading block is the one rich block type that cannot
		// sit inside a details block, so minting anchors as plain marked
		// paragraphs is what makes every interim block placeable: only the run's
		// opening header and closing footer stay outside a details block.
		return map[string]any{"type": "paragraph", "text": proseRichText(format.ToTelegram(markSection(t)))}, true
	case "preformatted":
		block, ok := toolStreamBlock(&contract.Block{Kind: contract.BlockToolCall, Text: t})
		if !ok {
			return nil, false
		}
		return block, true
	case "thinking":
		block, ok := thinkingStreamBlock(t)
		if !ok {
			return nil, false
		}
		return block, true
	case "paragraph":
		return proseStreamBlock(t), true
	case "report":
		return reportFooterBlock(proseRichText(format.ToTelegram(t))), true
	default:
		return nil, false
	}
}

// Detach clears the chat's session routing while keeping the agent instance
// alive until the agent settles and the idle timeout elapses.
func (b *Bot) Detach(ctx context.Context, chatID int64) error {
	if err := b.sessions.Detach(ctx, chatID); err != nil {
		return err
	}
	return b.applyMenuCommands(ctx, chatID)
}

// SendRich sends a rich formatted message via the sendRichMessage API.
func (b *Bot) SendRich(ctx context.Context, chatID int64, richMessage map[string]any, disableNotification bool) error {
	logDelivery(chatID, "sendRichMessage", !disableNotification)
	resp, err := b.tg.SendRichMessage(ctx, chatID, richMessage, disableNotification, nil)
	if err == nil {
		b.runs.RecordDelivery(chatRef(chatID), contract.DeliveryRef(telegram.MessageIDOf(resp)))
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
	line := tui.ReportLine(block.Report)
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
	rm := map[string]any{"blocks": []map[string]any{{"type": "paragraph", "text": format.ToTelegram(line)}}}
	if err := b.SendRich(ctx, chatID, rm, true); err != nil {
		log.Printf("bot: sendRichMessage agent report chat %d: %v", chatID, err)
	}
}

// SendRichMenu sends a menu (start screen or project list) as a rich message with
// rich-text buttons, silently and with the same inline keyboard attached.
func (b *Bot) SendRichMenu(ctx context.Context, chatID int64, text string, rows []tui.Row) error {
	blocks := richBlocksFromMarkdown(text, true)
	if len(blocks) == 0 {
		blocks = []map[string]any{telegram.RichBlockParagraph(proseRichText(strings.TrimSpace(text)))}
	}
	richMessage := map[string]any{"blocks": blocks}

	replyMarkup := map[string]any{}
	if len(rows) > 0 {
		if markup := b.replyMarkup(rows); markup != nil {
			replyMarkup = markup
		}
	}

	logDelivery(chatID, "sendRichMessage", false)
	_, err := b.tg.SendRichMessage(ctx, chatID, richMessage, true, replyMarkup)
	return err
}

// logDelivery names the chat, the send method and the notification mode of one
// delivery, so "exactly one notifying message per interaction" is checkable in
// the logs: Telegram's own response to a send carries no notification field.
func logDelivery(chatID int64, method string, notify bool) {
	mode := "false"
	if notify {
		mode = "true"
	}
	log.Printf("bot: delivered chat %d method=%s notify=%s", chatID, method, mode)
}

// SendNotifying delivers a plain reply with notifications enabled. It is reserved
// for the message that ends a run - the stop acknowledgement and the agent error
// that caught a live run - because every other bot message arrives silently.
func (b *Bot) SendNotifying(ctx context.Context, chatID int64, text string) error {
	tgText := format.ToTelegram(text)
	chunks := format.Chunk(tgText, telegram.MessageTextMaxLen)
	for _, c := range chunks {
		logDelivery(chatID, "sendMessage", true)
		resp, err := b.tg.SendMessage(ctx, chatID, c, "MarkdownV2", false)
		if err != nil {
			return err
		}
		b.runs.RecordDelivery(chatRef(chatID), contract.DeliveryRef(telegram.MessageIDOf(resp)))
	}
	return nil
}

// Send delivers a plain reply silently: interface replies, command answers, menus
// and failure strings must not interrupt the Master. Only the message that ends a
// run notifies, and that delivery goes through SendNotifying.
func (b *Bot) Send(ctx context.Context, chatID int64, text string) error {
	tgText := format.ToTelegram(text)
	chunks := format.Chunk(tgText, telegram.MessageTextMaxLen)
	for _, c := range chunks {
		logDelivery(chatID, "sendMessage", false)
		if _, err := b.tg.SendMessage(ctx, chatID, c, "MarkdownV2", true); err != nil {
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
