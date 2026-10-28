package bot

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/format"
	"github.com/brom/pibot/internal/pi"
	"github.com/brom/pibot/internal/telegram"
)

type Bot struct {
	cfg            *config.Config
	tg             telegram.Transport
	pi             pi.Harness
	drafts         map[int64]*draftState
	draftMu        sync.Mutex
	lastChat       int64
	lastCommandSet string
	draftSeq       int64
	// streamCh is the output-bus subscription channel: the manager publishes
	// universal run events here and the bot dispatches them onto the drafts.
	streamCh chan pi.Event
}

// draftState holds the running rich-message draft for a chat: the Telegram
// draft id and the blocks accumulated so far. It is recreated per run.
type draftState struct {
	draftID string
	blocks  []map[string]any
	// answer holds the streamed answer paragraph block for live runs; finalise
	// sends it as its own rich message and keeps it out of the persisted stream.
	answer map[string]any
}

const (
	startMenuText     = "Help:\n/start - start\n/new - new session\n/stop - stop\n/status - status\n/compact - compaction\n/dir <path> - working directory\n/info - working dir and binary version\n/logs - logs tail"
	selectProjectText = "Select project:"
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

// homeCommands is the contextual command set for chats without a bound session.
var homeCommands = []telegram.Command{
	{Command: "start", Description: "Start the bot"},
	{Command: "help", Description: "Show help"},
	{Command: "new", Description: "Start a new session"},
	{Command: "project", Description: "Manage projects"},
	{Command: "info", Description: "Show working directory info"},
	{Command: "logs", Description: "Show logs tail"},
}

// sessionCommands is the contextual command set shown while a session is bound.
var sessionCommands = []telegram.Command{
	{Command: "new", Description: "Start a new session"},
	{Command: "status", Description: "Show agent status"},
	{Command: "compact", Description: "Compact context"},
	{Command: "stop", Description: "Stop the agent"},
	{Command: "detach", Description: "Detach session"},
	{Command: "logs", Description: "Show logs tail"},
}

// commandSet picks the contextual command set from the chat's session state.
func (b *Bot) commandSet(chatID int64) string {
	if b.pi == nil {
		return commandSetHome
	}
	if b.pi.LastDir(chatID) != "" {
		return commandSetSession
	}
	return commandSetHome
}

// applyMenuCommands registers the contextual command set for the chat via
// setMyCommands. The Telegram menu is global to the bot, so the set is chosen
// from the chat's session state and re-registered only when it changes. The
// selected agent's own commands (tools and skills) are merged in with their
// descriptions so the menu surfaces the agent capabilities.
func (b *Bot) applyMenuCommands(ctx context.Context, chatID int64) error {
	set := b.commandSet(chatID)
	commands := homeCommands
	inSession := set == commandSetSession
	if inSession {
		// While a session is bound the menu registers the manager commands
		// (/start and friends) above the session commands, plus the selected
		// agent's commands on top of that.
		commands = append([]telegram.Command{}, homeCommands...)
		commands = append(commands, sessionCommands...)
	}
	if set == b.lastCommandSet {
		return nil
	}
	b.lastCommandSet = set
	if inSession {
		// A session is bound: drop the cached agent command set so the merged
		// menu re-resolves the selected agent's tools and skills instead of
		// reusing a stale or empty cached entry.
		if err := b.pi.RefreshAgentCommands(ctx, chatID); err != nil {
			return err
		}
	}
	return b.tg.SetMyCommands(ctx, b.menuCommands(ctx, chatID, commands))
}

// menuCommands merges the base command set with the commands the currently
// selected agent exposes through the manager. Agent command names are
// normalized to Telegram-safe command names; descriptions come from the agent
// and fall back to the source when the agent did not provide one. Agent
// commands (tools and skills) are surfaced only while the user is in a session
// context; the home command set stays bot-level only.
func (b *Bot) menuCommands(ctx context.Context, chatID int64, base []telegram.Command) []telegram.Command {
	commands := []telegram.Command{}
	seen := map[string]bool{}
	add := func(c telegram.Command) {
		if seen[c.Command] {
			return
		}
		seen[c.Command] = true
		commands = append(commands, c)
	}
	for _, c := range base {
		add(c)
	}
	// Agent commands (tools and skills) are only merged into the menu while
	// the user is in a session context; the home set stays bot-level only.
	if b.commandSet(chatID) == commandSetSession {
		for _, c := range b.agentCommands(ctx, chatID) {
			name := telegramCommandName(c.Name)
			if name == "" || seen[name] {
				continue
			}
			description := c.Description
			if description == "" {
				description = c.Source + " command"
			}
			add(telegram.Command{Command: name, Description: description})
		}
	}
	return commands
}

// agentCommands returns the commands the currently selected agent exposes via
// the manager. Failures degrade to no agent commands so the fixed set still
// works.
func (b *Bot) agentCommands(ctx context.Context, chatID int64) []pi.AgentCommand {
	if b.pi == nil {
		return nil
	}
	cmds, err := b.pi.AgentCommands(ctx, chatID)
	if err != nil {
		return nil
	}
	return cmds
}

// telegramCommandName normalizes an agent command name into a Telegram-safe
// bot command name: lowercase, alnum/underscore only, at most 64 chars. It
// returns an empty string when no Telegram-safe name can be derived.
func telegramCommandName(name string) string {
	var sb strings.Builder
	lastUnderscore := false
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' {
			sb.WriteRune(r)
			lastUnderscore = r == '_'
			continue
		}
		if !lastUnderscore {
			sb.WriteByte('_')
			lastUnderscore = true
		}
	}
	out := sb.String()
	if len(out) > 64 {
		out = out[:64]
	}
	return out
}

// streamBlockForTag converts a manager stream tag into the universal block kind
// it renders, or nil for an unknown tag.
func streamBlockForTag(tag, text string) *pi.Block {
	switch tag {
	case "preformatted":
		return &pi.Block{Kind: pi.BlockToolCall, Text: text}
	case "thinking":
		return &pi.Block{Kind: pi.BlockThinking, Text: text}
	case "paragraph":
		return &pi.Block{Kind: pi.BlockAnswer, Text: text}
	case "heading":
		return &pi.Block{Kind: pi.BlockHeading, Text: text}
	default:
		return nil
	}
}

// streamTagForBlock maps a universal block onto its stream tag and text.
func streamTagForBlock(b *pi.Block) (string, string) {
	if b == nil {
		return "", ""
	}
	switch b.Kind {
	case pi.BlockToolCall:
		text := strings.TrimSpace(b.Text)
		if text == "" {
			text = b.ToolName
			if b.Summary != "" {
				text = b.ToolName + ": " + b.Summary
			}
		}
		return "preformatted", text
	case pi.BlockThinking:
		return "thinking", b.Text
	case pi.BlockAnswer:
		return "paragraph", b.Text
	case pi.BlockHeading:
		return "heading", b.Text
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

// newDraftID allocates the next per-run draft id (a non-zero integer string).
func (b *Bot) newDraftID() string {
	b.draftSeq++
	return strconv.FormatInt(b.draftSeq, 10)
}

func New(cfg *config.Config) (*Bot, error) {
	tg := telegram.New(cfg.TelegramBotToken)
	pm := pi.NewManager(cfg.PiCLIPath, cfg.PiArgs, cfg.WorkingDir, cfg.MaxSessions)
	pm.SetStateFile(cfg.StateFile)
	b := &Bot{cfg: cfg, tg: tg, pi: pm, drafts: map[int64]*draftState{}}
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
	// Subscribe the run stream to the manager's output bus. The manager publishes
	// run_start / run_block / run_end per run; the ui maps the universal run output
	// onto the Telegram rich-message drafts: the draft is created at run_start,
	// appended on each interim block, and finalised at run_end so the answer is
	// one message with the reasoning ahead of it.
	b.streamCh = make(chan pi.Event, 32)
	pm.OutputBus().Subscribe(b.streamCh)
	go b.streamLoop(context.Background())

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
func (b *Bot) handleStreamEvent(ctx context.Context, ev pi.Event) {
	switch ev.Kind {
	case pi.RunStart:
		b.StreamStartHandler(ctx, ev.ChatID)
	case pi.RunBlock:
		b.StreamUpdateHandler(ctx, ev.ChatID, ev.Block)
	case pi.RunEnd:
		// Link the final answer delivery to the correlation id of the Telegram
		// update that delivered the prompt whose run produced it.
		if ev.TraceID != "" {
			ctx = pi.WithTraceID(ctx, ev.TraceID)
		}
		b.StreamFinaliseHandler(ctx, ev.ChatID, ev.Text, ev.StopReason)
	case pi.RunError:
		b.StreamErrorHandler(ctx, ev.ChatID, ev.Text)
	}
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
	ctx = pi.WithTraceID(ctx, strconv.FormatInt(u.UpdateID, 10))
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
func Run(ctx context.Context, cfg *config.Config) error {
	b, err := New(cfg)
	if err != nil {
		return err
	}
	return b.Run(ctx)
}

func (b *Bot) Run(ctx context.Context) error {
	offset := int64(0)
	b.draftMu.Lock()
	lastChat := b.lastChat
	b.draftMu.Unlock()
	if lastChat != 0 {
		if err := b.applyMenuCommands(ctx, lastChat); err != nil {
			return err
		}
	}
	for {
		updates, err := b.tg.GetUpdates(ctx, offset, 10, 30, nil)
		if err != nil {
			return err
		}
		for i := range updates {
			u := updates[i]
			if u.UpdateID > 0 {
				offset = u.UpdateID + 1
			}
			b.handleUpdate(ctx, &u)
		}
	}
}

// SendMarkup sends a text message with an inline keyboard reply markup.
func (b *Bot) SendMarkup(ctx context.Context, chatID int64, text string, replyMarkup map[string]any) error {
	tgText := format.ToTelegram(text)
	chunks := format.Chunk(tgText, format.MaxMessageLength)
	for _, c := range chunks {
		if _, err := b.tg.SendMessageWithMarkup(ctx, chatID, c, "MarkdownV2", false, replyMarkup); err != nil {
			return err
		}
	}
	return nil
}

// StartScreenKeyboard returns the inline keyboard for the Telegram start screen.
func (b *Bot) StartScreenKeyboard(chatID int64) map[string]any {
	dir := b.CurrentProject(chatID)
	if dir == "" {
		dir = b.cfg.WorkingDir
	}
	root := b.cfg.TelegramProjectRoot
	if root == "" {
		if home, err := os.UserHomeDir(); err == nil {
			root = home
		}
	}
	keyboard := []any{
		[]any{
			map[string]any{
				"text":          "🚀 New session",
				"callback_data": "new:" + dir,
			},
		},
		[]any{
			map[string]any{
				"text":          "🗂 Projects",
				"callback_data": "projects:" + root,
			},
		},
		[]any{
			map[string]any{
				"text":          "🕐 Last working session",
				"callback_data": "last",
			},
		},
		[]any{
			map[string]any{
				"text":          "⚙️ Settings",
				"callback_data": "detail:menu",
			},
		},
	}
	return map[string]any{"inline_keyboard": keyboard}
}

// SendProjectList sends the inline keyboard directory browser for the given root.
// Projects are listed one per row (a vertical column); each registers itself as
// the current project on selection.
func (b *Bot) SendProjectList(ctx context.Context, chatID int64, root string) error {
	// The merged working set is the source of truth: project directories that
	// have a pi session, plus any project registered through the overlay.
	dirs := b.pi.ProjectDirs()
	return b.SendMarkup(ctx, chatID, selectProjectText, b.projectListKeyboard(root, dirs))
}

// projectListKeyboard builds the project selector keyboard: one project per
// row, an "Add project" row and a "back" row that returns to the start menu.
func (b *Bot) projectListKeyboard(root string, dirs []string) map[string]any {
	keyboard := [][]map[string]any{}
	for _, d := range dirs {
		name := filepath.Base(d)
		keyboard = append(keyboard, []map[string]any{
			{
				"text":          "📁 " + name,
				"callback_data": "dir:" + d,
			},
		})
	}
	addRow := []map[string]any{
		{
			"text":          "🆕 Add project",
			"callback_data": "add:" + root,
		},
	}
	keyboard = append(keyboard, addRow)
	backRow := []map[string]any{
		{
			"text":          "◀ Назад",
			"callback_data": "back:menu",
		},
	}
	keyboard = append(keyboard, backRow)
	return map[string]any{"inline_keyboard": keyboard}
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
				return b.Send(ctx, msg.Chat.ID, "Failed to determine home directory.")
			}
			root = home
		}
		return b.SendProjectList(ctx, msg.Chat.ID, root)
	case len(args) > 0 && args[0] == "default":
		_ = b.pi.SetRegistered(msg.Chat.ID, "")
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
			return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Failed to determine parent directory.", "", nil)
		}
		parent = home
	}
	name := "project-" + fmt.Sprintf("%d", time.Now().UnixNano())
	newDir := filepath.Join(parent, name)
	if err := os.Mkdir(newDir, 0o755); err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Failed to create project folder: "+err.Error(), "", nil)
	}
	if err := b.RegisterProject(ctx, cb.Message.Chat.ID, newDir); err != nil {
		return err
	}
	if _, err := b.pi.Reattach(ctx, cb.Message.Chat.ID, newDir); err != nil {
		return err
	}
	if err := b.applyMenuCommands(ctx, cb.Message.Chat.ID); err != nil {
		return err
	}
	return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Project registered: "+newDir, "", nil)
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
		if err := b.pi.SetRegistered(cb.Message.Chat.ID, arg); err != nil {
			return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Failed to register project: "+err.Error(), "", nil)
		}
		return b.SendSessionList(ctx, cb.Message.Chat.ID, arg, 1)
	case "back":
		if arg == "menu" {
			return b.editToStartMenu(ctx, cb)
		}
		return b.editToProjectList(ctx, cb, b.projectRoot())
	case "new":
		if _, err := b.pi.Create(ctx, cb.Message.Chat.ID, arg); err != nil {
			return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Failed to create session: "+err.Error(), "", nil)
		}
		if err := b.applyMenuCommands(ctx, cb.Message.Chat.ID); err != nil {
			return err
		}
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "New session created.", "", nil)
	case "projects":
		return b.SendProjectList(ctx, cb.Message.Chat.ID, arg)
	case "last":
		dir := b.pi.LastDir(cb.Message.Chat.ID)
		if dir == "" {
			dir = b.cfg.WorkingDir
		}
		if _, err := b.pi.GetOrCreate(ctx, cb.Message.Chat.ID, dir); err != nil {
			return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Failed to start session: "+err.Error(), "", nil)
		}
		if err := b.applyMenuCommands(ctx, cb.Message.Chat.ID); err != nil {
			return err
		}
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Last working session started.", "", nil)
	case "add":
		return b.SendProjectList(ctx, cb.Message.Chat.ID, arg)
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

// runAgentCommand routes an agent command invocation back through the agent
// prompt flow for the currently selected agent. The command text is re-dispatched
// as the agent prompt so the harness executes the invocation (extension command,
// skill template and so on).
func (b *Bot) runAgentCommand(ctx context.Context, cb *telegram.TelegramCallbackQuery, name string) error {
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

// splitTrailing splits "left:right" on the last colon, returning left and right.
func splitTrailing(data string) (string, string) {
	if idx := strings.LastIndex(data, ":"); idx >= 0 {
		return data[:idx], data[idx+1:]
	}
	return data, ""
}

// editToStartMenu rewrites the current message back to the start menu.
func (b *Bot) editToStartMenu(ctx context.Context, cb *telegram.TelegramCallbackQuery) error {
	return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, format.ToTelegram(startMenuText), "MarkdownV2", b.StartScreenKeyboard(cb.Message.Chat.ID))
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
	b.pi.SetDetailLevel(chatID, stream, level)
	return b.SendDetailLevelMenu(ctx, chatID, stream)
}

// SendDetailMenu shows the top-level detail-levels settings menu with the
// current thinking and tool-action levels and a row of stream links.
func (b *Bot) SendDetailMenu(ctx context.Context, chatID int64) error {
	levels := b.pi.DetailLevels(chatID)
	text := "Detail levels:\n" +
		"Thinking: " + levelLabel(levels.Thinking) + "\n" +
		"Tool actions: " + levelLabel(levels.ToolAction)
	return b.SendMarkup(ctx, chatID, text, b.detailMenuKeyboard(levels))
}

// detailMenuKeyboard builds the top-level settings keyboard: one link per
// stream showing its current level, plus a back button.
func (b *Bot) detailMenuKeyboard(levels pi.DetailLevels) map[string]any {
	rows := [][]map[string]any{
		{
			{
				"text":          "Thinking: " + levelLabel(levels.Thinking),
				"callback_data": "detail:" + detailStreamThinking,
			},
			{
				"text":          "Tools: " + levelLabel(levels.ToolAction),
				"callback_data": "detail:" + detailStreamToolAction,
			},
		},
		{
			{
				"text":          "◀ Назад",
				"callback_data": "back:menu",
			},
		},
	}
	return map[string]any{"inline_keyboard": rows}
}

// SendDetailLevelMenu shows the level submenu for a single stream, offering
// off/summary/full with the current level marked.
func (b *Bot) SendDetailLevelMenu(ctx context.Context, chatID int64, stream string) error {
	levels := b.pi.DetailLevels(chatID)
	current := levels.ToolAction
	if stream == detailStreamThinking {
		current = levels.Thinking
	}
	return b.SendMarkup(ctx, chatID, detailLevelText(stream, current), b.detailLevelKeyboard(stream, current))
}

// detailLevelKeyboard builds the off/summary/full selector for one stream.
func (b *Bot) detailLevelKeyboard(stream string, current pi.DetailLevel) map[string]any {
	rows := [][]map[string]any{}
	row := []map[string]any{}
	for _, l := range []pi.DetailLevel{pi.DetailOff, pi.DetailSummary, pi.DetailFull} {
		label := string(l)
		if l == current {
			label += " ✓"
		}
		row = append(row, map[string]any{
			"text":          label,
			"callback_data": fmt.Sprintf("detail:%s:%s", stream, l),
		})
	}
	rows = append(rows, row)
	rows = append(rows, []map[string]any{
		{
			"text":          "◀ Назад",
			"callback_data": "detail:menu",
		},
	})
	return map[string]any{"inline_keyboard": rows}
}

// detailLevelText renders the header for a single-stream level submenu.
func detailLevelText(stream string, current pi.DetailLevel) string {
	name := "Thinking"
	if stream == detailStreamToolAction {
		name = "Tool actions"
	}
	return name + " detail: " + levelLabel(current)
}

// levelLabel renders a detail level for display, falling back to "off" for the
// zero value.
func levelLabel(l pi.DetailLevel) string {
	switch l {
	case pi.DetailSummary:
		return "summary"
	case pi.DetailFull:
		return "full"
	default:
		return "off"
	}
}

// editToProjectList rewrites the current message back to the project selector.
func (b *Bot) editToProjectList(ctx context.Context, cb *telegram.TelegramCallbackQuery, root string) error {
	return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, format.ToTelegram(selectProjectText), "MarkdownV2", b.projectListKeyboard(root, b.pi.ProjectDirs()))
}

// SendSessionList sends the paginated session list for a project as a new
// message. Sessions are ordered most-recent-first; the active session is marked.
func (b *Bot) SendSessionList(ctx context.Context, chatID int64, projectDir string, page int) error {
	entries, err := b.pi.ListSessions(projectDir)
	if err != nil {
		if _, err := b.tg.SendMessage(ctx, chatID, "Failed to load sessions: "+err.Error(), "", false); err != nil {
			return err
		}
	}
	name := filepath.Base(projectDir)
	if name == "" {
		name = projectDir
	}
	keyboard := b.sessionListKeyboard(projectDir, entries, page, b.agentCommands(ctx, chatID))
	if _, err := b.tg.SendMessageWithMarkup(ctx, chatID, "Sessions in "+name+":", "", false, map[string]any{"inline_keyboard": keyboard}); err != nil {
		return err
	}
	return nil
}

// sessionListKeyboard builds the session list keyboard for one page: the page's
// sessions, a "new session" button, pagination controls, the management menu and
// a back button.
func (b *Bot) sessionListKeyboard(projectDir string, entries []pi.SessionEntry, page int, agentCommands []pi.AgentCommand) [][]map[string]any {
	keyboard := [][]map[string]any{}
	pages := (len(entries) + sessionsPerPage - 1) / sessionsPerPage
	if pages < 1 {
		pages = 1
	}
	if page < 1 {
		page = 1
	}
	if page > pages {
		page = pages
	}
	start := (page - 1) * sessionsPerPage
	if start > len(entries) {
		start = len(entries)
	}
	end := start + sessionsPerPage
	if end > len(entries) {
		end = len(entries)
	}
	for _, e := range entries[start:end] {
		label := sessionLabel(e)
		keyboard = append(keyboard, []map[string]any{
			{
				"text":          label,
				"callback_data": "session:" + b.pi.SessionKey(e.Path, projectDir),
			},
		})
	}
	keyboard = append(keyboard, []map[string]any{
		{
			"text":          "➕ Новая сессия",
			"callback_data": "new:" + projectDir,
		},
	})
	for _, c := range agentCommands {
		name := telegramCommandName(c.Name)
		if name == "" {
			continue
		}
		description := c.Description
		if description == "" {
			description = c.Source + " command"
		}
		keyboard = append(keyboard, []map[string]any{
			{
				"text":          "/" + name + " — " + description,
				"callback_data": "agentcmd:" + name,
			},
		})
	}
	if pages > 1 {
		row := []map[string]any{}
		if page > 1 {
			row = append(row, map[string]any{"text": "⬅", "callback_data": "page:" + projectDir + ":" + strconv.Itoa(page-1)})
		}
		row = append(row, map[string]any{"text": fmt.Sprintf("%d/%d", page, pages), "callback_data": "page:" + projectDir + ":" + strconv.Itoa(page)})
		if page < pages {
			row = append(row, map[string]any{"text": "➡", "callback_data": "page:" + projectDir + ":" + strconv.Itoa(page+1)})
		}
		keyboard = append(keyboard, row)
	}
	keyboard = append(keyboard, []map[string]any{
		{
			"text":          "⚙ Управление проектом",
			"callback_data": "manage:" + projectDir,
		},
	})
	keyboard = append(keyboard, []map[string]any{
		{
			"text":          "/start — Главный экран",
			"callback_data": "back:menu",
		},
	})
	keyboard = append(keyboard, []map[string]any{
		{
			"text":          "◀ Назад",
			"callback_data": "back:projects",
		},
	})
	return keyboard
}

var monthAbbrev = []string{"янг", "фг", "мар", "апр", "май", "юн", "юл", "авг", "сен", "окт", "ноя", "дек"}

// sessionLabel renders a human-readable session button label: the time of the
// last message plus, when available, the truncated first user message. The
// active session is marked with the busy indicator.
func sessionLabel(e pi.SessionEntry) string {
	label := "🕐 " + sessionTimeLabel(e.LastMsgTime)
	if title := truncateRunes(e.FirstMsg, 44); title != "" {
		label += " — " + title
	}
	if e.Active {
		label += " ⏳"
	}
	return label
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

// truncateRunes truncates s to at most max runes, trimming trailing whitespace
// before the ellipsis so the label stays tidy.
func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return strings.TrimRight(string(r[:max]), " \t") + "…"
}

// startSession attaches the chat to the project and switches to the named
// session file, then confirms on the current message.
func (b *Bot) startSession(ctx context.Context, cb *telegram.TelegramCallbackQuery, arg string) error {
	sessionPath, dir, ok := b.pi.SessionFromKey(arg)
	if !ok {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Не удалось определить сессию. Выберите сессию из списка.", "", nil)
	}
	if _, err := b.pi.Reattach(ctx, cb.Message.Chat.ID, dir); err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Failed to attach to project: "+err.Error(), "", nil)
	}
	if err := b.pi.SwitchSession(ctx, cb.Message.Chat.ID, sessionPath); err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Failed to open session: "+err.Error(), "", nil)
	}
	qaEntries, err := b.pi.LastQAEntries(sessionPath, 2)
	if err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Failed to load session answers: "+err.Error(), "", nil)
	}
	var summary strings.Builder
	for _, qa := range qaEntries {
		summary.WriteString(qa)
		summary.WriteString("\n\n")
	}
	if sendErr := b.Send(ctx, cb.Message.Chat.ID, strings.TrimSpace(summary.String())); sendErr != nil {
		return sendErr
	}
	if err := b.applyMenuCommands(ctx, cb.Message.Chat.ID); err != nil {
		return err
	}
	return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Session opened.", "", nil)
}

// manageMenuKeyboard builds the project management menu keyboard.
func (b *Bot) manageMenuKeyboard(projectDir string) map[string]any {
	return map[string]any{"inline_keyboard": [][]map[string]any{
		[]map[string]any{
			{
				"text":          "🗑 Удалить все сессии",
				"callback_data": "delete-all:" + projectDir,
			},
		},
		[]map[string]any{
			{
				"text":          "◀ Назад",
				"callback_data": "back:projects",
			},
		},
	}}
}

// SendManageMenu sends the project management menu.
func (b *Bot) SendManageMenu(ctx context.Context, chatID int64, projectDir string) error {
	name := filepath.Base(projectDir)
	if name == "" {
		name = projectDir
	}
	if _, err := b.tg.SendMessageWithMarkup(ctx, chatID, "Manage project "+name+":", "", false, b.manageMenuKeyboard(projectDir)); err != nil {
		return err
	}
	return nil
}

// confirmDelete opens the delete confirmation dialog.
func (b *Bot) confirmDelete(ctx context.Context, cb *telegram.TelegramCallbackQuery, projectDir string) error {
	keyboard := [][]map[string]any{
		[]map[string]any{
			{
				"text":          "▸ Удалить",
				"callback_data": "confirm-delete:" + projectDir,
			},
		},
		[]map[string]any{
			{
				"text":          "Отмена",
				"callback_data": "back:projects",
			},
		},
	}
	return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Удалить все завершённые сессии проекта? Активные сессии сохранятся.", "", map[string]any{"inline_keyboard": keyboard})
}

// doDelete removes completed sessions and confirms on the current message.
func (b *Bot) doDelete(ctx context.Context, cb *telegram.TelegramCallbackQuery, projectDir string) error {
	entries, err := b.pi.ListSessions(projectDir)
	if err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Failed to load sessions: "+err.Error(), "", nil)
	}
	active := map[string]struct{}{}
	for _, e := range entries {
		if e.Active {
			active[e.Path] = struct{}{}
		}
	}
	if err := b.pi.DeleteCompletedSessions(projectDir, active); err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Failed to delete sessions: "+err.Error(), "MarkdownV2", nil)
	}
	return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Completed sessions deleted.", "", b.manageMenuKeyboard(projectDir))
}

// RegisterProject stores the project directory for a chat.
func (b *Bot) RegisterProject(ctx context.Context, chatID int64, dir string) error {
	return b.pi.SetRegistered(chatID, dir)
}

// CurrentProject returns the registered project directory for a chat.
func (b *Bot) CurrentProject(chatID int64) string {
	if b.pi == nil {
		return ""
	}
	return b.pi.LastDir(chatID)
}

// splitCallbackData splits a callback payload into action and argument.
func splitCallbackData(data string) (string, string) {
	if idx := strings.Index(data, ":"); idx >= 0 {
		return data[:idx], data[idx+1:]
	}
	return data, ""
}

// registerAllowedUserFrom records the first seen Telegram user as the only
// allowed user when no explicit allowlist is configured.
func (b *Bot) registerAllowedUserFrom(userID int64) error {
	if b.cfg == nil || b.cfg.TelegramAllowedUserID > 0 {
		return nil
	}
	b.cfg.TelegramAllowedUserID = userID
	return config.Save(b.cfg)
}

// stopRun aborts the agent run for a chat and acknowledges with a plain
// message. It backs both the /stop command and the inline stop button so the
// user path stays identical no matter how the run is cancelled.
func (b *Bot) stopRun(ctx context.Context, chatID int64) error {
	if err := b.pi.Abort(ctx, chatID); err != nil {
		return err
	}
	if err := b.applyMenuCommands(ctx, chatID); err != nil {
		return err
	}
	return b.Send(ctx, chatID, "🛑 Stopping agent...")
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
	cmd, args := parseCommand(msg.Text)
	switch cmd {
	case "start", "help":
		return b.SendMarkup(ctx, msg.Chat.ID, startMenuText, b.StartScreenKeyboard(msg.Chat.ID))
	case "new":
		dir := b.CurrentProject(msg.Chat.ID)
		if dir == "" {
			dir = b.cfg.WorkingDir
		}
		if _, err := b.pi.Create(ctx, msg.Chat.ID, dir); err != nil {
			return b.Send(ctx, msg.Chat.ID, "Failed to create new session: "+err.Error())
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
		st, err := b.pi.State(ctx, msg.Chat.ID)
		if err != nil {
			return err
		}
		return b.Send(ctx, msg.Chat.ID, statusLine(st, b.CurrentProject(msg.Chat.ID)))
	case "compact":
		if err := b.pi.Compact(ctx, msg.Chat.ID, "Compact context"); err != nil {
			return err
		}
		return b.Send(ctx, msg.Chat.ID, "Compaction started.")
	case "dir":
		if len(args) == 0 {
			return b.Send(ctx, msg.Chat.ID, "Usage: /dir <path>")
		}
		if err := b.pi.SetDir(ctx, msg.Chat.ID, args[0]); err != nil {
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
		return b.Send(ctx, msg.Chat.ID, "Failed to read log file: "+err.Error())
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
	dir := b.CurrentProject(msg.Chat.ID)
	if dir == "" {
		dir = b.cfg.WorkingDir
	}
	pi.Trace(ctx, msg.Chat.ID, "dispatch", text)
	if err := b.pi.SendPrompt(ctx, msg.Chat.ID, dir, text, images, attachments); err != nil {
		return b.Send(ctx, msg.Chat.ID, "Failed to send prompt: "+err.Error())
	}
	return nil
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
	ds := &draftState{draftID: b.newDraftID(), blocks: []map[string]any{thinkingBlock()}}
	b.drafts[chatID] = ds
	b.draftMu.Unlock()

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
func (b *Bot) StreamUpdateHandler(ctx context.Context, chatID int64, block *pi.Block) {
	if block == nil {
		return
	}
	var stream map[string]any
	var ok bool
	switch block.Kind {
	case pi.BlockAnswer:
		b.draftMu.Lock()
		ds := b.drafts[chatID]
		b.draftMu.Unlock()
		if ds == nil {
			return
		}
		answerText := strings.TrimSpace(block.Text)
		if answerText == "" {
			return
		}
		b.draftMu.Lock()
		ds.answer = map[string]any{"type": "paragraph", "text": answerText}
		b.draftMu.Unlock()
		return
	case pi.BlockToolCall:
		stream, ok = toolStreamBlock(block)
	case pi.BlockThinking, pi.BlockHeading:
		tag, text := streamTagForBlock(block)
		if tag == "" {
			return
		}
		stream, ok = streamBlock(tag, text)
	}
	if !ok || stream == nil {
		return
	}
	b.draftMu.Lock()
	ds := b.drafts[chatID]
	b.draftMu.Unlock()
	if ds == nil {
		return
	}
	// Interim delivery is immediate and silent: the block is finalised (thinking)
	// or emitted (tool action, heading) and sent right away as its own rich
	// message via sendRichMessage with notifications disabled, so the user sees
	// each thought and each tool as it happens without a notification. The final
	// answer is delivered separately by StreamFinaliseHandler as the notifying
	// final message.
	if err := b.finalizeDraft(ctx, chatID, []map[string]any{stream}, true); err != nil {
		log.Printf("bot: sendRichMessage interim chat %d: %v", chatID, err)
	}
}

// StreamFinaliseHandler finalizes the run: the final answer produced by the
// agent is delivered as the run's final notifying rich message via
// sendRichMessage (disable_notification=false), after the interim stream blocks
// were already delivered immediately and silently by StreamUpdateHandler as
// their own messages. The stored state is cleared so the next run starts fresh.
func (b *Bot) StreamFinaliseHandler(ctx context.Context, chatID int64, text, stopReason string) {
	b.draftMu.Lock()
	ds := b.drafts[chatID]
	if ds != nil {
		answerText := ""
		if ds.answer != nil {
			if streamed, ok := ds.answer["text"].(string); ok {
				answerText = streamed
			}
		}
		if answerText == "" {
			answerText = text
		}
		if answerText != "" {
			finalBlocks := richBlocksFromMarkdown(answerText, true)
			if err := b.finalizeDraft(ctx, chatID, finalBlocks, false); err != nil {
				log.Printf("bot: sendRichMessage finalise chat %d: %v", chatID, err)
			}
		}
		delete(b.drafts, chatID)
	}
	b.draftMu.Unlock()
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
	var list *richListState
	flushList := func() {
		if list == nil {
			return
		}
		if b := list.block(resolve); b != nil {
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
		if item, ok := parseListItem(trimmed); ok {
			indent := leadingSpaces(trimmed)
			if list == nil || list.ordered != item.ordered || indent < list.baseIndent {
				flushList()
				list = &richListState{ordered: item.ordered, baseIndent: indent}
			}
			if indent > list.baseIndent && len(list.items) > 0 {
				last := &list.items[len(list.items)-1]
				last.text = strings.TrimSpace(last.text + "\n" + item.text)
				continue
			}
			list.items = append(list.items, richListItem{text: item.text, task: item.task, checked: item.checked})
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
func isTableRowLine(line string) bool {
	return strings.HasPrefix(strings.TrimSpace(line), "|")
}

// splitTableRowCells splits one markdown table row into its trimmed cells,
// dropping the empty wrappers produced by the leading and trailing pipes. A
// row such as "| a | b |" yields [a b]; "| --- | :-- |" yields [--- :--].
func splitTableRowCells(line string) []string {
	body := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(line), "|"), "|"))
	parts := strings.Split(body, "|")
	cells := make([]string, 0, len(parts))
	for _, p := range parts {
		if c := strings.TrimSpace(p); c != "" {
			cells = append(cells, c)
		}
	}
	return cells
}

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

// leadingSpaces counts the leading spaces of a line, i.e. its indentation.
func leadingSpaces(line string) int {
	n := 0
	for n < len(line) && line[n] == ' ' {
		n++
	}
	return n
}

// richTextLimit is the max rendered rich-text length of one paragraph block
// before the content is split into several blocks without truncating.
const richTextLimit = format.MaxMessageLength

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
	s = unescapeRichText(s)
	s = format.StripMarkdownTables(s)
	s = format.StripProseInline(s)
	spans := format.BoldSpans(s)
	if len(spans) == 0 {
		return s
	}
	runs := make([]any, 0, len(spans)*2+1)
	prev := 0
	for _, sp := range spans {
		if sp[0] > prev {
			runs = append(runs, format.StripProseInline(s[prev:sp[0]]))
		}
		content := format.StripProseInline(s[sp[0]+2 : sp[1]-2])
		runs = append(runs, map[string]any{"type": "bold", "text": content})
		prev = sp[1]
	}
	if prev < len(s) {
		runs = append(runs, format.StripProseInline(s[prev:]))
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

// parsedListItem is one markdown list item parsed from a list line.
type parsedListItem struct {
	ordered bool
	indent  int
	text    string
	task    bool
	checked bool
}

// taskListRe matches a task-list item: "- [ ] do thing" / "- [x] done".
var taskListRe = regexp.MustCompile(`^[-*+]\s+\[([ xX])\]\s+(.*)$`)

// parseListItem reports whether a line is a markdown list item and describes
// it (text, task/checkbox state, ordered flag, indentation).
func parseListItem(line string) (parsedListItem, bool) {
	t := strings.TrimRight(line, " \t")
	indent := leadingSpaces(t)
	rest := strings.TrimSpace(t[indent:])
	if rest == "" {
		return parsedListItem{}, false
	}
	if m := taskListRe.FindStringSubmatch(rest); m != nil {
		return parsedListItem{ordered: false, indent: indent, text: strings.TrimSpace(m[2]), task: true, checked: m[1] == "x" || m[1] == "X"}, true
	}
	ordered := false
	body := rest
	if len(rest) > 0 && (rest[0] == '-' || rest[0] == '*' || rest[0] == '+') {
		// A list marker must be followed by a space: "- item" / "* item".
		// "*PHP:*" is bold text, not a list item.
		if len(rest) < 2 || rest[1] != ' ' {
			return parsedListItem{}, false
		}
		body = rest[1:]
	} else if len(rest) > 2 && rest[0] >= '0' && rest[0] <= '9' && (rest[1] == '.' || rest[1] == ')') {
		if len(rest) < 3 || rest[2] != ' ' {
			return parsedListItem{}, false
		}
		ordered = true
		body = rest[2:]
	} else {
		return parsedListItem{}, false
	}
	body = strings.TrimSpace(body)
	if body == "" {
		return parsedListItem{}, false
	}
	return parsedListItem{ordered: ordered, indent: indent, text: body}, true
}

// richListItem is one parsed markdown list item awaiting block emission.
type richListItem struct {
	text    string
	task    bool
	checked bool
}

// richListState accumulates the items of the markdown list currently being read.
type richListState struct {
	ordered    bool
	baseIndent int
	items      []richListItem
}

// block renders the accumulated list items as a Telegram rich list block.
func (l *richListState) block(resolve func(string) string) map[string]any {
	if len(l.items) == 0 {
		return nil
	}
	items := make([]any, 0, len(l.items))
	for i := range l.items {
		if strings.TrimSpace(l.items[i].text) == "" {
			continue
		}
		item := map[string]any{
			"blocks": []map[string]any{telegram.RichBlockParagraph(proseRichText(resolve(l.items[i].text)))},
		}
		if l.items[i].task {
			item["has_checkbox"] = true
			item["is_checked"] = l.items[i].checked
		}
		if l.ordered {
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

// isFenceStart reports whether a line opens a code fence. Fences may use any run
// of backticks or tildes as the marker, optionally tagged with a language.
func isFenceStart(line string) bool {
	return strings.HasPrefix(line, "```") || strings.HasPrefix(line, "~~~") || strings.HasPrefix(line, "`")
}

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
	delete(b.drafts, chatID)
	b.draftMu.Unlock()
	if text == "" {
		return
	}
	if _, err := b.tg.SendMessage(ctx, chatID, format.ToTelegram("Agent error: "+text), "MarkdownV2", false); err != nil {
		log.Printf("bot: sendRichMessage error chat %d: %v", chatID, err)
	}
}

// saveDraft pushes the partial rich message (blocks so far) as a draft.
// canStop shows the stop button while the run is in flight.
func (b *Bot) saveDraft(ctx context.Context, chatID int64, ds *draftState, canStop bool) error {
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
	_, err := b.tg.SendRichMessage(ctx, chatID, map[string]any{"blocks": blocks}, disableNotification)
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
		"blocks":  []map[string]any{{"type": "paragraph", "text": t}},
	}, true
}

// toolStreamBlock renders a tool-call block as a collapsible details block. The
// collapsed summary carries the one-line tool-action header: the bare tool
// name, without the action arguments. The nested block carries the action
// payload as a multiline code block with JSON syntax when the action carries a
// raw tool-call JSON payload, falling back to the human-readable action text.
// The block is collapsed by default, so a run of tool actions reads as
// compact summaries until the user expands one.
func toolStreamBlock(b *pi.Block) (map[string]any, bool) {
	summary := b.ToolName
	if summary == "" {
		summary = strings.TrimSpace(b.Text)
	}
	if summary == "" {
		return nil, false
	}
	nested := b.Text
	if strings.TrimSpace(nested) == "" {
		nested = summary
	}
	nestedBlock := map[string]any{"type": "paragraph", "text": proseRichText(format.ToTelegram(nested))}
	if strings.HasPrefix(strings.TrimSpace(nested), "{") {
		// The action carries a raw tool-call JSON payload: render it as a
		// multiline code block with JSON syntax instead of prose.
		var buf bytes.Buffer
		if err := json.Indent(&buf, []byte(nested), "", "  "); err == nil {
			nestedBlock = telegram.RichBlockPreformatted("json", buf.String())
		}
	}
	return map[string]any{
		"type":    "details",
		"summary": toolSummaryPrefix + summary,
		"blocks":  []map[string]any{nestedBlock},
	}, true
}

// thinkingStreamBlock renders an interim thinking block as a collapsible details
// block: the summary carries the "Thinking" heading and the nested blocks hold
// the thinking content as the block body; is_open controls the default visibility
// (collapsed by default, so the user expands the thinking to read it).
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
		"is_open": false,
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
		return map[string]any{"type": "heading", "size": 2, "text": t}, true
	case "preformatted":
		block, ok := toolStreamBlock(&pi.Block{Kind: pi.BlockToolCall, Text: t})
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
		return map[string]any{"type": "paragraph", "text": proseRichText(format.ToTelegram(t))}, true
	default:
		return nil, false
	}
}

// Detach clears the chat's session routing while keeping the agent instance
// alive until the agent settles and the idle timeout elapses.
func (b *Bot) Detach(ctx context.Context, chatID int64) error {
	if err := b.pi.Detach(ctx, chatID); err != nil {
		return err
	}
	return b.applyMenuCommands(ctx, chatID)
}

// SendRich sends a rich formatted message via the sendRichMessage API.
func (b *Bot) SendRich(ctx context.Context, chatID int64, richMessage map[string]any, disableNotification bool) error {
	_, err := b.tg.SendRichMessage(ctx, chatID, richMessage, disableNotification)
	return err
}

func (b *Bot) Send(ctx context.Context, chatID int64, text string) error {
	tgText := format.ToTelegram(text)
	chunks := format.Chunk(tgText, format.MaxMessageLength)
	for _, c := range chunks {
		if _, err := b.tg.SendMessage(ctx, chatID, c, "MarkdownV2", false); err != nil {
			return err
		}
	}
	return nil
}
