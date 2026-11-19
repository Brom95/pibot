// A document the reader sends gets one control under it, and that control writes the downloaded bytes into
// the project directory the chat works in. Row 4.2 of files-travel-between-the-chat-and-the-project: the bytes
// arrive in the temporary tree of the bridge, which is no use to an agent working in the project, and the
// reader is the one who decides whether a file he sent becomes part of it.
//
// The three answers the row names are measured together: the write and the directory that took it, a press
// that finds the name already standing there, and a press whose download never produced bytes.
package telegram

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/telegram"
)

// landingTransport writes real bytes where the bridge asks a document to be downloaded, and can be told to
// fail instead. The shared fakeTransport answers success without touching the disk, which is enough for the
// tests that only count calls; a landing test needs a file that exists.
type landingTransport struct {
	*fakeTransport
	// body is what the next download writes at the destination path. A nil body leaves the file unwritten.
	body []byte
	// downloadErr, when set, is what the download answers instead of writing anything.
	downloadErr error
	// downloadPaths records each destination the bridge asked for, in order.
	downloadPaths []string
}

func (l *landingTransport) DownloadFile(ctx context.Context, fileID string, destPath string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.downloadErr != nil {
		return l.downloadErr
	}
	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return err
	}
	if l.body == nil {
		return nil
	}
	l.downloadPaths = append(l.downloadPaths, destPath)
	return os.WriteFile(destPath, l.body, 0o644)
}

// landingHarness wires a bridge whose chat works in a project directory and hands it one document message.
// It answers the bridge, the transport, the project directory and the callback string of the control offered
// under that document - an empty string when no control was offered, which is where this row reads red.
func landingHarness(t *testing.T, body []byte, downloadErr error) (*Bot, *landingTransport, string, string) {
	t.Helper()
	project := t.TempDir()
	inner := &fakeTransport{}
	ft := &landingTransport{fakeTransport: inner, body: body, downloadErr: downloadErr}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp", TempDir: t.TempDir()}, tg: ft}
	wireAllPorts(b, &stubAgent{lastDir: project})

	msg := &telegram.TelegramMessage{
		ID:       7,
		Chat:     telegram.TelegramChat{ID: 42, Type: "private"},
		Date:     7,
		Caption:  "take a look",
		Document: &telegram.TelegramDocument{FileID: "DocLanding1", FileName: "report.pdf", MimeType: "application/pdf"},
	}
	b.Extract(context.Background(), msg)

	return b, ft, project, landingControl(ft)
}

// landingControl pulls the one file-put callback string out of what the bridge sent, so a test presses the
// control the bridge actually offered rather than one the test invented.
func landingControl(ft *landingTransport) string {
	ft.mu.Lock()
	defer ft.mu.Unlock()
	for _, p := range ft.plainSends {
		if p.markup == nil {
			continue
		}
		rows, _ := p.markup["inline_keyboard"].([][]map[string]any)
		for _, row := range rows {
			for _, button := range row {
				if data, ok := button["callback_data"].(string); ok && strings.HasPrefix(data, "nav:action:fileput:") {
					return data
				}
			}
		}
	}
	return ""
}

// pressLanding presses that control, and fails the test when the chat was never answered.
func pressLanding(t *testing.T, b *Bot, ft *landingTransport, data string) {
	t.Helper()
	if data == "" {
		t.Fatalf("the bridge offered no control to press under the document")
	}
	ft.mu.Lock()
	before := len(ft.editedTexts)
	ft.mu.Unlock()

	cb := &telegram.TelegramCallbackQuery{
		ID:      "landcb",
		From:    &telegram.TelegramUser{ID: 7},
		Message: &telegram.TelegramMessage{ID: 108, Chat: telegram.TelegramChat{ID: 42, Type: "private"}, Date: 108},
		Data:    data,
	}
	if err := b.HandleCallbackQuery(context.Background(), cb); err != nil {
		t.Fatalf("press %s: %v", data, err)
	}

	ft.mu.Lock()
	later := len(ft.editedTexts)
	ft.mu.Unlock()
	if later == before {
		t.Fatalf("the chat was never told what happened to the press %s", data)
	}
}

// TestTheLandingControlWritesTheDocumentIntoTheProject: the bytes land under the name the sender wrote, and
// the chat is told which directory took them.
func TestTheLandingControlWritesTheDocumentIntoTheProject(t *testing.T) {
	b, ft, project, data := landingHarness(t, []byte("quarterly figures"), nil)

	pressLanding(t, b, ft, data)

	got, err := os.ReadFile(filepath.Join(project, "report.pdf"))
	if err != nil {
		t.Fatalf("the project directory %s holds no report.pdf after the press: %v. The download went to %v, inside the temporary tree of the bridge, and an agent working in %s never sees it.", project, err, ft.downloadPaths, project)
	}
	if string(got) != "quarterly figures" {
		t.Fatalf("the project copy holds %q, want the bytes the reader sent", string(got))
	}
	ft.mu.Lock()
	answer := strings.Join(ft.editedTexts, "\n")
	ft.mu.Unlock()
	if !strings.Contains(answer, project) {
		t.Fatalf("the chat was told %q, which does not name the directory that took the file (%s)", answer, project)
	}
}

// TestASecondPressWithTheNameStandingRefusesAndNamesIt: a file the project already holds is not replaced.
func TestASecondPressWithTheNameStandingRefusesAndNamesIt(t *testing.T) {
	b, ft, project, data := landingHarness(t, []byte("quarterly figures"), nil)

	pressLanding(t, b, ft, data)
	first, err := os.ReadFile(filepath.Join(project, "report.pdf"))
	if err != nil {
		t.Fatalf("setup: the first press left no report.pdf in %s: %v", project, err)
	}

	ft.body = []byte("a different document with the same name")
	pressLanding(t, b, ft, data)

	second, _ := os.ReadFile(filepath.Join(project, "report.pdf"))
	if string(second) != string(first) {
		t.Fatalf("the second press replaced what the project holds: it now reads %q, want the first bytes %q untouched", string(second), string(first))
	}
	ft.mu.Lock()
	answers := append([]string(nil), ft.editedTexts...)
	ft.mu.Unlock()
	// The answer the bridge chose is the one that names a name already standing in the project, and that
	// sentence carries both the name and the directory it stands in - which is what the row asks a refusal of
	// this kind to say.
	want := fmt.Sprintf(Sentence(FileLandingTaken), "report.pdf", project)
	if got := answers[len(answers)-1]; got != want {
		t.Fatalf("the second press was answered %q, want the taken-name refusal %q", got, want)
	}
	if !strings.Contains(want, "report.pdf") || !strings.Contains(want, project) {
		t.Fatalf("the sentence the refusal is built from does not name both the standing name and the directory: %q", want)
	}
}

// TestAPressWhoseDownloadFailedRefusesWithThatReason: the offer stands even when no bytes arrived, and the
// press says why instead of writing a file of no bytes.
func TestAPressWhoseDownloadFailedRefusesWithThatReason(t *testing.T) {
	reason := errors.New("getFile answered no file path")
	b, ft, project, data := landingHarness(t, nil, reason)

	if data == "" {
		t.Fatalf("a document whose download failed was offered no control at all, so the reader holds a file he cannot place and has no word about why")
	}
	pressLanding(t, b, ft, data)

	if _, err := os.Stat(filepath.Join(project, "report.pdf")); err == nil {
		t.Fatalf("the press wrote report.pdf into %s although the download never produced bytes: half a file is worse than none", project)
	}
	ft.mu.Lock()
	answer := strings.Join(ft.editedTexts, "\n")
	ft.mu.Unlock()
	if !strings.Contains(answer, "no file path") {
		t.Fatalf("the refusal was %q, which does not carry the reason the transport gave (no file path)", answer)
	}
}
