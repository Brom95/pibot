package bot

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/config"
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
	want := longDir + "/sess.jsonl"
	if len(h.switchedSessions) != 1 || h.switchedSessions[0] != want {
		t.Fatalf("expected switched to %q, got %v", want, h.switchedSessions)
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
	if len(ft.editedTexts) != 1 || !strings.Contains(ft.editedTexts[0], "Unknown session") {
		t.Fatalf("expected unknown-session message, got %v", ft.editedTexts)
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
	switchedSessions []string
	sessionsByPath   map[string]string
	sessionsByKey    map[string]struct{ Path, Dir string }
	detailLevels     map[int64]pi.DetailLevels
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

func (f *fakeHarness) SendPrompt(ctx context.Context, chatID int64, dir string, text string, images []pi.ImageContent, attachments []string) error {
	return nil
}

func (f *fakeHarness) Abort(ctx context.Context, chatID int64) error { return nil }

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
	return &pi.Session{ChatID: chatID, Dir: dir}, nil
}

func (f *fakeHarness) GetOrCreate(ctx context.Context, chatID int64, dir string) (*pi.Session, error) {
	f.createdDirs = append(f.createdDirs, dir)
	return &pi.Session{ChatID: chatID, Dir: dir}, nil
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

// ensure the fake satisfies Harness at compile time.
var _ pi.Harness = (*fakeHarness)(nil)

func (f *fakeHarness) ListSessions(projectDir string) ([]pi.SessionEntry, error) {
	return f.sessions, nil
}
func (f *fakeHarness) DeleteCompletedSessions(projectDir string, active map[string]struct{}) error {
	return nil
}
func (f *fakeHarness) SwitchSession(ctx context.Context, chatID int64, sessionPath string) error {
	f.switchedSessions = append(f.switchedSessions, sessionPath)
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

type fakeTransport struct {
	sentTexts []string
	editedTexts []string
	lastMarkup  map[string]any
	// drafts records each sendRichMessageDraft; finalizes each sendRichMessage.
	drafts    []richCapture
	finalizes []richCapture
}

type richCapture struct {
	draftID int64
	canStop bool
	rm      map[string]any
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
	f.sentTexts = append(f.sentTexts, text)
	f.lastMarkup = replyMarkup
	return map[string]any{"message_id": 1}, nil
}

func (f *fakeTransport) SendRichMessage(ctx context.Context, chatID int64, richMessage map[string]any, disableNotification bool) (any, error) {
	f.finalizes = append(f.finalizes, richCapture{rm: richMessage})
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

// TestStreamHandlers verifies the run stream: one draft id is reused across
// updates, the <tg-thinking> placeholder is dropped on finalise, and the answer
// is appended as the last block of the persisted message.
func TestStreamHandlers(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	const draftID = "42"
	b.StreamStartHandler(ctx, 100, draftID, "hi")
	b.StreamUpdateHandler(ctx, 100, draftID, "preformatted", "🔧 read /a")
	b.StreamUpdateHandler(ctx, 100, draftID, "blockquote", "let me think")
	b.StreamFinaliseHandler(ctx, 100, draftID, "the answer", "stop")

	if len(ft.drafts) == 0 {
		t.Fatal("expected draft updates, got none")
	}
	// Every draft update reuses the same non-zero draft id and allows stopping.
	for i, d := range ft.drafts {
		if d.draftID != 42 {
			t.Errorf("draft %d: draft_id=%d want 42", i, d.draftID)
		}
		if d.draftID == 0 {
			t.Errorf("draft %d: draft_id must be non-zero", i)
		}
		if !d.canStop {
			t.Errorf("draft %d: can_stop must be true while running", i)
		}
	}
	if len(ft.finalizes) != 1 {
		t.Fatalf("expected 1 finalise, got %d", len(ft.finalizes))
	}
	final := ft.finalizes[0].rm
	draftIDv, ok := final["draft_id"].(int64)
	if !ok || draftIDv != 42 {
		t.Fatalf("finalise draft_id=%v want 42", final["draft_id"])
	}
	rm := final["rich_message"].(map[string]any)
	blocks := rm["blocks"].([]map[string]any)
	// Placeholder dropped, then tool action + thinking + answer blocks.
	if len(blocks) != 3 {
		t.Fatalf("final blocks=%d want 3 (thinking dropped, answer appended): %v", len(blocks), blocks)
	}
	for _, blk := range blocks {
		if blk["tag"] == "tg-thinking" {
			t.Errorf("tg-thinking placeholder leaked into final message: %v", blocks)
		}
	}
	last := blocks[len(blocks)-1]
	if last["tag"] != "paragraph" || last["text"] != "the answer" {
		t.Errorf("last block=%v want paragraph 'the answer'", last)
	}
}

// TestStreamHandlersDraftIDMismatch verifies an update/finalise for a stale
// draft id is ignored (e.g. a late event after the run already finalised).
func TestStreamHandlersDraftIDMismatch(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100, "1", "hi")
	b.StreamFinaliseHandler(ctx, 100, "1", "answer", "stop")

	// A late update for a different (stale) run must be dropped.
	b.StreamUpdateHandler(ctx, 100, "2", "blockquote", "late thinking")
	b.StreamFinaliseHandler(ctx, 100, "2", "late answer", "stop")

	if len(ft.finalizes) != 1 {
		t.Fatalf("expected 1 finalise, got %d (stale runs should be ignored)", len(ft.finalizes))
	}
}
