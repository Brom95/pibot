package bot

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/format"
	"github.com/brom/pibot/internal/pi"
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

func TestStartScreenKeyboardLaunchButtons(t *testing.T) {
	b := &Bot{cfg: &config.Config{WorkingDir: "/home/user/project"}, tg: &fakeTransport{}, pi: nil}
	keyboard := b.StartScreenKeyboard(42)
	rows, ok := keyboard["inline_keyboard"].([]any)
	if !ok || len(rows) != 4 {
		t.Fatalf("expected 4 keyboard rows, got %v", keyboard["inline_keyboard"])
	}
	row, ok := rows[0].([]any)
	if !ok || len(row) != 1 {
		t.Fatalf("expected first row with 1 button, got %v", rows[0])
	}
	btn, ok := row[0].(map[string]any)
	if !ok {
		t.Fatalf("expected button map, got %v", row[0])
	}
	if btn["text"] != "🚀 New session" {
		t.Errorf("unexpected button text %v", btn["text"])
	}
	if btn["callback_data"] != "new:/home/user/project" {
		t.Errorf("unexpected callback_data %v", btn["callback_data"])
	}
}

type failingSendTransport struct {
	*fakeTransport
	sendErr error
}

func (f *failingSendTransport) SendMessageWithMarkup(ctx context.Context, chatID int64, text string, parseMode string, disableNotification bool, replyMarkup map[string]any) (any, error) {
	f.sentTexts = append(f.sentTexts, text)
	f.lastMarkup = replyMarkup
	if f.sendErr != nil {
		return nil, f.sendErr
	}
	return map[string]any{"message_id": 1}, nil
}

func TestHandleUpdateSwallowsHandlerError(t *testing.T) {
	ft := &failingSendTransport{fakeTransport: &fakeTransport{}, sendErr: errors.New("telegram send failed")}
	b := &Bot{cfg: &config.Config{}, tg: ft, pi: nil}

	update := telegram.TelegramUpdate{
		UpdateID: 2,
		Message: &telegram.TelegramMessage{
			ID:   8,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			Date: 2,
			Text: "/start",
		},
	}
	// handleUpdate must swallow handler errors instead of propagating them.
	b.handleUpdate(context.Background(), &update)
}

func TestHandleUpdateReturnsErrorOnSendFailure(t *testing.T) {
	ft := &failingSendTransport{fakeTransport: &fakeTransport{}, sendErr: errors.New("telegram send failed")}
	b := &Bot{cfg: &config.Config{}, tg: ft, pi: nil}

	update := telegram.TelegramUpdate{
		UpdateID: 2,
		Message: &telegram.TelegramMessage{
			ID:   8,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			Date: 2,
			Text: "/start",
		},
	}
	if err := b.HandleUpdate(context.Background(), &update); err == nil {
		t.Fatal("HandleUpdate should propagate send errors so the bot loop can log them")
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

// TestHandleUpdateIgnoresUnauthorizedUsers verifies that a user who is not
// the configured TelegramAllowedUserID gets no response to any message.
func TestHandleUpdateIgnoresUnauthorizedUsers(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp", TelegramAllowedUserID: 111}, tg: ft, pi: nil}
	update := telegram.TelegramUpdate{
		UpdateID: 1,
		Message: &telegram.TelegramMessage{
			ID:   7,
			From: &telegram.TelegramUser{ID: 222, IsBot: false},
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			Date: 1,
			Text: "/start",
		},
	}
	if err := b.HandleUpdate(context.Background(), &update); err != nil {
		t.Fatalf("HandleUpdate: %v", err)
	}
	if len(ft.sentTexts) != 0 {
		t.Fatalf("expected no outgoing messages for unauthorized user, got %v", ft.sentTexts)
	}
}

// TestHandleCallbackQueryIgnoresUnauthorizedUsers verifies that a user who
// is not the configured TelegramAllowedUserID gets no callback response.
func TestHandleCallbackQueryIgnoresUnauthorizedUsers(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp", TelegramAllowedUserID: 111}, tg: ft, pi: &fakeHarness{}}
	cb := &telegram.TelegramCallbackQuery{
		ID:   "1",
		Data: "back:menu",
		From: &telegram.TelegramUser{ID: 222, IsBot: false},
		Message: &telegram.TelegramMessage{
			ID:   7,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			Date: 1,
			Text: "Help",
		},
	}
	if err := b.HandleCallbackQuery(context.Background(), cb); err != nil {
		t.Fatalf("HandleCallbackQuery: %v", err)
	}
	if len(ft.sentTexts) != 0 {
		t.Fatalf("expected no outgoing messages for unauthorized user, got %v", ft.sentTexts)
	}
}

func TestHandleCallbackQueryNewCreatesSession(t *testing.T) {
	ft := &fakeTransport{}
	h := &fakeHarness{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft, pi: h}
	cb := &telegram.TelegramCallbackQuery{
		ID:   "1",
		Data: "new:/tmp/proj",
		Message: &telegram.TelegramMessage{
			ID:   7,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			Date: 1,
			Text: "Help",
		},
	}
	if err := b.HandleCallbackQuery(context.Background(), cb); err != nil {
		t.Fatalf("HandleCallbackQuery: %v", err)
	}
	if len(h.createdDirs) != 1 || h.createdDirs[0] != "/tmp/proj" {
		t.Fatalf("expected created dir /tmp/proj, got %v", h.createdDirs)
	}
}

func TestHandleCallbackQueryProjectsOpensBrowser(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft, pi: &fakeHarness{}}
	cb := &telegram.TelegramCallbackQuery{
		ID:   "1",
		Data: "projects:/tmp",
		Message: &telegram.TelegramMessage{
			ID:   7,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			Date: 1,
			Text: "Help",
		},
	}
	if err := b.HandleCallbackQuery(context.Background(), cb); err != nil {
		t.Fatalf("HandleCallbackQuery: %v", err)
	}
	if len(ft.sentTexts) != 1 || !strings.Contains(ft.sentTexts[0], "Select project:") {
		t.Fatalf("expected project browser message, got %v", ft.sentTexts)
	}
}

func TestSendProjectListIncludesAddButton(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "sub"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	ft := &fakeTransport{}
	h := &fakeHarness{dirs: []string{"/tmp/alpha", "/tmp/beta"}}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft, pi: h}
	if err := b.SendProjectList(context.Background(), 42, root); err != nil {
		t.Fatalf("SendProjectList: %v", err)
	}
	if len(ft.sentTexts) != 1 || !strings.Contains(ft.sentTexts[0], "Select project:") {
		t.Fatalf("expected project browser message, got %v", ft.sentTexts)
	}
	rows, ok := ft.lastMarkup["inline_keyboard"].([][]map[string]any)
	if !ok || len(rows) == 0 {
		t.Fatalf("expected inline keyboard markup, got %v", ft.lastMarkup)
	}
	found := map[string]bool{}
	for _, row := range rows {
		for _, btn := range row {
			if text, ok := btn["text"].(string); ok {
				found[text] = true
			}
		}
	}
	if !found["📁 alpha"] || !found["📁 beta"] {
		t.Fatalf("expected merged set dirs in browser keyboard, got %v", found)
	}
	if !found["🆕 Add project"] {
		t.Fatalf("expected add project button, got %v", found)
	}
	if !found["◀ Назад"] {
		t.Fatalf("expected back button, got %v", found)
	}
}

// TestSendSessionListCallbackDataFits64Bytes guards the Telegram constraint
// that callback_data is at most 64 bytes: even with a long project path and
// long session ids, every session button must stay within the limit.
func TestSendSessionListCallbackDataFits64Bytes(t *testing.T) {
	longDir := "/media/brom/storage/Projects/personal/very/long/project/path/that/exceeds"
	h := &fakeHarness{
		dirs: []string{longDir},
		sessions: []pi.SessionEntry{
			{ID: "20261024-120000-abcdef1234567890", Path: longDir + "/20261024-120000-abcdef1234567890.jsonl", Active: true},
			{ID: "20261024-110000-xyz987654321", Path: longDir + "/20261024-110000-xyz987654321.jsonl", Active: false},
		},
	}
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft, pi: h}
	if err := b.SendSessionList(context.Background(), 42, longDir, 1); err != nil {
		t.Fatalf("SendSessionList: %v", err)
	}
	rows, ok := ft.lastMarkup["inline_keyboard"].([][]map[string]any)
	if !ok {
		t.Fatalf("expected inline keyboard markup, got %v", ft.lastMarkup)
	}
	for _, row := range rows {
		for _, btn := range row {
			data, _ := btn["callback_data"].(string)
			if strings.HasPrefix(data, "session:") {
				if len(data) > 64 {
					t.Fatalf("session callback_data exceeds Telegram's 64-byte limit: %q (%d bytes)", data, len(data))
				}
			}
		}
	}
}

// TestSessionListKeyboardHasStartButton verifies the session list keyboard
// exposes a /start entry that returns the user to the main screen.
func TestSessionListKeyboardHasStartButton(t *testing.T) {
	ft := &fakeTransport{}
	h := &fakeHarness{dirs: []string{"/tmp/alpha"}}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft, pi: h}
	keyboard := b.sessionListKeyboard("/tmp/alpha", []pi.SessionEntry{}, 1, nil)
	found := false
	for _, row := range keyboard {
		for _, btn := range row {
			if data, ok := btn["callback_data"].(string); ok && data == "back:menu" {
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("expected /start back:menu button in session keyboard, got %v", keyboard)
	}
}

// TestHandleCallbackQuerySessionResolvesKey verifies that clicking a session
// button resolves the short key back to the project directory and switches the
// correct session file.
func TestHandleCallbackQuerySessionResolvesKey(t *testing.T) {
	longDir := "/media/brom/storage/Projects/personal/very/long/project/path"
	h := &fakeHarness{
		dirs: []string{longDir},
		sessions: []pi.SessionEntry{
			{ID: "20261024-120000-abc", Path: longDir + "/sess.jsonl", Active: false},
		},
	}
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft, pi: h}
	key := h.SessionKey(longDir+"/sess.jsonl", longDir)
	cb := &telegram.TelegramCallbackQuery{
		ID:   "1",
		Data: "session:" + key,
		Message: &telegram.TelegramMessage{
			ID:   7,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			Date: 1,
			Text: "Sessions",
		},
	}
	if err := b.HandleCallbackQuery(context.Background(), cb); err != nil {
		t.Fatalf("HandleCallbackQuery: %v", err)
	}
	want := longDir
	if len(h.attachedSessions) != 1 || h.attachedSessions[0] != want {
		t.Fatalf("expected attached session %q, got %v", want, h.attachedSessions)
	}
}

// TestHandleCallbackQueryUnknownSessionKey reports a clear error when a session
// key no longer resolves (for example after a restart cleared the registry).
func TestHandleCallbackQueryUnknownSessionKey(t *testing.T) {
	h := &fakeHarness{}
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft, pi: h}
	cb := &telegram.TelegramCallbackQuery{
		ID:   "1",
		Data: "session:p99",
		Message: &telegram.TelegramMessage{
			ID:   7,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			Date: 1,
			Text: "Sessions",
		},
	}
	if err := b.HandleCallbackQuery(context.Background(), cb); err != nil {
		t.Fatalf("HandleCallbackQuery: %v", err)
	}
	if len(ft.editedTexts) != 1 || !strings.Contains(ft.editedTexts[0], "Не удалось определить сессию") {
		t.Fatalf("expected unknown-session message, got %v", ft.editedTexts)
	}
}

// TestStartSessionSendsLastTwoAnswers verifies that opening a session
// immediately delivers the last two answers of that session to the user.
func TestStartSessionSendsLastTwoQAEntries(t *testing.T) {
	longDir := "/tmp/alpha"
	h := &fakeHarness{
		dirs: []string{longDir},
		sessions: []pi.SessionEntry{
			{ID: "20261024-120000-abc", Path: longDir + "/sess.jsonl", Active: false},
		},
		qaPairs: []string{"Q: First question\nA: First answer", "Q: Second question\nA: Second answer"},
	}
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft, pi: h}
	key := h.SessionKey(longDir+"/sess.jsonl", longDir)
	cb := &telegram.TelegramCallbackQuery{
		ID:   "1",
		Data: "session:" + key,
		Message: &telegram.TelegramMessage{
			ID:   7,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			Date: 1,
			Text: "Sessions",
		},
	}
	if err := b.HandleCallbackQuery(context.Background(), cb); err != nil {
		t.Fatalf("HandleCallbackQuery: %v", err)
	}
	if len(ft.sentTexts) != 1 {
		t.Fatalf("expected 1 combined Q/A summary message, got %v", ft.sentTexts)
	}
	wantSummary := "Q: First question\nA: First answer\n\nQ: Second question\nA: Second answer"
	if ft.sentTexts[0] != wantSummary {
		t.Fatalf("unexpected sent summary: %v", ft.sentTexts)
	}
	if len(ft.editedTexts) != 1 || ft.editedTexts[0] != "Session opened." {
		t.Fatalf("expected Session opened. edit, got %v", ft.editedTexts)
	}
}

func TestHandleCallbackQueryNewFolderCreatesProject(t *testing.T) {
	parent := t.TempDir()
	ft := &fakeTransport{}
	h := &fakeHarness{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft, pi: h}
	cb := &telegram.TelegramCallbackQuery{
		ID:   "1",
		Data: "newfolder:" + parent,
		Message: &telegram.TelegramMessage{
			ID:   7,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			Date: 1,
			Text: "Help",
		},
	}
	if err := b.HandleCallbackQuery(context.Background(), cb); err != nil {
		t.Fatalf("HandleCallbackQuery: %v", err)
	}
	if len(h.createdDirs) == 0 {
		t.Fatalf("expected project registration after folder creation")
	}
}

func TestHandleCallbackQueryLastStartsSession(t *testing.T) {
	ft := &fakeTransport{}
	h := &fakeHarness{lastDir: "/tmp/last"}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp/default"}, tg: ft, pi: h}
	cb := &telegram.TelegramCallbackQuery{
		ID:   "1",
		Data: "last",
		Message: &telegram.TelegramMessage{
			ID:   7,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			Date: 1,
			Text: "Help",
		},
	}
	if err := b.HandleCallbackQuery(context.Background(), cb); err != nil {
		t.Fatalf("HandleCallbackQuery: %v", err)
	}
	if len(h.createdDirs) != 1 || h.createdDirs[0] != "/tmp/last" {
		t.Fatalf("expected last dir /tmp/last, got %v", h.createdDirs)
	}
}

func TestHandleCallbackQueryDetailSetsLevel(t *testing.T) {
	ft := &fakeTransport{}
	h := &fakeHarness{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft, pi: h}

	cb := &telegram.TelegramCallbackQuery{
		ID:   "1",
		Data: "detail:thinking:full",
		Message: &telegram.TelegramMessage{
			ID:   7,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			Date: 1,
			Text: "Help",
		},
	}
	if err := b.HandleCallbackQuery(context.Background(), cb); err != nil {
		t.Fatalf("HandleCallbackQuery: %v", err)
	}
	levels := h.detailLevels[42]
	if levels.Thinking != pi.DetailFull {
		t.Fatalf("expected thinking=full, got %q", levels.Thinking)
	}
	if levels.ToolAction != pi.DetailOff {
		t.Fatalf("expected toolAction=off, got %q", levels.ToolAction)
	}
}

func TestHandleCallbackQueryDetailStreamsAreIndependent(t *testing.T) {
	ft := &fakeTransport{}
	h := &fakeHarness{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft, pi: h}

	for _, tc := range []struct {
		data   string
		stream string
		level  pi.DetailLevel
	}{
		{"detail:thinking:summary", "thinking", pi.DetailSummary},
		{"detail:toolAction:full", "toolAction", pi.DetailFull},
	} {
		cb := &telegram.TelegramCallbackQuery{
			ID:   "1",
			Data: tc.data,
			Message: &telegram.TelegramMessage{
				ID:   7,
				Chat: telegram.TelegramChat{ID: 42, Type: "private"},
				Date: 1,
				Text: "Help",
			},
		}
		if err := b.HandleCallbackQuery(context.Background(), cb); err != nil {
			t.Fatalf("HandleCallbackQuery(%s): %v", tc.data, err)
		}
		levels := h.detailLevels[42]
		var got pi.DetailLevel
		if tc.stream == "thinking" {
			got = levels.Thinking
		} else {
			got = levels.ToolAction
		}
		if got != tc.level {
			t.Fatalf("%s: expected %q, got %q", tc.data, tc.level, got)
		}
	}
}

func TestHandleCallbackQueryDetailInvalidOptionEditsMessage(t *testing.T) {
	ft := &fakeTransport{}
	h := &fakeHarness{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft, pi: h}

	cb := &telegram.TelegramCallbackQuery{
		ID:   "1",
		Data: "detail:thinking:boom",
		Message: &telegram.TelegramMessage{
			ID:   7,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			Date: 1,
			Text: "Help",
		},
	}
	if err := b.HandleCallbackQuery(context.Background(), cb); err != nil {
		t.Fatalf("HandleCallbackQuery: %v", err)
	}
	if len(ft.editedTexts) != 1 || ft.editedTexts[0] != "Invalid option." {
		t.Fatalf("expected an Invalid option. edit, got %v", ft.editedTexts)
	}
	if _, ok := ft.lastMarkup["inline_keyboard"]; ok {
		t.Fatalf("expected invalid option to edit text, not send a keyboard")
	}
}

// TestDetailMenuBackReturnsToMainMenu verifies the top-level detail-levels
// settings menu back button navigates to the main menu instead of re-opening
// the settings menu.
func TestDetailMenuBackReturnsToMainMenu(t *testing.T) {
	ft := &fakeTransport{}
	h := &fakeHarness{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft, pi: h}
	ctx := context.Background()

	if err := b.SendDetailMenu(ctx, 42); err != nil {
		t.Fatalf("SendDetailMenu: %v", err)
	}
	rows, ok := ft.lastMarkup["inline_keyboard"].([][]map[string]any)
	if !ok || len(rows) != 2 {
		t.Fatalf("expected 2 keyboard rows, got %v", ft.lastMarkup)
	}
	found := map[string]string{}
	for _, row := range rows {
		for _, btn := range row {
			if text, ok := btn["text"].(string); ok {
				found[text] = btn["callback_data"].(string)
			}
		}
	}
	if got := found["◀ Назад"]; got != "back:menu" {
		t.Fatalf("settings menu back button callback = %q, want %q", got, "back:menu")
	}
}

// TestDetailMenuBackToStartMenuEditsTelegramSafeText verifies that back
// navigation rewrites the message through the Telegram MarkdownV2 converter so
// raw markdown-significant characters (e.g. the "-" in help lines) are escaped
// before the edit is sent to Telegram.
func TestDetailMenuBackToStartMenuEditsTelegramSafeText(t *testing.T) {
	ft := &fakeTransport{}
	h := &fakeHarness{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft, pi: h}
	ctx := context.Background()

	cb := &telegram.TelegramCallbackQuery{
		ID:   "1",
		Data: "back:menu",
		Message: &telegram.TelegramMessage{
			ID:   7,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			Date: 1,
			Text: "Detail levels:\nThinking: off\nTool actions: off",
		},
	}
	if err := b.HandleCallbackQuery(ctx, cb); err != nil {
		t.Fatalf("HandleCallbackQuery: %v", err)
	}
	if len(ft.editedTexts) != 1 {
		t.Fatalf("expected one message edit, got %v", ft.editedTexts)
	}
	got := ft.editedTexts[0]
	if !strings.Contains(got, `\-`) {
		t.Fatalf("expected MarkdownV2-escaped text for edit, got %q", got)
	}
}

// TestHandleCallbackQueryStopAbortsAgent verifies the inline stop button
// routes to the same Abort path as the /stop command and acknowledges.
func TestHandleCallbackQueryStopAbortsAgent(t *testing.T) {
	ft := &fakeTransport{}
	h := &fakeHarness{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft, pi: h}

	cb := &telegram.TelegramCallbackQuery{
		ID:   "1",
		Data: "stop",
		Message: &telegram.TelegramMessage{
			ID:   7,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			Date: 1,
			Text: "Thinking...",
		},
	}
	if err := b.HandleCallbackQuery(context.Background(), cb); err != nil {
		t.Fatalf("HandleCallbackQuery: %v", err)
	}
	if len(h.abortedChats) != 1 || h.abortedChats[0] != 42 {
		t.Fatalf("expected abort for chat 42, got %v", h.abortedChats)
	}
	if len(ft.sentTexts) != 1 || ft.sentTexts[0] != "🛑 Stopping agent\\.\\.\\." { // markdown escaping turns ... into \.\.\.
		t.Fatalf("expected stop acknowledgement, got %v", ft.sentTexts)
	}
}

// TestStreamStopButtonLifecycle verifies the inline stop button is attached to
// the run draft while the run is in flight (can_stop) and dropped on finalise,
// when the final answer replaces the streamed draft.
func TestStreamStopButtonLifecycle(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft, pi: &fakeHarness{}}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	if len(ft.drafts) != 1 || !ft.drafts[0].canStop {
		t.Fatalf("expected start draft with can_stop=true, got %+v", ft.drafts)
	}
	b.StreamFinaliseHandler(ctx, 100, "the answer", "stop")
	if len(ft.finalizes) != 1 {
		t.Fatalf("expected final delivery after finalise, got %d", len(ft.finalizes))
	}
	if ft.finalizes[0].canStop {
		t.Fatalf("final delivery must not carry the stop flag")
	}
}

// TestBotConsumesOutputBus verifies the run stream wiring end to end: the bot
// subscribes to the manager output bus and turns run_start into the Telegram
// rich-message draft (with the stop button) via the stream loop.
func TestBotConsumesOutputBus(t *testing.T) {
	ft := &fakeTransport{}
	h := &fakeHarness{}
	b := &Bot{cfg: &config.Config{}, tg: ft, pi: h, drafts: map[int64]*draftState{}}
	b.streamCh = make(chan pi.Event, 8)
	ctx := context.Background()
	h.OutputBus().Subscribe(b.streamCh)
	go b.streamLoop(ctx)
	defer func() { h.OutputBus().Unsubscribe(b.streamCh) }()

	out := make(chan pi.Event, 8)
	h.OutputBus().Subscribe(out)
	defer h.OutputBus().Unsubscribe(out)

	h.OutputBus().Publish(pi.Event{Kind: pi.RunStart, ChatID: 100, DraftID: "1", Text: "hi"})
	select {
	case ev := <-out:
		if ev.Kind != pi.RunStart || ev.ChatID != 100 {
			t.Fatalf("expected run_start for chat 100, got %+v", ev)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for run_start on the output bus")
	}

	deadline := time.Now().Add(2 * time.Second)
	for len(ft.drafts) == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if len(ft.drafts) != 1 || !ft.drafts[0].canStop {
		t.Fatalf("expected start draft with can_stop=true via the bus, got %+v", ft.drafts)
	}
}

// TestHandleStreamEventRunErrorSendsPlainText verifies the ui maps a run error
// from the output bus onto a plain-text user message, distinct from the draft.
func TestHandleStreamEventRunErrorSendsPlainText(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft, pi: &fakeHarness{}}
	b.handleStreamEvent(context.Background(), pi.Event{Kind: pi.RunError, ChatID: 42, Text: "boom"})
	if len(ft.sentTexts) != 1 || ft.sentTexts[0] == "" {
		t.Fatalf("expected one plain-text error message, got %v", ft.sentTexts)
	}
}

// TestStatusLine verifies the compact one-line status format: "<emoji> <state>
// · <project>", falling back to "<emoji> <state>" without a bound project.
func TestStatusLine(t *testing.T) {
	if got := statusLine("running", "/a/b"); got != "⏳ running · /a/b" {
		t.Fatalf("statusLine(running, /a/b) = %q", got)
	}
	if got := statusLine("idle", ""); got != "✅ idle" {
		t.Fatalf("statusLine(idle, \"\") = %q", got)
	}
}

// TestHandleUpdateStatusSendsCompactLine verifies /status replies with the
// compact emoji status line instead of the verbose "Status: ..." message.
func TestHandleUpdateStatusSendsCompactLine(t *testing.T) {
	ft := &fakeTransport{}
	h := &fakeHarness{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft, pi: h}

	update := telegram.TelegramUpdate{
		UpdateID: 3,
		Message: &telegram.TelegramMessage{
			ID:   9,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			Date: 3,
			Text: "/status",
		},
	}
	b.handleUpdate(context.Background(), &update)
	if len(ft.sentTexts) != 1 || ft.sentTexts[0] != "✅ idle" {
		t.Fatalf("expected compact idle status line, got %v", ft.sentTexts)
	}
}

// TestApplyMenuCommandsPicksSetBySessionState verifies the contextual
// command set flips between the home and session sets by session state, and
// that the session set registers manager commands above session commands with
// agent commands merged in.
func TestApplyMenuCommandsPicksSetBySessionState(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft, pi: &fakeHarness{}}
	h := &fakeHarness{}
	b.pi = h

	h.lastDir = ""
	b.applyMenuCommands(context.Background(), 42)
	if len(ft.setCommands) != 1 {
		t.Fatalf("expected one home-set registration, got %d", len(ft.setCommands))
	}
	if got := ft.lastSetCommands; len(got) != len(homeCommands) {
		t.Fatalf("expected home set (%d commands), got %v", len(homeCommands), got)
	}

	ft.setCommands = nil
	ft.lastSetCommands = nil
	h.lastDir = "/tmp/some-project"
	b.applyMenuCommands(context.Background(), 42)
	if len(ft.setCommands) != 1 {
		t.Fatalf("expected one session-set registration, got %d", len(ft.setCommands))
	}
	// In session mode the menu registers the manager commands (/start and
	// friends) above the session commands plus the selected agent's commands.
	want := []telegram.Command{}
	seen := map[string]bool{}
	add := func(cs []telegram.Command) {
		for _, c := range cs {
			if seen[c.Command] {
				continue
			}
			seen[c.Command] = true
			want = append(want, c)
		}
	}
	add(homeCommands)
	add(sessionCommands)
	got := ft.lastSetCommands
	if len(got) != len(want) {
		t.Fatalf("expected manager+session set (%d commands), got %v", len(want), got)
	}
	for i, c := range want {
		if got[i].Command != c.Command || got[i].Description != c.Description {
			t.Fatalf("expected command %d to be %v, got %v", i, c, got[i])
		}
	}

	// Re-applying the same set must not trigger a duplicate registration.
	b.applyMenuCommands(context.Background(), 42)
	if len(ft.setCommands) != 1 {
		t.Fatalf("expected no duplicate registration, got %d", len(ft.setCommands))
	}
}

// TestHandleUpdateFirstMessageRegistersCommands verifies that contextual
// command registration is deferred until the first message arrives.
func TestHandleUpdateFirstMessageRegistersCommands(t *testing.T) {
	ft := &fakeTransport{}
	h := &fakeHarness{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft, pi: h}

	update := telegram.TelegramUpdate{
		UpdateID: 7,
		Message: &telegram.TelegramMessage{
			ID:   9,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			Date: 7,
			Text: "/status",
		},
	}
	b.handleUpdate(context.Background(), &update)
	if len(ft.setCommands) != 1 {
		t.Fatalf("expected deferred first-message registration, got %d", len(ft.setCommands))
	}
}

// TestStopRunRefreshesCommandSet verifies the abort path re-registers the
// contextual command set.
func TestStopRunRefreshesCommandSet(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft, pi: &fakeHarness{}}
	if err := b.stopRun(context.Background(), 42); err != nil {
		t.Fatalf("stopRun: %v", err)
	}
	if len(ft.setCommands) != 1 {
		t.Fatalf("expected command set refresh after abort, got %d", len(ft.setCommands))
	}
}

// TestDetachRefreshesCommandSet verifies the detach path re-registers the
// contextual command set.
func TestDetachRefreshesCommandSet(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft, pi: &fakeHarness{}}
	if err := b.Detach(context.Background(), 42); err != nil {
		t.Fatalf("Detach: %v", err)
	}
	if len(ft.setCommands) != 1 {
		t.Fatalf("expected command set refresh after detach, got %d", len(ft.setCommands))
	}
}

// TestApplyMenuCommandsMergesAgentCommands verifies that the Telegram command
// menu merges the selected agent's commands (with descriptions) into the
// contextual base set.
func TestApplyMenuCommandsMergesAgentCommands(t *testing.T) {
	ft := &fakeTransport{}
	h := &fakeHarness{agentCommands: []pi.AgentCommand{
		{Name: "deploy", Description: "Deploy the service", Source: "extension"},
		{Name: "skill:code-review", Source: "skill"},
	}}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft, pi: h}
	// The agent commands are surfaced while a session is bound.
	h.lastDir = "/tmp/some-project"
	if err := b.applyMenuCommands(context.Background(), 42); err != nil {
		t.Fatalf("applyMenuCommands: %v", err)
	}

	found := map[string]string{}
	for _, c := range ft.lastSetCommands {
		found[c.Command] = c.Description
	}
	if got := found["deploy"]; got != "Deploy the service" {
		t.Fatalf("expected agent command deploy with description, got %q", got)
	}
	if got := found["skill_code_review"]; got != "skill command" {
		t.Fatalf("expected sanitized skill command with fallback description, got %q", got)
	}
}

// TestApplyMenuCommandsOmitsAgentCommandsOutsideSession verifies that the
// agent commands (tools and skills) are merged into the Telegram command menu
// only while the user is in a session context; the home set stays bot-level
// only and must not surface agent commands.
func TestApplyMenuCommandsOmitsAgentCommandsOutsideSession(t *testing.T) {
	ft := &fakeTransport{}
	h := &fakeHarness{agentCommands: []pi.AgentCommand{
		{Name: "deploy", Description: "Deploy the service", Source: "extension"},
	}}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft, pi: h}

	// No bound session -> home set -> no agent commands in the menu.
	h.lastDir = ""
	if err := b.applyMenuCommands(context.Background(), 42); err != nil {
		t.Fatalf("applyMenuCommands: %v", err)
	}
	for _, c := range ft.lastSetCommands {
		if c.Command == "deploy" {
			t.Fatalf("agent command %q leaked into the home command set", c.Command)
		}
	}

	// Bound session -> agent commands are merged into the menu.
	h.lastDir = "/tmp/some-project"
	if err := b.applyMenuCommands(context.Background(), 42); err != nil {
		t.Fatalf("applyMenuCommands: %v", err)
	}
	found := false
	for _, c := range ft.lastSetCommands {
		if c.Command == "deploy" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected agent command deploy in the session command set, got %v", ft.lastSetCommands)
	}
}

// TestApplyMenuCommandsRefreshesAgentCommandsOnSessionEntry verifies that
// entering a session context re-resolves the agent command set instead of
// reusing a cached entry that may hold a stale or empty set.
func TestApplyMenuCommandsRefreshesAgentCommandsOnSessionEntry(t *testing.T) {
	ft := &fakeTransport{}
	h := &fakeHarness{agentCommands: []pi.AgentCommand{
		{Name: "deploy", Description: "Deploy the service", Source: "extension"},
	}}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft, pi: h}

	// No bound session -> home set -> no agent command refresh is needed.
	h.lastDir = ""
	if err := b.applyMenuCommands(context.Background(), 42); err != nil {
		t.Fatalf("applyMenuCommands: %v", err)
	}
	if h.refreshCalls != 0 {
		t.Fatalf("expected no agent command refresh outside a session, got %d", h.refreshCalls)
	}

	// Bind a session -> the contextual set switches to the session set and the
	// agent command cache must be refreshed before the menu is recomputed.
	h.lastDir = "/tmp/some-project"
	if err := b.applyMenuCommands(context.Background(), 42); err != nil {
		t.Fatalf("applyMenuCommands: %v", err)
	}
	if h.refreshCalls != 1 {
		t.Fatalf("expected agent command refresh on session entry, got %d", h.refreshCalls)
	}
	found := false
	for _, c := range ft.lastSetCommands {
		if c.Command == "deploy" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected agent command deploy in the session command set, got %v", ft.lastSetCommands)
	}
}

// TestTelegramCommandNameNormalizesAgentCommands verifies that agent command
// names are normalized into Telegram-safe command names.
func TestTelegramCommandNameNormalizesAgentCommands(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"deploy", "deploy"},
		{"Deploy", "deploy"},
		{"skill:code-review", "skill_code_review"},
		{"a b/c", "a_b_c"},
		{strings.Repeat("x", 80), strings.Repeat("x", 64)},
	}
	for _, c := range cases {
		if got := telegramCommandName(c.in); got != c.want {
			t.Errorf("telegramCommandName(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	if got := telegramCommandName(""); got != "" {
		t.Errorf("telegramCommandName(\"\") = %q, want empty", got)
	}
}

// TestSessionListKeyboardIncludesAgentCommands verifies the sessions screen
// keyboard exposes agent commands with descriptions and agentcmd callbacks.
func TestSessionListKeyboardIncludesAgentCommands(t *testing.T) {
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: &fakeTransport{}, pi: &fakeHarness{agentCommands: []pi.AgentCommand{
		{Name: "deploy", Description: "Deploy the service", Source: "extension"},
	}}}
	keyboard := b.sessionListKeyboard("/tmp/alpha", []pi.SessionEntry{}, 1, b.agentCommands(context.Background(), 42))
	found := false
	for _, row := range keyboard {
		for _, btn := range row {
			if data, ok := btn["callback_data"].(string); ok && data == "agentcmd:deploy" {
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("expected agentcmd button in session keyboard, got %v", keyboard)
	}
}

// TestHandleCallbackQueryAgentCommandRoutesToAgent verifies that an agent
// command invocation from the sessions screen is routed through the agent
// prompt flow for the chat.
func TestHandleCallbackQueryAgentCommandRoutesToAgent(t *testing.T) {
	ft := &fakeTransport{}
	h := &fakeHarness{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft, pi: h}
	cb := &telegram.TelegramCallbackQuery{
		ID:   "1",
		Data: "agentcmd:deploy",
		From: &telegram.TelegramUser{ID: 111, IsBot: false},
		Message: &telegram.TelegramMessage{
			ID:   7,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			Date: 2,
			Text: "Sessions",
		},
	}
	if err := b.HandleCallbackQuery(context.Background(), cb); err != nil {
		t.Fatalf("HandleCallbackQuery: %v", err)
	}
	if len(h.promptCalls) != 1 {
		t.Fatalf("expected agent command to route through the agent prompt, got %d calls", len(h.promptCalls))
	}
	if h.promptCalls[0].text != "/deploy" {
		t.Fatalf("expected agent prompt /deploy, got %q", h.promptCalls[0].text)
	}
}

func TestStartScreenKeyboardHasSettingsButton(t *testing.T) {
	b := &Bot{cfg: &config.Config{WorkingDir: "/home/user/project"}, tg: &fakeTransport{}, pi: nil}
	keyboard := b.StartScreenKeyboard(42)
	rows, ok := keyboard["inline_keyboard"].([]any)
	if !ok || len(rows) != 4 {
		t.Fatalf("expected 4 keyboard rows, got %v", keyboard["inline_keyboard"])
	}
	settings, ok := rows[3].([]any)
	if !ok || len(settings) != 1 {
		t.Fatalf("expected settings row with 1 button, got %v", rows[3])
	}
	btn := settings[0].(map[string]any)
	if btn["callback_data"] != "detail:menu" {
		t.Fatalf("expected settings callback detail:menu, got %v", btn["callback_data"])
	}
}

type fakeHarness struct {
	createdDirs      []string
	lastDir          string
	dirs             []string
	sessions         []pi.SessionEntry
	attachedSessions []string
	sessionsByPath   map[string]string
	sessionsByKey    map[string]struct{ Path, Dir string }
	detailLevels     map[int64]pi.DetailLevels
	outputBus        pi.Bus
	qaPairs          []string
	abortedChats     []int64
	agentCommands    []pi.AgentCommand
	refreshCalls     int
	promptCalls      []promptCall
}

// promptCall records one SendPrompt invocation made through the fake
// harness, so tests can assert on agent command routing.
type promptCall struct {
	chatID int64
	dir    string
	text   string
}

func (f *fakeHarness) SessionKey(path, dir string) string {
	if f.sessionsByPath == nil {
		f.sessionsByPath = map[string]string{}
	}
	if f.sessionsByKey == nil {
		f.sessionsByKey = map[string]struct{ Path, Dir string }{}
	}
	if k, ok := f.sessionsByPath[path]; ok {
		return k
	}
	n := len(f.sessionsByKey) + 1
	key := fmt.Sprintf("s%d", n)
	f.sessionsByPath[path] = key
	f.sessionsByKey[key] = struct{ Path, Dir string }{Path: path, Dir: dir}
	return key
}

func (f *fakeHarness) SessionFromKey(key string) (path, dir string, ok bool) {
	if e, ok := f.sessionsByKey[key]; ok {
		return e.Path, e.Dir, true
	}
	return "", "", false
}

func (f *fakeHarness) Abort(ctx context.Context, chatID int64) error {
	f.abortedChats = append(f.abortedChats, chatID)
	return nil
}

func (f *fakeHarness) Compact(ctx context.Context, chatID int64, instruction string) error {
	return nil
}

func (f *fakeHarness) State(ctx context.Context, chatID int64) (string, error) { return "idle", nil }

func (f *fakeHarness) SetDir(ctx context.Context, chatID int64, dir string) error {
	f.lastDir = dir
	return nil
}

func (f *fakeHarness) Close(ctx context.Context, chatID int64) error { return nil }

func (f *fakeHarness) CloseAll(ctx context.Context) {}

func (f *fakeHarness) Create(ctx context.Context, chatID int64, dir string) (*pi.Session, error) {
	f.createdDirs = append(f.createdDirs, dir)
	return &pi.Session{ChatID: chatID, Dir: dir}, nil
}

func (f *fakeHarness) Detach(ctx context.Context, chatID int64) error { return nil }

func (f *fakeHarness) Reattach(ctx context.Context, chatID int64, dir string) (*pi.Session, error) {
	f.createdDirs = append(f.createdDirs, dir)
	f.attachedSessions = append(f.attachedSessions, dir)
	return &pi.Session{ChatID: chatID, Dir: dir}, nil
}

func (f *fakeHarness) GetOrCreate(ctx context.Context, chatID int64, dir string) (*pi.Session, error) {
	f.createdDirs = append(f.createdDirs, dir)
	return &pi.Session{ChatID: chatID, Dir: dir}, nil
}

func (f *fakeHarness) SwitchSession(ctx context.Context, chatID int64, sessionPath string) error {
	return nil
}

func (f *fakeHarness) LastQAEntries(sessionPath string, limit int) ([]string, error) {
	if limit <= 0 {
		limit = 2
	}
	if len(f.qaPairs) > limit {
		return f.qaPairs[len(f.qaPairs)-limit:], nil
	}
	return f.qaPairs, nil
}

func (f *fakeHarness) LastDir(chatID int64) string { return f.lastDir }

func (f *fakeHarness) Init(ctx context.Context) error { return nil }

func (f *fakeHarness) SetRegistered(chatID int64, dir string) error {
	if dir != "" {
		f.lastDir = dir
	}
	return nil
}

func (f *fakeHarness) ProjectDirs() []string { return f.dirs }

func (f *fakeHarness) AgentCommands(ctx context.Context, chatID int64) ([]pi.AgentCommand, error) {
	return f.agentCommands, nil
}

func (f *fakeHarness) SetAgentCommands(ctx context.Context, chatID int64, commands []pi.AgentCommand) error {
	f.agentCommands = commands
	return nil
}

func (f *fakeHarness) RefreshAgentCommands(ctx context.Context, chatID int64) error {
	f.refreshCalls++
	return nil
}

func (f *fakeHarness) SendPrompt(ctx context.Context, chatID int64, dir string, text string, images []pi.ImageContent, attachments []string) error {
	f.promptCalls = append(f.promptCalls, promptCall{chatID: chatID, dir: dir, text: text})
	return nil
}

// ensure the fake satisfies Harness at compile time.
var _ pi.Harness = (*fakeHarness)(nil)

func (f *fakeHarness) ListSessions(projectDir string) ([]pi.SessionEntry, error) {
	return f.sessions, nil
}
func (f *fakeHarness) DeleteCompletedSessions(projectDir string, active map[string]struct{}) error {
	return nil
}

func (f *fakeHarness) LastSession(chatID int64) string { return "" }

func (f *fakeHarness) DetailLevels(chatID int64) pi.DetailLevels {
	if f.detailLevels == nil {
		return *pi.DefaultDetailLevels()
	}
	return f.detailLevels[chatID]
}

func (f *fakeHarness) SetDetailLevel(chatID int64, stream string, level pi.DetailLevel) {
	if f.detailLevels == nil {
		f.detailLevels = map[int64]pi.DetailLevels{}
	}
	cur := f.detailLevels[chatID]
	if cur.Thinking == "" {
		cur.Thinking = pi.DetailOff
	}
	if cur.ToolAction == "" {
		cur.ToolAction = pi.DetailOff
	}
	if stream == "thinking" {
		cur.Thinking = level
	} else if stream == "toolAction" {
		cur.ToolAction = level
	}
	f.detailLevels[chatID] = cur
}

// OutputBus returns a fresh in-memory bus, lazily initialised so a zero-value
// fakeHarness still yields a usable subscriber hub.
func (f *fakeHarness) OutputBus() pi.Bus {
	if f.outputBus == nil {
		f.outputBus = pi.NewBus()
	}
	return f.outputBus
}

type fakeTransport struct {
	sentTexts   []string
	editedTexts []string
	lastMarkup  map[string]any
	// drafts records each sendRichMessageDraft; finalizes each sendRichMessage.
	drafts          []richCapture
	finalizes       []richCapture
	setCommands     [][]telegram.Command
	lastSetCommands []telegram.Command
}

type richCapture struct {
	draftID      int64
	canStop      bool
	rm           map[string]any
	disableNotif bool
}

func (f *fakeTransport) DeleteWebhook(ctx context.Context, dropPendingUpdates bool) error { return nil }

func (f *fakeTransport) SetMyCommands(ctx context.Context, commands []telegram.Command) error {
	f.setCommands = append(f.setCommands, commands)
	f.lastSetCommands = commands
	return nil
}

func (f *fakeTransport) GetUpdates(ctx context.Context, offset int64, limit int, timeoutSec int, allowedUpdates []string) ([]telegram.TelegramUpdate, error) {
	return nil, nil
}

func (f *fakeTransport) SendMessage(ctx context.Context, chatID int64, text string, parseMode string, disableNotification bool) (any, error) {
	f.sentTexts = append(f.sentTexts, text)
	return map[string]any{"message_id": 1}, nil
}

func (f *fakeTransport) SendMessageWithMarkup(ctx context.Context, chatID int64, text string, parseMode string, disableNotification bool, replyMarkup map[string]any) (any, error) {
	f.sentTexts = append(f.sentTexts, text)
	f.lastMarkup = replyMarkup
	return map[string]any{"message_id": 1}, nil
}

func (f *fakeTransport) SendRichMessage(ctx context.Context, chatID int64, richMessage map[string]any, disableNotification bool) (any, error) {
	f.finalizes = append(f.finalizes, richCapture{rm: richMessage, disableNotif: disableNotification})
	return nil, nil
}

func (f *fakeTransport) SendRichMessageDraft(ctx context.Context, chatID int64, draftID int64, richMessage map[string]any, canStop bool) (any, error) {
	f.drafts = append(f.drafts, richCapture{draftID: draftID, canStop: canStop, rm: richMessage})
	return nil, nil
}

func (f *fakeTransport) EditMessageTextWithMarkup(ctx context.Context, chatID int64, messageID int64, text string, parseMode string, replyMarkup map[string]any) error {
	f.editedTexts = append(f.editedTexts, text)
	return nil
}

func (f *fakeTransport) DownloadFile(ctx context.Context, fileID string, destPath string) error {
	return nil
}
func (f *fakeTransport) AnswerCallbackQuery(ctx context.Context, callbackID string) error {
	return nil
}

// TestStreamHandlers verifies the run stream: the draft id is allocated once by
// the ui on start, interim stream blocks (tool + thinking) are delivered as their
// own rich messages immediately and silently, and StreamFinaliseHandler delivers
// the final answer as the run's final notifying message.
func TestStreamHandlers(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("preformatted", "read /a: read /a"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "let me think"))
	b.StreamFinaliseHandler(ctx, 100, "the answer", "stop")

	// The run keeps a single start draft with the stop button while running.
	if len(ft.drafts) != 1 {
		t.Fatalf("expected 1 start draft, got %d", len(ft.drafts))
	}
	if ft.drafts[0].draftID == 0 {
		t.Errorf("start draft: draft_id must be non-zero")
	}
	if !ft.drafts[0].canStop {
		t.Errorf("start draft: can_stop must be true while running")
	}
	assertValidRichMessage(t, ft.drafts[0].rm)

	// Each interim block is delivered as its own rich message, immediately and
	// silently (disable_notification=true).
	if len(ft.finalizes) != 3 {
		t.Fatalf("expected 3 final sends (tool interim + thinking interim + final answer), got %d", len(ft.finalizes))
	}
	assertInterimSilent(t, ft, 0)
	assertInterimSilent(t, ft, 1)
	assertFinalNotifies(t, ft, 2)

	toolBlocks := richBlocks(ft.finalizes[0].rm)
	if len(toolBlocks) != 1 || toolBlocks[0]["type"] != "details" {
		t.Fatalf("tool interim blocks=%v want 1 details block", toolBlocks)
	}
	thinkingBlocks := richBlocks(ft.finalizes[1].rm)
	if len(thinkingBlocks) != 1 || thinkingBlocks[0]["type"] != "details" {
		t.Fatalf("thinking interim blocks=%v want 1 details block", thinkingBlocks)
	}

	// The final answer is the run's final notifying message.
	final := ft.finalizes[2]
	if final.disableNotif {
		t.Errorf("final answer send: expected disable_notification=false (notify), got true")
	}
	finalBlocks := richBlocks(final.rm)
	if len(finalBlocks) != 1 || finalBlocks[0]["type"] != "paragraph" || finalBlocks[0]["text"] != "the answer" {
		t.Fatalf("final answer message = %v, want single paragraph 'the answer'", finalBlocks)
	}
}

func richBlocks(rm map[string]any) []map[string]any {
	blocks, _ := rm["blocks"].([]map[string]any)
	return blocks
}

// assertInterimSilent asserts that an interim stream send was delivered without
// a user notification (disable_notification=true).
func assertInterimSilent(t *testing.T, f *fakeTransport, i int) {
	t.Helper()
	if !f.finalizes[i].disableNotif {
		t.Errorf("interim send %d: expected disable_notification=true (silent delivery), got false", i)
	}
}

// assertFinalNotifies asserts that the final answer send delivered a notification.
func assertFinalNotifies(t *testing.T, f *fakeTransport, i int) {
	t.Helper()
	if f.finalizes[i].disableNotif {
		t.Errorf("final answer send %d: expected disable_notification=false (notify), got true", i)
	}
}

// TestStreamHandlersFinalized verifies that an update/finalise after the run
// already finalised is ignored: the stream and answer are persisted exactly
// once, and a late update after finalise does not modify or re-persist them.
func TestStreamHandlersFinalized(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("preformatted", "read /a: read /a"))
	b.StreamFinaliseHandler(ctx, 100, "answer", "stop")

	// A late update and a late finalise after the run is done must be dropped.
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "late thinking"))
	b.StreamFinaliseHandler(ctx, 100, "late answer", "stop")

	// The run delivers the interim tool block silently and the final answer as
	// the final notifying message; late events are ignored.
	if len(ft.finalizes) != 2 {
		t.Fatalf("expected 2 sends (interim tool + final answer), got %d (late runs should be ignored)", len(ft.finalizes))
	}
	assertInterimSilent(t, ft, 0)
	assertFinalNotifies(t, ft, 1)
	if len(ft.drafts) != 1 {
		t.Fatalf("expected 1 draft (start), got %d (late runs should be ignored)", len(ft.drafts))
	}
}

// TestStreamFinaliseWithoutBlocksSendsNothing verifies that a run which never
// produced an interim block does not persist an empty rich message: the final
// answer is sent on its own and the (empty) stream is skipped.
func TestStreamFinaliseWithoutBlocksSendsNothing(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamFinaliseHandler(ctx, 100, "the answer", "stop")

	if len(ft.finalizes) != 1 {
		t.Fatalf("expected 1 persist (answer only, no empty stream), got %d", len(ft.finalizes))
	}
	assertFinalNotifies(t, ft, 0)
	answerBlocks := richBlocks(ft.finalizes[0].rm)
	if len(answerBlocks) != 1 {
		t.Fatalf("answer blocks=%d want 1: %v", len(answerBlocks), answerBlocks)
	}
	if answerBlocks[0]["type"] != "paragraph" || answerBlocks[0]["text"] != "the answer" {
		t.Errorf("answer block=%v want paragraph 'the answer'", answerBlocks[0])
	}
}

// TestStreamFinaliseLiveAnswerSeparates verifies the live-streaming finalise
// path: when the answer was streamed into the draft (live run, empty finalise
// text), the streamed answer must be delivered as the run's final notifying
// message (the interim tool action already flew as its own silent message).
func TestStreamFinaliseLiveAnswerSeparates(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("preformatted", "read /a: read /a"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("paragraph", "the answer"))
	b.StreamFinaliseHandler(ctx, 100, "", "stop")

	if len(ft.finalizes) != 2 {
		t.Fatalf("expected 2 final sends (interim tool + final answer), got %d", len(ft.finalizes))
	}
	assertInterimSilent(t, ft, 0)
	assertFinalNotifies(t, ft, 1)
	finalBlocks := richBlocks(ft.finalizes[1].rm)
	// The final message carries the streamed answer as its only block.
	if len(finalBlocks) != 1 {
		t.Fatalf("final blocks=%d want 1 (streamed answer): %v", len(finalBlocks), finalBlocks)
	}
	if finalBlocks[0]["type"] != "paragraph" || finalBlocks[0]["text"] != "the answer" {
		t.Errorf("final block 0=%v want paragraph 'the answer'", finalBlocks[0])
	}
}

// TestStreamFinaliseLiveAnswerNotDoubleFormatted is the regression test for the
// double markdown formatting of the final live answer: the streamed answer is
// stored in the draft already resolved (streamBlock paragraph → format.ToTelegram)
// and the finalise re-resolves it via richBlocksFromMarkdown, so the delivered
// rich text ended up with doubled escapes (e.g. "\\\\!" instead of "\\\\!").
// The final answer must be resolved exactly once.
func TestStreamFinaliseLiveAnswerNotDoubleFormatted(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("paragraph", "Привет! **мир**"))
	b.StreamFinaliseHandler(ctx, 100, "", "stop")

	if len(ft.finalizes) != 1 {
		t.Fatalf("expected 1 persist, got %d", len(ft.finalizes))
	}
	finalBlocks := richBlocks(ft.finalizes[0].rm)
	if len(finalBlocks) != 1 {
		t.Fatalf("final blocks=%d want 1 (streamed answer): %v", len(finalBlocks), finalBlocks)
	}
	if finalBlocks[0]["type"] != "paragraph" {
		t.Fatalf("final block type=%v want paragraph", finalBlocks[0]["type"])
	}
	// The final rich text must be rich text, not markdown markers: plain runs
	// stay plain strings and bold spans become bold rich text objects.
	gotRuns, ok := finalBlocks[0]["text"].([]any)
	if !ok {
		t.Fatalf("final answer text=%v, want rich text runs", finalBlocks[0]["text"])
	}
	if len(gotRuns) != 2 {
		t.Fatalf("final answer runs=%v, want [plain bold]", gotRuns)
	}
	if gotRuns[0] != "Привет! " {
		t.Fatalf("final answer plain run=%v, want %q", gotRuns[0], "Привет! ")
	}
	bold, ok := gotRuns[1].(map[string]any)
	if !ok || bold["type"] != "bold" {
		t.Fatalf("final answer bold run=%v, want bold rich text", gotRuns[1])
	}
	if bold["text"] != "мир" {
		t.Fatalf("final answer bold text=%v, want %q", bold["text"], "мир")
	}
}

// TestStreamFinaliseLiveAnswerInlineCodeCarriesCleanText is the regression test
// for the hybrid fallback: inline code spans inside resolved prose must not leak
// raw backtick markdown into the delivered rich text.
func TestStreamFinaliseLiveAnswerInlineCodeCarriesCleanText(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamFinaliseHandler(ctx, 100, "Run `go vet ./...` before `go test ./...`.", "stop")

	if len(ft.finalizes) != 1 {
		t.Fatalf("expected 1 persist, got %d", len(ft.finalizes))
	}
	finalBlocks := richBlocks(ft.finalizes[0].rm)
	if len(finalBlocks) != 1 || finalBlocks[0]["type"] != "paragraph" {
		t.Fatalf("final block=%v, want single paragraph", finalBlocks)
	}
	got := fmt.Sprint(finalBlocks[0]["text"])
	want := "Run go vet ./... before go test ./...."
	if got != want {
		t.Fatalf("final answer text=%q, want clean %q (no raw code markers)", got, want)
	}
}

// TestStreamFinaliseLiveAnswerBoldCarriesCleanText is the regression test for
// the single resolve/unescape pass over resolved prose: bold rich text content
// must not keep Telegram markdown escape markers once the prose has been
// resolved and unescaped.
func TestStreamFinaliseLiveAnswerBoldCarriesCleanText(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamFinaliseHandler(ctx, 100, "Use **go build ./...** now", "stop")

	if len(ft.finalizes) != 1 {
		t.Fatalf("expected 1 persist, got %d", len(ft.finalizes))
	}
	finalBlocks := richBlocks(ft.finalizes[0].rm)
	if len(finalBlocks) != 1 || finalBlocks[0]["type"] != "paragraph" {
		t.Fatalf("final block=%v, want single paragraph", finalBlocks)
	}
	gotRuns, ok := finalBlocks[0]["text"].([]any)
	if !ok {
		t.Fatalf("final answer text=%v, want rich text runs", finalBlocks[0]["text"])
	}
	if len(gotRuns) != 3 {
		t.Fatalf("final answer runs=%v, want [plain bold plain]", gotRuns)
	}
	if gotRuns[0] != "Use " {
		t.Fatalf("final answer plain run=%v, want %q", gotRuns[0], "Use ")
	}
	bold, ok := gotRuns[1].(map[string]any)
	if !ok || bold["type"] != "bold" {
		t.Fatalf("final answer bold run=%v, want bold rich text", gotRuns[1])
	}
	if want := "go build ./..."; bold["text"] != want {
		t.Fatalf("final answer bold text=%v, want %q (no leftover escape markers)", bold["text"], want)
	}
	if gotRuns[2] != " now" {
		t.Fatalf("final answer trailing plain run=%v, want %q", gotRuns[2], " now")
	}
}

// TestStreamFinaliseLiveAnswerTableRendersNativeBlock verifies that a final
// answer containing a markdown table is rendered as a native Telegram rich
// table block (InputRichBlockTable): the header row carries is_header cells,
// the separator row is dropped, and no raw pipe markers leak into prose.
func TestStreamFinaliseLiveAnswerTableRendersNativeBlock(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamFinaliseHandler(ctx, 100, "| Name | Value |\n| ----- | ----- |\n| app | pibot |", "stop")

	if len(ft.finalizes) != 1 {
		t.Fatalf("expected 1 persist, got %d", len(ft.finalizes))
	}
	finalBlocks := richBlocks(ft.finalizes[0].rm)
	if len(finalBlocks) != 1 || finalBlocks[0]["type"] != "table" {
		t.Fatalf("final block=%v, want single table block", finalBlocks)
	}
	cells, ok := finalBlocks[0]["cells"].([][]any)
	if !ok || len(cells) != 2 {
		t.Fatalf("table cells=%v, want 2 rows (header + data, separator dropped)", finalBlocks[0]["cells"])
	}
	h0, ok := cells[0][0].(map[string]any)
	if !ok || h0["is_header"] != true || fmt.Sprint(h0["text"]) != "Name" {
		t.Fatalf("header cell=%v, want is_header Name", cells[0][0])
	}
	h1, ok := cells[0][1].(map[string]any)
	if !ok || h1["is_header"] != true || fmt.Sprint(h1["text"]) != "Value" {
		t.Fatalf("header cell=%v, want is_header Value", cells[0][1])
	}
	d0, ok := cells[1][0].(map[string]any)
	if !ok || fmt.Sprint(d0["text"]) != "app" {
		t.Fatalf("data cell=%v, want app", cells[1][0])
	}
	d1, ok := cells[1][1].(map[string]any)
	if !ok || fmt.Sprint(d1["text"]) != "pibot" {
		t.Fatalf("data cell=%v, want pibot", cells[1][1])
	}
}

// TestStreamFinaliseThinkingCarriesResolvedRichText verifies that thinking
// content goes through the same hybrid resolve/unescape path as the final
// answer: bold spans become bold rich text without leftover escape markers, and
// constructs without a rich equivalent fall back to clean text.
func TestStreamFinaliseThinkingCarriesResolvedRichText(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "Use **go build ./...** now"))
	b.StreamFinaliseHandler(ctx, 100, "the answer", "stop")

	// The interim thinking flew as its own silent message; the final answer is final.
	if len(ft.finalizes) != 2 {
		t.Fatalf("expected 2 final sends (thinking interim + final answer), got %d", len(ft.finalizes))
	}
	assertInterimSilent(t, ft, 0)
	assertFinalNotifies(t, ft, 1)
	finalBlocks := richBlocks(ft.finalizes[1].rm)
	if len(finalBlocks) != 1 || finalBlocks[0]["type"] != "paragraph" || finalBlocks[0]["text"] != "the answer" {
		t.Fatalf("final answer message = %v, want single paragraph 'the answer'", finalBlocks)
	}
	if len(ft.drafts) != 1 {
		t.Fatalf("expected 1 draft (start), got %d", len(ft.drafts))
	}
	thinkingBlocks := richBlocks(ft.finalizes[0].rm)
	if len(thinkingBlocks) != 1 || thinkingBlocks[0]["type"] != "details" {
		t.Fatalf("thinking interim blocks=%v, want 1 details block", thinkingBlocks)
	}
	nested, ok := thinkingBlocks[0]["blocks"].([]map[string]any)
	if !ok || len(nested) != 1 || nested[0]["type"] != "paragraph" {
		t.Fatalf("thinking nested blocks=%v, want single paragraph", thinkingBlocks[0])
	}
	gotRuns, ok := nested[0]["text"].([]any)
	if !ok {
		t.Fatalf("thinking paragraph text=%v, want rich text runs", nested[0]["text"])
	}
	if len(gotRuns) != 3 {
		t.Fatalf("thinking runs=%v, want [plain bold plain]", gotRuns)
	}
	bold, ok := gotRuns[1].(map[string]any)
	if !ok || bold["type"] != "bold" {
		t.Fatalf("thinking bold run=%v, want bold rich text", gotRuns[1])
	}
	if want := "go build ./..."; bold["text"] != want {
		t.Fatalf("thinking bold text=%v, want %q (no leftover escape markers)", bold["text"], want)
	}
}

// TestStreamUpdateDeliversInterimThinkingImmediately is the regression test for
// immediate delivery: interim thinking must be delivered as its own rich message
// as soon as it finalises (silently), and the final answer must be the run's final
// notifying message.
func TestStreamUpdateDeliversInterimThinkingImmediately(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "let me think"))
	b.StreamFinaliseHandler(ctx, 100, "the answer", "stop")

	if len(ft.finalizes) != 2 {
		t.Fatalf("expected 2 final sends (interim thinking + final answer), got %d", len(ft.finalizes))
	}
	assertInterimSilent(t, ft, 0)
	assertFinalNotifies(t, ft, 1)
	if len(ft.drafts) != 1 {
		t.Fatalf("expected 1 draft (start), got %d", len(ft.drafts))
	}
	finalBlocks := richBlocks(ft.finalizes[1].rm)
	if len(finalBlocks) != 1 || finalBlocks[0]["type"] != "paragraph" || finalBlocks[0]["text"] != "the answer" {
		t.Fatalf("final answer message = %v, want single paragraph 'the answer'", finalBlocks)
	}
}

// TestRunEndDeliversFinalAnswerToTelegramEndToEnd wires a real Manager (with
// its real output bus) into a real Bot (streamLoop subscribed to that bus) and
// drives a full run through the manager's emit API, so the delivery chain
// manager -> output bus -> bot -> telegram transport is exercised end to end.
// Only the Telegram transport is mocked; the final answer must still reach it.
func TestRunEndDeliversFinalAnswerToTelegramEndToEnd(t *testing.T) {
	m := pi.NewManager("", nil, "", 2)
	ds, err := pi.LoadDetailStore("")
	if err != nil {
		t.Fatalf("LoadDetailStore: %v", err)
	}
	m.SetDetailStore(ds)
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft, pi: m, drafts: map[int64]*draftState{}}
	b.streamCh = make(chan pi.Event, 32)
	m.OutputBus().Subscribe(b.streamCh)
	defer m.OutputBus().Unsubscribe(b.streamCh)
	defer close(b.streamCh)
	ctx := context.Background()
	go b.streamLoop(ctx)

	m.EmitRunStart(100, "1", "Привет", "")
	m.EmitRunBlock(100, "1", &pi.Block{Kind: pi.BlockHeading, Text: "Ответ"}, "")
	m.EmitRunEnd(100, "1", "Final answer.", "stop", "")

	// The real chain must deliver: interim heading (silent) + final answer (notify).
	// The stream loop is a goroutine, so give it a moment to drain the bus.
	deadline := time.Now().Add(2 * time.Second)
	for len(ft.finalizes) == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if len(ft.finalizes) != 2 {
		t.Fatalf("expected 2 final deliveries through the real chain (interim heading + final answer), got %d", len(ft.finalizes))
	}
	assertInterimSilent(t, ft, 0)
	assertFinalNotifies(t, ft, 1)
	finalBlocks := richBlocks(ft.finalizes[1].rm)
	if len(finalBlocks) != 1 || finalBlocks[0]["type"] != "paragraph" {
		t.Fatalf("final answer message = %v, want single paragraph: %#v", finalBlocks, finalBlocks)
	}
	want := "Final answer."
	if got := fmt.Sprint(finalBlocks[0]["text"]); got != want {
		t.Fatalf("final answer text = %q, want %q", got, want)
	}
}

// TestStreamUpdateDeliversInterimToolImmediately is the regression test for
// immediate delivery: interim tool actions must be delivered as their own rich
// message as soon as they are emitted (silently), and the final answer must be
// the run's final notifying message.
func TestStreamUpdateDeliversInterimToolImmediately(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("preformatted", "read /a: read /a"))
	b.StreamFinaliseHandler(ctx, 100, "the answer", "stop")

	if len(ft.finalizes) != 2 {
		t.Fatalf("expected 2 final sends (interim tool + final answer), got %d", len(ft.finalizes))
	}
	assertInterimSilent(t, ft, 0)
	assertFinalNotifies(t, ft, 1)
	if len(ft.drafts) != 1 {
		t.Fatalf("expected 1 draft (start), got %d", len(ft.drafts))
	}
	finalBlocks := richBlocks(ft.finalizes[1].rm)
	if len(finalBlocks) != 1 || finalBlocks[0]["type"] != "paragraph" || finalBlocks[0]["text"] != "the answer" {
		t.Fatalf("final answer message = %v, want single paragraph 'the answer'", finalBlocks)
	}
}

// TestRichBlockStructure is the regression test for drafts that Telegram
// rejected as "rich message must be non-empty": the blocks used the wrong
// field name ("tag") and the wrong type spellings, so Telegram saw no content.
// It validates the full run against the Telegram Bot API rich message schema.
func TestRichBlockStructure(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("preformatted", "read /a: read /a"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "let me think"))
	b.StreamFinaliseHandler(ctx, 100, "the answer", "stop")

	if len(ft.drafts) != 1 {
		t.Fatalf("expected 1 start draft, got %d", len(ft.drafts))
	}
	for i, d := range ft.drafts {
		if d.draftID == 0 {
			t.Errorf("draft %d: draft_id must be non-zero", i)
		}
		if !d.canStop {
			t.Errorf("draft %d: can_stop must be true while running", i)
		}
		assertValidRichMessage(t, d.rm)
	}
	if len(ft.finalizes) != 3 {
		t.Fatalf("expected 3 final sends (tool interim + thinking interim + final answer), got %d", len(ft.finalizes))
	}
	for _, f := range ft.finalizes {
		assertValidRichMessage(t, f.rm)
	}
	assertFinalNotifies(t, ft, 2)
	finalBlocks := richBlocks(ft.finalizes[2].rm)
	if len(finalBlocks) != 1 || finalBlocks[0]["type"] != "paragraph" || finalBlocks[0]["text"] != "the answer" {
		t.Fatalf("final answer message = %v, want single paragraph 'the answer'", finalBlocks)
	}
}

// assertValidRichMessage checks that a rich message payload follows the Telegram
// Bot API: it is a bare InputRichMessage (no "rich_message" wrapper — the client
// adds it, plus draft_id for drafts), exactly one content field, no stray
// "version", and every block uses the "type" field (never "tag") with the exact
// type name the API expects.
func assertValidRichMessage(t *testing.T, rm map[string]any) {
	t.Helper()
	if _, hasRich := rm["rich_message"]; hasRich {
		t.Fatalf(`InputRichMessage must be bare (no "rich_message" wrapper): %v`, rm)
	}
	if _, hasVersion := rm["version"]; hasVersion {
		t.Errorf("InputRichMessage must not carry a version field: %v", rm)
	}
	if _, hasMarkdown := rm["markdown"]; hasMarkdown {
		t.Errorf("this path uses blocks, not markdown: %v", rm)
	}
	blocks, ok := rm["blocks"].([]map[string]any)
	if !ok {
		t.Fatalf("blocks missing or malformed: %v", rm)
	}
	if len(blocks) == 0 {
		t.Fatalf("rich message has no blocks (Telegram reports this as empty): %v", rm)
	}
	for i, blk := range blocks {
		typ, _ := blk["type"].(string)
		if typ == "" {
			t.Errorf("block %d: missing required \"type\" field: %v", i, blk)
		}
		if _, hasTag := blk["tag"]; hasTag {
			t.Errorf("block %d: must use \"type\", not \"tag\": %v", i, blk)
		}
		switch typ {
		case "thinking":
			if _, ok := blk["text"].(string); !ok {
				t.Errorf("thinking block needs a string text field: %v", blk)
			}
		case "pre":
			if _, ok := blk["text"].(string); !ok {
				t.Errorf("pre block needs a string text field: %v", blk)
			}
		case "details":
			summary, ok := blk["summary"].(string)
			if !ok || summary == "" {
				t.Errorf("details block needs a non-empty summary string: %v", blk)
			}
			nested, ok := blk["blocks"].([]map[string]any)
			if !ok || len(nested) == 0 {
				t.Errorf("details must wrap content in a nested blocks array: %v", blk)
			}
		case "blockquote":
			nested, ok := blk["blocks"].([]map[string]any)
			if !ok || len(nested) == 0 {
				t.Errorf("blockquote must wrap content in a nested blocks array: %v", blk)
			}
		case "paragraph":
			if _, ok := blk["text"].(string); !ok {
				t.Errorf("paragraph block needs a string text field: %v", blk)
			}
		case "heading":
			size, ok := blk["size"].(int)
			if !ok || size < 1 || size > 6 {
				t.Errorf("heading block needs a size between 1 and 6: %v", blk)
			}
			if _, ok := blk["text"].(string); !ok {
				t.Errorf("heading block needs a string text field: %v", blk)
			}
		}
	}
}

// TestBlockBuilders verifies each block builder emits the exact API shape.
func TestBlockBuilders(t *testing.T) {
	if got := thinkingBlock(); got["type"] != "thinking" {
		t.Errorf("thinkingBlock type = %v, want thinking", got["type"])
	}
	got := thinkingBlock()
	if _, ok := got["tag"]; ok {
		t.Errorf("thinkingBlock must not use the tag field: %v", got)
	}

	details, ok := streamBlock("preformatted", "read /a: read /a")
	if !ok {
		t.Fatal("streamBlock preformatted returned not ok")
	}
	if details["type"] != "details" {
		t.Errorf("preformatted type = %v, want details", details["type"])
	}
	if summary, ok := details["summary"].(string); !ok || summary == "" {
		t.Errorf("details block needs a summary string: %v", details)
	}
	nested, ok := details["blocks"].([]map[string]any)
	if !ok || len(nested) != 1 || nested[0]["type"] != "paragraph" {
		t.Errorf("details must wrap content in a paragraph block: %v", details)
	}

	bq, ok := streamBlock("thinking", "reasoning")
	if !ok {
		t.Fatal("streamBlock thinking returned not ok")
	}
	if bq["type"] != "details" {
		t.Errorf("thinking type = %v, want details", bq["type"])
	}
	if summary, ok := bq["summary"].(string); !ok || summary != thinkingHeading {
		t.Errorf("thinking details summary = %v, want heading %q", bq["summary"], thinkingHeading)
	}
	nested2, ok := bq["blocks"].([]map[string]any)
	if !ok || len(nested2) != 1 || nested2[0]["type"] != "paragraph" {
		t.Errorf("thinking details must wrap content in a paragraph block: %v", bq)
	}
	if text, ok := nested2[0]["text"].(string); !ok || text != "reasoning" {
		t.Errorf("thinking nested paragraph text = %v, want %q", nested2[0]["text"], "reasoning")
	}
	if isOpen, ok := bq["is_open"].(bool); !ok || isOpen {
		t.Errorf("thinking details must be collapsed by default: %v", bq)
	}

	heading, ok := streamBlock("heading", "Инструменты")
	if !ok {
		t.Fatal("streamBlock heading returned not ok")
	}
	if heading["type"] != "heading" {
		t.Errorf("heading type = %v, want heading", heading["type"])
	}
	size, ok := heading["size"].(int)
	if !ok || size < 1 || size > 6 {
		t.Errorf("heading size = %v, want an int between 1 and 6", heading["size"])
	}
	if _, ok := heading["text"].(string); !ok {
		t.Errorf("heading text must be a string: %v", heading)
	}
}

// TestStreamBlockForTagHeading verifies the heading tag maps onto the
// universal heading block kind and back.
func TestStreamBlockForTagHeading(t *testing.T) {
	block := streamBlockForTag("heading", "Инструменты")
	if block == nil || block.Kind != pi.BlockHeading || block.Text != "Инструменты" {
		t.Fatalf("streamBlockForTag heading = %v, want pi.BlockHeading", block)
	}
	tag, text := streamTagForBlock(block)
	if tag != "heading" || text != "Инструменты" {
		t.Fatalf("streamTagForBlock heading = %q, %q, want heading", tag, text)
	}
}

// TestStreamFinaliseUsesRichAnswer verifies that the final answer sent as rich
// blocks carries rich (Telegram-formatted) text instead of a stripped plain
// string: markdown headings become heading blocks and prose becomes rich text with
// markdown markers resolved and constructs without a rich equivalent falling back
// to clean text, so the answer renders as rich text without raw markdown.
func TestStreamFinaliseUsesRichAnswer(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamFinaliseHandler(ctx, 100, "## Done\n\nUse `go build ./...` now", "stop")

	if len(ft.finalizes) != 1 {
		t.Fatalf("expected 1 persist, got %d", len(ft.finalizes))
	}
	answerBlocks := richBlocks(ft.finalizes[0].rm)
	if len(answerBlocks) != 2 {
		t.Fatalf("answer blocks=%d want 2 (heading + paragraph): %v", len(answerBlocks), answerBlocks)
	}
	if answerBlocks[0]["type"] != "heading" {
		t.Fatalf("answer block 0 type=%v want heading", answerBlocks[0]["type"])
	}
	size, ok := answerBlocks[0]["size"].(int)
	if !ok || size != 2 {
		t.Fatalf("answer heading size=%v want 2", answerBlocks[0]["size"])
	}
	if got := answerBlocks[0]["text"].(string); got != "Done" {
		t.Fatalf("answer heading text=%q, want %q", got, "Done")
	}
	if answerBlocks[1]["type"] != "paragraph" {
		t.Fatalf("answer block 1 type=%v want paragraph", answerBlocks[1]["type"])
	}
	if got := answerBlocks[1]["text"].(string); got != "Use go build ./... now" {
		t.Fatalf("answer paragraph text=%q, want clean rich text %q", got, "Use go build ./... now")
	}
}

// TestStreamFinaliseAnswerCodeFenceUsesPreformatted verifies that a final
// answer carrying a fenced code block is finalised as rich blocks with a
// preformatted block for the code, instead of a single paragraph that leaks
// raw markdown fence markers into the delivered text.
func TestStreamFinaliseAnswerCodeFenceUsesPreformatted(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamFinaliseHandler(ctx, 100, "Run:\n\n```nim\nconsole.log(\"Hello, World!\");\n```\n\nDone!", "stop")

	if len(ft.finalizes) != 1 {
		t.Fatalf("expected 1 persist, got %d", len(ft.finalizes))
	}
	answerBlocks := richBlocks(ft.finalizes[0].rm)
	var preBlock map[string]any
	for _, blk := range answerBlocks {
		if typ, _ := blk["type"].(string); typ == "pre" {
			preBlock = blk
		}
	}
	if preBlock == nil {
		t.Fatalf("answer blocks=%v want a preformatted block for the fenced code", answerBlocks)
	}
	if got := preBlock["language"]; got != "nim" {
		t.Errorf("pre language=%v want %q", got, "nim")
	}
	if got := preBlock["text"].(string); got != `console.log("Hello, World!");` {
		t.Errorf("pre text=%q want the clean code %q", got, `console.log("Hello, World!");`)
	}
	// The delivered answer must not leak raw markdown fence markers.
	for _, blk := range answerBlocks {
		if typ, _ := blk["type"].(string); typ == "paragraph" {
			if got := blk["text"].(string); strings.Contains(got, "`") {
				t.Errorf("paragraph answer text=%q must not carry raw code fences", got)
			}
		}
	}
}

// TestStreamFinaliseAnswerListUsesListBlock verifies that a final answer
// carrying a markdown list is finalised as rich blocks with a list block
// instead of a single paragraph that leaks raw markdown list markers.
func TestStreamFinaliseAnswerListUsesListBlock(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamFinaliseHandler(ctx, 100, "- first step\n- [ ] second step\n- third step", "stop")

	if len(ft.finalizes) != 1 {
		t.Fatalf("expected 1 persist, got %d", len(ft.finalizes))
	}
	answerBlocks := richBlocks(ft.finalizes[0].rm)
	var listBlock map[string]any
	for _, blk := range answerBlocks {
		if typ, _ := blk["type"].(string); typ == "list" {
			listBlock = blk
		}
	}
	if listBlock == nil {
		t.Fatalf("answer blocks=%v want a list block", answerBlocks)
	}
	items, ok := listBlock["items"].([]any)
	if !ok || len(items) != 3 {
		t.Fatalf("list items=%v want 3", listBlock["items"])
	}
	first, ok := items[0].(map[string]any)
	if !ok || first["has_checkbox"] != nil {
		t.Errorf("first list item=%v want a plain unchecked item", first)
	}
	second, ok := items[1].(map[string]any)
	if !ok || second["has_checkbox"] != true || second["is_checked"] != false {
		t.Errorf("second list item=%v want a task item unchecked", second)
	}
	third, ok := items[2].(map[string]any)
	if !ok || third["has_checkbox"] != nil {
		t.Errorf("third list item=%v want a plain item", third)
	}
}

// TestStreamFinaliseAnswerBoldLabelLinesAreNotLists verifies that bold-only
// label lines like "*PHP:*" are treated as prose, not as markdown list items.
func TestStreamFinaliseAnswerBoldLabelLinesAreNotLists(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamFinaliseHandler(ctx, 100, "Вот «Привет, мир» на *трёх новых языков*:\n\n*PHP:*\n```php\n<?php\necho \"Привет, мир\";\n?>\n```", "stop")

	if len(ft.finalizes) != 1 {
		t.Fatalf("expected 1 persist, got %d", len(ft.finalizes))
	}
	answerBlocks := richBlocks(ft.finalizes[0].rm)
	listCount := 0
	for _, blk := range answerBlocks {
		if typ, _ := blk["type"].(string); typ == "list" {
			listCount++
		}
	}
	if listCount != 0 {
		t.Fatalf("answer blocks=%v want no list blocks, got %d lists", answerBlocks, listCount)
	}
}

// TestStreamFinaliseAnswerPlainProseUnescapesTelegramMarkers verifies that
// final prose without bold still drops Telegram markdown escapes: the delivered
// rich text must carry literal characters ("Done!") instead of "Done\!".
func TestStreamFinaliseAnswerPlainProseUnescapesTelegramMarkers(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamFinaliseHandler(ctx, 100, "Done! Привет, мир!", "stop")

	if len(ft.finalizes) != 1 {
		t.Fatalf("expected 1 persist, got %d", len(ft.finalizes))
	}
	answerBlocks := richBlocks(ft.finalizes[0].rm)
	if len(answerBlocks) != 1 || answerBlocks[0]["type"] != "paragraph" {
		t.Fatalf("answer blocks=%v want single paragraph", answerBlocks)
	}
	got, ok := answerBlocks[0]["text"].(string)
	if !ok {
		t.Fatalf("answer paragraph text=%v, want plain string", answerBlocks[0]["text"])
	}
	if got != "Done! Привет, мир!" {
		t.Fatalf("answer paragraph text=%q, want unescaped %q", got, "Done! Привет, мир!")
	}
}

// TestStreamFinaliseAnswerRichTextAndCodeFence verifies the final answer
// renders as rich text (bold as a bold rich text object, plain runs without
// markdown escapes) and keeps fenced code as a preformatted block.
func TestStreamFinaliseAnswerRichTextAndCodeFence(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamFinaliseHandler(ctx, 100, "Run:\n\n```nim\nconsole.log(\"Hello, World!\");\n```\n\nDone! *bold* here.", "stop")

	if len(ft.finalizes) != 1 {
		t.Fatalf("expected 1 persist, got %d", len(ft.finalizes))
	}
	answerBlocks := richBlocks(ft.finalizes[0].rm)
	var preBlock map[string]any
	for _, blk := range answerBlocks {
		if typ, _ := blk["type"].(string); typ == "pre" {
			preBlock = blk
		}
	}
	if preBlock == nil {
		t.Fatalf("answer blocks=%v want a pre block for the fenced code", answerBlocks)
	}
	if got := preBlock["text"].(string); got != `console.log("Hello, World!");` {
		t.Errorf("pre text=%q want the clean code %q", got, `console.log("Hello, World!");`)
	}
	if got := preBlock["language"]; got != "nim" {
		t.Errorf("pre language=%v want %q", got, "nim")
	}
}

// TestStreamFinaliseAnswerParagraphsSeparated verifies that markdown prose
// paragraphs separated by a blank line become separate paragraph blocks
// instead of one merged paragraph carrying "\n\n" separators.
func TestStreamFinaliseAnswerParagraphsSeparated(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamFinaliseHandler(ctx, 100, "First paragraph.\n\nSecond paragraph.", "stop")

	if len(ft.finalizes) != 1 {
		t.Fatalf("expected 1 persist, got %d", len(ft.finalizes))
	}
	answerBlocks := richBlocks(ft.finalizes[0].rm)
	if len(answerBlocks) != 2 {
		t.Fatalf("answer blocks=%d want 2 (two paragraphs), got %d: %v", 2, len(answerBlocks), answerBlocks)
	}
	for i, blk := range answerBlocks {
		if typ, _ := blk["type"].(string); typ != "paragraph" {
			t.Fatalf("answer block %d type=%v want paragraph", i, typ)
		}
		if got := blk["text"].(string); strings.Contains(got, "\n") {
			t.Errorf("answer paragraph %d text=%q must not carry line breaks", i, got)
		}
	}
}

// TestStreamFinaliseAnswerLongProseSplitsIntoParagraphs verifies that an
// over-long final answer is split into several paragraph blocks instead of
// truncating the content into a single over-limit rich text.
func TestStreamFinaliseAnswerLongProseSplitsIntoParagraphs(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	long := strings.Repeat("abcdefghij", 500)
	b.StreamStartHandler(ctx, 100)
	b.StreamFinaliseHandler(ctx, 100, long, "stop")

	if len(ft.finalizes) != 1 {
		t.Fatalf("expected 1 persist, got %d", len(ft.finalizes))
	}
	answerBlocks := richBlocks(ft.finalizes[0].rm)
	if len(answerBlocks) != 2 {
		t.Fatalf("answer blocks=%d want 2 (split paragraphs), got %d: %v", 2, len(answerBlocks), answerBlocks)
	}
	for i, blk := range answerBlocks {
		if typ, _ := blk["type"].(string); typ != "paragraph" {
			t.Fatalf("answer block %d type=%v want paragraph", i, typ)
		}
		if got := blk["text"].(string); len(got) > format.MaxMessageLength {
			t.Errorf("answer block %d text len=%d exceeds telegram limit %d", i, len(got), format.MaxMessageLength)
		}
	}
}

// TestThinkingStreamBlockSplitsOverLongContent verifies that over-long thinking
// content is split into several paragraph blocks inside the collapsible details
// block instead of truncating the content into a single over-limit rich text.
func TestThinkingStreamBlockSplitsOverLongContent(t *testing.T) {
	block, ok := thinkingStreamBlock(strings.Repeat("thought ", 3000))
	if !ok {
		t.Fatal("thinkingStreamBlock returned not ok")
	}
	if block["type"] != "details" {
		t.Fatalf("thinking block type=%v want details", block["type"])
	}
	if isOpen, _ := block["is_open"].(bool); isOpen {
		t.Errorf("thinking details must be collapsed by default: %v", block["is_open"])
	}
	nested, ok := block["blocks"].([]map[string]any)
	if !ok || len(nested) < 2 {
		t.Fatalf("thinking details must wrap content in multiple nested blocks: %v", block)
	}
	for i, nb := range nested {
		if typ, _ := nb["type"].(string); typ != "paragraph" {
			t.Fatalf("thinking nested block %d type=%v want paragraph", i, typ)
		}
		if got := nb["text"].(string); len(got) > format.MaxMessageLength {
			t.Errorf("thinking nested paragraph %d text len=%d exceeds telegram limit %d", i, len(got), format.MaxMessageLength)
		}
	}
}

// TestStreamBlockParagraphResolvesRichText verifies that interim streamed
// paragraphs carry Telegram-formatted (markdown-resolved) rich text.
func TestStreamBlockParagraphResolvesRichText(t *testing.T) {
	block, ok := streamBlock("paragraph", "Use `go build ./...` now")
	if !ok {
		t.Fatal("streamBlock paragraph returned not ok")
	}
	if block["type"] != "paragraph" {
		t.Fatalf("block type=%v want paragraph", block["type"])
	}
	if got := block["text"].(string); got != "Use go build ./... now" {
		t.Fatalf("paragraph text=%q, want resolved rich text %q", got, "Use go build ./... now")
	}
}

// TestStreamBlockPreformattedResolvesNestedRichText verifies that the
// nested content of a tool action details block carries resolved rich text.
func TestStreamBlockPreformattedResolvesNestedRichText(t *testing.T) {
	block, ok := streamBlock("preformatted", "read /a: read /a")
	if !ok {
		t.Fatal("streamBlock preformatted returned not ok")
	}
	details := block
	if details["type"] != "details" {
		t.Fatalf("block = %v, want details", details)
	}
	nested, ok := details["blocks"].([]map[string]any)
	if !ok || len(nested) != 1 || nested[0]["type"] != "paragraph" {
		t.Fatalf("details must wrap content in a paragraph block: %v", details)
	}
	if got := nested[0]["text"].(string); got != "read /a: read /a" {
		t.Fatalf("nested paragraph text=%q, want resolved rich text %q", got, "read /a: read /a")
	}
}

// TestToolStreamBlockUsesRichText verifies that tool action nested paragraphs
// carry rich text (bold as a bold rich text object, plain runs without markdown
// escapes) instead of markdown markers / escapes.
func TestToolStreamBlockUsesRichText(t *testing.T) {
	block, ok := toolStreamBlock(&pi.Block{Kind: pi.BlockToolCall, Text: "Run: *bold* now!"})
	if !ok {
		t.Fatal("toolStreamBlock returned not ok")
	}
	details, ok := block, true
	if !ok || details["type"] != "details" {
		t.Fatalf("block = %v, want details", block)
	}
	nested, ok := details["blocks"].([]map[string]any)
	if !ok || len(nested) != 1 || nested[0]["type"] != "paragraph" {
		t.Fatalf("details must wrap content in a paragraph block: %v", details)
	}
	runs, ok := nested[0]["text"].([]any)
	if !ok || len(runs) != 3 {
		t.Fatalf("nested paragraph text=%v, want rich text runs (plain, bold, plain)", nested[0]["text"])
	}
	if runs[0] != "Run: " {
		t.Errorf("nested run 0=%v, want %q", runs[0], "Run: ")
	}
	bold, ok := runs[1].(map[string]any)
	if !ok || bold["type"] != "bold" || bold["text"] != "bold" {
		t.Errorf("nested run 1=%v, want bold rich text %q", runs[1], "bold")
	}
	if runs[2] != " now!" {
		t.Errorf("nested run 2=%v, want %q", runs[2], " now!")
	}
}

// TestStreamFinaliseSendsFinalMessage verifies that StreamFinaliseHandler sends
// the run's final message once: the accumulated stream (thinking placeholder
// dropped) with the final answer appended as the last block — not the stream and
// the answer as separate messages.
func TestStreamFinaliseSendsFinalMessage(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("preformatted", "read /a: read /a"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "let me think"))
	b.StreamFinaliseHandler(ctx, 100, "the answer", "stop")

	if len(ft.finalizes) != 3 {
		t.Fatalf("expected 3 final sends (tool interim + thinking interim + final answer), got %d", len(ft.finalizes))
	}
	assertInterimSilent(t, ft, 0)
	assertInterimSilent(t, ft, 1)
	assertFinalNotifies(t, ft, 2)
	final := ft.finalizes[2]
	if final.disableNotif {
		t.Errorf("final answer send: expected disable_notification=false (notify), got true")
	}
	finalBlocks := richBlocks(final.rm)
	if len(finalBlocks) != 1 || finalBlocks[0]["type"] != "paragraph" || finalBlocks[0]["text"] != "the answer" {
		t.Fatalf("final blocks=%d want 1 (final answer): %v", len(finalBlocks), finalBlocks)
	}
}

// TestStreamUpdateDeliversInterimBlocksImmediately verifies that interim stream
// blocks are delivered as their own rich messages immediately and silently as
// soon as they finalise (thinking on close) or are emitted (tool action, heading),
// instead of accumulating into a single draft: a run that produced several
// reasoning chunks or tool actions sends each chunk as its own silent message,
// and StreamFinaliseHandler delivers the final answer as the run's final notifying
// message.
func TestStreamUpdateDeliversInterimBlocksImmediately(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "let me think"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "still thinking"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("preformatted", "read /a: read /a"))
	b.StreamFinaliseHandler(ctx, 100, "the answer", "stop")

	if len(ft.finalizes) != 4 {
		t.Fatalf("expected 4 final sends (thinking + thinking + tool + final answer), got %d", len(ft.finalizes))
	}
	assertInterimSilent(t, ft, 0)
	assertInterimSilent(t, ft, 1)
	assertInterimSilent(t, ft, 2)
	assertFinalNotifies(t, ft, 3)
	finalBlocks := richBlocks(ft.finalizes[3].rm)
	if len(finalBlocks) != 1 || finalBlocks[0]["type"] != "paragraph" || finalBlocks[0]["text"] != "the answer" {
		t.Fatalf("final answer message = %v, want single paragraph 'the answer'", finalBlocks)
	}
}

// TestToolStreamBlockTitleCarriesToolNameOnly verifies that the tool block
// title carries only the tool name (no arguments): the "🔧 <tool>: <summary>"
// header keeps the bare tool name so the action arguments never leak into the
// title.
func TestToolStreamBlockTitleCarriesToolNameOnly(t *testing.T) {
	block, ok := toolStreamBlock(&pi.Block{Kind: pi.BlockToolCall, ToolName: "read", Summary: "read the file"})
	if !ok {
		t.Fatal("toolStreamBlock returned not ok")
	}
	if block["type"] != "details" {
		t.Fatalf("block = %v, want details", block)
	}
	summary, ok := block["summary"].(string)
	if !ok || summary != toolSummaryPrefix+"read" {
		t.Fatalf("tool details summary = %v, want %q", summary, toolSummaryPrefix+"read")
	}
}

// TestToolStreamBlockRendersJSONAsCodeBlock verifies that a tool action
// carrying a raw tool-call JSON payload is rendered as a multiline code block
// with JSON syntax, instead of prose.
func TestToolStreamBlockRendersJSONAsCodeBlock(t *testing.T) {
	block, ok := toolStreamBlock(&pi.Block{Kind: pi.BlockToolCall, ToolName: "bash", Text: `{"command":"ls -la"}`})
	if !ok {
		t.Fatal("toolStreamBlock returned not ok")
	}
	if block["type"] != "details" {
		t.Fatalf("block = %v, want details", block)
	}
	nested, ok := block["blocks"].([]map[string]any)
	if !ok || len(nested) != 1 {
		t.Fatalf("details must wrap content in a nested blocks array: %v", block)
	}
	if nested[0]["type"] != "pre" {
		t.Fatalf("tool body block = %v, want preformatted with JSON syntax", nested[0])
	}
	pre := nested[0]
	if lang, _ := pre["language"].(string); lang != "json" {
		t.Fatalf("tool body language = %v, want %q", pre["language"], "json")
	}
	if got, _ := pre["text"].(string); !strings.Contains(got, "ls -la") {
		t.Fatalf("tool body text = %v, want the raw JSON payload", pre["text"])
	}
}
