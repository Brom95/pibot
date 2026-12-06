// Row 1.2 of the-status-an-extension-publishes-reaches-the-one-live-line, the half the reader sees: a status an
// extension published stands in the chat's status line as an element of its own. It appears while it holds a
// value, a restatement replaces the text rather than adding a second part, a clear takes the part out, and the
// centre's own run state keeps its icon beside it - two sources, two parts, never one over the other.
package telegram

import (
	"context"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
)

// stubPublished answers the chat's published parts, and counts the asks so a figure kept from a previous
// message cannot pass as a read one.
type stubPublished struct {
	parts []manager.PublishedStatus
	spoke int
}

func (s *stubPublished) PublishedStatus(_ context.Context, _ contract.ConversationID) ([]manager.PublishedStatus, error) {
	s.spoke++
	return s.parts, nil
}

func publishedStatusLineBot(t *testing.T, parts []manager.PublishedStatus) (*Bot, *fakeTransport, *stubPublished) {
	t.Helper()
	b, ft, _ := newStatusLineBot(t, "running", nil)
	stub := &stubPublished{parts: parts}
	b.published = stub
	return b, ft, stub
}

func TestTheStatusLineCarriesAStatusAnExtensionPublished(t *testing.T) {
	b, ft, _ := publishedStatusLineBot(t, []manager.PublishedStatus{{Key: "goal", Text: "working toward the objective"}})
	b.StreamStartHandler(context.Background(), 200)
	line := footerText(t, ft)
	if !strings.Contains(line, "working toward the objective") {
		t.Errorf("the status line does not carry the status the extension published: %q", line)
	}
	// The run-state icon the line already carried stays where it was: a published status is a second source, not a
	// replacement for the centre's own state.
	if !strings.Contains(line, "⏳") {
		t.Errorf("the published status displaced the run-state icon: %q", line)
	}
}

// The centre hands the keys in the order they sort (internal/manager/published_status.go); what this bridge
// decides is that they read as one part of the line, joined rather than stacked.
func TestSeveralPublishedKeysReadAsOneJoinedPart(t *testing.T) {
	b, ft, _ := publishedStatusLineBot(t, []manager.PublishedStatus{
		{Key: "goal", Text: "working toward the objective"},
		{Key: "review", Text: "waiting for the reader"},
	})
	b.StreamStartHandler(context.Background(), 200)
	line := footerText(t, ft)
	goal := strings.Index(line, "working toward the objective")
	review := strings.Index(line, "waiting for the reader")
	if goal < 0 || review < 0 {
		t.Fatalf("the line does not carry both published parts: %q", line)
	}
	if !strings.Contains(line, "working toward the objective - waiting for the reader") {
		t.Errorf("the published parts do not read as one joined part in the order the centre handed them: %q", line)
	}
}

func TestAChatWithNothingPublishedKeepsItsLineExactlyAsItWas(t *testing.T) {
	b, ft, _ := publishedStatusLineBot(t, nil)
	b.StreamStartHandler(context.Background(), 200)
	line := footerText(t, ft)
	for _, want := range []string{"⏳", "alpha"} {
		if !strings.Contains(line, want) {
			t.Errorf("a chat that published nothing lost the element it shows %q: %q", want, line)
		}
	}
}
