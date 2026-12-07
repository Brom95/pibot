package manager

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// TestAFileSendAskIsCarriedToTheChatThatRaisedTheAgent holds row 3.1 of agent-sends-a-file-to-the-chat:
// the ask the agent's session wrote into its record (the pibot:send-file entry the send_file tool appends)
// travels to the chat that raised that session and to no other. The fixture is the shape bus_fanout_isolation_test.go
// holds: two conversations stand, one agent speaks, and what reaches the output bus says which conversation
// the ask belongs to - a file asked for in one chat is not delivered into another's.

func TestAFileSendAskIsCarriedToTheChatThatRaisedTheAgent(t *testing.T) {
	m := NewManager("", nil, "", 4)
	a := newFakeAgent(m, convOf(11))
	out := make(chan contract.Event, 64)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	ctx := context.Background()
	m.mu.Lock()
	if _, err := m.startLocked(ctx, 11, "/project/one"); err != nil {
		t.Fatalf("the first conversation could not be raised: %v", err)
	}
	if _, err := m.startLocked(ctx, 12, "/project/two"); err != nil {
		t.Fatalf("the second conversation could not be raised: %v", err)
	}
	m.mu.Unlock()
	drainReports(t, out)

	ask := map[string]any{
		"type": "entry_appended",
		"entry": map[string]any{
			"type":       "custom",
			"customType": "pibot:send-file",
			"data":       map[string]any{"path": "/project/one/alpha.txt", "caption": "the report", "at": float64(1234)},
		},
	}
	line, err := json.Marshal(ask)
	if err != nil {
		t.Fatalf("the fixture this test wrote does not marshal: %v", err)
	}
	a.speakProtocol(t, convOf(11), string(line))

	evs := drainReports(t, out)
	var sends []contract.Event
	for _, ev := range evs {
		if ev.Kind == contract.FileSend {
			sends = append(sends, ev)
		}
	}
	if len(sends) != 1 {
		t.Fatalf("the ask said %d file send reports on the bus, want exactly 1: %v", len(sends), kindsOf(evs))
	}
	if sends[0].Conversation != convOf(11) {
		t.Fatalf("the ask of chat 11 was carried to chat %s", sends[0].Conversation)
	}
	if sends[0].File == nil || sends[0].File.Path != "/project/one/alpha.txt" || sends[0].File.Caption != "the report" {
		t.Fatalf("the report does not carry the file and the caption the ask named: %+v", sends[0].File)
	}
	for _, ev := range evs {
		if ev.Kind == contract.FileSend && ev.Conversation != convOf(11) {
			t.Fatalf("a chat that raised no asking agent was carried a file send report: %+v", ev)
		}
	}
}
