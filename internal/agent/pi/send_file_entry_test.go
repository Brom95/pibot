package pi

import (
	"testing"

	"github.com/brom/pibot/internal/agent"
)

// The fixtures are the entry shapes the extension writes: pi wraps an appended entry in an entry_appended
// event whose entry carries type "custom", the customType, and the data - the shape run_ending_statement_test.go
// and the handoff readings are held against.

func fileSendEvent(path string, caption string) map[string]any {
	data := map[string]any{"path": path, "caption": caption, "at": float64(1234)}
	return map[string]any{
		"type":  "entry_appended",
		"entry": map[string]any{"type": "custom", "customType": SendFileEntryType, "data": data},
	}
}

func TestAFileSendEntryReadsAsAFileSendAsk(t *testing.T) {
	ask, ok := FileSendAskOf(fileSendEvent("/p/alpha.txt", "the report"))
	if !ok {
		t.Fatalf("a pibot:send-file entry carried no reading: %v", ask)
	}
	if ask.Path != "/p/alpha.txt" {
		t.Fatalf("the path did not cross whole: %q", ask.Path)
	}
	if ask.Caption != "the report" {
		t.Fatalf("the caption did not cross: %q", ask.Caption)
	}
}

func TestEveryOtherEntryCarriesNoFileSendAsk(t *testing.T) {
	ending := map[string]any{"type": "entry_appended", "entry": map[string]any{"type": "custom", "customType": RunEndingEntryType, "data": map[string]any{"kind": "run_aborted"}}}
	handoff := map[string]any{"type": "entry_appended", "entry": map[string]any{"type": "custom", "customType": SessionHandoffEntryType, "data": map[string]any{"command": "/resume"}}}
	withoutPath := map[string]any{"type": "entry_appended", "entry": map[string]any{"type": "custom", "customType": SendFileEntryType, "data": map[string]any{"caption": "nothing to send"}}}
	for name, ev := range map[string]map[string]any{"run-ending": ending, "handoff": handoff, "no path": withoutPath, "not an entry event": {"type": "agent_end"}} {
		if ask, ok := FileSendAskOf(ev); ok {
			t.Fatalf("%s read as a file send ask: %+v", name, ask)
		}
	}
}

func TestTheReaderTurnsAFileSendEntryIntoAFileSendNotice(t *testing.T) {
	notices := NewRunReader().Read(fileSendEvent("/p/alpha.txt", ""))
	if len(notices) != 1 {
		t.Fatalf("one entry said %d notices, want the one file send ask", len(notices))
	}
	if notices[0].Kind != agent.NoticeFileSend {
		t.Fatalf("the notice kind is %q, want the file send ask", notices[0].Kind)
	}
	if notices[0].FileAsk == nil || notices[0].FileAsk.Path != "/p/alpha.txt" {
		t.Fatalf("the notice carries no ask for the file the entry named: %+v", notices[0])
	}
	// The same reader answers no notice for the entries that already have their own doors.
	ending := map[string]any{"type": "entry_appended", "entry": map[string]any{"type": "custom", "customType": RunEndingEntryType, "data": map[string]any{"kind": "run_aborted"}}}
	for _, ev := range []map[string]any{ending} {
		for _, n := range NewRunReader().Read(ev) {
			if n.Kind == agent.NoticeFileSend {
				t.Fatalf("a %s entry read as a file send ask", RunEndingEntryType)
			}
		}
	}
}
