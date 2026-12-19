// A file control leads inside the project the chat works in, and nowhere else. Row 3.3 of
// files-travel-between-the-chat-and-the-project: a link that points out of the listed directory is not offered
// as sendable, and a key handed to one chat is refused when another chat presses it. The reason is the same for
// both: the control is the reader's request, and a request that names a file outside the project he chose is
// not a request he made.
package telegram

import (
	"bytes"
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/telegram"
)

// linkFixture makes a project directory holding one real file, one symlink to a file outside it, and one
// symlink to a directory outside it. The outside halves live in a sibling temporary directory, so they are
// genuinely outside the listed root rather than merely named oddly.
func linkFixture(t *testing.T) (project, outside string) {
	t.Helper()
	project = t.TempDir()
	outside = t.TempDir()
	writeFile(t, filepath.Join(project, "inside.txt"), "inside the project")
	writeFile(t, filepath.Join(outside, "secret.txt"), "outside the project")
	if err := os.Mkdir(filepath.Join(outside, "secretdir"), 0o755); err != nil {
		t.Fatalf("cannot make the outside directory: %v", err)
	}
	if err := os.Symlink(filepath.Join(outside, "secret.txt"), filepath.Join(project, "escape.txt")); err != nil {
		t.Fatalf("cannot link out of the project: %v", err)
	}
	if err := os.Symlink(filepath.Join(outside, "secretdir"), filepath.Join(project, "outlink")); err != nil {
		t.Fatalf("cannot link a directory out of the project: %v", err)
	}
	return project, outside
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("cannot write %q: %v", path, err)
	}
}

// TestALinkOutOfTheProjectIsNotOfferedAsSendable: a file link out of the project carries no sendable control and
// is named in the journal, because the send would refuse it. A directory link out of the project is offered as a
// navigable control - the reader's tap «through any links» of 2026-12-09 lets navigation work through links leading
// outside the project, while the ban on sending files out of the project stays.
func TestALinkOutOfTheProjectIsNotOfferedAsSendable(t *testing.T) {
	project, _ := linkFixture(t)
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	stub := &stubAgent{lastDir: project}
	wireAllPorts(b, stub)

	var buf bytes.Buffer
	log.SetOutput(&buf)
	b.handleUpdate(context.Background(), &telegram.TelegramUpdate{
		UpdateID: 1,
		Message:  &telegram.TelegramMessage{ID: 7, Chat: telegram.TelegramChat{ID: 42, Type: "private"}, Date: 7, Text: "/files"},
	})
	log.SetOutput(os.Stderr)

	rows := sentListingKeyboard(t, ft)
	recorded := buf.String()

	// The file link out of the project carries no sendable control: the send would refuse it, so offering it would
	// be a control the bridge will not honour. The journal names it, so a reader who expected that file and was not
	// given a control for it has something to read back.
	if _, ok := controlForEntry(t, rows, b, filepath.Join(project, "escape.txt")); ok {
		t.Errorf("the listing offered %q as sendable, which is a file link out of the project %q: the send would refuse it, so a control for it is a request the bridge will not honour", "escape.txt", project)
	}
	if !strings.Contains(recorded, "escape.txt") {
		t.Errorf("the journal does not name the entry %q it refused to offer: %q", "escape.txt", recorded)
	}

	// The directory link out of the project is offered as a navigable control: pressing it walks into where the link
	// leads, which the reader's tap «through any links» asks for. It is navigable, not sendable - the send of a file
	// out of the project is still refused.
	data, ok := controlForEntry(t, rows, b, filepath.Join(project, "outlink"))
	if !ok {
		t.Errorf("the listing offers no control for the directory link out of the project %q: the reader asked that navigation work through links leading outside the project, labels %v", "outlink", buttonLabels(rows))
	} else if !strings.HasPrefix(data, "nav:action:files:") {
		t.Errorf("the directory link out of the project %q carries no directory control (%q), so pressing it asks to send a directory rather than walk into it", "outlink", data)
	}
}

// TestAFileKeyHandedToOneChatIsRefusedFromAnother: the key was issued while listing one chat's project, and a
// second chat working in a different project presses the same payload. Nothing is uploaded, and the answer says
// the file is not in this chat's project.
func TestAFileKeyHandedToOneChatIsRefusedFromAnother(t *testing.T) {
	projectA, projectB := t.TempDir(), t.TempDir()
	writeFile(t, filepath.Join(projectA, "a-only.txt"), "only in project A")
	writeFile(t, filepath.Join(projectB, "b-only.txt"), "only in project B")

	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	stub := &stubAgent{lastDir: projectA}
	wireAllPorts(b, stub)

	b.handleUpdate(context.Background(), &telegram.TelegramUpdate{
		UpdateID: 1,
		Message:  &telegram.TelegramMessage{ID: 7, Chat: telegram.TelegramChat{ID: 42, Type: "private"}, Date: 7, Text: "/files"},
	})
	data := ""
	for _, row := range sentListingKeyboard(t, ft) {
		for _, button := range row {
			cb, ok := button["callback_data"].(string)
			if ok && strings.HasPrefix(cb, "nav:action:file:") {
				data = cb
			}
		}
	}
	if data == "" {
		t.Fatalf("the listing of project A carried no file control to replay")
	}

	// The second chat works in another project and presses the payload it was not shown.
	stub.lastDir = projectB
	cb := &telegram.TelegramCallbackQuery{
		ID:      "21",
		Data:    data,
		From:    &telegram.TelegramUser{ID: 7},
		Message: &telegram.TelegramMessage{ID: 12, Chat: telegram.TelegramChat{ID: 43, Type: "private"}, Date: 12},
	}
	var buf bytes.Buffer
	log.SetOutput(&buf)
	if err := b.HandleCallbackQuery(context.Background(), cb); err != nil {
		t.Fatalf("the second chat's press failed: %v", err)
	}
	log.SetOutput(os.Stderr)

	ft.mu.Lock()
	sent := append([]documentCapture{}, ft.sentDocuments...)
	ft.mu.Unlock()
	if len(sent) != 0 {
		t.Fatalf("a key issued while listing %q uploaded %q for a chat working in %q: the file of one project came into another project's chat", projectA, sent[0].path, projectB)
	}
	recorded := buf.String()
	if !strings.Contains(recorded, "outside") {
		t.Fatalf("the journal of the refused replay does not say the file lies outside the project of that chat: %q", recorded)
	}
}

// TestTheContainmentRefusalNamesTheLimitTheFileAndTheProject covers the half of files-names-the-limit-that-bites
// the containment refusal left unsaid: the sentence said only that the file was outside, so the reader could not
// tell which file, outside of which project, or what to do about it. The facts the answer owes are the limit by
// what it is, the file with its name, and the project it lies outside of - and the journal carries the same three.
func TestTheContainmentRefusalNamesTheLimitTheFileAndTheProject(t *testing.T) {
	projectA, projectB := t.TempDir(), t.TempDir()
	writeFile(t, filepath.Join(projectA, "a-only.txt"), "only in project A")
	writeFile(t, filepath.Join(projectB, "b-only.txt"), "only in project B")

	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	stub := &stubAgent{lastDir: projectA}
	wireAllPorts(b, stub)

	b.handleUpdate(context.Background(), &telegram.TelegramUpdate{
		UpdateID: 1,
		Message:  &telegram.TelegramMessage{ID: 7, Chat: telegram.TelegramChat{ID: 42, Type: "private"}, Date: 7, Text: "/files"},
	})
	data := ""
	for _, row := range sentListingKeyboard(t, ft) {
		for _, button := range row {
			cb, ok := button["callback_data"].(string)
			if ok && strings.HasPrefix(cb, "nav:action:file:") {
				data = cb
			}
		}
	}
	if data == "" {
		t.Fatalf("the listing of project A carried no file control to replay")
	}

	// A chat working in another project presses the control it was never shown.
	stub.lastDir = projectB
	ft.mu.Lock()
	ft.editedTexts = nil
	ft.mu.Unlock()
	cb := &telegram.TelegramCallbackQuery{
		ID:      "22",
		Data:    data,
		From:    &telegram.TelegramUser{ID: 7},
		Message: &telegram.TelegramMessage{ID: 13, Chat: telegram.TelegramChat{ID: 43, Type: "private"}, Date: 13},
	}
	var buf bytes.Buffer
	log.SetOutput(&buf)
	if err := b.HandleCallbackQuery(context.Background(), cb); err != nil {
		t.Fatalf("the second chat's press failed: %v", err)
	}
	log.SetOutput(os.Stderr)

	ft.mu.Lock()
	edits := append([]string{}, ft.editedTexts...)
	ft.mu.Unlock()
	answered := strings.Join(edits, "\n")
	t.Logf("the containment refusal the reader was given: %s", answered)
	if !strings.Contains(answered, "a-only.txt") {
		t.Fatalf("the containment refusal does not name the file it refused: it reads %q, and a reader with two projects cannot tell which file the bridge turned down", answered)
	}
	if !strings.Contains(answered, projectB) {
		t.Fatalf("the containment refusal does not name the project the file lies outside of (%q), so it names the limit without naming what the limit is about: it reads %q", projectB, answered)
	}
	recorded := buf.String()
	if !strings.Contains(recorded, "a-only.txt") || !strings.Contains(recorded, projectB) {
		t.Fatalf("the journal records a containment refusal that a later reading cannot place: %q", recorded)
	}
}
