package bot

import (
	"context"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/telegram"
)

// TestTheNameCommandNamesTheSessionThisChatWorksIn is the reader door of row 13.4, the half the Master
// picked together with agent-given names. The button of a session is built by sessionLabel as a time plus
// the first message of that session cut to 44 characters, and in this project the first message is so often
// harness text (the measured journal window carried 🏁 27 times and 🧠 20 times) that the reader reads emoji
// instead of a session - which is what he reported as «все меню inline команд забито непонятно чем со
// смайлами». A name is what fixes that: the session record already carries one (session_info entries, read
// by parseSessionMeta), the label already prefers it, and what was missing was the reader door that puts a
// name on the session the chat works in. Red first, honestly recorded: this test was compile-red against the
// tree that had no such door (no Bot.naming port, no NameChatSession in the centre).
func TestTheNameCommandNamesTheSessionThisChatWorksIn(t *testing.T) {
	h := &stubAgent{lastDir: "/home/user/go/project-x"}
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, h)

	send := func(id int64, text string) {
		update := telegram.TelegramUpdate{
			UpdateID: id,
			Message: &telegram.TelegramMessage{
				ID:   id,
				Chat: telegram.TelegramChat{ID: 42, Type: "private"},
				Date: id,
				Text: text,
			},
		}
		if err := b.HandleUpdate(context.Background(), &update); err != nil {
			t.Fatalf("HandleUpdate(%q): %v", text, err)
		}
	}

	send(11, "/name restart screen work")
	if len(h.namedSessions) != 1 {
		t.Fatalf("the reader asked for a name and the centre was asked %d time(s) to name the session: %+v", len(h.namedSessions), h.namedSessions)
	}
	if h.namedSessions[0].chatID != 42 || h.namedSessions[0].name != "restart screen work" {
		t.Fatalf("the name the reader asked for arrived wrong: %+v", h.namedSessions[0])
	}
	if reply := strings.Join(ft.sentTexts, "\n"); !strings.Contains(reply, "restart screen work") {
		t.Fatalf("the reader got no word back about the name he set: %q", reply)
	}

	// An empty name is what clears one (the port already says so), and the reader has to be able to reach it.
	send(12, "/name -")
	if len(h.namedSessions) != 2 || h.namedSessions[1].name != "" {
		t.Fatalf("the reader asked to clear the name and the centre was not asked to name the session with nothing: %+v", h.namedSessions)
	}

	// With no argument the command tells him what the session is called now, and it does not name anything.
	h.sessionName = "restart screen work"
	before := len(h.namedSessions)
	send(13, "/name")
	if len(h.namedSessions) != before {
		t.Fatalf("a bare /name named a session when the reader only asked what the name is: %+v", h.namedSessions)
	}
	if reply := strings.Join(ft.sentTexts, "\n"); !strings.Contains(reply, "restart screen work") {
		t.Fatalf("a bare /name did not say what the session is called: %q", reply)
	}
}
