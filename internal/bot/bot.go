package bot

import (
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/format"
	"github.com/brom/pibot/internal/pi"
	"github.com/brom/pibot/internal/telegram"
)

type Bot struct {
	cfg      *config.Config
	tg       telegram.Transport
	pi       pi.Harness
	projects map[int64]string
}

func New(cfg *config.Config) (*Bot, error) {
	tg := telegram.New(cfg.TelegramBotToken)
	pm := pi.NewManager(cfg.PiCLIPath, cfg.PiArgs, cfg.WorkingDir, cfg.MaxSessions)
	b := &Bot{cfg: cfg, tg: tg, pi: pm}
	ctx := context.Background()
	if err := tg.DeleteWebhook(ctx, false); err != nil {
		return nil, err
	}
	pm.SetFinalHandler(func(chatID int64, text string, stopReason string, errMsg string) {
		b.SendFinal(context.Background(), chatID, text, stopReason, errMsg)
	})
	pm.SetBusyHandler(func(chatID int64, running bool) {
		b.MarkBusy(context.Background(), chatID, running)
	})
	return b, nil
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
			if err := b.HandleUpdate(ctx, &u); err != nil {
				return err
			}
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

// SendProjectList sends the inline keyboard directory browser for the given root.
func (b *Bot) SendProjectList(ctx context.Context, chatID int64, root string) error {
	entries, err := os.ReadDir(root)
	if err != nil {
		return b.Send(ctx, chatID, "Failed to read directory: "+err.Error())
	}
	var keyboard [][]map[string]any
	var row []map[string]any
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		row = append(row, map[string]any{
			"text":          "📁 " + e.Name(),
			"callback_data": "dir:" + filepath.Join(root, e.Name()),
		})
		if len(row) >= 8 {
			keyboard = append(keyboard, row)
			row = []map[string]any{}
		}
	}
	if len(row) > 0 {
		keyboard = append(keyboard, row)
	}
	return b.SendMarkup(ctx, chatID, "Select project:", map[string]any{"inline_keyboard": keyboard})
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
		home, err := os.UserHomeDir()
		if err != nil {
			return b.Send(ctx, msg.Chat.ID, "Failed to determine home directory.")
		}
		return b.SendProjectList(ctx, msg.Chat.ID, home)
	case len(args) > 0 && args[0] == "default":
		if b.projects == nil {
			b.projects = map[int64]string{}
		}
		b.projects[msg.Chat.ID] = ""
		return b.Send(ctx, msg.Chat.ID, "Project disconnected. Using default working directory.")
	}
	return b.Send(ctx, msg.Chat.ID, "Commands: /project new - create project")
}

// HandleCallbackQuery handles inline keyboard callbacks.
func (b *Bot) HandleCallbackQuery(ctx context.Context, cb *telegram.TelegramCallbackQuery) error {
	if cb == nil {
		return nil
	}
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
	switch action {
	case "dir":
		if err := b.RegisterProject(ctx, cb.Message.Chat.ID, arg); err != nil {
			return err
		}
		if _, err := b.pi.Reattach(ctx, cb.Message.Chat.ID, arg); err != nil {
			return err
		}
		return b.tg.EditMessageTextWithMarkup(ctx, cb.Message.Chat.ID, cb.Message.ID, "Project registered: "+arg, "MarkdownV2", nil)
	case "back":
		if _, err := os.UserHomeDir(); err != nil {
			return nil
		}
		return b.SendProjectList(ctx, cb.Message.Chat.ID, arg)
	default:
		return nil
	}
}

// RegisterProject stores the project directory for a chat.
func (b *Bot) RegisterProject(ctx context.Context, chatID int64, dir string) error {
	if dir == "" {
		return nil
	}
	if b.projects == nil {
		b.projects = map[int64]string{}
	}
	b.projects[chatID] = dir
	return nil
}

// CurrentProject returns the registered project directory for a chat.
func (b *Bot) CurrentProject(chatID int64) string {
	return b.projects[chatID]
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
		return b.Send(ctx, msg.Chat.ID, "Help:\n/start - start\n/new - new session\n/stop - stop\n/status - status\n/compact - compaction\n/dir <path> - working directory")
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
	default:
		return b.HandlePrompt(ctx, msg)
	}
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

func (b *Bot) SendFinal(ctx context.Context, chatID int64, text string, stopReason string, errMsg string) {
	if errMsg != "" {
		text = "⚠️ Agent error: " + errMsg
	}
	tgText := format.ToTelegram(text)
	chunks := format.Chunk(tgText, format.MaxMessageLength)
	for _, c := range chunks {
		if _, err := b.tg.SendMessage(ctx, chatID, c, "MarkdownV2", true); err != nil {
			return
		}
	}
}

// Detach clears the chat's session routing while keeping the agent instance
// alive until the agent settles and the idle timeout elapses.
func (b *Bot) Detach(ctx context.Context, chatID int64) error {
	if b.projects == nil {
		b.projects = map[int64]string{}
	}
	delete(b.projects, chatID)
	return b.pi.Detach(ctx, chatID)
}

// MarkBusy sends a bot-side busy marker with an emoji for the chat.
func (b *Bot) MarkBusy(ctx context.Context, chatID int64, running bool) {
	text := "⏳ Agent is busy"
	if !running {
		text = "✅ Agent idle"
	}
	_ = b.Send(ctx, chatID, text)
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
