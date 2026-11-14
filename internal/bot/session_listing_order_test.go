package bot

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/config"
)

// TestSessionsAreListedMostRecentFirstAndTheLiveOneMarked holds the order this screen renders sessions
// in, and the marker it puts on the session a conversation is on. Both assertions used to sit in the
// centre, next to a listing entry type only this screen ever consumed; the core session port reports
// which sessions exist and promises nothing about the order a reader walks them in, so the order and the
// marker are this interface's decisions now and their proof moved here with them. The marker travels
// because it is the same fact that keeps a running session out of a delete.
func TestSessionsAreListedMostRecentFirstAndTheLiveOneMarked(t *testing.T) {
	dir := "/tmp/alpha"
	oldest := time.Date(2026, 10, 22, 6, 0, 0, 0, time.UTC)
	newest := time.Date(2026, 10, 25, 6, 0, 0, 0, time.UTC)
	live := time.Date(2026, 10, 23, 6, 0, 0, 0, time.UTC)
	h := &stubAgent{
		dirs: []string{dir},
		sessions: []agent.SessionMeta{
			{Ref: agent.SessionRef(dir + "/oldest.jsonl"), FirstPrompt: "the oldest session", LastActiveAt: oldest},
			{Ref: agent.SessionRef(dir + "/live.jsonl"), FirstPrompt: "the session in flight", LastActiveAt: live, Current: true},
			{Ref: agent.SessionRef(dir + "/newest.jsonl"), FirstPrompt: "the newest session", LastActiveAt: newest},
		},
	}
	ft := &fakeTransport{}
	agentStubOrder := h
	b := &Bot{cfg: &config.Config{WorkingDir: dir}, tg: ft}
	wireAllPorts(b, agentStubOrder)

	if err := b.SendSessionList(context.Background(), 42, dir, 1, nil); err != nil {
		t.Fatalf("SendSessionList: %v", err)
	}
	rows, ok := ft.lastMarkup["inline_keyboard"].([][]map[string]any)
	if !ok {
		t.Fatalf("expected the sessions keyboard markup, got %v", ft.lastMarkup)
	}
	// Only the session buttons: the screen also carries its own navigation, and this test is about the
	// order the sessions themselves arrive in.
	var labels []string
	for _, row := range rows {
		for _, btn := range row {
			data, _ := btn["callback_data"].(string)
			if !strings.HasPrefix(data, "nav:action:sessions:") {
				continue
			}
			text, _ := btn["text"].(string)
			labels = append(labels, text)
		}
	}
	if len(labels) != 3 {
		t.Fatalf("expected three session buttons, got %v", labels)
	}
	if !contains(labels[0], "the newest session") {
		t.Fatalf("first session button reads %q, want the newest session first", labels[0])
	}
	if !contains(labels[1], "the session in flight") {
		t.Fatalf("second session button reads %q, want the live session next by recency", labels[1])
	}
	if !contains(labels[2], "the oldest session") {
		t.Fatalf("third session button reads %q, want the oldest last", labels[2])
	}
	marked := 0
	for i, label := range labels {
		if contains(label, "⏳") {
			marked++
			if i != 1 {
				t.Fatalf("button %d (%q) carries the busy marker, want it only on the session a conversation is on", i, label)
			}
		}
	}
	if marked != 1 {
		t.Fatalf("%d buttons carry the busy marker, want exactly the current one: %v", marked, labels)
	}
}

func contains(hay string, needle string) bool {
	return len(needle) == 0 || (len(hay) >= len(needle) && indexOf(hay, needle) >= 0)
}

func indexOf(hay string, needle string) int {
	for i := 0; i+len(needle) <= len(hay); i++ {
		if hay[i:i+len(needle)] == needle {
			return i
		}
	}
	return -1
}
