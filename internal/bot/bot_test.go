package bot

import (
	"context"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/telegram"
)

func TestParseCommand(t *testing.T) {
	cases := []struct {
		text string
		cmd  string
		args []string
	}{
		{"/start", "start", nil},
		{"/project new", "project", []string{"new"}},
		{"/new@MyBot hello", "new", []string{"hello"}},
		{"hello", "", nil},
	}
	for _, c := range cases {
		cmd, args := parseCommand(c.text)
		if cmd != c.cmd {
			t.Errorf("parseCommand(%q) cmd = %q, want %q", c.text, cmd, c.cmd)
		}
		if len(args) != len(c.args) {
			t.Errorf("parseCommand(%q) args = %v, want %v", c.text, args, c.args)
			continue
		}
		for i := range args {
			if args[i] != c.args[i] {
				t.Errorf("parseCommand(%q) args = %v, want %v", c.text, args, c.args)
			}
		}
	}
}

func TestSplitCallbackData(t *testing.T) {
	action, arg := splitCallbackData("dir:/home/user/project")
	if action != "dir" || arg != "/home/user/project" {
		t.Errorf("splitCallbackData = %q, %q; want dir, /home/user/project", action, arg)
	}
	action, arg = splitCallbackData("back:/home/user")
	if action != "back" || arg != "/home/user" {
		t.Errorf("splitCallbackData = %q, %q; want back, /home/user", action, arg)
	}
}

func TestHandleUpdateStartSendsHelpReply(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft, pi: nil}

	update := telegram.TelegramUpdate{
		UpdateID: 1,
		Message: &telegram.TelegramMessage{
			ID:   7,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			Date: 1,
			Text: "/start",
		},
	}
	if err := b.HandleUpdate(context.Background(), &update); err != nil {
		t.Fatalf("HandleUpdate: %v", err)
	}
	if len(ft.sentTexts) != 1 {
		t.Fatalf("expected 1 sent message, got %v", len(ft.sentTexts))
	}
	if !strings.Contains(ft.sentTexts[0], "/start") {
		t.Fatalf("expected help reply to mention /start, got %q", ft.sentTexts[0])
	}
}

type fakeTransport struct {
	sentTexts []string
}

func (f *fakeTransport) DeleteWebhook(ctx context.Context, dropPendingUpdates bool) error { return nil }

func (f *fakeTransport) GetUpdates(ctx context.Context, offset int64, limit int, timeoutSec int, allowedUpdates []string) ([]telegram.TelegramUpdate, error) {
	return nil, nil
}

func (f *fakeTransport) SendMessage(ctx context.Context, chatID int64, text string, parseMode string, disableNotification bool) (any, error) {
	f.sentTexts = append(f.sentTexts, text)
	return map[string]any{"message_id": 1}, nil
}

func (f *fakeTransport) SendMessageWithMarkup(ctx context.Context, chatID int64, text string, parseMode string, disableNotification bool, replyMarkup map[string]any) (any, error) {
	return nil, nil
}

func (f *fakeTransport) SendRichMessage(ctx context.Context, chatID int64, richMessage map[string]any, disableNotification bool) (any, error) {
	return nil, nil
}

func (f *fakeTransport) SendRichMessageDraft(ctx context.Context, chatID int64, draftID int64, richMessage map[string]any, canStop bool) (any, error) {
	return nil, nil
}

func (f *fakeTransport) EditMessageTextWithMarkup(ctx context.Context, chatID int64, messageID int64, text string, parseMode string, replyMarkup map[string]any) error {
	return nil
}

func (f *fakeTransport) DownloadFile(ctx context.Context, fileID string, destPath string) error { return nil }
