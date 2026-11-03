package bot

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/pi"
	"github.com/brom/pibot/internal/telegram"
)

// Row 12.5 of layered-module-architecture. A button that carries a directory carries it whole:
// internal/ui/telegram/navigation.go builds nav:action:new:<dir>, nav:action:dir:<abs>,
// nav:action:choose:<root>, nav:action:up:<parent> and the rest by concatenating what the bridge
// handed it, and the bridge hands it live directories. Telegram publishes (core.telegram.org,
// InlineKeyboardButton.callback_data) that a button carries 1-64 bytes, and internal/telegram
// refuses a longer key only at send time — so a deep project path produces a button the reader
// sees and that answers nothing, which is the defect the row names.

// deepestWorkspace returns a real directory deeper than a button can carry: the longest nav prefix
// this project builds is "nav:action:create-newdir:" at 23 bytes, so a path past 41 bytes already
// leaves no room, and 49 bytes is what the shortest of the directory prefixes ("nav:action:new:")
// allows. The number is checked rather than assumed because the test is about this length.
func deepestWorkspace(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("the test directory cannot be read: %v", err)
	}
	deep, err := filepath.Abs(filepath.Join(root, "storage", "Projects", "personal", "very", "deep", "nested", "workspaces", "2026-11-03-layered-module-architecture"))
	if err != nil {
		t.Fatalf("the test directory cannot be resolved: %v", err)
	}
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatalf("the test directory cannot be created: %v", err)
	}
	if n := len([]byte(deep)); n <= 49 {
		t.Fatalf("the test directory is %d bytes (%q); this row is about a path past the 49 bytes a new-session button leaves room for", n, deep)
	}
	return deep
}

// keyboardCallbackData collects every callback_data a rendered keyboard carries.
func keyboardCallbackData(markup map[string]any) []string {
	rows, ok := markup["inline_keyboard"].([][]map[string]any)
	if !ok {
		return nil
	}
	keys := []string{}
	for _, row := range rows {
		for _, btn := range row {
			if data, ok := btn["callback_data"].(string); ok {
				keys = append(keys, data)
			}
		}
	}
	return keys
}

// lastMenuMarkup returns the keyboard attached to the last menu this bridge sent. The directory browser
// travels as a rich message, and this transport records a rich send's markup on the capture it kept, not
// in lastMarkup - which is the plain-send field. Reading the wrong field is what made my first version of
// this test report "the browser rendered no buttons at all": a bug in the test, not a fact about the bridge.
func lastMenuMarkup(ft *fakeTransport) map[string]any {
	ft.mu.Lock()
	defer ft.mu.Unlock()
	if len(ft.finalizes) == 0 {
		return nil
	}
	return ft.finalizes[len(ft.finalizes)-1].markup
}

// TestEveryDirectoryButtonFitsWhatAButtonCanCarry is the defect as the reader meets it: a menu
// rendered over a deep project directory hands out keys Telegram will not deliver, and nothing
// between the builder and the send refuses them, so the reader presses a button and gets nothing.
func TestEveryDirectoryButtonFitsWhatAButtonCanCarry(t *testing.T) {
	deep := deepestWorkspace(t)
	ft := &fakeTransport{}
	h := &stubAgent{
		dirs:     []string{deep},
		sessions: []pi.SessionEntry{{ID: "20261103-220000-abcdef1234567890", Path: filepath.Join(deep, "20261103-220000-abcdef1234567890.jsonl")}},
	}
	b := &Bot{cfg: &config.Config{WorkingDir: deep, TelegramProjectRoot: deep}, tg: ft}
	wireAllPorts(b, h)
	ctx := context.Background()

	rendered := map[string][]string{
		"start screen":    keyboardCallbackData(b.StartScreenKeyboard(42)),
		"project list":    keyboardCallbackData(b.keyboard(b.projectListRows(deep, []string{deep}, 1))),
		"sessions screen": keyboardCallbackData(b.sessionListKeyboard(deep, nil, 1, nil)),
	}
	if err := b.SendDirBrowser(ctx, 42, deep); err != nil {
		t.Fatalf("SendDirBrowser: %v", err)
	}
	rendered["directory browser"] = keyboardCallbackData(lastMenuMarkup(ft))

	for screen, keys := range rendered {
		if len(keys) == 0 {
			t.Fatalf("%s rendered no buttons at all", screen)
		}
		directoryKeys := 0
		for _, key := range keys {
			if !strings.HasPrefix(key, "nav:action:") {
				continue
			}
			directoryKeys++
			if err := telegram.CheckCallbackKey(key); err != nil {
				t.Errorf("%s rendered a button that cannot arrive: %v", screen, err)
			}
		}
		if directoryKeys == 0 {
			t.Fatalf("%s rendered no directory control at all: %v", screen, keys)
		}
	}
}

// TestADirectoryPressTravelsBackToTheDirectoryTheButtonWasRenderedFor is the half a fix must keep:
// the reader's press still reaches the centre as the directory the menu was built from, whatever
// the button carried in between.
func TestADirectoryPressTravelsBackToTheDirectoryTheButtonWasRenderedFor(t *testing.T) {
	deep := deepestWorkspace(t)
	ft := &fakeTransport{}
	h := &stubAgent{dirs: []string{deep}}
	b := &Bot{cfg: &config.Config{WorkingDir: deep, TelegramProjectRoot: deep}, tg: ft}
	wireAllPorts(b, h)
	b.cfg.TelegramAllowedUserID = 1
	ctx := context.Background()

	if err := b.SendDirBrowser(ctx, 42, deep); err != nil {
		t.Fatalf("SendDirBrowser: %v", err)
	}
	menuKeys := keyboardCallbackData(lastMenuMarkup(ft))
	chosen := ""
	for _, key := range menuKeys {
		if strings.HasPrefix(key, "nav:action:choose:") {
			chosen = key
		}
	}
	if chosen == "" {
		t.Fatalf("the directory browser rendered no choose control: %v", menuKeys)
	}
	if strings.Contains(chosen, deep) {
		t.Fatalf("the choose control carries the directory %q whole, which is the shape row 12.5 refuses: %q", deep, chosen)
	}

	b.HandleNavCallback(ctx, &telegram.TelegramCallbackQuery{
		ID:      "cb-choose",
		Data:    chosen,
		Message: &telegram.TelegramMessage{ID: 7, Chat: telegram.TelegramChat{ID: 42, Type: "private"}},
		From:    &telegram.TelegramUser{ID: 1},
	})
	if h.lastDir != deep {
		t.Fatalf("the press registered %q; the button was rendered from %q", h.lastDir, deep)
	}
}

// TestAPressNamingADirectoryThisInterfaceNeverRenderedIsRefusedWithItsReason is the other half of
// the same row: today the argument of a directory control is whatever the reader's client says it
// is, and a path this menu never offered is handed straight to the centre as a project. Refusing
// it is what the row names as the fix's second clause — and the refusal has to name why.
func TestAPressNamingADirectoryThisInterfaceNeverRenderedIsRefusedWithItsReason(t *testing.T) {
	deep := deepestWorkspace(t)
	ft := &fakeTransport{}
	h := &stubAgent{dirs: []string{deep}}
	b := &Bot{cfg: &config.Config{WorkingDir: deep, TelegramProjectRoot: deep}, tg: ft}
	wireAllPorts(b, h)
	b.cfg.TelegramAllowedUserID = 1
	ctx := context.Background()

	b.HandleNavCallback(ctx, &telegram.TelegramCallbackQuery{
		ID:      "cb-stray",
		Data:    "nav:action:choose:/etc",
		Message: &telegram.TelegramMessage{ID: 8, Chat: telegram.TelegramChat{ID: 42, Type: "private"}},
		From:    &telegram.TelegramUser{ID: 1},
	})

	if h.lastDir == "/etc" {
		t.Fatalf("a control this interface never rendered registered /etc as this chat's project")
	}
	told := false
	for _, text := range ft.editedTexts {
		if strings.Contains(strings.ToLower(text), "menu") {
			told = true
		}
	}
	if !told {
		t.Fatalf("the reader was told nothing about the button they pressed: edited texts %v", ft.editedTexts)
	}
}
