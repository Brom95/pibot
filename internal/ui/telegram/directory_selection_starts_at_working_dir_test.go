// Rows 1.1 and 1.2 of the-new-project-directory-selection-starts-at-working-dir. The reader's words of
// 2026-12-10: «the directory choice of a new project must start from the pibot's working directory», and his word
// on the fate of the setting: «we bind it to the workingDir».
// The selection stands over the working directory the bridge works in: the project list names it as the root
// new projects are browsed from, the picker the Add project press opens stands over it, and the new-directory
// handlers and the redraw root leave it the same way.
package telegram

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/telegram"
)

// TestTheSelectionStartsAtTheWorkingDir reads the two screens of the selection back: the project list names
// the working directory as the root new projects are browsed from, and the picker the Add project press opens
// stands over it.
func TestTheSelectionStartsAtTheWorkingDir(t *testing.T) {
	workDir := t.TempDir()
	if err := os.Mkdir(filepath.Join(workDir, "inner"), 0o755); err != nil {
		t.Fatalf("cannot make the fixture: %v", err)
	}
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{WorkingDir: workDir, TelegramAllowedUserID: 7}, tg: ft}
	wireAllPorts(b, &stubAgent{lastDir: workDir, dirs: []string{filepath.Join(workDir, "inner")}})

	// The project list browses from the working directory and names it on its body.
	if err := b.SendProjectList(context.Background(), 42, "", 1, nil); err != nil {
		t.Fatalf("the projects screen failed: %v", err)
	}
	body := lastRichSendBody(t, ft)
	if !strings.Contains(body, workDir) {
		t.Fatalf("the projects screen browsing from %q says %q, which does not name the working directory", workDir, body)
	}

	// The Add project press opens the picker over the working directory.
	rows := sentListingKeyboard(t, ft)
	data, ok := controlForEntry(t, rows, b, workDir)
	if !ok {
		t.Fatalf("the projects screen over %q offers no control that carries the working directory", workDir)
	}
	if err := pressListing(b, data); err != nil {
		t.Fatalf("the Add project press failed: %v", err)
	}
	body = lastRichEditBody(t, ft)
	if !strings.Contains(body, workDir) {
		t.Fatalf("the picker the Add project press opened says %q, which does not stand over the working directory %q", body, workDir)
	}
}

// TestTheHandlersAndTheRedrawRootStandOverTheWorkingDir is the binding's other end: the new-directory handlers
// and the redraw root leave the picker on the working directory in place of the retired setting.
func TestTheHandlersAndTheRedrawRootStandOverTheWorkingDir(t *testing.T) {
	workDir := t.TempDir()
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{WorkingDir: workDir, TelegramAllowedUserID: 7}, tg: ft, pendingDirName: map[int64]string{}}
	wireAllPorts(b, &stubAgent{lastDir: workDir})

	// The redraw root - the root the project browser is redrawn over after a back or a confirmed deletion - is
	// the working directory.
	if got := b.projectRoot(); got != workDir {
		t.Fatalf("projectRoot() = %q, want the working directory %q", got, workDir)
	}

	// A new project folder made with no parent named is made under the working directory.
	cb := &telegram.TelegramCallbackQuery{
		ID:      "1",
		Data:    "nav:action:newfolder:0",
		From:    &telegram.TelegramUser{ID: 7},
		Message: &telegram.TelegramMessage{ID: 9, Chat: telegram.TelegramChat{ID: 42, Type: "private"}, Date: 9},
	}
	if err := b.HandleNewFolderCallback(context.Background(), cb, ""); err != nil {
		t.Fatalf("the new folder handler failed: %v", err)
	}
	assertProjectFolders(t, workDir, 1)

	// A new directory asked for with no parent named waits for its name under the working directory.
	if err := b.HandleCreateNewDirCallback(context.Background(), cb, ""); err != nil {
		t.Fatalf("the new directory handler failed: %v", err)
	}
	b.pendingDirMu.Lock()
	pending := b.pendingDirName[42]
	b.pendingDirMu.Unlock()
	if pending != workDir {
		t.Fatalf("the pending new directory stands over %q, want the working directory %q", pending, workDir)
	}
}

// assertProjectFolders counts the project folders a directory holds.
func assertProjectFolders(t *testing.T, dir string, want int) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("cannot read %q: %v", dir, err)
	}
	got := 0
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), "project-") {
			got++
		}
	}
	if got != want {
		t.Fatalf("%q holds %d project folder(s), want %d", dir, got, want)
	}
}
