// The file the agent asked for travels to its chat. Row 3.2 of agent-sends-a-file-to-the-chat: the ask the
// agent's session wrote arrives on the output bus, and this bridge delivers the file as a document under the
// name it has on disk, with the caption the ask named; a file that went away between the ask and the delivery
// is named as gone at the chat, never sent from memory.

package telegram

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/telegram"
)

// agentFileBot stands the bridge up with a transport of its own and a chat 42 working in dir, the way the
// file listing's own tests stand it up.
func agentFileBot(t *testing.T, dir string) (*fakeTransport, *Bot) {
	t.Helper()
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, &stubAgent{lastDir: dir})
	return ft, b
}

// deliverAgentFileAsk drives one file-send event into the bridge the way the output bus delivers it.
func deliverAgentFileAsk(t *testing.T, b *Bot, path, caption string) {
	t.Helper()
	b.handleStreamEvent(context.Background(), contract.Event{
		Kind:         contract.FileSend,
		Conversation: contract.ConversationID("42"),
		File:         &contract.FileSendAsk{Path: path, Caption: caption},
	})
}

func TestAFileTheAgentAskedForArrivesInTheChat(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "alpha.txt")
	if err := os.WriteFile(path, []byte(strings.Repeat("x", 1234)), 0o644); err != nil {
		t.Fatalf("cannot write the fixture: %v", err)
	}
	ft, b := agentFileBot(t, dir)

	deliverAgentFileAsk(t, b, path, "the report")

	ft.mu.Lock()
	defer ft.mu.Unlock()
	if len(ft.sentDocuments) != 1 {
		t.Fatalf("the chat received %d document(s), want exactly 1: %v", len(ft.sentDocuments), ft.sentTexts)
	}
	got := ft.sentDocuments[0]
	if got.chatID != 42 {
		t.Fatalf("the document went to chat %d, want the asking chat 42", got.chatID)
	}
	if got.filename != "alpha.txt" {
		t.Fatalf("the document carries the name %q, want the name the file has on disk", got.filename)
	}
	if got.caption != "the report" {
		t.Fatalf("the document carries the caption %q, want the caption the ask named", got.caption)
	}
	if len(ft.sentTexts) != 0 {
		t.Fatalf("a delivered file still left words in the chat: %v", ft.sentTexts)
	}
}

// TestACaptionOverTheTransportCeilingIsRefusedBeforeAnyUpload holds row 3.3 of agent-sends-a-file-to-the-chat:
// a caption longer than the 1024 characters Telegram carries on one document caption (0-1024 characters after
// entities parsing, stated at #senddocument) is refused at the chat with both numbers in front of the reader,
// and no byte is uploaded for a document that would be refused anyway.
func TestACaptionOverTheTransportCeilingIsRefusedBeforeAnyUpload(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "alpha.txt")
	if err := os.WriteFile(path, []byte(strings.Repeat("x", 1234)), 0o644); err != nil {
		t.Fatalf("cannot write the fixture: %v", err)
	}
	ft, b := agentFileBot(t, dir)

	deliverAgentFileAsk(t, b, path, strings.Repeat("y", telegram.DocumentCaptionMaxLen+1))

	ft.mu.Lock()
	defer ft.mu.Unlock()
	if len(ft.sentDocuments) != 0 {
		t.Fatalf("a caption over the ceiling still left a document: %v", ft.sentDocuments)
	}
	if len(ft.sentTexts) != 1 {
		t.Fatalf("the chat was told %d time(s) about the refused caption, want exactly 1", len(ft.sentTexts))
	}
	want := fmt.Sprintf(Sentence(FileAgentCaptionOverBudget), "alpha.txt", telegram.DocumentCaptionMaxLen+1, telegram.DocumentCaptionMaxLen)
	if ft.sentTexts[0] != want {
		t.Fatalf("the chat was told %q, want %q", ft.sentTexts[0], want)
	}
}

// TestAFileOverTheTransportBudgetIsRefusedBeforeAnyUpload holds row 3.4 of agent-sends-a-file-to-the-chat:
// a file above the 50 MiB the transport carries is refused at the chat with the file's size and the ceiling in
// front of the reader - the same words the listing's own over-budget sends carry - and no byte is uploaded.
// The fixture is a sparse file: the budget is measured in size, and a 50-megabyte hole on disk answers the
// same question a 50-megabyte file does.
func TestAFileOverTheTransportBudgetIsRefusedBeforeAnyUpload(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "heavy.bin")
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("cannot create the fixture: %v", err)
	}
	if err := f.Truncate(telegram.DocumentSendMaxBytes + 1); err != nil {
		t.Fatalf("cannot grow the fixture: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("cannot close the fixture: %v", err)
	}
	ft, b := agentFileBot(t, dir)

	deliverAgentFileAsk(t, b, path, "")

	ft.mu.Lock()
	defer ft.mu.Unlock()
	if len(ft.sentDocuments) != 0 {
		t.Fatalf("a file over the budget still left a document: %v", ft.sentDocuments)
	}
	if len(ft.sentTexts) != 1 {
		t.Fatalf("the chat was told %d time(s) about the refused file, want exactly 1", len(ft.sentTexts))
	}
	want := fmt.Sprintf(Sentence(FileOverSendBudget), "heavy.bin", sizeInBytesWords(telegram.DocumentSendMaxBytes+1),
		sizeInBytesWords(int64(telegram.DocumentSendMaxBytes)), path)
	if ft.sentTexts[0] != want {
		t.Fatalf("the chat was told %q, want %q", ft.sentTexts[0], want)
	}
}

// TestAFileOutsideTheChatProjectDoesNotLeaveTheChat holds row 3.5 of agent-sends-a-file-to-the-chat: the
// delivery walks inside the chat's own project and no further. The ask is the agent's, but the guard is the
// bridge's - a path that resolves outside the directory this chat works in is refused with the two facts the
// reader acts on, the file's name and the project it lies outside of, and no byte leaves the machine. The
// second case is the same guard over a link: a name inside the project that points out of it is refused by
// where it resolves, not by where it was written.
func TestAFileOutsideTheChatProjectDoesNotLeaveTheChat(t *testing.T) {
	project := t.TempDir()
	outside := t.TempDir()
	path := filepath.Join(outside, "secret.txt")
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatalf("cannot write the fixture: %v", err)
	}
	ft, b := agentFileBot(t, project)

	deliverAgentFileAsk(t, b, path, "")

	ft.mu.Lock()
	if len(ft.sentDocuments) != 0 {
		ft.mu.Unlock()
		t.Fatalf("a file outside the project left the chat anyway: %v", ft.sentDocuments)
	}
	got := ft.sentTexts
	ft.mu.Unlock()
	if len(got) != 1 {
		t.Fatalf("the chat was told %d time(s) about the refused file, want exactly 1", len(got))
	}
	want := fmt.Sprintf(Sentence(FileSendOutsideProject), "secret.txt", project)
	if got[0] != want {
		t.Fatalf("the chat was told %q, want %q", got[0], want)
	}
}

func TestAFileTheAgentAskedForOutsideTheChatProjectDoesNotLeaveTheChat(t *testing.T) {
	project := t.TempDir()
	outside := t.TempDir()
	real := filepath.Join(outside, "secret.txt")
	if err := os.WriteFile(real, []byte("x"), 0o644); err != nil {
		t.Fatalf("cannot write the fixture: %v", err)
	}
	link := filepath.Join(project, "to-secret.txt")
	if err := os.Symlink(real, link); err != nil {
		t.Fatalf("cannot lay the link: %v", err)
	}
	ft, b := agentFileBot(t, project)

	deliverAgentFileAsk(t, b, link, "")

	ft.mu.Lock()
	defer ft.mu.Unlock()
	if len(ft.sentDocuments) != 0 {
		t.Fatalf("a link out of the project sent its file anyway: %v", ft.sentDocuments)
	}
	if len(ft.sentTexts) != 1 || !strings.Contains(ft.sentTexts[0], "outside the project") {
		t.Fatalf("the chat was not told the file lies outside its project: %v", ft.sentTexts)
	}
}

// TestADeliveredSendLeavesItsLineInTheJournal holds row 3.6 of agent-sends-a-file-to-the-chat: a delivered
// send reads one journal line carrying the fixture file's name and its exact byte count - the line is where a
// later reading of the machine answers what left it, so the file and the number must both be on it.
func TestADeliveredSendLeavesItsLineInTheJournal(t *testing.T) {
	dir := t.TempDir()
	body := strings.Repeat("x", 1234)
	path := filepath.Join(dir, "alpha.txt")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("cannot write the fixture: %v", err)
	}
	ft, b := agentFileBot(t, dir)

	var buf bytes.Buffer
	log.SetOutput(&buf)
	deliverAgentFileAsk(t, b, path, "the report")
	log.SetOutput(os.Stderr)

	line := buf.String()
	if !strings.Contains(line, "alpha.txt") {
		t.Fatalf("the journal of the send does not carry the file's name: %q", line)
	}
	if !strings.Contains(line, fmt.Sprintf("size=%d", len(body))) {
		t.Fatalf("the journal of the send does not carry the file's exact byte count (%d): %q", len(body), line)
	}
	if strings.Count(line, "agent file sent") != 1 {
		t.Fatalf("the send left %d journal line(s) saying it was sent, want exactly 1: %q",
			strings.Count(line, "agent file sent"), line)
	}
	_ = ft
}

func TestAFileTheAgentAskedForThatGoneAwayIsNamedAsGone(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "alpha.txt")
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatalf("cannot write the fixture: %v", err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatalf("cannot remove the fixture: %v", err)
	}
	ft, b := agentFileBot(t, dir)

	deliverAgentFileAsk(t, b, path, "the report")

	ft.mu.Lock()
	defer ft.mu.Unlock()
	if len(ft.sentDocuments) != 0 {
		t.Fatalf("a file that went away was sent anyway: %v", ft.sentDocuments)
	}
	if len(ft.sentTexts) != 1 {
		t.Fatalf("the chat was told %d time(s) about the gone file, want exactly 1", len(ft.sentTexts))
	}
	if !strings.Contains(ft.sentTexts[0], Sentence(FileAgentSendGone)) {
		t.Fatalf("the chat was told %q, which does not say the file is gone: %q", ft.sentTexts[0], Sentence(FileAgentSendGone))
	}
}
