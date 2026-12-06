// Row 1.2 of the-status-an-extension-publishes-reaches-the-one-live-line. A status an extension publishes is a
// fact about the chat: the centre holds it and the status line draws it, so it is never a message the chat is
// carried a news about. These cases stand at the door an extension publishes through - the key names the centre
// will hold, how many it will hold, how long one text may be, and the order the parts read in.
package manager

import (
	"context"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

func publishedStatusRecord(text string) map[string]any {
	return map[string]any{
		"type":       "extension_ui_request",
		"method":     "setStatus",
		"statusKey":  "goal",
		"statusText": text,
	}
}

func TestPublishedStatusKeysReadInKeyOrderAndOneKeyIsReplacedNotStacked(t *testing.T) {
	m := NewManager("", nil, "", 2)
	for _, key := range []string{"zeta", "alpha", "mid-key"} {
		if err := m.PublishStatus(convOf(76), key, "text of "+key); err != nil {
			t.Fatalf("the centre refused the key %q: %v", key, err)
		}
	}
	if err := m.PublishStatus(convOf(76), "alpha", "replaced text of alpha"); err != nil {
		t.Fatalf("the centre refused a restatement of a key it already holds: %v", err)
	}
	held, err := m.PublishedStatus(context.Background(), convOf(76))
	if err != nil {
		t.Fatalf("the centre refused to answer: %v", err)
	}
	if len(held) != 3 {
		t.Fatalf("the chat holds %d published parts %+v, want three keys with the restatement replacing one", len(held), held)
	}
	if held[0].Key != "alpha" || held[1].Key != "mid-key" || held[2].Key != "zeta" {
		t.Fatalf("the parts read %v, want them ordered by the keys the reader cannot name in advance", held)
	}
	if held[0].Text != "replaced text of alpha" {
		t.Fatalf("the restatement did not replace the held text: %+v", held[0])
	}
}

func TestPublishedStatusRefusesFifthKeyAndBadNamesAndCutsLongText(t *testing.T) {
	m := NewManager("", nil, "", 2)
	for _, key := range []string{"one", "two", "three", "four"} {
		if err := m.PublishStatus(convOf(77), key, "text"); err != nil {
			t.Fatalf("the centre refused key %q inside the bound: %v", key, err)
		}
	}
	if err := m.PublishStatus(convOf(77), "five", "text"); err == nil {
		t.Fatalf("a fifth published key was accepted; a status line is one line")
	} else if !strings.Contains(err.Error(), "four") {
		t.Fatalf("the refusal does not name the keys the chat already holds: %v", err)
	}
	for _, bad := range []string{"", "Bad Key", "UPPER", "with space", strings.Repeat("k", PublishedStatusKeyLengthBound+1)} {
		if err := m.PublishStatus(convOf(78), bad, "text"); err == nil {
			t.Errorf("the centre accepted the key %q, which would be drawn in the line as an extension spelled it", bad)
		}
	}
	long := strings.Repeat("row ", 40)
	if err := m.PublishStatus(convOf(79), "goal", long); err != nil {
		t.Fatalf("the centre refused a long text instead of cutting it: %v", err)
	}
	held, _ := m.PublishedStatus(context.Background(), convOf(79))
	if len(held) != 1 || len([]rune(held[0].Text)) != PublishedStatusTextBound || !strings.HasSuffix(held[0].Text, "…") {
		t.Fatalf("the long text was held as %+v, want it cut to %d runes with the cut shown", held, PublishedStatusTextBound)
	}
}

func TestAPublishedStatusIsNotCarriedToTheChatAsAReportMessage(t *testing.T) {
	m := NewManager("", nil, "", 2)
	out := make(chan contract.Event, 16)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	s := &Session{ConvID: convOf(75), Dir: "/tmp", Status: "running", Manager: m, ctx: context.Background()}
	m.sessions[convOf(75)] = s

	s.feedHarnessEvent(publishedStatusRecord("reading the checklist rows"))

	for _, ev := range drainReports(t, out) {
		if ev.Kind != contract.AgentReport || ev.Block == nil {
			continue
		}
		if ev.Block.Report.Kind == contract.ReportAgentStatus {
			t.Fatalf("a published status rode the chat as a report message with the text %q; a published status belongs to the status line, not to the message stream", ev.Block.Report.Detail)
		}
	}
}

// Row 1.1 of a-published-status-does-not-outlive-its-run. Decision 4 of the published-status design says a published
// value stands until it is restated, cleared, or a new run starts, and ClearPublishedStatus carries the comment that a
// run start calls it. This case asks what a run start actually leaves held.
func TestANewRunStartTakesThePublishedStatusOfTheFinishedRunOut(t *testing.T) {
	m := NewManager("", nil, "", 2)
	s := &Session{ConvID: convOf(80), Dir: "/tmp", Status: "running", Manager: m, ctx: context.Background()}
	m.sessions[convOf(80)] = s

	s.feedHarnessEvent(publishedStatusRecord("reading the checklist rows"))
	held, err := m.PublishedStatus(context.Background(), convOf(80))
	if err != nil {
		t.Fatalf("the centre refused to answer what it holds: %v", err)
	}
	if len(held) != 1 {
		t.Fatalf("nothing was held before the run start (%+v), so this case would measure nothing", held)
	}

	s.startStream()

	held, err = m.PublishedStatus(context.Background(), convOf(80))
	if err != nil {
		t.Fatalf("the centre refused to answer after the run start: %v", err)
	}
	if len(held) != 0 {
		t.Fatalf("a new run starts carrying a finished run status into the status line: %+v", held)
	}
}
