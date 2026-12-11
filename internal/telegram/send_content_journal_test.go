package telegram

// Row 6.19 of the-bridge-says-everything-in-english-and-says-less-on-a-restart: the record the transport
// keeps of a call that worked names the method, the status and the size of the answer, and no word of what
// was posted. The question this change is chasing - did this sentence reach the chat twice? - cannot be
// answered from a line that says only that something went out. The line gains what the call carried: the
// bytes posted and a stamp over exactly those bytes, so two calls that posted the same thing carry the same
// stamp and a reader of the journal can tell one message sent twice from two messages sent once.

import (
	"bytes"
	"context"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func okReplyServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("{\"ok\":true,\"result\":{\"message_id\":42}}"))
	}))
}

// contentShaOf reads the content stamp out of one journal line.
func contentShaOf(t *testing.T, line string) string {
	t.Helper()
	m := regexp.MustCompile("sha=([0-9a-f]+)").FindStringSubmatch(line)
	if m == nil {
		t.Fatalf("the journal line names no content stamp: %q", line)
	}
	return m[1]
}

// TestTheTransportJournalNamesWhatASendCarried guards the transport client's own journal: the record a worked
// call leaves names the size of what was posted and a stamp over those bytes, so a sentence posted twice is
// tellable from one posted once. It stands apart from the interface side's send record, guarded in
// internal/ui/telegram/send_content_record_test.go.
func TestTheTransportJournalNamesWhatASendCarried(t *testing.T) {
	srv := okReplyServer(t)
	defer srv.Close()

	var logged bytes.Buffer
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	c := NewWithBase("TESTTOKEN", srv.URL)
	ctx := context.Background()
	same := map[string]any{"blocks": []map[string]any{{"type": "paragraph", "text": "the interim text this run streamed"}}}
	other := map[string]any{"blocks": []map[string]any{{"type": "paragraph", "text": "the answer this run finished with"}}}

	for _, rm := range []map[string]any{same, same, other} {
		if _, err := c.SendRichMessage(ctx, 123, rm, false, nil, 0); err != nil {
			t.Fatalf("SendRichMessage: %v", err)
		}
	}

	var lines []string
	for _, line := range strings.Split(logged.String(), "\n") {
		if strings.Contains(line, "pibot: telegram call ok: method=sendRichMessage") {
			lines = append(lines, line)
		}
	}
	if len(lines) != 3 {
		t.Fatalf("three sends wrote %d transport records of themselves:\n%s", len(lines), logged.String())
	}
	for _, line := range lines {
		if !strings.Contains(line, "sent=") {
			t.Fatalf("the record of a taken call names no size for what it posted: %q", line)
		}
	}
	first, second, third := contentShaOf(t, lines[0]), contentShaOf(t, lines[1]), contentShaOf(t, lines[2])
	if first != second {
		t.Fatalf("two calls that posted the same payload carry different content stamps: %q and %q", lines[0], lines[1])
	}
	if first == third {
		t.Fatalf("two calls that posted different payloads carry the same content stamp: %q", lines[2])
	}
}
