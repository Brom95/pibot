// A chat that works in no project is told that fact. Row 2.3 of files-travel-between-the-chat-and-the-project:
// the file command does not answer it with a listing of some other directory, and does not dress the answer up
// as a screen of controls the reader cannot fill.
package telegram

import (
	"context"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/telegram"
)

// noProjectFiles sends /files for a chat whose session is bound to no project directory, and answers the text
// the chat was given. The stub agent reports no last directory, which is the state this bridge reads when it
// resolves the project of a chat.
func noProjectFiles(t *testing.T) (*fakeTransport, *Bot) {
	t.Helper()
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, &stubAgent{})

	b.handleUpdate(context.Background(), &telegram.TelegramUpdate{
		UpdateID: 1,
		Message:  &telegram.TelegramMessage{ID: 7, Chat: telegram.TelegramChat{ID: 42, Type: "private"}, Date: 7, Text: "/files"},
	})
	return ft, b
}

// TestAChatWorkingInNoProjectIsToldThatFact: the answer names the absent project, and it is not a complaint
// about a directory the bridge tried to read.
func TestAChatWorkingInNoProjectIsToldThatFact(t *testing.T) {
	ft, _ := noProjectFiles(t)
	if len(ft.sentTexts) == 0 {
		t.Fatalf("the file command reached a chat working in no project and said nothing at all")
	}
	answered := strings.Join(ft.sentTexts, "\n")
	if strings.Contains(answered, Sentence(FailedReadDirectory)) {
		t.Fatalf("a chat working in no project was answered with a filesystem complaint, %q: the bridge looked for a directory it never had, and the reader is left to guess which project he forgot to choose", answered)
	}
	if !strings.Contains(strings.ToLower(answered), "project") {
		t.Fatalf("the answer %q does not name the project that is missing, which is the one fact the reader can act on", answered)
	}
}

// TestTheNoProjectAnswerOffersNoControls: a listing of nothing is a screen of dead controls. The answer is a
// sentence, so no menu goes out with it.
func TestTheNoProjectAnswerOffersNoControls(t *testing.T) {
	ft, _ := noProjectFiles(t)
	if len(ft.finalizes) != 0 {
		t.Fatalf("the no-project answer went out as a menu with %d control row(s): a reader is shown controls that lead to a directory this chat does not work in", len(ft.finalizes))
	}
}
