// Row 1.3 of the-status-an-extension-publishes-reaches-the-one-live-line, the half the reader operates:
// the settings screen offers the published status as a row of its own with the same two controls every
// other element has, and what he chooses there is what his status line draws.
package telegram

import (
	"context"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/manager"
)

// TestTheStatuslineMenuOffersThePublishedElementInItsOwnWords is the menu half: the screen lists the
// element after the ones a reader already learned, names it in the bridge own words rather than in a
// publisher key, and the button behind it opens the same submenu every element opens.
func TestTheStatuslineMenuOffersThePublishedElementInItsOwnWords(t *testing.T) {
	rows := (&Bot{}).statuslineMenuRows(true)
	var cb, label string
	for _, row := range rows {
		for _, button := range row {
			if strings.HasSuffix(button.CallbackData, ":published") {
				cb = button.CallbackData
				label = button.Text
			}
		}
	}
	if cb == "" {
		t.Fatal("the statusline screen offers no controls for the status an extension publishes")
	}
	if !strings.Contains(label, "Published") {
		t.Fatalf("the row reads %q: a reader looking for the part an extension published reads the bridge words, not a key he was never shown", label)
	}
	if screen := StatusLineMenu(true); !strings.Contains(screen, "Published status") {
		t.Fatalf("the screen text does not list the published element among its parts:\n%s", screen)
	}
	// The row joins the screen after the rows a reader already learned, in the canonical order the
	// machine keeps on both sides of the seam.
	menu := StatusLineMenu(true)
	at := strings.Index(menu, "Progress")
	if at < 0 || strings.Index(menu, "Published") < at {
		t.Fatalf("the published element was placed before the rows a reader already learned:\n%s", menu)
	}
}

// publishedPositionedBot is the same chat with its published part, raised over a chat document that already
// holds the reader choice about where the element sits - the state a restarted daemon reads back.
func publishedPositionedBot(t *testing.T, parts []manager.PublishedStatus, positions map[string]string) (*Bot, *fakeTransport, *stubPublished) {
	t.Helper()
	b, ft, _ := newStatusLineBot(t, "running", positions)
	stub := &stubPublished{parts: parts}
	b.published = stub
	return b, ft, stub
}

// TestAChatThatHidThePublishedElementDrawsNoPublishedPart and TestAPublishedElementTheChatMovedToTheHeader
// ReadsInTheHeader are the two controls, measured on the line the reader is shown.
func TestAChatThatHidThePublishedElementDrawsNoPublishedPart(t *testing.T) {
	b, ft, _ := publishedStatusLineBot(t, []manager.PublishedStatus{{Key: "goal", Text: "working toward the objective"}})
	if err := b.statusline.SetStatusElementVisibility(context.Background(), chatRef(200), "published", false); err != nil {
		t.Fatalf("the stand-in refuses to hide the published element: %v", err)
	}
	b.StreamStartHandler(context.Background(), 200)
	line := footerText(t, ft)
	if strings.Contains(line, "working toward the objective") {
		t.Errorf("the reader switched the published element off and the line still carries its text: %q", line)
	}
	if !strings.Contains(line, "alpha") {
		t.Errorf("switching the published element off took the rest of the line with it: %q", line)
	}
}

func TestAPublishedElementTheChatMovedToTheHeaderReadsInTheHeader(t *testing.T) {
	b, ft, _ := publishedPositionedBot(t, []manager.PublishedStatus{{Key: "goal", Text: "working toward the objective"}}, map[string]string{"published": "header"})
	b.StreamStartHandler(context.Background(), 200)
	head := headerText(t, ft)
	if !strings.Contains(head, "working toward the objective") {
		t.Errorf("the header does not carry the element the chat placed there: %q", head)
	}
	if foot := footerText(t, ft); strings.Contains(foot, "working toward the objective") {
		t.Errorf("an element the chat put in the header also reads in the footer: %q", foot)
	}
}
