package pi

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// TestAOneWayShowRequestIsCarriedAsAConceptAndNeverAnswered is row 4.11: the asking side has half its
// surface in methods that expect no answer - notify, setStatus, setWidget, setTitle, set_editor_text -
// and an extension that lives on those methods (a reader-installed extension says "the draft is stale; it was
// discarded" through ctx.ui.notify six times in one file) currently reaches a default branch here and
// is dropped, so a plugin that did something reads as a plugin that said nothing. Three things have to
// hold: the record is carried to the centre as a concept with the asking side own value attached, no
// answer frame is ever written for a method that waits for nothing, and a reader is not turned into a
// status bar - terminal chrome (a widget, a window title, an editor buffer) is not a message, while a
// status the asking side restates every turn is one line and not a stack of them.
func TestAOneWayShowRequestIsCarriedAsAConceptAndNeverAnswered(t *testing.T) {
	reader := NewShowOnlyReader()

	notice := reader.Block(map[string]any{"type": "extension_ui_request", "method": "notify", "message": "Draft start cancelled; the existing draft stays active.", "notifyType": "info"})
	if notice == nil {
		t.Fatalf("a notify the asking side sent was dropped, so the reader was told nothing about something that just happened to its agent")
	}
	if notice.Kind != contract.BlockReport {
		t.Fatalf("a notice arrived as kind %q, want a report", notice.Kind)
	}
	if notice.Report.Kind != contract.ReportAgentNotice {
		t.Fatalf("a notice carried concept %q, want %q", notice.Report.Kind, contract.ReportAgentNotice)
	}
	if notice.Report.Detail != "Draft start cancelled; the existing draft stays active." {
		t.Fatalf("the asking side own text was reworded or lost: %q", notice.Report.Detail)
	}
	if notice.Text != "" {
		t.Fatalf("the adapter spelled a sentence into the block (%q); wording belongs to the interface that shows it", notice.Text)
	}

	status := reader.Block(map[string]any{"type": "extension_ui_request", "method": "setStatus", "statusKey": "goal", "statusText": "Turn 3 running..."})
	if status == nil || status.Report.Kind != contract.ReportAgentStatus {
		t.Fatalf("a status line the asking side set carried %v, want a status report", status)
	}
	if again := reader.Block(map[string]any{"type": "extension_ui_request", "method": "setStatus", "statusKey": "goal", "statusText": "Turn 3 running..."}); again != nil {
		t.Fatalf("a status restated unchanged reached the reader twice; a status bar would arrive as a stack of identical messages")
	}
	if changed := reader.Block(map[string]any{"type": "extension_ui_request", "method": "setStatus", "statusKey": "goal", "statusText": "Turn 4 running..."}); changed == nil {
		t.Fatalf("a status that changed was not carried at all: the reader keeps a line they already answered and never sees the new one")
	}
	if cleared := reader.Block(map[string]any{"type": "extension_ui_request", "method": "setStatus", "statusKey": "goal", "statusText": ""}); cleared != nil {
		t.Fatalf("clearing a status produced a message (%v); clearing is not news to a reader", cleared)
	}

	for _, chrome := range []map[string]any{
		{"type": "extension_ui_request", "method": "setWidget", "widgetKey": "goal", "widgetLines": []any{"--- goal ---", "line 1"}, "widgetPlacement": "aboveEditor"},
		{"type": "extension_ui_request", "method": "setTitle", "title": "pi - pibot"},
		{"type": "extension_ui_request", "method": "set_editor_text", "text": "draft"},
	} {
		method, _ := chrome["method"].(string)
		if block := reader.Block(chrome); block != nil {
			t.Fatalf("%s was turned into a chat message (%v): terminal chrome is not something a reader is messaged about - and saying so is what keeps the transport honest about its limits", method, block)
		}
	}
}

// TestAOneWayShowRequestIsHandedOnAndNeverAnswered covers the transport half: the record has to reach
// the pipeline that carries run content, and it must not be answered - answering a method that waits
// for nothing invents a reply to a question nobody asked, which the asking side would then read as an
// answer its reader gave.
func TestAOneWayShowRequestIsHandedOnAndNeverAnswered(t *testing.T) {
	buf := &captureWriter{}
	c := NewSilentClient()
	c.stdin = buf
	received := make(chan map[string]any, 4)
	c.Subscribe(func(raw map[string]any) {
		select {
		case received <- raw:
		default:
		}
	})
	c.DeliverLine(`{"type":"extension_ui_request","id":"n-1","method":"notify","message":"No open goals.","notifyType":"warning"}`)

	select {
	case raw := <-received:
		if raw["method"] != "notify" {
			t.Fatalf("the pipeline got a record for method %v, want the notify the asking side sent", raw["method"])
		}
	default:
		t.Fatalf("the one-way record never reached the pipeline that carries run content, so nothing downstream could have shown it")
	}
	buf.mu.Lock()
	defer buf.mu.Unlock()
	for _, line := range buf.lines {
		if !strings.Contains(line, "extension_ui_response") {
			continue
		}
		var check map[string]any
		if err := json.Unmarshal([]byte(line), &check); err != nil {
			t.Fatalf("the frame written back is not readable: %v", err)
		}
		if check["id"] == "n-1" {
			t.Fatalf("the daemon answered a method that waits for no answer: %s", line)
		}
	}
}
