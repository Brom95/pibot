// Row 1.1 of the-directory-picker-walks-deeper-and-names-where-it-is. The reader's word of 2026-11-20:
// «нет возможности уйти глубоко. На уровне вложенности два предлагается только создание сессии».
// Today HandleNavAction case "dir" (internal/ui/telegram/bot.go) resolves a directory key, registers that
// directory as the chat's project and draws its session list, so the picker is one press deep and the screen it
// lands on offers a new session and nothing else. The row asks for the press to walk: the picker is drawn over
// the directory, and making a project stays the control that already names the directory the screen stands in.
package telegram

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// pickerNestedFixture makes root/inner/deep and answers the three directory paths.
func pickerNestedFixture(t *testing.T) (string, string, string) {
	t.Helper()
	root := t.TempDir()
	inner := filepath.Join(root, "inner")
	deep := filepath.Join(inner, "deep")
	for _, dir := range []string{inner, deep} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("cannot make the fixture: %v", err)
		}
	}
	return root, inner, deep
}

// pickerOwnRows answers the labels every screen of the project picker carries: make a project of the directory it
// stands in, make a new directory, go up to the parent, back to the projects list. It answers the ones that are
// absent, so a screen that lost one of its own controls is named by which one.
func pickerOwnRows(t *testing.T, labels []string) []string {
	t.Helper()
	want := []string{Sentence(DirChoose), Sentence(DirCreate), Sentence(DirUp), Sentence(BackShort)}
	missing := []string{}
	for _, label := range want {
		found := false
		for _, have := range labels {
			if have == label {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, label)
		}
	}
	return missing
}

// choosePressFor answers the control that makes a project of dir: the choose control carrying the key the bridge
// issued for that directory.
func choosePressFor(t *testing.T, rows [][]map[string]any, b *Bot, dir string) (string, bool) {
	t.Helper()
	prefix := ChooseDirActionCallback("")
	for _, row := range rows {
		for _, button := range row {
			data, ok := button["callback_data"].(string)
			if !ok || !strings.HasPrefix(data, prefix) {
				continue
			}
			key := callbackKey(data)
			if key == "" {
				continue
			}
			if got, ok := b.dirKeys().Resolve(key); ok && filepath.Clean(got) == filepath.Clean(dir) {
				return data, true
			}
		}
	}
	return "", false
}

// sessionControlsAnswered names the controls of a session screen - start a session, make a new one - that a
// directory press must not answer with. They are read from the callback grammar, not from a label, because a
// label is wording the chat language can move.
func sessionControlsAnswered(rows [][]map[string]any) []string {
	out := []string{}
	for _, row := range rows {
		for _, button := range row {
			data, ok := button["callback_data"].(string)
			if !ok {
				continue
			}
			if strings.HasPrefix(data, "nav:action:new:") || strings.HasPrefix(data, "nav:action:sessions:") {
				label, _ := button["text"].(string)
				out = append(out, data+" "+label)
			}
		}
	}
	return out
}

// TestAPressOnADirectoryControlOfThePickerDrawsThePickerOverIt is the row's first half: the press continues the
// walk. The screen drawn after it is the picker over that directory - its own four controls, the subdirectories
// of the directory listed - and not a session list.
func TestAPressOnADirectoryControlOfThePickerDrawsThePickerOverIt(t *testing.T) {
	root, inner, _ := pickerNestedFixture(t)
	b, ft := listingBot(t, root)

	if err := b.SendDirBrowser(context.Background(), 42, root, nil); err != nil {
		t.Fatalf("the picker failed: %v", err)
	}
	rows := sentListingKeyboard(t, ft)
	data, ok := controlForEntry(t, rows, b, inner)
	if !ok {
		t.Fatalf("the picker offered no control for %q", inner)
	}
	if err := pressListing(b, data); err != nil {
		t.Fatalf("the press on the directory control failed: %v", err)
	}

	walked := pressedListingKeyboard(t, ft)
	entries := directoryOrder(t, walked, b, "dir")
	if strings.Join(entries, ",") != "deep" {
		t.Fatalf("the press on %q drew a screen listing %q instead of the picker over that directory, whose only subdirectory is deep", filepath.Base(inner), strings.Join(entries, ","))
	}
	if missing := pickerOwnRows(t, buttonLabels(walked)); len(missing) > 0 {
		t.Fatalf("the picker drawn over %q lost its own controls: missing %q", filepath.Base(inner), strings.Join(missing, ", "))
	}
	if answered := sessionControlsAnswered(walked); len(answered) > 0 {
		t.Fatalf("the press on a directory control answered with a session screen instead of the walk: %q", strings.Join(answered, " | "))
	}
}

// TestThePickerWalksToADeepDirectoryAndTheChooseControlRegistersIt is the reader's reach: a directory at any
// depth is arrived at by pressing directory controls, and the control that makes a project registers the
// directory the walk ended on.
func TestThePickerWalksToADeepDirectoryAndTheChooseControlRegistersIt(t *testing.T) {
	root, inner, deep := pickerNestedFixture(t)
	b, ft := listingBot(t, root)

	if err := b.SendDirBrowser(context.Background(), 42, root, nil); err != nil {
		t.Fatalf("the picker failed: %v", err)
	}
	currentRows := sentListingKeyboard(t, ft)
	for _, want := range []string{inner, deep} {
		data, ok := controlForEntry(t, currentRows, b, want)
		if !ok {
			t.Fatalf("the picker offers no control for %q: entries on this screen %q", want, strings.Join(directoryOrder(t, currentRows, b, "dir"), ","))
		}
		if err := pressListing(b, data); err != nil {
			t.Fatalf("the press into %q failed: %v", filepath.Base(want), err)
		}
		currentRows = pressedListingKeyboard(t, ft)
		if answered := sessionControlsAnswered(currentRows); len(answered) > 0 {
			t.Fatalf("the walk stopped at %q and answered with a session screen: %q", filepath.Base(want), strings.Join(answered, " | "))
		}
	}

	register, ok := choosePressFor(t, currentRows, b, deep)
	if !ok {
		t.Fatalf("the picker drawn over %q offers no control that makes a project of it: labels %q", deep, strings.Join(buttonLabels(currentRows), " | "))
	}
	if got := b.CurrentProject(42); got != "" && filepath.Clean(got) != filepath.Clean(root) {
		t.Fatalf("walking the picker moved the chat's project to %q before any control that makes a project was pressed", got)
	}
	if err := pressListing(b, register); err != nil {
		t.Fatalf("the press that makes a project failed: %v", err)
	}
	if got := b.CurrentProject(42); filepath.Clean(got) != filepath.Clean(deep) {
		t.Fatalf("the control that makes a project of %q registered %q instead", deep, got)
	}
}

// TestADirectoryControlOfThePickerRegistersNothingOnTheWay keeps the walk free of the side effect the reader is
// walking through: a directory control names a directory to open, not a project to register.
func TestADirectoryControlOfThePickerRegistersNothingOnTheWay(t *testing.T) {
	root, inner, _ := pickerNestedFixture(t)
	b, ft := listingBot(t, root)
	before := b.CurrentProject(42)

	if err := b.SendDirBrowser(context.Background(), 42, root, nil); err != nil {
		t.Fatalf("the picker failed: %v", err)
	}
	data, ok := controlForEntry(t, sentListingKeyboard(t, ft), b, inner)
	if !ok {
		t.Fatalf("the picker offered no control for %q", inner)
	}
	if err := pressListing(b, data); err != nil {
		t.Fatalf("the press on the directory control failed: %v", err)
	}
	if after := b.CurrentProject(42); filepath.Clean(after) != filepath.Clean(before) {
		t.Fatalf("a press on the directory control moved the chat's project from %q to %q; only the control that makes a project may do that", before, after)
	}
}
