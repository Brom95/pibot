package telegram

// Row 6.19 of the-bridge-says-everything-in-english-and-says-less-on-a-restart, at the interface door. The
// measured pair of 2026-12-04 (two sendRichMessage calls of one run for chat 123456789) is invisible in the
// journal as content: bot: send chat names the chat, the method, the notify flag and the outcome, and never
// a word of what went out, so a reader cannot tell a sentence sent twice from two sentences sent once. The
// send record now names what it carried - how many characters the reader was shown, the leading words of
// them, and a stamp over the whole - and the stamp is what makes the duplication question answerable.

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func sendContentSha(t *testing.T, line string) string {
	t.Helper()
	m := regexp.MustCompile("sha=([0-9a-f]+)").FindStringSubmatch(line)
	if m == nil {
		t.Fatalf("the send record names no content stamp: %q", line)
	}
	return m[1]
}

// TestTheInterfaceSendRecordNamesWhatTheReaderWasShown guards the send record at the interface door: it names
// the characters the reader was shown, the leading words of them, and a stamp over the whole, so a duplication
// is answerable at the door. It stands apart from the transport client's journal, guarded in
// internal/telegram/send_content_journal_test.go.
func TestTheInterfaceSendRecordNamesWhatTheReaderWasShown(t *testing.T) {
	t.Run("a rich send names the words the reader was shown", func(t *testing.T) {
		b, _, ctx := newRefusalBot(t, 91)
		logged := captureJournal(t)

		blocks := []map[string]any{{"type": "paragraph", "text": "the interim text this run streamed"}}
		if _, err := b.sendRichContent(ctx, 91, blocks, false, false, 0); err != nil {
			t.Fatalf("the send was refused: %v", err)
		}
		line := lineWith(t, logged, "bot: send chat 91 method=sendRichMessage notify=false outcome=taken")
		want := countRichPayloadChars(blocks)
		if !strings.Contains(line, fmt.Sprintf("chars=%d", want)) {
			t.Fatalf("the send record is %q, want it to name the %d characters the reader was shown", line, want)
		}
		if !strings.Contains(line, "the interim text this run streamed") {
			t.Fatalf("the send record carries no word of what the reader was shown: %q", line)
		}
		if got := sendContentSha(t, line); len(got) < 8 {
			t.Fatalf("the content stamp is %q, want a stamp a second send can be compared with", got)
		}
	})

	t.Run("the same content sent twice carries the same name", func(t *testing.T) {
		b, _, ctx := newRefusalBot(t, 92)
		logged := captureJournal(t)

		once := []map[string]any{{"type": "paragraph", "text": "the sentence the reader was shown twice"}}
		twice := []map[string]any{{"type": "paragraph", "text": "a different sentence of the same run"}}
		for _, blocks := range [][]map[string]any{once, once, twice} {
			if _, err := b.sendRichContent(ctx, 92, blocks, false, false, 0); err != nil {
				t.Fatalf("the send was refused: %v", err)
			}
		}
		var shas []string
		for _, line := range strings.Split(logged.String(), "\n") {
			if strings.Contains(line, "bot: send chat 92 method=sendRichMessage") {
				shas = append(shas, sendContentSha(t, line))
			}
		}
		if len(shas) != 3 {
			t.Fatalf("three sends wrote %d records of their content:\n%s", len(shas), logged.String())
		}
		if shas[0] != shas[1] {
			t.Fatalf("the same content sent twice was named %q and %q, want one name", shas[0], shas[1])
		}
		if shas[0] == shas[2] {
			t.Fatalf("different content was named the same: %q", shas[2])
		}
	})

	t.Run("a plain notifying send names its words", func(t *testing.T) {
		b, _, ctx := newRefusalBot(t, 93)
		logged := captureJournal(t)

		if err := b.SendNotifying(ctx, 93, "the closing line of a run that left no answer", 0); err != nil {
			t.Fatalf("the plain send was refused: %v", err)
		}
		line := lineWith(t, logged, "bot: delivered chat 93 method=sendMessage notify=true")
		if !strings.Contains(line, "the closing line of a run that left no answer") {
			t.Fatalf("the plain send record carries no word of what went out: %q", line)
		}
		sendContentSha(t, line)
	})
}
