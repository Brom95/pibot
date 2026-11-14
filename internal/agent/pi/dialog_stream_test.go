package pi

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/agent"
)

// blockingHost holds a question open until the test releases it, the way a chat holds a question open
// while its reader is still deciding what to say.
type blockingHost struct {
	started chan agent.Dialog
	release chan struct{}
	answer  agent.DialogAnswer
}

func (h *blockingHost) AskDialog(_ context.Context, dialog agent.Dialog) agent.DialogAnswer {
	h.started <- dialog
	<-h.release
	return h.answer
}

func (h *blockingHost) DeclineUnsupported(_ context.Context, dialog agent.Dialog) {}

func (h *blockingHost) ReleaseDialog(string) {}

// TestAQuestionWaitDoesNotStopTheStreamAboveIt is row 4.2: a question the reader has not answered yet is
// held on its own goroutine, and the run that asked it keeps streaming above it. A wait that sat on the
// read loop would freeze the draft the reader is already watching, which is the one thing a dialog bridge
// must not do to a conversation that is in motion.
func TestAQuestionWaitDoesNotStopTheStreamAboveIt(t *testing.T) {
	host := &blockingHost{
		started: make(chan agent.Dialog, 1),
		release: make(chan struct{}),
		answer:  agent.DialogAnswer{Value: "a"},
	}
	buf := &captureWriter{}
	c := NewSilentClient()
	c.stdin = buf
	c.SetDialogHost(host)
	events := make(chan map[string]any, 8)
	c.Subscribe(func(raw map[string]any) { events <- raw })

	c.DeliverLine(`{"type":"extension_ui_request","id":"q-1","method":"select","title":"Wait there?","options":["a","b"]}`)
	select {
	case got := <-host.started:
		if got.Prompt != "Wait there?" || len(got.Options) != 2 {
			t.Fatalf("the question reached the centre as %+v", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("the question never reached the centre")
	}

	c.DeliverLine(`{"type":"message_update","text":"still streaming"}`)
	select {
	case ev := <-events:
		if ev["type"] != "message_update" {
			t.Fatalf("the event that arrived above the open question was %v", ev["type"])
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("the read loop stopped delivering agent messages while a question was open")
	}

	close(host.release)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && len(buf.written()) == 0 {
		time.Sleep(20 * time.Millisecond)
	}
	written := buf.written()
	if len(written) != 1 || !strings.Contains(written[0], `"value":"a"`) || !strings.Contains(written[0], `"id":"q-1"`) {
		t.Fatalf("the answer did not travel back on the identity the question arrived on: %v", written)
	}
}
