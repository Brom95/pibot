package bot

import (
	"context"
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"path/filepath"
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
	cfg    *config.Config
	tg     telegram.Transport
	pi     pi.Harness
	drafts map[int64]*draftState
	draftMu sync.Mutex
}

// draftState holds the running rich-message draft for a chat: the Telegram
// draft id and the blocks accumulated so far. It is recreated per run.
type draftState struct {
	draftID string
	blocks  []map[string]any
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

func New(cfg *config.Config) (*Bot, error) {
	tg := telegram.New(cfg.TelegramBotToken)
	pm := pi.NewManager(cfg.PiCLIPath, cfg.PiArgs, cfg.WorkingDir, cfg.MaxSessions)
	pm.SetStateFile(cfg.StateFile)
	b := &Bot{cfg: cfg, tg: tg, pi: pm, drafts: map[int64]*draftState{}}
	ctx := context.Background()
	if err := tg.DeleteWebhook(ctx, false); err != nil {
		return nil, err
	}
	if err := pm.Init(ctx); err != nil {
		return nil, err
	}
	// Wire the run stream to a single rich-message draft per chat. The draft is
	// created at agent_start, appended on each interim block, and finalised at
	// agent_end so the answer is one message with the reasoning ahead of it.
	pm.SetStreamStartHandler(func(chatID int64, draftID, firstText string) {
		b.StreamStartHandler(context.Background(), chatID, draftID, firstText)
	})
	pm.SetStreamUpdateHandler(func(chatID int64, draftID, tag, text string) {
		b.StreamUpdateHandler(context.Background(), chatID, draftID, tag, text)
	})
	pm.SetStreamFinaliseHandler(func(chatID int64, draftID, text, stopReason string) {
		b.StreamFinaliseHandler(context.Background(), chatID, draftID, text, stopReason)
	})
	return b, nil
}

// handleUpdate processes a single Telegram update, logging incoming events and
// handler failures instead of letting them terminate the bot's update loop.
func (b *Bot) handleUpdate(ctx context.Context, u *telegram.TelegramUpdate) {
	if u == nil {
		return
	}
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

func (b *Bot) Run(ctx context.Context) error {
	offset := int64(0)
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
	default:
		return nil
	}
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
	return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, startMenuText, "MarkdownV2", b.StartScreenKeyboard(cb.Message.Chat.ID))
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
				"callback_data": "detail:menu",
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
	return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, selectProjectText, "MarkdownV2", b.projectListKeyboard(root, b.pi.ProjectDirs()))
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
	keyboard := b.sessionListKeyboard(projectDir, entries, page)
	if _, err := b.tg.SendMessageWithMarkup(ctx, chatID, "Sessions in "+name+":", "", false, map[string]any{"inline_keyboard": keyboard}); err != nil {
		return err
	}
	return nil
}

// sessionListKeyboard builds the session list keyboard for one page: the page's
// sessions, a "new session" button, pagination controls, the management menu and
// a back button.
func (b *Bot) sessionListKeyboard(projectDir string, entries []pi.SessionEntry, page int) [][]map[string]any {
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
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Unknown session.", "", nil)
	}
	if _, err := b.pi.Reattach(ctx, cb.Message.Chat.ID, dir); err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Failed to attach to project: "+err.Error(), "", nil)
	}
	if err := b.pi.SwitchSession(ctx, cb.Message.Chat.ID, sessionPath); err != nil {
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Failed to open session: "+err.Error(), "", nil)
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
		return b.Send(ctx, msg.Chat.ID, "New session created.")
	case "detach":
		if err := b.Detach(ctx, msg.Chat.ID); err != nil {
			return err
		}
		return b.Send(ctx, msg.Chat.ID, "Session detached.")
	case "stop":
		if err := b.pi.Abort(ctx, msg.Chat.ID); err != nil {
			return err
		}
		return b.Send(ctx, msg.Chat.ID, "Stopping agent...")
	case "status":
		st, err := b.pi.State(ctx, msg.Chat.ID)
		if err != nil {
			return err
		}
		if st == "running" {
			return b.Send(ctx, msg.Chat.ID, "Status: running")
		}
		return b.Send(ctx, msg.Chat.ID, "Status: idle")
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
// records the draft state and shows a "Thinking…" placeholder so the chat knows
// the agent is working. The draft id is unique per run.
//
// Drafts only work in private chats, so this path is private-only by
// construction: the message handler rejects non-private chats before a run is
// ever started, and the nil/zero chat id below is a defensive guard.
func (b *Bot) StreamStartHandler(ctx context.Context, chatID int64, draftID, firstText string) {
	if chatID <= 0 {
		return
	}
	b.draftMu.Lock()
	if b.drafts == nil {
		b.drafts = map[int64]*draftState{}
	}
	ds := &draftState{draftID: draftID, blocks: []map[string]any{thinkingBlock()}}
	b.drafts[chatID] = ds
	b.draftMu.Unlock()

	if err := b.saveDraft(ctx, chatID, ds, true); err != nil {
		log.Printf("bot: sendRichMessageDraft start chat %d: %v", chatID, err)
	}
}

// StreamUpdateHandler appends an interim block (tool action or reasoning) to the
// running draft and pushes it to Telegram. The tag selects the block style.
func (b *Bot) StreamUpdateHandler(ctx context.Context, chatID int64, draftID, tag, text string) {
	b.draftMu.Lock()
	ds := b.drafts[chatID]
	b.draftMu.Unlock()
	if ds == nil || ds.draftID != draftID {
		return
	}
	block, ok := streamBlock(tag, text)
	if !ok {
		return
	}
	b.draftMu.Lock()
	ds.blocks = append(ds.blocks, block)
	b.draftMu.Unlock()

	if err := b.saveDraft(ctx, chatID, ds, true); err != nil {
		log.Printf("bot: sendRichMessageDraft update chat %d: %v", chatID, err)
	}
}

// StreamFinaliseHandler finalises the running draft with the agent's answer and
// clears the stored state so the next run starts fresh.
func (b *Bot) StreamFinaliseHandler(ctx context.Context, chatID int64, draftID, text, stopReason string) {
	b.draftMu.Lock()
	ds := b.drafts[chatID]
	b.draftMu.Unlock()
	if ds == nil || ds.draftID != draftID {
		return
	}
	if block, ok := answerBlock(text); ok {
		b.draftMu.Lock()
		// Drop the <tg-thinking> placeholder (it cannot appear in a regular
		// message) and append the answer after the accumulated blocks.
		kept := ds.blocks[:0]
		for _, blk := range ds.blocks {
			if blk["tag"] != "tg-thinking" {
				kept = append(kept, blk)
			}
		}
		ds.blocks = append(kept, block)
		b.draftMu.Unlock()
	}
	if err := b.finalizeDraft(ctx, chatID, ds, draftID); err != nil {
		log.Printf("bot: sendRichMessage finalise chat %d: %v", chatID, err)
	}
	delete(b.drafts, chatID)
}

// saveDraft pushes the partial rich message (blocks so far) as a draft.
// canStop shows the stop button while the run is in flight.
func (b *Bot) saveDraft(ctx context.Context, chatID int64, ds *draftState, canStop bool) error {
	draftID, err := strconv.ParseInt(ds.draftID, 10, 64)
	if err != nil {
		return err
	}
	_, err = b.tg.SendRichMessageDraft(ctx, chatID, draftID, richMessage(ds.blocks, 0), canStop)
	return err
}

// finalizeDraft finalises the draft with all blocks (including the answer) via
// sendRichMessage, converting the ephemeral draft into a regular message.
func (b *Bot) finalizeDraft(ctx context.Context, chatID int64, ds *draftState, draftID string) error {
	id, err := strconv.ParseInt(draftID, 10, 64)
	if err != nil {
		return err
	}
	_, err = b.tg.SendRichMessage(ctx, chatID, richMessage(ds.blocks, id), false)
	return err
}

// richMessage builds the sendRichMessage/sendRichMessageDraft payload from the
// accumulated blocks. A non-zero draftID adds draft_id for finalising.
func richMessage(blocks []map[string]any, draftID int64) map[string]any {
	rm := map[string]any{
		"rich_message": map[string]any{
			"blocks":  blocks,
			"version": 1,
		},
	}
	if draftID != 0 {
		rm["draft_id"] = draftID
	}
	return rm
}

// thinkingBlock is the <tg-thinking> placeholder shown at the start of a run.
// It renders an animated "Thinking…" in the draft and cannot appear in a
// regular message, so it is dropped on finalise.
func thinkingBlock() map[string]any {
	return map[string]any{"tag": "tg-thinking"}
}

// streamBlock renders an interim block for a stream tag. It returns false for an
// unknown tag or empty text.
func streamBlock(tag, text string) (map[string]any, bool) {
	if strings.TrimSpace(text) == "" {
		return nil, false
	}
	switch tag {
	case "preformatted":
		return map[string]any{"tag": "preformatted", "text": strings.TrimSpace(text)}, true
	case "blockquote":
		return map[string]any{"tag": "blockquote", "text": strings.TrimSpace(text)}, true
	default:
		return nil, false
	}
}

// answerBlock renders the final answer as a paragraph. Empty text is skipped.
func answerBlock(text string) (map[string]any, bool) {
	t := strings.TrimSpace(text)
	if t == "" {
		return nil, false
	}
	return map[string]any{"tag": "paragraph", "text": t}, true
}

// Detach clears the chat's session routing while keeping the agent instance
// alive until the agent settles and the idle timeout elapses.
func (b *Bot) Detach(ctx context.Context, chatID int64) error {
	return b.pi.Detach(ctx, chatID)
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
