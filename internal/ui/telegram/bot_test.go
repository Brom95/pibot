package telegram

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
	"github.com/brom/pibot/internal/telegram"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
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
	b := &Bot{cfg: &Settings{WorkingDir: "/home/user/project"}, tg: &fakeTransport{}}
	keyboard := b.StartScreenKeyboard(42)
	rows, ok := keyboard["inline_keyboard"].([][]map[string]any)
	if !ok || len(rows) != 4 {
		// Four rows, one control each: New session, Projects, Settings, and the management control - the
		// reader hid the emergency controls in the management submenu and took the Last working session
		// button off the screen on 2026-12-09 (the-start-menu-points-at-the-project-and-hides-management).
		// The budget this screen is checked against is ten rows.
		t.Fatalf("expected 4 keyboard rows, got %v", keyboard["inline_keyboard"])
	}
	row := rows[0]
	if len(row) != 1 {
		t.Fatalf("expected first row with 1 button, got %v", rows[0])
	}
	btn := row[0]
	if !ok {
		t.Fatalf("expected button map, got %v", row[0])
	}
	if btn["text"] != "🚀 New session" {
		t.Errorf("unexpected button text %v", btn["text"])
	}
	// Row 12.5: the new-session button names this chat's project directory by a short key the bridge
	// handed out, not by the path itself - a Telegram button carries 1-64 bytes of callback_data, and the
	// start screen is built over live project directories. The press resolves back through the same mapping.
	if btn["callback_data"] != "nav:action:new:d1" {
		t.Errorf("unexpected callback_data %v; row 12.5 carries a directory key here, not a path", btn["callback_data"])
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

// SendRichMessage fails like the plain sends: menus are delivered as rich
// messages, so a transport that cannot deliver anything must fail those too.
func (f *failingSendTransport) SendRichMessage(ctx context.Context, chatID int64, richMessage map[string]any, disableNotification bool, replyMarkup map[string]any, replyTo int64) (any, error) {
	f.finalizes = append(f.finalizes, richCapture{rm: richMessage, disableNotif: disableNotification, markup: replyMarkup})
	if f.sendErr != nil {
		return nil, f.sendErr
	}
	return map[string]any{"message_id": 1}, nil
}

// SendMessage fails like the rich sends: a transport that cannot deliver
// anything must fail the plain fallback sends too.
func (f *failingSendTransport) SendMessage(ctx context.Context, chatID int64, text string, parseMode string, disableNotification bool, replyTo int64) (any, error) {
	f.sentTexts = append(f.sentTexts, text)
	if f.sendErr != nil {
		return nil, f.sendErr
	}
	return map[string]any{"message_id": 1}, nil
}

func TestHandleUpdateSwallowsHandlerError(t *testing.T) {
	ft := &failingSendTransport{fakeTransport: &fakeTransport{}, sendErr: errors.New("telegram send failed")}
	b := &Bot{cfg: &Settings{}, tg: ft}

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

// TestHandleUpdateStartSendsRichMenuWithKeyboard verifies the shipped /start
// delivery: the start menu travels as a rich message that carries its inline
// keyboard. A failing rich send is not swallowed here - it propagates so the
// bot loop can log it (see TestHandleUpdateReturnsErrorOnSendFailure).
func TestHandleUpdateStartSendsRichMenuWithKeyboard(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}

	update := telegram.TelegramUpdate{
		UpdateID: 2,
		Message: &telegram.TelegramMessage{
			ID:   8,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			Date: 2,
			Text: "/start",
		},
	}
	if err := b.HandleUpdate(context.Background(), &update); err != nil {
		t.Fatalf("HandleUpdate: %v", err)
	}
	if len(ft.finalizes) != 1 {
		t.Fatalf("expected the start menu as one rich message, got %d", len(ft.finalizes))
	}
	send := ft.finalizes[0]
	if blocks := richBlocks(send.rm); len(blocks) == 0 {
		t.Fatalf("the start menu rich message must carry Blocks: %v", send.rm)
	}
	// The menu keyboard travels with the rich message, so it is observable even
	// though the delivery is not a plain text send.
	rows, ok := send.markup["inline_keyboard"].([][]map[string]any)
	if !ok || len(rows) == 0 {
		t.Fatalf("the start menu keyboard is missing: %v", send.markup)
	}
}

func TestHandleUpdateStartSendsStartScreen(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}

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
	if len(ft.finalizes) != 1 {
		t.Fatalf("expected the start screen to be delivered as one rich menu, got %d rich sends and %d plain sends", len(ft.finalizes), len(ft.sentTexts))
	}
	if got := richFlatten(ft.finalizes[0].rm); !strings.Contains(got, "Project") {
		t.Fatalf("expected the start reply to name the project state, got %q", got)
	}
	if len(ft.plainSends) != 0 {
		t.Fatalf("the start screen must not also go out as a plain message, got %v", ft.plainSends)
	}
}

// TestHandleUpdateIgnoresUnauthorizedUsers verifies that a user who is not
// the configured TelegramAllowedUserID gets no response to any message.
func TestHandleUpdateIgnoresUnauthorizedUsers(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp", TelegramAllowedUserID: 111}, tg: ft}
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
	agentStub6 := &stubAgent{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp", TelegramAllowedUserID: 111}, tg: ft}
	wireAllPorts(b, agentStub6)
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
	h := &stubAgent{}
	agentStub7 := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub7)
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

// TestHandleCallbackQueryProjectsOpensBrowser verifies the shipped projects
// callback opens the merged projects browser as a rich menu.
func TestHandleCallbackQueryProjectsOpensBrowser(t *testing.T) {
	ft := &fakeTransport{}
	agentStub8 := &stubAgent{dirs: []string{"/tmp/alpha"}}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub8)
	cb := &telegram.TelegramCallbackQuery{
		ID:   "1",
		Data: ProjectsListCallback(),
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
	// The press carries the screen on the message it was pressed on: the reader pressed Projects on the help
	// screen, and the help screen is where the browser appears. Sending a second message in front of it is
	// what the bridge used to do, and what the Master told it to stop doing.
	if len(ft.editedRich) != 1 {
		t.Fatalf("expected the project browser as one rich edit of the pressed message, got %d rich edits and %d rich sends", len(ft.editedRich), len(ft.finalizes))
	}
	if got := richFlatten(ft.editedRich[0]); !strings.Contains(got, "Select project:") {
		t.Fatalf("expected the project browser heading, got %q", got)
	}
	if len(ft.finalizes) != 0 {
		t.Fatalf("the press put a second message in the chat: %d rich send(s)", len(ft.finalizes))
	}
}

func TestSendProjectListIncludesAddButton(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "sub"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	ft := &fakeTransport{}
	h := &stubAgent{dirs: []string{"/tmp/alpha", "/tmp/beta"}}
	agentStub9 := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub9)
	if err := b.SendProjectList(context.Background(), 42, root, 0, nil); err != nil {
		t.Fatalf("SendProjectList: %v", err)
	}
	// The project browser is delivered as a rich message that carries its own
	// inline keyboard, not as a plain MarkdownV2 text message.
	if len(ft.finalizes) != 1 {
		t.Fatalf("expected the project browser as one rich message, got %d", len(ft.finalizes))
	}
	if blocks := richBlocks(ft.finalizes[0].rm); !strings.Contains(fmt.Sprint(blocks), "Select project") {
		t.Fatalf("expected the project browser prompt in the rich blocks, got %v", blocks)
	}
	rows, ok := ft.finalizes[0].markup["inline_keyboard"].([][]map[string]any)
	if !ok || len(rows) == 0 {
		t.Fatalf("expected inline keyboard markup, got %v", ft.finalizes[0].markup)
	}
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
	if !found["◀ Back"] {
		t.Fatalf("expected back button, got %v", found)
	}
}

// TestSendSessionListCallbackDataFits64Bytes guards the Telegram constraint
// that callback_data is at most 64 bytes: even with a long project path and
// long session ids, every session button must stay within the limit.
func TestSendSessionListCallbackDataFits64Bytes(t *testing.T) {
	longDir := "/media/brom/storage/Projects/personal/very/long/project/path/that/exceeds"
	h := &stubAgent{
		dirs: []string{longDir},
		sessions: []agent.SessionMeta{
			{Ref: agent.SessionRef(longDir + "/20261024-120000-abcdef1234567890.jsonl"), Current: true},
			{Ref: agent.SessionRef(longDir + "/20261024-110000-xyz987654321.jsonl"), Current: false},
		},
	}
	ft := &fakeTransport{}
	agentStub10 := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub10)
	if err := b.SendSessionList(context.Background(), 42, longDir, 1, nil); err != nil {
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
	h := &stubAgent{dirs: []string{"/tmp/alpha"}}
	agentStub11 := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub11)
	keyboard := b.keyboard(b.sessionListRows("/tmp/alpha", []agent.SessionMeta{}, 1))
	rows, ok := keyboard["inline_keyboard"].([][]map[string]any)
	if !ok {
		t.Fatalf("expected inline_keyboard rows, got %v", keyboard["inline_keyboard"])
	}
	found := false
	for _, row := range rows {
		for _, btn := range row {
			if data, ok := btn["callback_data"].(string); ok && data == "nav:back:projects" {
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
	h := &stubAgent{
		dirs: []string{longDir},
		sessions: []agent.SessionMeta{
			{Ref: agent.SessionRef(longDir + "/sess.jsonl"), Current: false},
		},
	}
	ft := &fakeTransport{}
	agentStub12 := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub12)
	// The key a press carries is the bridge's own to hand out: it is the mapping that built the
	// menu, so the test asks the bridge for it rather than the stand-in agent.
	key := b.sessionKeys().KeyFor(longDir+"/sess.jsonl", longDir)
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
// TestHandleCallbackQueryUnknownSessionKey verifies a session callback whose key
// is no longer known edits the pressed message with the shipped guidance instead
// of guessing a session.
func TestHandleCallbackQueryUnknownSessionKey(t *testing.T) {
	h := &stubAgent{}
	ft := &fakeTransport{}
	agentStub13 := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub13)
	cb := &telegram.TelegramCallbackQuery{
		ID:   "1",
		Data: "nav:action:sessions:p99",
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
	if len(ft.editedTexts) != 1 || !strings.Contains(ft.editedTexts[0], "Could not determine session") {
		t.Fatalf("expected the unknown-session guidance edit, got %v", ft.editedTexts)
	}
}

func TestStartSessionSendsLastTwoQAEntries(t *testing.T) {
	longDir := "/tmp/alpha"
	h := &stubAgent{
		dirs: []string{longDir},
		sessions: []agent.SessionMeta{
			{Ref: agent.SessionRef(longDir + "/sess.jsonl"), Current: false},
		},
		qaExchanges: []agent.QAExchange{
			{Question: "First question", Answer: "First answer"},
			{Question: "Second question", Answer: "Second answer"},
		},
	}
	ft := &fakeTransport{}
	agentStub14 := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub14)
	key := b.sessionKeys().KeyFor(longDir+"/sess.jsonl", longDir)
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
	h := &stubAgent{}
	agentStub15 := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub15)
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
	h := &stubAgent{lastDir: "/tmp/last"}
	agentStub16 := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp/default"}, tg: ft}
	wireAllPorts(b, agentStub16)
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
	h := &stubAgent{}
	agentStub17 := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub17)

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
	if levels.Thinking != manager.DetailFull {
		t.Fatalf("expected thinking=full, got %q", levels.Thinking)
	}
	if levels.ToolAction != manager.DetailOff {
		t.Fatalf("expected toolAction=off, got %q", levels.ToolAction)
	}
}

func TestHandleCallbackQueryDetailStreamsAreIndependent(t *testing.T) {
	ft := &fakeTransport{}
	h := &stubAgent{}
	agentStub18 := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub18)

	for _, tc := range []struct {
		data   string
		stream string
		level  manager.DetailLevel
	}{
		{"detail:thinking:summary", "thinking", manager.DetailSummary},
		{"detail:toolAction:full", "toolAction", manager.DetailFull},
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
		var got manager.DetailLevel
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
	h := &stubAgent{}
	agentStub19 := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub19)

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
// TestDetailMenuBackReturnsToMainMenu verifies the settings menu keyboard: one row
// per stream showing its current level, the statusline entry, the delivery entry, the
// harness entry, and a back button that returns to the start menu through the
// unified navigation callback.
func TestDetailMenuBackReturnsToMainMenu(t *testing.T) {
	ft := &fakeTransport{}
	h := &stubAgent{}
	agentStub20 := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub20)
	ctx := context.Background()

	if err := b.SendDetailMenu(ctx, 42, nil); err != nil {
		t.Fatalf("SendDetailMenu: %v", err)
	}
	rows, ok := ft.lastMarkup["inline_keyboard"].([][]map[string]any)
	if !ok || len(rows) != 6 {
		t.Fatalf("expected 6 keyboard rows (the two stream levels each on their own row, status line, delivery, harness, back), got %v", ft.lastMarkup)
	}
	found := map[string]string{}
	for _, row := range rows {
		for _, btn := range row {
			if text, ok := btn["text"].(string); ok {
				found[text] = btn["callback_data"].(string)
			}
		}
	}
	if _, ok := found["Thinking: off"]; !ok {
		t.Fatalf("the settings menu must show the thinking stream level, got %v", found)
	}
	if _, ok := found["Tools: off"]; !ok {
		t.Fatalf("the settings menu must show the tool action stream level, got %v", found)
	}
	if got := found["◀ Back"]; got != BackCallback(ScreenStart) {
		t.Fatalf("settings menu back button callback = %q, want %q", got, BackCallback(ScreenStart))
	}
}

// TestDetailMenuBackToStartMenuEditsRichStartMenu verifies that pressing back from
// the settings menu re-renders the pressed message in place as the rich start menu,
// so the screen returns without leaving the settings text behind.
func TestDetailMenuBackToStartMenuEditsRichStartMenu(t *testing.T) {
	ft := &fakeTransport{}
	h := &stubAgent{}
	agentStub21 := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub21)
	ctx := context.Background()

	cb := &telegram.TelegramCallbackQuery{
		ID:   "1",
		Data: BackCallback(ScreenStart),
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
	if len(ft.editedRich) != 1 {
		t.Fatalf("expected one rich edit of the pressed message, got %d rich and %d plain edits", len(ft.editedRich), len(ft.editedTexts))
	}
	if got := richFlatten(ft.editedRich[0]); !strings.Contains(got, "Project") {
		t.Fatalf("the back press must re-render the start menu, got %q", got)
	}
	if len(ft.editedRichMarkup[0]) == 0 {
		t.Fatalf("the re-rendered start menu must keep its keyboard")
	}
}

func TestHandleUpdateReturnsErrorOnSendFailure(t *testing.T) {
	ft := &failingSendTransport{fakeTransport: &fakeTransport{}, sendErr: errors.New("telegram send failed")}
	b := &Bot{cfg: &Settings{}, tg: ft}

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

func TestDetailMenuBackToStartMenuEditsTelegramSafeText(t *testing.T) {
	ft := &fakeTransport{}
	h := &stubAgent{}
	agentStub23 := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub23)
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
	// Menus travel as rich messages: the edit carries rich blocks plus rich-text
	// buttons, so the Telegram-safety guarantee is structural (no MarkdownV2
	// markers survive to be escaped) instead of relying on backslash escaping.
	if len(ft.editedRich) != 1 {
		t.Fatalf("expected one rich message edit, got %v", ft.editedRich)
	}
	blocks := richBlocks(ft.editedRich[0])
	if len(blocks) == 0 {
		t.Fatalf("the start menu reached the pressed message with no blocks: %v", ft.editedRich[0])
	}
	// The start screen's text names the current project as plain text (the reader took the command
	// help list off the screen on 2026-12-09); it reaches Telegram as a paragraph, not as raw
	// MarkdownV2 to be escaped.
	if blocks[0]["type"] != "paragraph" {
		t.Fatalf("expected the start menu to arrive as parsed blocks, got %v", blocks)
	}
	if got := richFlatten(ft.editedRich[0]); !strings.Contains(got, "Project") {
		t.Fatalf("the redrawn start menu lost the project line: %q", got)
	}
	if len(ft.editedRichMarkup) != 1 || ft.editedRichMarkup[0]["inline_keyboard"] == nil {
		t.Fatalf("expected the rich edit to carry the start menu keyboard, got %v", ft.editedRichMarkup)
	}
	if len(ft.plainEdits) != 0 {
		t.Fatalf("the start menu was also edited as plain text, which the rich shape was meant to make unnecessary: %v", ft.plainEdits)
	}
}

// TestHandleCallbackQueryStopAbortsAgent verifies the inline stop button
// routes to the same Abort path as the /stop command and acknowledges.
func TestHandleCallbackQueryStopAbortsAgent(t *testing.T) {
	ft := &fakeTransport{}
	h := &stubAgent{}
	agentStub24 := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub24)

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
	if len(ft.sentTexts) != 1 || unescapeTelegram(ft.sentTexts[0]) != stopNoticeAcknowledged { // the interface's sentence, read back unescaped
		t.Fatalf("expected stop acknowledgement, got %v", ft.sentTexts)
	}
}

func TestBotConsumesOutputBus(t *testing.T) {
	ft := &fakeTransport{}
	h := &stubAgent{}
	agentStub25 := h
	b := &Bot{cfg: &Settings{}, tg: ft, drafts: map[int64]*Draft{}}
	wireAllPorts(b, agentStub25)
	// The same join the composition root makes when the daemon starts (row 7.1): the channel, the
	// subscription and the loop are the interface side's JoinRunStream, and the channel it returns is
	// what this test waits on. The loop used to be started twice, here and further down, and the first
	// one kept writing to the fake transport while the test read its records - the race detector named
	// that pair, and the test failed under a loaded `go test ./...` even without -race.
	loopDone := b.JoinRunStream(h.OutputBus())
	defer func() { h.OutputBus().Unsubscribe(b.streamCh) }()

	out := make(chan contract.Event, 8)
	h.OutputBus().Subscribe(out)
	defer h.OutputBus().Unsubscribe(out)

	h.OutputBus().Publish(contract.Event{Kind: contract.RunStart, Conversation: contract.ConversationIDFromInt64(100), Run: contract.RunRef("1"), Text: "hi"})
	select {
	case ev := <-out:
		if ev.Kind != contract.RunStart || chatID(ev) != 100 {
			t.Fatalf("expected run_start for chat 100, got %+v", ev)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for run_start on the output bus")
	}

	// The bridge's stream loop is what must carry the event from its own subscription onto
	// the draft. Routing to the subscription is stopped and the channel closed, so the loop
	// handles what it already holds and returns: every write to the fake transport happens
	// before this goroutine reads its records, and the test reports what the bridge did
	// instead of racing it.
	h.OutputBus().Unsubscribe(b.streamCh)
	close(b.streamCh)
	select {
	case <-loopDone:
	case <-time.After(2 * time.Second):
		t.Fatal("the stream loop did not finish the event it was handed")
	}
	if len(ft.drafts) != 1 || !ft.drafts[0].canStop {
		t.Fatalf("expected start draft with can_stop=true via the bus, got %+v", ft.drafts)
	}
}

func TestHandleStreamEventRunErrorSendsPlainText(t *testing.T) {
	ft := &fakeTransport{}
	agentStub26 := &stubAgent{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	wireAllPorts(b, agentStub26)
	b.handleStreamEvent(context.Background(), contract.Event{Kind: contract.RunError, Conversation: contract.ConversationIDFromInt64(42), Text: "boom"})
	if len(ft.sentTexts) != 1 || ft.sentTexts[0] == "" {
		t.Fatalf("expected one plain-text error message, got %v", ft.sentTexts)
	}
}

func TestStatusLine(t *testing.T) {
	if got := StatusLine("running", "/a/b"); got != "⏳ running · /a/b" {
		t.Fatalf("StatusLine(running, /a/b) = %q", got)
	}
	if got := StatusLine("idle", ""); got != "✅ idle" {
		t.Fatalf("StatusLine(idle, \"\") = %q", got)
	}
}

func TestApplyMenuCommandsPicksSetBySessionState(t *testing.T) {
	ft := &fakeTransport{}
	agentStub27 := &stubAgent{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub27)
	h := &stubAgent{}
	wireAllPorts(b, h)

	h.lastDir = ""
	b.applyMenuCommands(context.Background(), 42)
	if menuOffers(ft) != 1 {
		t.Fatalf("expected one home-set registration, got %d", menuOffers(ft))
	}
	if got := ft.lastSetCommands; len(got) != len(homeCommands) {
		t.Fatalf("expected home set (%d commands), got %v", len(homeCommands), got)
	}

	ft.setCommands = nil
	ft.lastSetCommands = nil
	ft.setCommandScopes = nil
	h.lastDir = "/tmp/some-project"
	b.applyMenuCommands(context.Background(), 42)
	if menuOffers(ft) != 1 {
		t.Fatalf("expected one session-set registration, got %d", menuOffers(ft))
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
	if menuOffers(ft) != 1 {
		t.Fatalf("expected no duplicate registration, got %d", menuOffers(ft))
	}
}

func TestHandleUpdateFirstMessageRegistersCommands(t *testing.T) {
	ft := &fakeTransport{}
	h := &stubAgent{}
	agentStub28 := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub28)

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
	if menuOffers(ft) != 1 {
		t.Fatalf("expected deferred first-message registration, got %d", menuOffers(ft))
	}
}

// TestTheFiveCommandsNoLongerAnswerWhenTyped is row 1.2's measurement. Each of the five - /help,
// /project, /info, /status and /restart - left the bridge's command switch, so typing one no longer
// reaches the bridge's own answer: it falls through to the agent's side like any message the bridge has
// never heard of. On the tree where each command still answered this reads fail, because the bridge
// handled the command and never asked the agent; it passes only after the handlers come down.
func TestTheFiveCommandsNoLongerAnswerWhenTyped(t *testing.T) {
	for _, cmd := range []string{"help", "project", "info", "status", "restart"} {
		h := &stubAgent{}
		b, _ := newReconcileBot(t, h)

		dispatchChat(b, "/"+cmd)

		asked := false
		for _, p := range h.promptCalls {
			if p.text == "/"+cmd {
				asked = true
			}
		}
		if !asked {
			t.Fatalf("typing /%s never reached the agent as a prompt: the bridge still answers it as one of its own commands and the agent was never asked: %+v", cmd, h.promptCalls)
		}
	}
}

func TestStopRunRefreshesCommandSet(t *testing.T) {
	ft := &fakeTransport{}
	agentStub29 := &stubAgent{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub29)
	if err := b.stopRun(context.Background(), 42); err != nil {
		t.Fatalf("stopRun: %v", err)
	}
	if menuOffers(ft) != 1 {
		t.Fatalf("expected command set refresh after abort, got %d", menuOffers(ft))
	}
}

func TestDetachRefreshesCommandSet(t *testing.T) {
	ft := &fakeTransport{}
	agentStub30 := &stubAgent{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub30)
	if err := b.Detach(context.Background(), 42); err != nil {
		t.Fatalf("Detach: %v", err)
	}
	if menuOffers(ft) != 1 {
		t.Fatalf("expected command set refresh after detach, got %d", menuOffers(ft))
	}
}

func TestApplyMenuCommandsMergesAgentCommands(t *testing.T) {
	ft := &fakeTransport{}
	h := &stubAgent{agentCommands: []agent.CommandSpec{
		{Name: "deploy", Description: "Deploy the service", Kind: "extension",
			SourcePath: "/tmp/some-project/pi-extensions/deploy/extensions/deploy.ts"},
		{Name: "skill:code-review", Kind: "skill", Scope: "project",
			SourcePath: "/tmp/some-project/.pi/skills/code-review/SK.md"},
	}}
	agentStub31 := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub31)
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
	// A skill reaches the list like any other command the agent reports (every-menu-redrawn-in-its-message row
	// 4.5, the Master's word 2026-11-14, after he had seen what replaced the old door: «а через что я смогу их
	// вызвать? Почему он не может быть просто по названию команды? Мне это не нравится»). What he complained of
	// on 2026-11-06 - «команды со смайлами вместо описания» - was 49 entries with no description of their own;
	// the entry today carries what the agent says about the command, cut to the length Telegram accepts.
	if _, offered := found["skill_code_review"]; !offered {
		t.Fatal("a command the agent reported for this chat is missing from the offer")
	}
}

func TestApplyMenuCommandsOmitsAgentCommandsOutsideSession(t *testing.T) {
	ft := &fakeTransport{}
	h := &stubAgent{agentCommands: []agent.CommandSpec{
		{Name: "deploy", Description: "Deploy the service", Kind: "extension",
			SourcePath: "/tmp/some-project/pi-extensions/deploy/extensions/deploy.ts"},
	}}
	agentStub32 := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub32)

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

func TestApplyMenuCommandsRefreshesAgentCommandsOnSessionEntry(t *testing.T) {
	ft := &fakeTransport{}
	h := &stubAgent{agentCommands: []agent.CommandSpec{
		{Name: "deploy", Description: "Deploy the service", Kind: "extension",
			SourcePath: "/tmp/some-project/pi-extensions/deploy/extensions/deploy.ts"},
	}}
	agentStub33 := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub33)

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

func TestTelegramCommandNameNormalizesAgentCommands(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"deploy", "deploy"},
		{"Deploy", "deploy"},
		{"skill:code-review", "skill_code_review"},
		{"a b/c", "a_b_c"},
		{strings.Repeat("x", 80), strings.Repeat("x", 32)},
		{"/deploy", "deploy"},
		{"__edge__", "edge"},
		{"!!!", ""},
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

// TestTheSessionsScreenCarriesNoCommandControlForAProjectThatReportsCommands is row 4.1 again, on the shape
// this test grew up with: the raw keyboard map, an agent that reports a command whose definition lives under
// the project path. Before 2026-11-14 the answer was a button per command; the reader said what was wrong with
// that («Мне это не нравится»), and the screen carries none today.
func TestTheSessionsScreenCarriesNoCommandControlForAProjectThatReportsCommands(t *testing.T) {
	agentStub34 := &stubAgent{agentCommands: []agent.CommandSpec{
		{Name: "deploy", Description: "Deploy the service", Kind: "extension",
			SourcePath: "/tmp/some-project/pi-extensions/deploy/extensions/deploy.ts"},
	}}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: &fakeTransport{}}
	wireAllPorts(b, agentStub34)
	keyboard := b.keyboard(b.sessionListRows("/tmp/alpha", []agent.SessionMeta{}, 1))
	rows, ok := keyboard["inline_keyboard"].([][]map[string]any)
	if !ok {
		t.Fatalf("expected inline_keyboard rows, got %v", keyboard["inline_keyboard"])
	}
	for _, row := range rows {
		for _, btn := range row {
			data, _ := btn["callback_data"].(string)
			if strings.HasPrefix(data, "agentcmd:") {
				t.Fatalf("the sessions screen carries the command control %q; the command menu is where the reader meets an agent command now", data)
			}
		}
	}
}

func TestHandleCallbackQueryAgentCommandRoutesToAgent(t *testing.T) {
	ft := &fakeTransport{}
	h := &stubAgent{}
	agentStub35 := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub35)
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
	b := &Bot{cfg: &Settings{WorkingDir: "/home/user/project"}, tg: &fakeTransport{}}
	keyboard := b.StartScreenKeyboard(42)
	rows, ok := keyboard["inline_keyboard"].([][]map[string]any)
	if !ok || len(rows) != 4 {
		// Four, and that is inside this project's own row budget (MaxRows, ten rows of one control each):
		// New session, Projects, Settings, the management control (the reader hid the emergency controls
		// in the management submenu on 2026-12-09).
		t.Fatalf("expected 4 keyboard rows, got %v", keyboard["inline_keyboard"])
	}
	settings := rows[2]
	if len(settings) != 1 {
		t.Fatalf("expected settings row with 1 button, got %v", rows[2])
	}
	btn := settings[0]
	if cd, ok := btn["callback_data"].(string); !ok || !strings.HasPrefix(cd, "nav:forward:detail:") {
		t.Fatalf("expected settings callback nav:forward:detail:*, got %v", btn["callback_data"])
	}
}

// unescapeTelegram undoes the MarkdownV2 escaping the transport applies to text it is told to send, so
// a test can compare the sentence the interface wrote with the sentence the chat will read. Only the
// escaping is undone: a test that pinned the wire text would be pinning an escaping rule it has no
// business owning.
func unescapeTelegram(s string) string { return strings.ReplaceAll(s, "\\", "") }

// stopNoticeAcknowledged is the sentence this daemon words a landed stop with. It is spelled once here
// because several tests read it back, and a test that retypes a sentence it is asserting on is a test
// that fails for the wrong reason when the wording moves.
const stopNoticeAcknowledged = "🛑 Stopping. The agent accepted the stop."

type stubAgent struct {
	// cutRuns records what the bridge reported about runs a restart left open (row 12.7).
	cutRuns map[int64]string
	// cadenceMode is what this stand-in answers about how a chat wants the stream of its run delivered,
	// and cadenceTaps records what the reader's tap asked to store. The zero value answers what a chat
	// that chose nothing gets, which is the answer the delivery path is required to give as well.
	cadenceMode manager.Cadence
	cadenceTaps []string
	// cutOutcome, cutReason and cutParkedDialogs are what a test installs as the centre's answer to a
	// stop request, and lastCutWhy is what the bridge said when it asked. They belong to the stop path
	// added by emergency-stop-for-runs row 5: a notice can only be tested by deciding, per test, which of
	// the four things the stop was.
	cutOutcome contract.RunStopOutcome
	cutReason  string
	cutParked  int
	lastCutWhy string
	// arrival is this stand-in's answer about what became of the reader's last message (row 3.2 of
	// reader-text-steers-the-run): a test decides which of the two footer words it will see, and the zero
	// value is the third case - nothing of the reader's is in flight.
	arrival manager.PromptArrival
	// sendPark, when non-nil, holds the prompt side busy: the first SendPrompt closes sendParked and then
	// waits for sendPark itself to be closed. Row 12.14 of emergency-stop-for-runs needs a working side
	// that is standing inside the very run a drain is asked to stand behind, because that is the only way
	// to find the poll loop parked where no fetch context reaches it - handing an update to a busy side.
	sendPark    chan struct{}
	sendParked  chan struct{}
	sendOnce    sync.Once
	createdDirs []string
	lastDir     string
	// deletedProjects records the projects the whole deletion was asked to remove (row 3.1 of
	// delete-a-project-with-its-sessions).
	deletedProjects  []string
	dirs             []string
	sessions         []agent.SessionMeta
	attachedSessions []string
	sessionsByPath   map[string]string
	sessionsByKey    map[string]struct{ Path, Dir string }
	detailLevels     map[int64]manager.DetailLevels
	outputBus        manager.OutputHub
	qaExchanges      []agent.QAExchange
	abortedChats     []int64
	agentCommands    []agent.CommandSpec
	refreshCalls     int
	// warmedOnly models the centre's rule that an agent command answer exists only
	// after one really arrived: until WarmAgentCommands succeeded, AgentCommands
	// serves nothing. warmErr makes that arrival fail. agentAnswerHeld states that a
	// real answer is already held for the chat's project, which is what a menu
	// application consults before dropping the cached answer.
	warmedOnly      bool
	warmed          bool
	warmErr         error
	agentAnswerHeld bool
	persistedChats  []manager.PersistedChat
	warmCalls       []int64
	promptCalls     []promptCall
	// statusLine configures the statusline getters the way a chat with saved
	// statusline state behaves on the real Manager. When it is nil the getters
	// keep reporting "statusline off", so tests that do not care about the
	// statusline are unaffected by it.
	statusLine    *fakeStatusLine
	namedSessions []namedSessionRecord
	sessionName   string
}

type namedSessionRecord struct {
	chatID int64
	name   string
}

// Projects and MergedProjects answer the abstraction's project port (agent.ProjectSource)
// from the same directories the test record already holds: the bridge reads a declared
// capability, so the stand-in has to answer that capability and not only the bridge's own
// reader port (row 3.4).
func (f *stubAgent) Projects(ctx context.Context) ([]agent.ProjectMeta, error) {
	out := make([]agent.ProjectMeta, 0, len(f.dirs))
	for _, dir := range f.dirs {
		out = append(out, agent.ProjectMeta{Dir: dir})
	}
	return out, nil
}

func (f *stubAgent) MergedProjects(ctx context.Context) ([]agent.ProjectMeta, error) {
	return f.Projects(ctx)
}

// fakeStatusLine is the per-chat statusline configuration used by tests that
// exercise the statusline regions.
type fakeStatusLine struct {
	enabled   bool
	state     string
	positions map[string]string
	// hidden is how a test says "this chat turned this element off", which is a thing the reader does one
	// element at a time in the settings menu. A stand-in that reports every element visible cannot show a
	// reader's choice, so the two work elements could not be switched separately.
	hidden map[string]bool
}

// newStatusLineHarness returns a harness whose statusline is enabled, whose run
// state is state, and whose element positions are positions (elements not named
// there default to the footer). All other harness behaviour is unchanged.
func newStatusLineHarness(state string, positions map[string]string) *stubAgent {
	return &stubAgent{statusLine: &fakeStatusLine{enabled: true, state: state, positions: positions}}
}

type promptCall struct {
	chatID int64
	dir    string
	text   string
	// attachments and images record what the prompt carried beside its text, so a test can say which of a
	// message attachments reached the agent and which were left behind (row 5.1 of
	// files-travel-between-the-chat-and-the-project).
	attachments []string
	images      int
}

func (f *stubAgent) Abort(ctx context.Context, chatID int64) error {
	f.abortedChats = append(f.abortedChats, chatID)
	return nil
}

// CutRun is how a reader's stop reaches the centre, and what the stand-in answers with matters more
// than most: the bridge now words one of four outcomes, so a test says which outcome this stop got.
// The request lands in abortedChats, the record every existing stop test already reads — a stop asked
// and a stop answered are the same event to those tests — and the outcome the test installed is what
// comes back.
func (f *stubAgent) CutRun(ctx context.Context, chatID int64, why string) manager.CutResult {
	f.abortedChats = append(f.abortedChats, chatID)
	f.lastCutWhy = why
	outcome := f.cutOutcome
	if outcome == "" {
		outcome = contract.RunStopAcknowledged
	}
	return manager.CutResult{Outcome: outcome, ParkedDialogs: f.cutParked, Reason: f.cutReason}
}

func (f *stubAgent) Compact(ctx context.Context, chatID int64, instruction string) error {
	return nil
}

func (f *stubAgent) State(ctx context.Context, chatID int64) (string, error) {
	if f.statusLine != nil && f.statusLine.state != "" {
		return f.statusLine.state, nil
	}
	return "idle", nil
}

// LastPromptArrival answers with what the test installed, because the answer is a fact about the centre's
// run, and a bridge test states that fact rather than building a run to produce it.
func (f *stubAgent) LastPromptArrival(chatID int64) manager.PromptArrival { return f.arrival }

func (f *stubAgent) SetDir(ctx context.Context, chatID int64, dir string) error {
	f.lastDir = dir
	return nil
}

func (f *stubAgent) Close(ctx context.Context, chatID int64) error { return nil }

func (f *stubAgent) CloseAll(ctx context.Context) {}

func (f *stubAgent) Create(ctx context.Context, chatID int64, dir string) (*manager.Session, error) {
	f.createdDirs = append(f.createdDirs, dir)
	return &manager.Session{ConvID: convOf(chatID), Dir: dir}, nil
}

func (f *stubAgent) Detach(ctx context.Context, chatID int64) error { return nil }

func (f *stubAgent) Reattach(ctx context.Context, chatID int64, dir string) (*manager.Session, error) {
	f.createdDirs = append(f.createdDirs, dir)
	f.attachedSessions = append(f.attachedSessions, dir)
	return &manager.Session{ConvID: convOf(chatID), Dir: dir}, nil
}

func (f *stubAgent) GetOrCreate(ctx context.Context, chatID int64, dir string) (*manager.Session, error) {
	f.createdDirs = append(f.createdDirs, dir)
	return &manager.Session{ConvID: convOf(chatID), Dir: dir}, nil
}

func (f *stubAgent) SwitchSession(ctx context.Context, chatID int64, sessionPath string) error {
	return nil
}

// History answers the core's own session port (agent.SessionCatalog): the exchanges arrive as pairs and
// the bridge composes the lines a reader reads (internal/ui/telegram SessionExchangePair). The identity
// asked about is the core's, not a path this stand-in chose to accept (row 3.4).
func (f *stubAgent) History(ctx context.Context, ref agent.SessionRef, limit int) ([]agent.QAExchange, error) {
	if limit <= 0 {
		limit = 2
	}
	if len(f.qaExchanges) > limit {
		return f.qaExchanges[len(f.qaExchanges)-limit:], nil
	}
	return f.qaExchanges, nil
}

func (f *stubAgent) LastDir(chatID int64) string { return f.lastDir }

func (f *stubAgent) Init(ctx context.Context) error { return nil }

func (f *stubAgent) SetRegistered(chatID int64, dir string) error {
	if dir != "" {
		f.lastDir = dir
	}
	return nil
}

func (f *stubAgent) ProjectDirs() []string { return f.dirs }

func (f *stubAgent) AgentCommands(ctx context.Context, chatID int64) ([]agent.CommandSpec, error) {
	if f.warmedOnly && !f.warmed {
		return nil, nil
	}
	return f.agentCommands, nil
}

func (f *stubAgent) SetAgentCommands(ctx context.Context, chatID int64, commands []agent.CommandSpec) error {
	f.agentCommands = commands
	return nil
}

func (f *stubAgent) RefreshAgentCommands(ctx context.Context, chatID int64) error {
	f.refreshCalls++
	return nil
}

func (f *stubAgent) HasAgentCommands(chatID int64) bool {
	if f.agentAnswerHeld {
		return true
	}
	if !f.warmedOnly {
		return false
	}
	for _, warmed := range f.warmCalls {
		if warmed == chatID {
			return f.warmErr == nil
		}
	}
	return false
}

func (f *stubAgent) PersistedChats() []manager.PersistedChat { return f.persistedChats }

func (f *stubAgent) WarmAgentCommands(ctx context.Context, chatID int64) error {
	f.warmCalls = append(f.warmCalls, chatID)
	if f.warmErr != nil {
		return f.warmErr
	}
	f.warmed = true
	return nil
}

func (f *stubAgent) SendPrompt(ctx context.Context, chatID int64, dir string, text string, images []agent.Image, attachments []string) error {
	f.promptCalls = append(f.promptCalls, promptCall{chatID: chatID, dir: dir, text: text, attachments: append([]string(nil), attachments...), images: len(images)})
	if f.sendPark != nil {
		f.sendOnce.Do(func() {
			if f.sendParked != nil {
				close(f.sendParked)
			}
		})
		<-f.sendPark
	}
	return nil
}

// Sessions answers the core's own session port (agent.SessionCatalog), which is how the bridge reads a
// listing now: what the store holds, reported as the core reports it (row 3.4).
func (f *stubAgent) Sessions(ctx context.Context, dir string) ([]agent.SessionMeta, error) {
	return f.sessions, nil
}

// DeleteCompletedSessions answers with the number of records removed. The bridge hands no set of live
// sessions to spare: which sessions are live is the centre's own knowledge (row 3.4).
func (f *stubAgent) DeleteCompletedSessions(projectDir string) (int, error) {
	return 1, nil
}

// DeleteProject answers with the number of records the whole deletion removed, the way the centre answers it.
func (f *stubAgent) DeleteProject(projectDir string) (int, error) {
	f.deletedProjects = append(f.deletedProjects, projectDir)
	return 1, nil
}

func (f *stubAgent) LastSession(chatID int64) string { return "" }

func (f *stubAgent) DetailLevels(chatID int64) manager.DetailLevels {
	if f.detailLevels == nil {
		return *manager.DefaultDetailLevels()
	}
	return f.detailLevels[chatID]
}

func (f *stubAgent) SetDetailLevel(chatID int64, stream string, level manager.DetailLevel) {
	if f.detailLevels == nil {
		f.detailLevels = map[int64]manager.DetailLevels{}
	}
	cur := f.detailLevels[chatID]
	if cur.Thinking == "" {
		cur.Thinking = manager.DetailOff
	}
	if cur.ToolAction == "" {
		cur.ToolAction = manager.DetailOff
	}
	if stream == "thinking" {
		cur.Thinking = level
	} else if stream == "toolAction" {
		cur.ToolAction = level
	}
	f.detailLevels[chatID] = cur
}

func (f *stubAgent) OutputBus() manager.OutputHub {
	if f.outputBus == nil {
		f.outputBus = manager.NewBus()
	}
	return f.outputBus
}

// type fakeTransport records what the bridge wrote to the chat. The lock is not
// decoration: the bridge legitimately calls a transport from more than one goroutine —
// a run's own goroutine, a scheduled resume firing from a timer, a callback handler —
// and an unsynchronised recorder makes go test -race fail or pass depending on which
// goroutine won, which is a suite that cannot be trusted either way.
type fakeTransport struct {
	// mu guards every recorded field below, because the bridge writes through this
	// transport from several goroutines at once.
	mu        sync.Mutex
	sentTexts []string
	// sentDocuments records each document upload the bridge asked the transport for, so a test can say which
	// file reached the chat and under which name (files-travel-between-the-chat-and-the-project).
	sentDocuments []documentCapture
	// documentErr is what a test installs to make the next document upload fail, the way the refused sends
	// and refused edits are installed today.
	documentErr          error
	editedTexts          []string
	editedRich           []map[string]any
	lastMarkup           map[string]any
	plainSends           []plainCapture
	editedRichMarkup     []map[string]any
	editedRichMessages   []map[string]any
	chatActions          int
	lastChatActionChatID int64
	lastChatActionAction string
	// answeredCallbackIDs records which callback queries were answered.
	// editedTextMarkup records the markup each plain-text edit carried, so a test can tell a
	// keyboard that was taken away from a keyboard that was left standing.
	editedTextMarkup []map[string]any
	// editRichErrs is what a test installs to make a rich edit fail, in order, and refusedRichEdits
	// records the message ids that were refused - the ids the redraw ladder logs, which a test reads back
	// instead of reading the journal.
	editRichErrs     []error
	refusedRichEdits []int64
	// editedRichIDs records the message id of each rich edit, in order, so a test can say which message a
	// press rewrote rather than only that some message was rewritten.
	editedRichIDs []int64
	// editedTextIDs records the message id of each plain edit, for the same reason.
	editedTextIDs []int64
	// plainEdits records each plain-text edit on its own, apart from the words the reader ends up reading:
	// a screen redrawn rich and a screen redrawn in the plain shape leave different entries here, and a test
	// that asks "was this ever edited as plain text" must not be answered by the redraw's own words.
	plainEdits          []plainCapture
	answeredCallbackIDs map[string]bool
	// drafts records each sendRichMessageDraft; finalizes each sendRichMessage.
	drafts          []richCapture
	finalizes       []richCapture
	setCommands     [][]telegram.Command
	lastSetCommands []telegram.Command
	// setCommandScopes records the scope of each registration in write order, so a test can
	// tell a menu that was written everywhere a chat resolves it from one that only reached the default.
	setCommandScopes []telegram.CommandScope
	// setCommandsErr makes the menu registration fail, so a rejected command set
	// can be observed instead of assumed.
	setCommandsErr error
	// setCommandsRefuseAbove makes the transport answer the way Telegram did live on 2026-11-03
	// 08:29:37 - a menu long enough to be refused outright, while a shorter one would be taken.
	// 0 means every length is accepted.
	setCommandsRefuseAbove int
	// editTextErr makes the next plain-text edit fail the way Telegram answered live on 2026-11-02
	// 21:26:28 - 400 "message is not modified". A test that has to know what the bridge does with
	// that answer has to be able to hand it over honestly. It is one-shot: the answer belongs to one
	// request.
	editTextErr error
	// richSendErrs hands sendRichMessage the answers a test needs it to give. The queue is read one answer
	// per send, in order, so a test can say "refused once, taken on the offer after it" without counting
	// anything inside the bridge; an exhausted or empty queue means the transport takes the message. The
	// answers were read live: Telegram refused a run's message with 400 RICH_MESSAGE_BLOCK_UNSUPPORTED on
	// 2026-11-10 14:19:43 in chat 123456789.
	richSendErrs []error
	// richRefuseBlockKinds makes sendRichMessage answer the way Telegram answered live on 2026-11-10
	// 15:16:11: 400 RICH_MESSAGE_BLOCK_UNSUPPORTED for a payload carrying one of these block kinds, and a
	// plain send for a payload that carries none of them. A refusal of the decoration is then a fact about
	// the shape of a payload, not a position in a queue, and a test of "refused decorated, taken bare" reads
	// as the transport behaved rather than as the test scripted it.
	richRefuseBlockKinds []string
	// calls records, in the order they happened, what the bridge asked the transport to do.
	// Separate lists say what was sent; only an ordered trace can say in what order it arrived,
	// which is what a test about ordering has to read.
	calls []string
}

type richCapture struct {
	DraftID      int64
	canStop      bool
	rm           map[string]any
	disableNotif bool
	// refused says the transport answered this very attempt with a refusal. A notifying attempt that was
	// refused notified nobody: the count of notifying messages a run owes its reader exactly one of is a
	// count of what arrived, not of what the bridge attempted.
	refused bool
	// markup records the reply markup that went with the rich send, so menu
	// keyboards delivered through a rich message are still observable.
	markup map[string]any
	// replyTo records the Telegram message id the send was offered as a reply to, 0 when it named no
	// reply at all. It is a sibling of rich_message in Telegram's own body, which is why it is recorded
	// beside it and not read out of it (answers-reply-to-the-readers-message row 1.1).
	replyTo int64
}

func (f *fakeTransport) DeleteWebhook(ctx context.Context, dropPendingUpdates bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return nil
}

func (f *fakeTransport) SetMyCommands(ctx context.Context, scope telegram.CommandScope, commands []telegram.Command) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.setCommandScopes = append(f.setCommandScopes, scope)
	f.setCommands = append(f.setCommands, commands)
	f.lastSetCommands = commands
	if f.setCommandsErr != nil {
		return f.setCommandsErr
	}
	if f.setCommandsRefuseAbove > 0 && len(commands) > f.setCommandsRefuseAbove {
		return fmt.Errorf("telegram api error: method=setMyCommands ok=false error_code=400 description=Bad Request: BOT_COMMANDS_TOO_MUCH")
	}
	return nil
}

func (f *fakeTransport) GetUpdates(ctx context.Context, offset int64, limit int, timeoutSec int, allowedUpdates []string) ([]telegram.TelegramUpdate, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return nil, nil
}

func snippetOf(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) > 200 {
		s = s[:200]
	}
	return s
}

func (f *fakeTransport) SendMessage(ctx context.Context, chatID int64, text string, parseMode string, disableNotification bool, replyTo int64) (any, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sentTexts = append(f.sentTexts, text)
	f.calls = append(f.calls, "send "+snippetOf(text))
	f.plainSends = append(f.plainSends, plainCapture{text: text, disableNotif: disableNotification, replyTo: replyTo})
	return map[string]any{"message_id": 1}, nil
}

func (f *fakeTransport) SendMessageWithMarkup(ctx context.Context, chatID int64, text string, parseMode string, disableNotification bool, replyMarkup map[string]any) (any, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sentTexts = append(f.sentTexts, text)
	f.calls = append(f.calls, "sendMarkup "+snippetOf(text))
	f.lastMarkup = replyMarkup
	f.plainSends = append(f.plainSends, plainCapture{text: text, parseMode: parseMode, disableNotif: disableNotification, markup: replyMarkup})
	return map[string]any{"message_id": 1}, nil
}

func (f *fakeTransport) SendRichMessage(ctx context.Context, chatID int64, richMessage map[string]any, disableNotification bool, replyMarkup map[string]any, replyTo int64) (any, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.finalizes = append(f.finalizes, richCapture{rm: richMessage, disableNotif: disableNotification, markup: replyMarkup, replyTo: replyTo})
	// A rich message is a message the reader reads, so its words join sentTexts and its controls join
	// lastMarkup: a test that asks what the chat holds after a screen went out must get the same answer
	// whichever shape the screen went out in. Since change every-menu-redrawn-in-its-message the menu
	// screens go out rich, and a test double that recorded only the plain shape would report a chat that
	// shows nothing.
	f.sentTexts = append(f.sentTexts, richMessageText(richMessage))
	if replyMarkup != nil {
		f.lastMarkup = replyMarkup
	}
	f.calls = append(f.calls, "rich "+snippetOf(fmt.Sprintf("%v", richMessage)))
	for _, kind := range payloadKinds(richMessage) {
		for _, refused := range f.richRefuseBlockKinds {
			if kind == refused {
				f.finalizes[len(f.finalizes)-1].refused = true
				return nil, &telegram.APIError{
					Method:      "sendRichMessage",
					Code:        400,
					Description: "Bad Request: RICH_MESSAGE_BLOCK_UNSUPPORTED",
				}
			}
		}
	}
	if len(f.richSendErrs) > 0 {
		err := f.richSendErrs[0]
		f.richSendErrs = f.richSendErrs[1:]
		if err != nil {
			// The attempt is recorded, and so is the answer it got: a refused send still happened, and a
			// test about a refusal has to be able to count how many times the bridge knocked.
			f.finalizes[len(f.finalizes)-1].refused = true
			return nil, err
		}
	}
	return nil, nil
}

func (f *fakeTransport) SendRichMessageDraft(ctx context.Context, chatID int64, DraftID int64, richMessage map[string]any, canStop bool) (any, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.drafts = append(f.drafts, richCapture{DraftID: DraftID, canStop: canStop, rm: richMessage})
	f.calls = append(f.calls, "draft "+snippetOf(fmt.Sprintf("%v", richMessage)))
	return nil, nil
}

func (f *fakeTransport) EditMessageTextWithMarkup(ctx context.Context, chatID int64, messageID int64, text string, parseMode string, replyMarkup map[string]any) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.editedTexts = append(f.editedTexts, text)
	f.editedTextMarkup = append(f.editedTextMarkup, replyMarkup)
	f.editedTextIDs = append(f.editedTextIDs, messageID)
	f.plainEdits = append(f.plainEdits, plainCapture{text: text, parseMode: parseMode, markup: replyMarkup})
	f.calls = append(f.calls, fmt.Sprintf("editMessageText#%d", messageID))
	if f.editTextErr != nil {
		err := f.editTextErr
		f.editTextErr = nil
		return err
	}
	return nil
}

func (f *fakeTransport) DownloadFile(ctx context.Context, fileID string, destPath string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return nil
}

// SendDocumentFromPath records one document upload and refuses nothing: whether a file is above the
// transport's send budget is the bridge's decision, taken before it reaches this seam. A test that wants
// the upload itself to fail installs documentErr, the way the send refusals are installed today.
func (f *fakeTransport) SendDocumentFromPath(ctx context.Context, chatID int64, path string, filename string, mimeType string, caption string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sentDocuments = append(f.sentDocuments, documentCapture{chatID: chatID, path: path, filename: filename, mimeType: mimeType, caption: caption})
	f.calls = append(f.calls, "sendDocument:"+filename)
	if f.documentErr != nil {
		err := f.documentErr
		f.documentErr = nil
		return err
	}
	return nil
}

func (f *fakeTransport) AnswerCallbackQuery(ctx context.Context, callbackID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.answeredCallbackIDs == nil {
		f.answeredCallbackIDs = map[string]bool{}
	}
	f.answeredCallbackIDs[callbackID] = true
	return nil
}

func TestStreamHandlers(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("preformatted", "read /a: read /a"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "let me think"))
	b.StreamFinaliseHandler(ctx, 100, "the answer", "stop")

	// Interim blocks stream to drafts; buffer + final answer send via finalizes.
	if len(ft.drafts) != 3 {
		t.Fatalf("expected 3 drafts (start + tool interim + thinking interim), got %d", len(ft.drafts))
	}
	if ft.drafts[0].DraftID == 0 {
		t.Errorf("start draft: draft_id must be non-zero")
	}
	if !ft.drafts[0].canStop {
		t.Errorf("start draft: can_stop must be true while running")
	}
	assertValidRichMessage(t, ft.drafts[0].rm)

	// Buffer (tool interim + thinking interim) + final answer send via finalizes.
	if len(ft.finalizes) != 2 {
		t.Fatalf("expected 2 final sends (buffer + final answer), got %d", len(ft.finalizes))
	}
	assertFinalNotifies(t, ft, 1)

	// The buffer message carries the interim details blocks.
	bufferBlocks := richBlocks(ft.finalizes[0].rm)
	if len(bufferBlocks) < 2 {
		t.Fatalf("buffer blocks=%v want at least header + details blocks", bufferBlocks)
	}

	// The final answer is the run's final notifying message.
	final := ft.finalizes[1]
	if final.disableNotif {
		t.Errorf("final answer send: expected disable_notification=false (notify), got true")
	}
	finalBlocks := richBlocks(final.rm)
	if len(finalBlocks) != 1 || finalBlocks[0]["type"] != "paragraph" || finalBlocks[0]["text"] != "💬 the answer" {
		t.Fatalf("final answer message = %v, want single paragraph '💬 the answer'", finalBlocks)
	}
}

func richBlocks(rm map[string]any) []map[string]any {
	blocks, _ := rm["blocks"].([]map[string]any)
	return blocks
}

func assertInterimSilent(t *testing.T, f *fakeTransport, i int) {
	t.Helper()
	if !f.finalizes[i].disableNotif {
		t.Errorf("interim send %d: expected disable_notification=true (silent delivery), got false", i)
	}
}

func assertFinalNotifies(t *testing.T, f *fakeTransport, i int) {
	t.Helper()
	if f.finalizes[i].disableNotif {
		t.Errorf("final answer send %d: expected disable_notification=false (notify), got true", i)
	}
}

func TestStreamHandlersFinalized(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("preformatted", "read /a: read /a"))
	b.StreamFinaliseHandler(ctx, 100, "answer", "stop")

	// A late update and a late finalise after the run is done must be dropped.
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "late thinking"))
	b.StreamFinaliseHandler(ctx, 100, "late answer", "stop")

	// The run streams the interim tool block into the draft, delivers the interim
	// buffer silently at finalise, then delivers the final answer as the run's one
	// notifying message; late events are ignored.
	if len(ft.finalizes) != 2 {
		t.Fatalf("expected 2 sends (interim buffer + final answer), got %d (late runs should be ignored)", len(ft.finalizes))
	}
	assertInterimSilent(t, ft, 0)
	assertFinalNotifies(t, ft, 1)
	if len(ft.drafts) != 2 {
		t.Fatalf("expected 2 draft pushes (start + interim tool), got %d (late runs should be ignored)", len(ft.drafts))
	}
}

func TestStreamFinaliseWithoutBlocksSendsNothing(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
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
	if answerBlocks[0]["type"] != "paragraph" || answerBlocks[0]["text"] != "💬 the answer" {
		t.Errorf("answer block=%v want paragraph '💬 the answer'", answerBlocks[0])
	}
}

func TestStreamFinaliseLiveAnswerSeparates(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("preformatted", "read /a: read /a"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("paragraph", "the answer"))
	b.StreamFinaliseHandler(ctx, 100, "", "stop")

	// The run's only answer is held, never released mid-run, so the draft is not
	// restarted: drafts = start + interim tool = 2.
	if len(ft.drafts) != 2 {
		t.Fatalf("expected 2 drafts (start + interim tool), got %d", len(ft.drafts))
	}
	// finalizes: silent interim buffer + the run's one notifying final answer.
	if len(ft.finalizes) != 2 {
		t.Fatalf("expected 2 finalizes (interim buffer + final answer), got %d", len(ft.finalizes))
	}
	assertInterimSilent(t, ft, 0)
	assertFinalNotifies(t, ft, 1)
	finalBlocks := richBlocks(ft.finalizes[1].rm)
	// The mid-run answer carries the streamed answer as its only block.
	if len(finalBlocks) != 1 {
		t.Fatalf("mid-run answer blocks=%d want 1 (streamed answer): %v", len(finalBlocks), finalBlocks)
	}
	if finalBlocks[0]["type"] != "paragraph" || finalBlocks[0]["text"] != "💬 the answer" {
		t.Errorf("mid-run answer block 0=%v want paragraph '💬 the answer'", finalBlocks[0])
	}
}

func TestStreamFinaliseLiveAnswerNotDoubleFormatted(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("paragraph", "hello **world**"))
	b.StreamFinaliseHandler(ctx, 100, "", "stop")

	// Mid-run answer triggers live delivery; no interim blocks, so buffer is empty.
	// Only the mid-run answer finalizes.
	if len(ft.finalizes) != 1 {
		t.Fatalf("expected 1 finalize (mid-run answer), got %d", len(ft.finalizes))
	}
	midBlocks := richBlocks(ft.finalizes[0].rm)
	if len(midBlocks) != 1 {
		t.Fatalf("mid-run answer blocks=%d want 1 (streamed answer): %v", len(midBlocks), midBlocks)
	}
	if midBlocks[0]["type"] != "paragraph" {
		t.Fatalf("mid-run answer block type=%v want paragraph", midBlocks[0]["type"])
	}
	// The mid-run rich text must be rich text, not markdown markers: plain runs
	// stay plain strings and bold spans become bold rich text objects.
	gotRuns, ok := midBlocks[0]["text"].([]any)
	if !ok {
		t.Fatalf("mid-run answer text=%v, want rich text runs", midBlocks[0]["text"])
	}
	if len(gotRuns) != 2 {
		t.Fatalf("mid-run answer runs=%v, want [plain bold]", gotRuns)
	}
	if gotRuns[0] != "💬 hello " {
		t.Fatalf("answer plain run=%v, want %q (prose answers carry the 💬 prefix)", gotRuns[0], "💬 hello ")
	}
	bold, ok := gotRuns[1].(map[string]any)
	if !ok || bold["type"] != "bold" {
		t.Fatalf("mid-run answer bold run=%v, want bold rich text", gotRuns[1])
	}
	if bold["text"] != "world" {
		t.Fatalf("mid-run answer bold text=%v, want %q", bold["text"], "world")
	}
}

func TestStreamFinaliseLiveAnswerInlineCodeCarriesCleanText(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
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
	// Row 4.2 of render-agent-markdown-whole-in-telegram put each span into a code run, so the words are read
	// off the runs: the ask of this test is that no marker character survives into what the reader is shown.
	got := RichTextPlain(finalBlocks[0]["text"])
	want := "💬 Run go vet ./... before go test ./...."
	if got != want {
		t.Fatalf("final answer text=%q, want clean %q (no raw code markers)", got, want)
	}
	if strings.Contains(got, "`") {
		t.Fatalf("a backtick survived into the final answer: %q", got)
	}
}

func TestStreamFinaliseLiveAnswerBoldCarriesCleanText(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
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
	if gotRuns[0] != "💬 Use " {
		t.Fatalf("final answer plain run=%v, want %q", gotRuns[0], "💬 Use ")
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

func TestStreamFinaliseLiveAnswerTableRendersNativeBlock(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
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

func TestStreamFinaliseThinkingCarriesResolvedRichText(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	// The cadence this test pins is the 30-second window, so the test names it: a chat that chose
	// nothing gets each block as a message of its own, and in that cadence nothing accumulates in a
	// window to be flushed.
	inWindowsCadence(b)
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "Use **go build ./...** now"))
	b.StreamFinaliseHandler(ctx, 100, "the answer", "stop")

	// The interim thinking streams into the draft and accumulates in the buffer;
	// finalise delivers it as the silent interim message, then the final answer
	// arrives as the run's notifying message.
	if len(ft.finalizes) != 2 {
		t.Fatalf("expected 2 sends (interim buffer + final answer), got %d", len(ft.finalizes))
	}
	assertInterimSilent(t, ft, 0)
	assertFinalNotifies(t, ft, 1)
	finalBlocks := richBlocks(ft.finalizes[1].rm)
	if len(finalBlocks) != 1 || finalBlocks[0]["type"] != "paragraph" || finalBlocks[0]["text"] != "💬 the answer" {
		t.Fatalf("final answer message = %v, want single paragraph '💬 the answer'", finalBlocks)
	}
	if len(ft.drafts) != 2 {
		t.Fatalf("expected 2 draft pushes (start + interim thinking), got %d", len(ft.drafts))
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

func TestStreamUpdateDeliversInterimThinkingImmediately(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "let me think"))
	b.StreamFinaliseHandler(ctx, 100, "the answer", "stop")

	// The interim thinking is streamed into the draft as it happens and reaches
	// the user in the silent interim message; the answer is the notifying one.
	if len(ft.finalizes) != 2 {
		t.Fatalf("expected 2 sends (interim thinking buffer + final answer), got %d", len(ft.finalizes))
	}
	assertInterimSilent(t, ft, 0)
	assertFinalNotifies(t, ft, 1)
	if len(ft.drafts) != 2 {
		t.Fatalf("expected 2 draft pushes (start + interim thinking), got %d", len(ft.drafts))
	}
	if draftBlocks := richBlocks(ft.drafts[1].rm); len(draftBlocks) == 0 {
		t.Fatalf("interim thinking must have been streamed into the draft: %v", ft.drafts[1])
	}
	finalBlocks := richBlocks(ft.finalizes[1].rm)
	if len(finalBlocks) != 1 || finalBlocks[0]["type"] != "paragraph" || finalBlocks[0]["text"] != "💬 the answer" {
		t.Fatalf("final answer message = %v, want single paragraph '💬 the answer'", finalBlocks)
	}
}

func TestRunEndDeliversFinalAnswerToTelegramEndToEnd(t *testing.T) {
	m := manager.NewManager("", nil, "", 2)
	ds, err := manager.LoadDetailStore("")
	if err != nil {
		t.Fatalf("LoadDetailStore: %v", err)
	}
	m.SetDetailStore(ds)
	ft := &fakeTransport{}
	agentStub37 := m
	b := &Bot{cfg: &Settings{}, tg: ft, drafts: map[int64]*Draft{}}
	wireAllPorts(b, agentStub37)
	// The bridge needs its records to report what a run did, and the settle point a run end is
	// reaches through them.
	b.runs = newRunLedger(t.TempDir() + "/pibot-runs.json")
	b.streamCh = make(chan contract.Event, 32)
	m.OutputBus().Subscribe(b.streamCh)
	defer m.OutputBus().Unsubscribe(b.streamCh)
	ctx := context.Background()

	m.EmitRunStart(convOf(100), "1", "Hello", "")
	m.EmitRunBlock(convOf(100), "1", &contract.Block{Kind: contract.BlockHeading, Text: "The answer"}, "")
	m.EmitRunEnd(convOf(100), "1", "Final answer.", "stop", "", "")

	// The real chain must deliver: interim heading (silent) + final answer (notify). The
	// stream loop is stopped the same way the tests stop it everywhere else: routing is
	// unsubscribed, the channel is closed, and the loop returns after handling what it
	// already holds, so the fake transport is read only after every write to it is done.
	done := make(chan struct{})
	go func() { b.streamLoop(ctx); close(done) }()
	m.OutputBus().Unsubscribe(b.streamCh)
	close(b.streamCh)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("the stream loop did not finish the events it was handed")
	}
	if len(ft.finalizes) != 2 {
		t.Fatalf("expected 2 final deliveries through the real chain (interim heading + final answer), got %d", len(ft.finalizes))
	}
	assertInterimSilent(t, ft, 0)
	assertFinalNotifies(t, ft, 1)
	finalBlocks := richBlocks(ft.finalizes[1].rm)
	if len(finalBlocks) < 1 || finalBlocks[0]["type"] != "paragraph" {
		t.Fatalf("final answer message = %v, want paragraph first: %#v", finalBlocks, finalBlocks)
	}
	want := "💬 Final answer."
	if got := fmt.Sprint(finalBlocks[0]["text"]); got != want {
		t.Fatalf("final answer text = %q, want %q", got, want)
	}
}

func TestStreamUpdateDeliversInterimToolImmediately(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("preformatted", "read /a: read /a"))
	b.StreamFinaliseHandler(ctx, 100, "the answer", "stop")

	// The tool action streams into the draft as it happens, then reaches the user
	// in the silent interim message; the answer is the notifying final message.
	if len(ft.finalizes) != 2 {
		t.Fatalf("expected 2 sends (interim tool buffer + final answer), got %d", len(ft.finalizes))
	}
	assertInterimSilent(t, ft, 0)
	assertFinalNotifies(t, ft, 1)
	if len(ft.drafts) != 2 {
		t.Fatalf("expected 2 draft pushes (start + interim tool), got %d", len(ft.drafts))
	}
	if draftBlocks := richBlocks(ft.drafts[1].rm); len(draftBlocks) == 0 {
		t.Fatalf("the interim tool block must have been streamed into the draft: %v", ft.drafts[1])
	}
	finalBlocks := richBlocks(ft.finalizes[1].rm)
	if len(finalBlocks) != 1 || finalBlocks[0]["type"] != "paragraph" || finalBlocks[0]["text"] != "💬 the answer" {
		t.Fatalf("final answer message = %v, want single paragraph '💬 the answer'", finalBlocks)
	}
}

func TestRichBlockStructure(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	// The cadence this test pins is the 30-second window, so the test names it: a chat that chose
	// nothing gets each block as a message of its own, and in that cadence nothing accumulates in a
	// window to be flushed.
	inWindowsCadence(b)
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("preformatted", "read /a: read /a"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "let me think"))
	b.StreamFinaliseHandler(ctx, 100, "the answer", "stop")

	// Every interim block is pushed through the same draft stream: start plus one
	// push per streamed block, each a bare InputRichMessage with can_stop set.
	if len(ft.drafts) != 3 {
		t.Fatalf("expected 3 draft pushes (start + tool + thinking), got %d", len(ft.drafts))
	}
	for i, d := range ft.drafts {
		if d.DraftID == 0 {
			t.Errorf("draft %d: draft_id must be non-zero", i)
		}
		if !d.canStop {
			t.Errorf("draft %d: can_stop must be true while running", i)
		}
		assertValidRichMessage(t, d.rm)
	}
	// The accumulated interim blocks arrive grouped in ONE silent message, then
	// the final answer arrives as the run's notifying message.
	if len(ft.finalizes) != 2 {
		t.Fatalf("expected 2 sends (grouped interim buffer + final answer), got %d", len(ft.finalizes))
	}
	for _, f := range ft.finalizes {
		assertValidRichMessage(t, f.rm)
	}
	assertInterimSilent(t, ft, 0)
	if blocks := richBlocks(ft.finalizes[0].rm); len(blocks) != 2 {
		t.Fatalf("interim buffer message = %v, want the tool and thinking blocks", blocks)
	}
	assertFinalNotifies(t, ft, 1)
	finalBlocks := richBlocks(ft.finalizes[1].rm)
	if len(finalBlocks) != 1 || finalBlocks[0]["type"] != "paragraph" || finalBlocks[0]["text"] != "💬 the answer" {
		t.Fatalf("final answer message = %v, want single paragraph '💬 the answer'", finalBlocks)
	}
}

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
			summary := collapsedLineOf(blk)
			if summary == "" {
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

func TestBlockBuilders(t *testing.T) {
	if got := ThinkingBlock(); got["type"] != "thinking" {
		t.Errorf("thinkingBlock type = %v, want thinking", got["type"])
	}
	got := ThinkingBlock()
	if _, ok := got["tag"]; ok {
		t.Errorf("thinkingBlock must not use the tag field: %v", got)
	}

	details, ok := StreamBlock("preformatted", "read /a: read /a", richTextLimit)
	if !ok {
		t.Fatal("streamBlock preformatted returned not ok")
	}
	if details["type"] != "details" {
		t.Errorf("preformatted type = %v, want details", details["type"])
	}
	if summary := collapsedLineOf(details); summary == "" {
		t.Errorf("details block needs a summary string: %v", details)
	}
	nested, ok := details["blocks"].([]map[string]any)
	if !ok || len(nested) != 1 || nested[0]["type"] != "paragraph" {
		t.Errorf("details must wrap content in a paragraph block: %v", details)
	}

	bq, ok := StreamBlock("thinking", "reasoning", richTextLimit)
	if !ok {
		t.Fatal("streamBlock thinking returned not ok")
	}
	if bq["type"] != "details" {
		t.Errorf("thinking type = %v, want details", bq["type"])
	}
	if summary := collapsedLineOf(bq); summary != ThinkingHeading {
		t.Errorf("thinking details summary = %v, want heading %q", bq["summary"], ThinkingHeading)
	}
	nested2, ok := bq["blocks"].([]map[string]any)
	if !ok || len(nested2) != 1 || nested2[0]["type"] != "paragraph" {
		t.Errorf("thinking details must wrap content in a paragraph block: %v", bq)
	}
	if text, ok := nested2[0]["text"].(string); !ok || text != "reasoning" {
		t.Errorf("thinking nested paragraph text = %v, want %q", nested2[0]["text"], "reasoning")
	}
	if isOpen, ok := bq["is_open"].(bool); !ok || !isOpen {
		t.Errorf("thinking details must be open in the run stream (the Master's ruling of 2026-11-03): %v", bq)
	}

	headline, ok := StreamBlock("heading", "Tools", richTextLimit)
	if !ok {
		t.Fatal("streamBlock heading returned not ok")
	}
	if headline["type"] != "paragraph" {
		t.Errorf("section anchor type = %v, want a paragraph marked with the section marker at body size", headline["type"])
	}
	if _, has := headline["size"]; has {
		t.Errorf("section anchor must not carry a size field: %v", headline)
	}
	if text, ok := headline["text"].(string); !ok || !strings.HasPrefix(text, "\U0001F516 Tools") {
		t.Errorf("section anchor text = %v, want it to start with the bookmark marker followed by the anchor text", headline["text"])
	}
}

func TestStreamBlockForTagHeading(t *testing.T) {
	block := streamBlockForTag("heading", "Tools")
	if block == nil || block.Kind != contract.BlockHeading || block.Text != "Tools" {
		t.Fatalf("streamBlockForTag heading = %v, want contract.BlockHeading", block)
	}
	tag, text := StreamTagForBlock(block)
	if tag != "heading" || text != "Tools" {
		t.Fatalf("streamTagForBlock heading = %q, %q, want heading", tag, text)
	}
}

func TestStreamFinaliseUsesRichAnswer(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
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
	if got := RichTextPlain(answerBlocks[0]["text"]); got != "Done" {
		t.Fatalf("answer heading text=%q, want %q", got, "Done")
	}
	if answerBlocks[1]["type"] != "paragraph" {
		t.Fatalf("answer block 1 type=%v want paragraph", answerBlocks[1]["type"])
	}
	if got := RichTextPlain(answerBlocks[1]["text"]); got != "Use go build ./... now" {
		t.Fatalf("answer paragraph text=%q, want clean rich text %q", got, "Use go build ./... now")
	}
	// Row 4.2 of render-agent-markdown-whole-in-telegram: the words stay clean and the span the agent
	// wrote in backticks arrives as a code run, not as words that lost their monospace.
	answerRuns, _ := answerBlocks[1]["text"].([]any)
	if len(answerRuns) == 0 {
		t.Fatalf("the paragraph text is %T, want runs with a code run inside", answerBlocks[1]["text"])
	}
	var code []string
	for _, run := range answerRuns {
		if m, _ := run.(map[string]any); m != nil && m["type"] == "code" {
			if s, _ := m["text"].(string); s != "" {
				code = append(code, s)
			}
		}
	}
	if len(code) != 1 || code[0] != "go build ./..." {
		t.Fatalf("the paragraph carries code runs %v, want [go build ./...]", code)
	}
}

// TestStreamFinaliseAnswerCodeFenceUsesPreformatted verifies that a final
// answer carrying a fenced code block is finalised as rich blocks with a
// preformatted block for the code, instead of a single paragraph that leaks
// raw markdown fence markers into the delivered text.
func TestStreamFinaliseAnswerCodeFenceUsesPreformatted(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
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

func TestStreamFinaliseAnswerListUsesListBlock(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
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

func TestStreamFinaliseAnswerBoldLabelLinesAreNotLists(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamFinaliseHandler(ctx, 100, "Here is «Hello, world» in *three new languages*:\n\n*PHP:*\n```php\n<?php\necho \"Hello, world\";\n?>\n```", "stop")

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

func TestStreamFinaliseAnswerPlainProseUnescapesTelegramMarkers(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamFinaliseHandler(ctx, 100, "Done! Hello, world!", "stop")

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
	if got != "💬 Done! Hello, world!" {
		t.Fatalf("answer paragraph text=%q, want unescaped %q", got, "💬 Done! Hello, world!")
	}
}

func TestStreamFinaliseAnswerRichTextAndCodeFence(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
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

func TestStreamFinaliseAnswerParagraphsSeparated(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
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

func TestStreamFinaliseAnswerLongProseSplitsIntoParagraphs(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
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
		if got := blk["text"].(string); len(got) > telegram.MessageTextMaxLen {
			t.Errorf("answer block %d text len=%d exceeds telegram limit %d", i, len(got), telegram.MessageTextMaxLen)
		}
	}
}

func TestThinkingStreamBlockSplitsOverLongContent(t *testing.T) {
	block, ok := ThinkingStreamBlock(strings.Repeat("thought ", 3000), richTextLimit)
	if !ok {
		t.Fatal("thinkingStreamBlock returned not ok")
	}
	if block["type"] != "details" {
		t.Fatalf("thinking block type=%v want details", block["type"])
	}
	if isOpen, _ := block["is_open"].(bool); !isOpen {
		t.Errorf("thinking details must be open in the run stream (the Master's ruling of 2026-11-03): %v", block["is_open"])
	}
	nested, ok := block["blocks"].([]map[string]any)
	if !ok || len(nested) < 2 {
		t.Fatalf("thinking details must wrap content in multiple nested Blocks: %v", block)
	}
	for i, nb := range nested {
		if typ, _ := nb["type"].(string); typ != "paragraph" {
			t.Fatalf("thinking nested block %d type=%v want paragraph", i, typ)
		}
		if got := nb["text"].(string); len(got) > telegram.MessageTextMaxLen {
			t.Errorf("thinking nested paragraph %d text len=%d exceeds telegram limit %d", i, len(got), telegram.MessageTextMaxLen)
		}
	}
}

func TestStreamBlockParagraphResolvesRichText(t *testing.T) {
	block, ok := StreamBlock("paragraph", "Use `go build ./...` now", richTextLimit)
	if !ok {
		t.Fatal("streamBlock paragraph returned not ok")
	}
	if block["type"] != "paragraph" {
		t.Fatalf("block type=%v want paragraph", block["type"])
	}
	got, isPlain := block["text"].(string)
	if !isPlain {
		t.Fatalf("paragraph text=%v, want plain resolved rich text", block["text"])
	}
	// The "paragraph" tag carries prose, and prose carries the prose marker.
	if got != "💬 Use go build ./... now" {
		t.Fatalf("paragraph text=%q, want the prose marker followed by resolved rich text %q", got, "💬 Use go build ./... now")
	}
}

func TestStreamBlockPreformattedResolvesNestedRichText(t *testing.T) {
	block, ok := StreamBlock("preformatted", "read /a: read /a", richTextLimit)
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

func TestToolStreamBlockUsesRichText(t *testing.T) {
	block, ok := ToolStreamBlock(&contract.Block{Kind: contract.BlockToolCall, Text: "Run: *bold* now!"})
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

func TestStreamFinaliseSendsFinalMessage(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("preformatted", "read /a: read /a"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "let me think"))
	b.StreamFinaliseHandler(ctx, 100, "the answer", "stop")

	// Both interim blocks accumulate in the buffer and arrive as ONE silent
	// message; the final answer is the run's one notifying message.
	if len(ft.finalizes) != 2 {
		t.Fatalf("expected 2 sends (grouped interim buffer + final answer), got %d", len(ft.finalizes))
	}
	assertInterimSilent(t, ft, 0)
	assertFinalNotifies(t, ft, 1)
	final := ft.finalizes[1]
	if final.disableNotif {
		t.Errorf("final answer send: expected disable_notification=false (notify), got true")
	}
	finalBlocks := richBlocks(final.rm)
	if len(finalBlocks) != 1 || finalBlocks[0]["type"] != "paragraph" || finalBlocks[0]["text"] != "💬 the answer" {
		t.Fatalf("final blocks=%d want 1 (final answer): %v", len(finalBlocks), finalBlocks)
	}
}

func TestStreamUpdateDeliversInterimBlocksImmediately(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	// The cadence this test pins is the 30-second window, so the test names it: a chat that chose
	// nothing gets each block as a message of its own, and in that cadence nothing accumulates in a
	// window to be flushed.
	inWindowsCadence(b)
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "let me think"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "still thinking"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("preformatted", "read /a: read /a"))
	b.StreamFinaliseHandler(ctx, 100, "the answer", "stop")

	// Each interim block is streamed into the draft as it arrives (start plus one
	// push per block) and accumulates in the buffer, which finalise delivers as
	// ONE silent interim message before the notifying final answer.
	if len(ft.drafts) != 4 {
		t.Fatalf("expected 4 draft pushes (start + 3 interim blocks), got %d", len(ft.drafts))
	}
	if len(ft.finalizes) != 2 {
		t.Fatalf("expected 2 sends (grouped interim buffer + final answer), got %d", len(ft.finalizes))
	}
	assertInterimSilent(t, ft, 0)
	if blocks := richBlocks(ft.finalizes[0].rm); len(blocks) != 3 {
		t.Fatalf("interim buffer message = %v, want the 3 accumulated interim blocks", blocks)
	}
	assertFinalNotifies(t, ft, 1)
	finalBlocks := richBlocks(ft.finalizes[1].rm)
	if len(finalBlocks) != 1 || finalBlocks[0]["type"] != "paragraph" || finalBlocks[0]["text"] != "💬 the answer" {
		t.Fatalf("final answer message = %v, want single paragraph '💬 the answer'", finalBlocks)
	}
}

// TestToolStreamBlockTitleNamesTheToolAndNotTheCall: the collapsed line is the tool and how its call
// stands - never a summary of the arguments. What the call was made with is inside the block, whole.
func TestToolStreamBlockTitleCarriesToolNameOnly(t *testing.T) {
	block, ok := ToolStreamBlock(&contract.Block{Kind: contract.BlockToolCall, ToolName: "read", Summary: "read the file", Text: "read\npath = /etc/hosts"})
	if !ok {
		t.Fatal("toolStreamBlock returned not ok")
	}
	if block["type"] != "details" {
		t.Fatalf("block = %v, want details", block)
	}
	summary := collapsedLineOf(block)
	if !strings.HasPrefix(summary, ToolSummaryPrefix+"read") {
		t.Fatalf("tool details summary = %v, want it to open with %q", summary, ToolSummaryPrefix+"read")
	}
	if strings.Contains(summary, "/etc/hosts") || strings.Contains(summary, "read the file") {
		t.Fatalf("the collapsed line repeats what the block inside already carries: %q", summary)
	}
}

// TestToolStreamBlockCarriesTheCallItWasGiven: the reader asked, on 2026-11-10, to see the whole call
// with its arguments (openspec change show-tool-calls-whole-while-they-run). This test used to pin the
// opposite - that a call's arguments never reach the chat - and says now what the reader overruled:
// what reaches him is the call, every argument of it, in a block of preformatted text.
func TestToolStreamBlockCarriesNoRawPayload(t *testing.T) {
	block, ok := ToolStreamBlock(&contract.Block{Kind: contract.BlockToolCall, ToolName: "codemode", Text: "codemode\ncode = const x = 1\nmax_output_tokens = 9000"})
	if !ok {
		t.Fatal("toolStreamBlock returned not ok")
	}
	summary := collapsedLineOf(block)
	if !strings.HasPrefix(summary, ToolSummaryPrefix+"codemode") {
		t.Fatalf("tool details summary = %v, want it to open with %q", summary, ToolSummaryPrefix+"codemode")
	}
	nested, ok := block["blocks"].([]map[string]any)
	if !ok || len(nested) != 1 {
		t.Fatalf("details must wrap content in a nested blocks array: %v", block)
	}
	if nested[0]["type"] != "pre" {
		t.Fatalf("a call's arguments are code and must be shown as code: %v", nested[0])
	}
	text, _ := nested[0]["text"].(string)
	// The escaping Telegram's entities need is this interface's plumbing, not part of what the reader
	// recognizes; the assertion below is about the latter.
	text = strings.ReplaceAll(text, "\\", "")
	if !strings.Contains(text, "max_output_tokens") || !strings.Contains(text, "const x = 1") {
		t.Fatalf("tool body text = %v, want both arguments the call was made with", text)
	}
}

// TestToolStreamBlockRefusesUnnamedRawPayload: a call this bridge cannot name is not
// content the reader is given, because naming it is all there is to show.
func TestToolStreamBlockRefusesUnnamedRawPayload(t *testing.T) {
	if _, ok := ToolStreamBlock(&contract.Block{Kind: contract.BlockToolCall, Text: "{\"command\":\"ls\"}"}); ok {
		t.Fatal("an unnamed tool payload must not be rendered as content")
	}
}

func (f *fakeTransport) EditMessageTextRich(ctx context.Context, chatID int64, messageID int64, richMessage map[string]any, replyMarkup map[string]any) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	// A test that wants the plain rung of the redraw ladder answers the rich edit the way Telegram answers a
	// message it will not take in that shape.
	if len(f.editRichErrs) > 0 {
		err := f.editRichErrs[0]
		f.editRichErrs = f.editRichErrs[1:]
		if err != nil {
			f.refusedRichEdits = append(f.refusedRichEdits, messageID)
			return err
		}
	}
	f.editedRich = append(f.editedRich, richMessage)
	f.editedRichMarkup = append(f.editedRichMarkup, replyMarkup)
	f.editedRichIDs = append(f.editedRichIDs, messageID)
	f.calls = append(f.calls, fmt.Sprintf("editMessageTextRich#%d", messageID))
	// The same reading for an edit: the message the reader is looking at now says this, and offers these
	// controls.
	f.editedTexts = append(f.editedTexts, richMessageText(richMessage))
	if replyMarkup != nil {
		f.lastMarkup = replyMarkup
	}
	return nil
}

// richMessageText pulls the words a rich message carries out of its blocks, so a test double can report what
// the reader would read no matter which of the two shapes the bridge sent it in.
func richMessageText(richMessage map[string]any) string {
	blocks, _ := richMessage["blocks"].([]map[string]any)
	out := []string{}
	for _, block := range blocks {
		out = append(out, richBlockText(block))
	}
	return strings.Join(out, "\n")
}

func richBlockText(block map[string]any) string {
	switch body := block["text"].(type) {
	case string:
		return body
	case []map[string]any:
		parts := []string{}
		for _, piece := range body {
			if t, ok := piece["text"].(string); ok {
				parts = append(parts, t)
			}
		}
		return strings.Join(parts, "")
	}
	if items, ok := block["items"].([]map[string]any); ok {
		parts := []string{}
		for _, item := range items {
			parts = append(parts, richBlockText(item))
		}
		return strings.Join(parts, "\n")
	}
	return ""
}

func (f *fakeTransport) EditRichMessage(ctx context.Context, chatID int64, messageID int64, richMessage map[string]any) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.editedRichMessages = append(f.editedRichMessages, richMessage)
	return nil
}

func (f *stubAgent) MergedProjectDirs() []string {
	return f.dirs
}

func (f *failingSendTransport) SendChatAction(ctx context.Context, chatID int64, action string) error {
	return nil
}

func (f *fakeTransport) SendChatAction(ctx context.Context, chatID int64, action string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.chatActions++
	f.lastChatActionChatID = chatID
	f.lastChatActionAction = action
	return nil
}

func (f *stubAgent) SessionContextUsage(chatID int64) (int, int, float64) {
	return 0, 0, 0.0
}

func (f *stubAgent) SessionCount() int {
	return 0
}

func (f *stubAgent) SessionByRef(ctx context.Context, ref agent.SessionRef) (agent.SessionMeta, error) {
	for _, s := range f.sessions {
		if string(s.Ref) == string(ref) {
			return s, nil
		}
	}
	return agent.SessionMeta{}, fmt.Errorf("stub: no session %s", ref)
}

// CurrentSession, SetSession, NameSession and ClearSettled are the conversation-keyed half of the core's
// session port. The bridge does not ask them through yet - a listing is addressed to a directory and a
// deletion to a chosen project - so the stub answers them the way an adapter that has no conversation
// registry would: by saying so.
func (f *stubAgent) CurrentSession(ctx context.Context, conv contract.ConversationID) (agent.SessionMeta, error) {
	return agent.SessionMeta{}, fmt.Errorf("stub: no session bound to conversation %s", conv)
}

func (f *stubAgent) SetSession(ctx context.Context, conv contract.ConversationID, ref agent.SessionRef) error {
	return fmt.Errorf("stub: this stand-in cannot switch conversation %s onto %s", conv, ref)
}

func (f *stubAgent) NameSession(ctx context.Context, ref agent.SessionRef, name string) error {
	return fmt.Errorf("stub: this stand-in cannot name %s", ref)
}

func (f *stubAgent) ClearSettled(ctx context.Context, conv contract.ConversationID) (int, error) {
	return 0, fmt.Errorf("stub: this stand-in cannot clear the finished sessions of %s", conv)
}

func (f *stubAgent) SessionModel(chatID int64) (string, string) {
	return "", ""
}

func (f *stubAgent) SessionName(chatID int64) string {
	return f.sessionName
}

// namedSessions records every naming the bridge asked for (row 13.4), and sessionName is the name the stub
// reports as already held for a chat, which is what a bare /name reads back.
func (f *stubAgent) ChatSessionName(chatID int64) string { return f.sessionName }

func (f *stubAgent) NameChatSession(ctx context.Context, chatID int64, name string) (string, error) {
	f.namedSessions = append(f.namedSessions, namedSessionRecord{chatID: chatID, name: name})
	f.sessionName = name
	return name, nil
}

func (f *stubAgent) SessionTokenCount(chatID int64) int {
	return 0
}

func (f *stubAgent) SessionTokenStats(chatID int64) (int, int, int) {
	return 0, 0, 0
}

func (f *stubAgent) SetStatusLineEnabled(chatID int64, enabled bool) error {
	return nil
}

func (f *stubAgent) SetStatusLinePosition(chatID int64, element string, position string) error {
	return nil
}

func (f *stubAgent) SetStatusLineVisibility(chatID int64, element string, visible bool) error {
	if f.statusLine != nil {
		if f.statusLine.hidden == nil {
			f.statusLine.hidden = map[string]bool{}
		}
		f.statusLine.hidden[element] = !visible
	}
	return nil
}

func (f *stubAgent) StatusLineEnabled(chatID int64) bool {
	if f.statusLine == nil {
		return false
	}
	return f.statusLine.enabled
}

func (f *stubAgent) StatusLinePosition(chatID int64, element string) string {
	if f.statusLine == nil {
		return ""
	}
	if pos, ok := f.statusLine.positions[element]; ok {
		return pos
	}
	return "footer"
}

func (f *stubAgent) StatusLineVisibility(chatID int64, element string) bool {
	if f.statusLine == nil {
		return false
	}
	return !f.statusLine.hidden[element]
}

func TestBotPollOffsetPersistsAcrossRestart(t *testing.T) {
	dir := t.TempDir()
	stateFile := filepath.Join(dir, "test-pibot-state.json")
	cfg := &Settings{StateFile: stateFile, WorkingDir: "/tmp"}

	// First bot: simulate processing an update by saving an offset.
	b1 := &Bot{cfg: cfg, tg: &fakeTransport{}}
	b1.savePollOffset(12345)
	if v := b1.loadPollOffset(); v != 12345 {
		t.Fatalf("first bot loadPollOffset = %d, want 12345", v)
	}

	// Simulate a restart: a new bot loads the persisted offset.
	b2 := &Bot{cfg: cfg, tg: &fakeTransport{}}
	if v := b2.loadPollOffset(); v != 12345 {
		t.Fatalf("restart loadPollOffset = %d, want 12345", v)
	}

	// A bot with no offset file defaults to 0.
	cfg.StateFile = filepath.Join(t.TempDir(), "pibot-state-no-poll.json")
	b3 := &Bot{cfg: cfg, tg: &fakeTransport{}}
	if v := b3.loadPollOffset(); v != 0 {
		t.Fatalf("no-offset loadPollOffset = %d, want 0", v)
	}
}

func TestBufferMessageEmissionAfterTimeout(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	// The draft stream is closed here on purpose: while a draft is live the reader
	// already has the interim blocks in the one message that grows with the run, and
	// the buffer is settled instead of emitted (2026-11-03, row 12.3). This test keeps
	// the other half of the rule - with no draft in front of the chat, an expired
	// window still flushes.
	b.draftMu.Lock()
	delete(b.drafts, 100)
	b.draftMu.Unlock()

	// Simulate a quiet 31-second window that already accumulated one interim
	// block: the window started before the 30-second interval expired.
	b.bufferMu.Lock()
	if bs := b.bufferStates[100]; bs != nil {
		bs.Blocks = append(bs.Blocks, map[string]any{"type": "paragraph", "text": "buffered update"})
		bs.WindowStart = time.Now().Add(-31 * time.Second)
	}
	b.bufferMu.Unlock()

	b.emitBufferMessages(ctx)

	if len(ft.finalizes) == 0 {
		t.Fatalf("expected a buffer message via sendRichMessage, got none")
	}
	last := ft.finalizes[len(ft.finalizes)-1]
	// Interim content never notifies: only the run's final message may notify.
	if !last.disableNotif {
		t.Errorf("interim buffer messages must arrive silently (disableNotif=true), got a notifying send")
	}
	blocks := richBlocks(last.rm)
	if len(blocks) != 1 || blocks[0]["type"] != "paragraph" {
		t.Fatalf("buffer message blocks=%v want 1 paragraph block", blocks)
	}
	text, ok := blocks[0]["text"].(string)
	if !ok {
		t.Fatalf("buffer message text=%v want string", blocks[0]["text"])
	}
	if !strings.HasPrefix(text, "💬 ") {
		t.Errorf("buffer message text=%q must start with 💬 ", text)
	}
}

func TestMidRunAnswerStreaming(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "let me check"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("paragraph", "mid answer"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "checking now"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("paragraph", "final answer"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "after final answer"))
	b.StreamFinaliseHandler(ctx, 100, "final answer", "stop")

	// Drafts: start, thinking before the first answer, the draft restarted by the
	// release, thinking after the release, thinking after the second answer.
	if len(ft.drafts) != 5 {
		t.Fatalf("expected 5 drafts, got %d", len(ft.drafts))
	}
	for _, d := range ft.drafts {
		for _, blk := range richBlocks(d.rm) {
			if txt, ok := blk["text"].(string); ok && strings.HasPrefix(txt, "💬") {
				t.Fatalf("draft stream must never carry a 💬 answer block: %q", txt)
			}
		}
	}

	// finalizes: buffer(before released answer) + released answer + buffer +
	// notifying final answer.
	if len(ft.finalizes) != 4 {
		t.Fatalf("expected 4 finalizes, got %d", len(ft.finalizes))
	}
	released := richBlocks(ft.finalizes[1].rm)
	if len(released) != 1 || released[0]["type"] != "paragraph" || released[0]["text"] != "💬 mid answer" {
		t.Fatalf("released mid-run answer = %v, want single paragraph '💬 mid answer'", released)
	}
	if !ft.finalizes[1].disableNotif {
		t.Fatalf("the released mid-run answer must be silent")
	}
	final := richBlocks(ft.finalizes[3].rm)
	if len(final) != 1 || final[0]["text"] != "💬 final answer" {
		t.Fatalf("final answer message = %v", final)
	}
	if ft.finalizes[3].disableNotif {
		t.Fatalf("the final answer must notify")
	}
}

func TestMultipleMidRunAnswers(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "thinking 1"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("paragraph", "answer one"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "thinking 2"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("paragraph", "answer two"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "thinking 3"))
	b.StreamFinaliseHandler(ctx, 100, "answer two", "stop")

	var interim, notifying []string
	for _, fin := range ft.finalizes {
		for _, blk := range richBlocks(fin.rm) {
			txt, _ := blk["text"].(string)
			if !strings.HasPrefix(txt, "💬 ") {
				continue
			}
			if fin.disableNotif {
				interim = append(interim, txt)
			} else {
				notifying = append(notifying, txt)
			}
		}
	}
	if len(interim) != 1 || interim[0] != "💬 answer one" {
		t.Fatalf("interim answers = %v, want exactly [💬 answer one]", interim)
	}
	if len(notifying) != 1 || notifying[0] != "💬 answer two" {
		t.Fatalf("notifying answers = %v, want the final answer only", notifying)
	}
}

func TestNavCallbackAnswers(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{WorkingDir: "/home/user/project"}, tg: ft}
	ctx := context.Background()
	cb := &telegram.TelegramCallbackQuery{
		ID:      "cb1",
		Data:    "nav:back:start",
		Message: &telegram.TelegramMessage{ID: 1, Chat: telegram.TelegramChat{ID: 42, Type: "private"}},
		From:    &telegram.TelegramUser{ID: 1},
	}
	b.cfg.TelegramAllowedUserID = 1
	b.HandleNavCallback(ctx, cb)
	if !ft.answeredCallbackIDs["cb1"] {
		t.Fatalf("HandleNavCallback did not answer callback query cb1")
	}
}

func TestProseMidRunMessageNotDuplicated(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	ctx := context.Background()

	// Start the stream.
	b.StreamStartHandler(ctx, 100)

	// Emit a 💬 prose block: kind "paragraph" is unhandled by the switch,
	// so it hits the fallback that prefixes 💬 and streams to draft.
	proseBlock := &contract.Block{Kind: "paragraph", Text: "Lord — let me check the logs."}
	b.StreamUpdateHandler(ctx, 100, proseBlock)

	// Draft should contain the 💬 prose exactly once.
	proseDraftCount := 0
	for _, d := range ft.drafts {
		blocks := richBlocks(d.rm)
		for _, blk := range blocks {
			if blk["type"] == "paragraph" {
				if t, ok := blk["text"].(string); ok && strings.HasPrefix(t, "💬 ") {
					proseDraftCount++
				}
			}
		}
	}
	if proseDraftCount != 1 {
		t.Fatalf("expected 💬 prose in draft exactly once, got %d", proseDraftCount)
	}

	// Buffer/finalize should NOT contain the 💬 prose paragraph (it was sent
	// immediately via draft and must not be re-sent by the buffer).
	for _, fin := range ft.finalizes {
		blocks := richBlocks(fin.rm)
		for _, blk := range blocks {
			if blk["type"] == "paragraph" {
				if txt, ok := blk["text"].(string); ok && strings.HasPrefix(txt, "💬 ") {
					t.Errorf("buffer/finalize must not contain 💬 prose paragraph: %q", txt)
				}
			}
		}
	}
}

// TestSendSessionListDescribesAgentCommands was removed on 2026-11-03 with row 13.1 closed by the Master's
// choice of removal over bounding: it was the test that locked the command block onto the sessions screen
// (/compact with its description in the screen text), and that requirement no longer exists. The keyboard
// half it also held is held by TestSessionListKeyboardCarriesAgentCommands, the absence of the text half by
// TestTheSessionsScreenCarriesNoAgentCommandBlock, and sendability by
// TestTheSessionsScreenStaysSendableWhenTheAgentReportsDozensOfCommands.

// TestTheSessionsScreenCarriesNoAgentCommandControl is row 4.1 of every-menu-redrawn-in-its-message, the
// Master's word of 2026-11-14: «а через что я смогу их вызвать? Почему он не может быть просто по названию
// команды? Мне это не нравится» - and asked what should replace the door the sessions screen was, «Их тоже в
// список команд Telegram». The screen is the sessions and their navigation now. A keyboard drawn before this
// change keeps its own command controls and they still route, which is what
// TestHandleCallbackQueryAgentCommandRoutesToAgent holds.
func TestTheSessionsScreenCarriesNoAgentCommandControl(t *testing.T) {
	agentStub43 := &stubAgent{agentCommands: []agent.CommandSpec{
		{Name: "compact", Description: "Compact the session history", Kind: "core"},
		{Name: "model", Description: "Show or switch the model", Kind: "core"},
	}}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: &fakeTransport{}}
	wireAllPorts(b, agentStub43)
	kb := b.keyboard(b.sessionListRows("/home/user/go/project-x", []agent.SessionMeta{
		{Ref: agent.SessionRef("/home/user/go/project-x/20261024-120000-abcdef1234567890.jsonl"), Current: true},
		{Ref: agent.SessionRef("/home/user/go/project-x/20261024-110000-xyz987654321.jsonl"), Current: false},
	}, 1))
	rows := sessionRows(t, kb)
	if len(rows) > MaxRows {
		t.Fatalf("sessions keyboard has %d rows, the limit is %d", len(rows), MaxRows)
	}
	labels := ""
	callbacks := []string{}
	for _, row := range rows {
		for _, btn := range row {
			labels += btn.Text + "\n"
			callbacks = append(callbacks, btn.CallbackData)
		}
	}
	for _, want := range []string{"/compact", "/model"} {
		if strings.Contains(labels, want) {
			t.Fatalf("the sessions screen presents the agent command %q; the reader meets an agent command in the Telegram command menu now, not here", want)
		}
	}
	for _, cb := range callbacks {
		if strings.HasPrefix(cb, "agentcmd:") {
			t.Fatalf("the sessions screen carries a command control (%s); row 4.1 gave this screen back to the sessions", cb)
		}
	}
	if !strings.Contains(labels, "New session") {
		t.Errorf("sessions keyboard lost its New session control")
	}
	if !strings.Contains(labels, "🕐") {
		t.Errorf("sessions keyboard must still list session entries, got labels:\n%s", labels)
	}
}

// TestTheSessionsScreenPaginatesAtWhatItsOwnControlsLeaveRoomFor is row 4.2 of
// every-menu-redrawn-in-its-message: the sessions screen is a column of one-control rows - New session, the
// sessions, Prev and Next when the list runs over, Manage, Back - and what a page holds is the row budget minus
// what the screen's own controls cost. With the budget at 10 rows: seven sessions where the screen does not
// paginate, five where it pays two rows for Prev and Next. Before this change the same screen also carried a
// control per agent command, so the page shrank by however many commands the agent happened to report: 12
// commands measured 2 rows of command buttons and left 4 sessions on the page.
func TestTheSessionsScreenPaginatesAtWhatItsOwnControlsLeaveRoomFor(t *testing.T) {
	agentStub44 := &stubAgent{}
	b := &Bot{cfg: &Settings{}, tg: &fakeTransport{}}
	wireAllPorts(b, agentStub44)

	countPrefix := func(rows [][]Button, prefix string) int {
		n := 0
		for _, row := range rows {
			for _, btn := range row {
				if strings.HasPrefix(btn.CallbackData, prefix) {
					n++
				}
				_ = btn
			}
		}
		return n
	}
	fill := func(n int) []agent.SessionMeta {
		out := []agent.SessionMeta{}
		for i := 0; i < n; i++ {
			id := fmt.Sprintf("20261024-120000-s%02dabcdef1234567890", i)
			out = append(out, agent.SessionMeta{Ref: agent.SessionRef("/home/user/go/project-x/" + id + ".jsonl")})
		}
		return out
	}

	t.Logf("the sessions screen's page sizes: %d unpaginated, %d paginated, row budget %d",
		SessionsPerPageUnpaginated, SessionsPerPagePaginated, MaxRows)

	// A list that fits beside the screen's own controls is one page: New session, 7 sessions, Manage, Back.
	onePage := sessionRows(t, b.keyboard(b.sessionListRows("/home/user/go/project-x", fill(7), 1)))
	if len(onePage) > MaxRows {
		t.Fatalf("a one-page sessions screen has %d rows, the limit is %d", len(onePage), MaxRows)
	}
	if got, want := countPrefix(onePage, "nav:action:sessions:"), MaxRows-3; got != want {
		t.Errorf("a one-page sessions screen shows %d sessions, want %d: the %d-row budget less New session, Manage and Back", got, want, MaxRows)
	}
	if got := countPrefix(onePage, "nav:page:"); got != 0 {
		t.Errorf("a one-page sessions screen carries %d paging controls", got)
	}
	// Row 4.3: the project that holds this list is managed from it, and a one-page list is a session-list page.
	if got := countPrefix(onePage, "nav:forward:manage:"); got != 1 {
		t.Errorf("a one-page sessions screen carries %d Manage controls, want 1 (the project menu opens from here)", got)
	}

	// Past that, the screen pays two rows for Prev and Next out of the sessions it shows.
	twoPages := sessionRows(t, b.keyboard(b.sessionListRows("/home/user/go/project-x", fill(9), 1)))
	if len(twoPages) > MaxRows {
		t.Fatalf("a paginated sessions screen has %d rows, the limit is %d", len(twoPages), MaxRows)
	}
	if got, want := countPrefix(twoPages, "nav:action:sessions:"), MaxRows-5; got != want {
		t.Errorf("a paginated sessions screen shows %d sessions, want %d: the %d-row budget less New session, Manage, Back, Prev and Next", got, want, MaxRows)
	}
	if got := countPrefix(twoPages, "nav:page:"); got != 1 {
		t.Errorf("page 1 of a paginated sessions screen carries %d paging controls, want 1 (Next)", got)
	}
	if got := countPrefix(twoPages, "nav:forward:manage:"); got != 1 {
		t.Errorf("a paginated sessions screen carries %d Manage controls, want 1", got)
	}
	if got := countPrefix(twoPages, "agentcmd:"); got != 0 {
		t.Errorf("the sessions screen carries %d command controls; row 4.1 gave this screen back to the sessions", got)
	}
}

func TestStoppedGenerationIgnoresUnmatchedRequest(t *testing.T) {
	ft := &fakeTransport{}
	h := &stubAgent{}
	agentStub45 := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub45)
	ctx := context.Background()

	b.StreamStartHandler(ctx, 42)
	b.StreamStartHandler(ctx, 43)

	u := telegram.TelegramUpdate{
		UpdateID: 11,
		StoppedGeneration: &telegram.MessageGenerationStopped{
			Chat:    telegram.TelegramChat{ID: 888, Type: "private"},
			DraftID: 999999,
		},
	}
	if err := b.HandleUpdate(ctx, &u); err != nil {
		t.Fatalf("HandleUpdate: %v", err)
	}
	if len(h.abortedChats) != 0 {
		t.Fatalf("expected no abort for an unresolvable stop request, got %v", h.abortedChats)
	}
	if len(ft.plainSends) != 0 {
		t.Fatalf("expected no message for an unresolvable stop request, got %v", ft.plainSends)
	}
}

func TestStoppedGenerationPreservesSeenContent(t *testing.T) {
	ft := &fakeTransport{}
	h := &stubAgent{}
	agentStub46 := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub46)
	ctx := context.Background()

	b.StreamStartHandler(ctx, 42)
	b.StreamUpdateHandler(ctx, 42, streamBlockForTag("thinking", "planning the work"))
	b.StreamUpdateHandler(ctx, 42, streamBlockForTag("paragraph", "the answer so far"))
	DraftID := trackedDraftID(t, b, 42)

	u := telegram.TelegramUpdate{
		UpdateID: 12,
		StoppedGeneration: &telegram.MessageGenerationStopped{
			Chat:    telegram.TelegramChat{ID: 42, Type: "private"},
			DraftID: DraftID,
		},
	}
	if err := b.HandleUpdate(ctx, &u); err != nil {
		t.Fatalf("HandleUpdate: %v", err)
	}

	seen := ""
	for i, fin := range ft.finalizes {
		if fin.disableNotif == false {
			t.Errorf("delivery %d: content preserved from a stopped run must arrive silently", i)
		}
		seen += richFlatten(fin.rm)
	}
	for _, want := range []string{"planning the work", "the answer so far"} {
		if !strings.Contains(seen, want) {
			t.Fatalf("stopped run lost content the user had already seen: %q missing (rich sends=%d)", want, len(ft.finalizes))
		}
	}
}

func TestStoppedGenerationResolvesChatFromDraftID(t *testing.T) {
	ft := &fakeTransport{}
	h := &stubAgent{}
	agentStub47 := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub47)
	ctx := context.Background()

	b.StreamStartHandler(ctx, 42)
	b.StreamUpdateHandler(ctx, 42, streamBlockForTag("thinking", "planning the work"))
	DraftID := trackedDraftID(t, b, 42)

	u := telegram.TelegramUpdate{
		UpdateID: 10,
		StoppedGeneration: &telegram.MessageGenerationStopped{
			Chat:    telegram.TelegramChat{ID: 999, Type: "private"},
			DraftID: DraftID,
		},
	}
	if err := b.HandleUpdate(ctx, &u); err != nil {
		t.Fatalf("HandleUpdate: %v", err)
	}
	if len(h.abortedChats) != 1 || h.abortedChats[0] != 42 {
		t.Fatalf("expected the draft owner chat 42 to be aborted, got %v", h.abortedChats)
	}
	if len(ft.plainSends) != 1 || !strings.Contains(unescapeTelegram(ft.plainSends[0].text), "🛑 Stopping") {
		t.Fatalf("expected the acknowledgement in the resolved chat, got %v", ft.plainSends)
	}
}

func TestStoppedGenerationUpdateStopsRun(t *testing.T) {
	ft := &fakeTransport{}
	h := &stubAgent{}
	agentStub48 := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub48)
	ctx := context.Background()

	b.StreamStartHandler(ctx, 42)
	b.StreamUpdateHandler(ctx, 42, streamBlockForTag("thinking", "planning the work"))
	DraftID := trackedDraftID(t, b, 42)

	u := telegram.TelegramUpdate{
		UpdateID: 9,
		StoppedGeneration: &telegram.MessageGenerationStopped{
			Chat:    telegram.TelegramChat{ID: 42, Type: "private"},
			DraftID: DraftID,
		},
	}
	if err := b.HandleUpdate(ctx, &u); err != nil {
		t.Fatalf("HandleUpdate(stopped_message_generation): %v", err)
	}
	if len(h.abortedChats) != 1 || h.abortedChats[0] != 42 {
		t.Fatalf("expected the run of chat 42 to be aborted, got %v", h.abortedChats)
	}
	if len(ft.plainSends) != 1 || !strings.Contains(unescapeTelegram(ft.plainSends[0].text), "🛑 Stopping") {
		t.Fatalf("expected a stop acknowledgement, got %v", ft.plainSends)
	}
	if ft.plainSends[0].disableNotif {
		t.Errorf("the stop acknowledgement must notify the user")
	}
}

func TestStoppedRunNotifiesOnce(t *testing.T) {
	ft := &fakeTransport{}
	h := &stubAgent{}
	agentStub49 := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub49)
	ctx := context.Background()

	b.StreamStartHandler(ctx, 42)
	b.StreamUpdateHandler(ctx, 42, streamBlockForTag("paragraph", "answer before stop"))
	DraftID := trackedDraftID(t, b, 42)

	u := telegram.TelegramUpdate{
		UpdateID: 13,
		StoppedGeneration: &telegram.MessageGenerationStopped{
			Chat:    telegram.TelegramChat{ID: 42, Type: "private"},
			DraftID: DraftID,
		},
	}
	if err := b.HandleUpdate(ctx, &u); err != nil {
		t.Fatalf("HandleUpdate: %v", err)
	}
	// The engine closes the stopped run; its closing delivery must not notify.
	b.StreamFinaliseHandler(ctx, 42, "", "aborted")
	b.StreamErrorHandler(ctx, 42, "aborted by user")

	notifying := []string{}
	for _, ps := range ft.plainSends {
		if !ps.disableNotif {
			notifying = append(notifying, ps.text)
		}
	}
	if len(notifying) != 1 || !strings.Contains(unescapeTelegram(notifying[0]), "🛑 Stopping") {
		t.Fatalf("expected exactly one notifying message - the stop acknowledgement - got %v", notifying)
	}
	for i, fin := range ft.finalizes {
		if !fin.disableNotif {
			t.Errorf("rich delivery %d of a stopped run must be silent", i)
		}
	}
}

func TestStreamStartHandlerNoTypingForNonPrivateChat(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 0)
	b.StreamStartHandler(ctx, -1)

	if ft.chatActions != 0 {
		t.Fatalf("expected 0 sendChatAction calls for non-private chats, got %d", ft.chatActions)
	}
}

func TestStreamStartHandlerSetsTypingStatus(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)

	if ft.chatActions != 1 {
		t.Fatalf("expected 1 sendChatAction call, got %d", ft.chatActions)
	}
	if ft.lastChatActionChatID != 100 {
		t.Errorf("expected sendChatAction chatID 100, got %d", ft.lastChatActionChatID)
	}
	if ft.lastChatActionAction != "typing" {
		t.Errorf("expected sendChatAction action 'typing', got %q", ft.lastChatActionAction)
	}
}

// sessionRows reads the rows out of a rendered keyboard, failing the test when
// the markup is not an inline keyboard.
func sessionRows(t *testing.T, kb map[string]any) [][]Button {
	t.Helper()
	return keyboardRows(t, kb)
}

func keyboardRows(t *testing.T, kb map[string]any) [][]Button {
	t.Helper()
	rows, ok := kb["inline_keyboard"].([][]map[string]any)
	if !ok {
		t.Fatalf("expected inline keyboard markup, got %T", kb["inline_keyboard"])
	}
	out := [][]Button{}
	for _, r := range rows {
		row := []Button{}
		for _, btn := range r {
			text, _ := btn["text"].(string)
			data, _ := btn["callback_data"].(string)
			row = append(row, Button{Text: text, CallbackData: data})
		}
		out = append(out, row)
	}
	return out
}

// documentCapture records one document the transport was asked to upload: the file it reads from, the name
// it carries into the chat, the mime type it was given and the caption beside it.
type documentCapture struct {
	chatID   int64
	path     string
	filename string
	mimeType string
	caption  string
}

type plainCapture struct {
	text         string
	parseMode    string
	disableNotif bool
	markup       map[string]any
	// replyTo records the message id a plain send was offered as a reply to, 0 when it named none.
	replyTo int64
}

func richFlatten(rm map[string]any) string {
	b, err := json.Marshal(rm)
	if err != nil {
		return ""
	}
	return string(b)
}

func trackedDraftID(t *testing.T, b *Bot, chatID int64) int64 {
	t.Helper()
	b.draftMu.Lock()
	defer b.draftMu.Unlock()
	ds := b.drafts[chatID]
	if ds == nil {
		t.Fatalf("expected a tracked draft for chat %d", chatID)
	}
	id, err := strconv.ParseInt(ds.DraftID, 10, 64)
	if err != nil {
		t.Fatalf("tracked draft id %q is not numeric: %v", ds.DraftID, err)
	}
	return id
}

// chatID reads an output-bus event's conversation identity as the numeric Telegram chat
// id these fixtures key bot state by. The identities come from events the fixtures
// themselves published with a chat id, so a parse failure is a broken fixture.
func chatID(ev contract.Event) int64 {
	id, _ := chatIDOfEvent(ev)
	return id
}
