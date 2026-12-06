// A name the sender wrote becomes one file name, or it is refused. Row 4.3 of
// files-travel-between-the-chat-and-the-project: the text in a document file_name arrives as written, and a
// name carrying a separator, or naming a directory rather than a file, is not a name the project directory can
// hold. What the bridge refuses has to be said back in the words of the refusal, because the refused text is
// the reader own.
package telegram

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/telegram"
)

// landWithName downloads one document whose sender wrote the given name, presses the control offered under it,
// and answers what the bridge said.
func landWithName(t *testing.T, written string) (*landingTransport, string, string) {
	t.Helper()
	project := t.TempDir()
	inner := &fakeTransport{}
	ft := &landingTransport{fakeTransport: inner, body: []byte("the bytes of the document")}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp", TempDir: t.TempDir()}, tg: ft}
	wireAllPorts(b, &stubAgent{lastDir: project})

	b.Extract(context.Background(), &telegram.TelegramMessage{
		ID:       9,
		Chat:     telegram.TelegramChat{ID: 42, Type: "private"},
		Date:     9,
		Text:     "put this where I can read it",
		Document: &telegram.TelegramDocument{FileID: "DocName1", FileName: written, MimeType: "text/plain"},
	})
	pressLanding(t, b, ft, landingControl(ft))

	ft.mu.Lock()
	defer ft.mu.Unlock()
	return ft, project, strings.Join(ft.editedTexts, " | ")
}

// TestANameWrittenWithASeparatorLandsAsItsLastElement: a file_name of a/b.txt is one name to the reader, and
// the project directory is not asked to grow a subdirectory to hold it.
func TestANameWrittenWithASeparatorLandsAsItsLastElement(t *testing.T) {
	_, project, answer := landWithName(t, "a/b.txt")

	_, err := os.ReadFile(filepath.Join(project, "b.txt"))
	if err != nil {
		t.Fatalf("the name a/b.txt did not land as b.txt directly in %s: %v. The answer the chat got was %q.", project, err, answer)
	}
	if _, dirErr := os.Stat(filepath.Join(project, "a")); dirErr == nil {
		t.Fatalf("the name a/b.txt made the project directory %s grow a subdirectory a: one file_name became two path elements", project)
	}
}

// TestANamingADirectoryIsRefusedWithItsOwnWords: the three names that describe no file at all are refused, and
// each answer carries the name as it was written.
func TestANamingADirectoryIsRefusedWithItsOwnWords(t *testing.T) {
	for _, written := range []string{"..", ".", ""} {
		_, project, answer := landWithName(t, written)

		want := fmt.Sprintf(Sentence(FileLandingNoUsableName), written)
		if answer != want {
			t.Fatalf("the name %q was answered %q, want the refusal that says this name is no file name: %q", written, answer, want)
		}
		entries, readErr := os.ReadDir(project)
		if readErr != nil {
			t.Fatalf("the project directory %s cannot be read back: %v", project, readErr)
		}
		if len(entries) != 0 {
			t.Fatalf("the refused name %q left %d entries in the project directory %s: %v", written, len(entries), project, entries)
		}
	}
}

// TestNoNameWritesOutsideTheProject: a file_name that reaches for another directory is answered one element
// inside the project the chat works in, and the directory it reached for keeps its own bytes. The names here are
// spelled against a real neighbouring directory, so a guard that only looks like it works would leave that
// directory changed.
func TestNoNameWritesOutsideTheProject(t *testing.T) {
	neighbour := t.TempDir()
	victim := filepath.Join(neighbour, "victim.txt")
	if err := os.WriteFile(victim, []byte("the bytes of another directory"), 0o644); err != nil {
		t.Fatalf("cannot write the neighbouring file: %v", err)
	}

	for _, written := range []string{"../../victim.txt", "../victim.txt", "sub/victim.txt"} {
		ft, project, answer := landWithName(t, written)

		kept, readErr := os.ReadFile(victim)
		if readErr != nil || string(kept) != "the bytes of another directory" {
			t.Fatalf("the name %q reached into %s: the file there reads %q (read error %v)", written, neighbour, string(kept), readErr)
		}
		entries, dirErr := os.ReadDir(project)
		if dirErr != nil {
			t.Fatalf("the project directory %s cannot be read back: %v", project, dirErr)
		}
		if len(entries) != 1 || entries[0].Name() != "victim.txt" || entries[0].IsDir() {
			t.Fatalf("the name %q left %v in the project directory %s, want one file named victim.txt: the answer was %q", written, namesOf(entries), project, answer)
		}
		landed, landErr := os.ReadFile(filepath.Join(project, "victim.txt"))
		if landErr != nil || string(landed) != "the bytes of the document" {
			t.Fatalf("the name %q did not land the sent bytes as one file in %s: %q (read error %v)", written, project, string(landed), landErr)
		}
		if len(ft.downloadPaths) == 0 {
			t.Fatalf("the press of %q never asked the transport for the document", written)
		}
	}
}

// namesOf spells the entries of a project directory out for a failure message, so a reader of the failure can
// see what the bridge actually left behind.
func namesOf(entries []os.DirEntry) []string {
	out := make([]string, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() {
			name += "/"
		}
		out = append(out, name)
	}
	return out
}
