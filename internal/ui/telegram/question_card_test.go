package telegram

import (
	"bytes"
	"context"
	"log"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/brom/pibot/internal/manager"
	"github.com/brom/pibot/internal/telegram"
)

// Rows 2.1 to 2.3 of openspec/changes/the-ask-tool-refuses-only-what-the-transport-cannot-carry.
// Requirements under telegram-bridge: "A question card is measured against the message it is drawn on" and
// "A question the interface will not draw releases the asking side and is named in the daemon's own account".
//
// The card is composed here and nowhere else: renderQuestion puts the wording table's heading over the
// prompt and appends one numbered line per option, then hands the whole thing to the transport as one
// message with the keyboard attached. A card longer than the message budget therefore has to be refused
// at the place that composed it, and the ceiling it is measured against is the one the transport layer
// declares - not a second copy of it.

const questionCardChat int64 = 77
const questionCardToken = "11"

// questionCardBridge is the bridge and the centre one question is standing on. The centre lists the
// question as open so the cleanup that runs before anything is drawn finds nothing closed to clean, and
// the harness records every way the interface reached it.
func questionCardBridge(t *testing.T, prompt string) (*Bot, *fakeTransport, *agentQuestionHarness) {
	t.Helper()
	h := &agentQuestionHarness{open: []manager.OpenDialog{{Token: questionCardToken, Prompt: prompt}}}
	b, ft := agentQuestionBridge(t, h)
	return b, ft, h
}

// captureDaemonLog puts the daemon's own account behind a buffer for the length of one test, the way
// internal/app and internal/agent/pi read it back in their own tests.
func captureDaemonLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	sink := &bytes.Buffer{}
	old := log.Writer()
	log.SetOutput(sink)
	t.Cleanup(func() { log.SetOutput(old) })
	return sink
}

// namedCardLength reads back the card length the daemon wrote about, and reports the line it came from.
func namedCardLength(journal string) (int, string) {
	for _, line := range strings.Split(journal, "\n") {
		at := strings.Index(line, "card is ")
		if at < 0 {
			continue
		}
		tail := line[at+len("card is "):]
		end := 0
		for end < len(tail) && tail[end] >= '0' && tail[end] <= '9' {
			end++
		}
		if end == 0 {
			continue
		}
		card, err := strconv.Atoi(tail[:end])
		if err != nil {
			continue
		}
		return card, line
	}
	return 0, ""
}

// TestAQuestionCardOverTheMessageCeilingIsNeverDrawn: the reader is never shown half a question. A card
// longer than one message sends nothing, offers no control, leaves no edit behind, releases the asking
// side, and names both numbers where the daemon keeps its own account.
func TestAQuestionCardOverTheMessageCeilingIsNeverDrawn(t *testing.T) {
	prompt := strings.Repeat("A question that reads as several paragraphs of prose. ", 150)
	if utf8.RuneCountInString(prompt) <= telegram.MessageTextMaxLen {
		t.Fatalf("the prompt of this case is %d characters and would fit one message", utf8.RuneCountInString(prompt))
	}
	b, ft, h := questionCardBridge(t, prompt)
	journal := captureDaemonLog(t)

	b.renderQuestion(context.Background(), questionCardChat, questionCardToken, prompt, []string{"the first", "the second", "the third"}, "")

	if got := allDeliveries(ft); len(got) != 0 {
		t.Fatalf("a question too long for one message reached the chat as %d message(s): %s", len(got), describeDeliveries(got))
	}
	if got := len(ft.editedTexts); got != 0 {
		t.Fatalf("the refused question rewrote a message: %v", ft.editedTexts)
	}
	if len(h.refused) != 1 || h.refused[0] != questionCardToken {
		t.Fatalf("the asking side was released for %v, want the question %q released", h.refused, questionCardToken)
	}
	written := journal.String()
	if !strings.Contains(written, questionCardToken) {
		t.Fatalf("the refused card is not named with the question it belongs to in the daemon's own account: %q", written)
	}
	card, line := namedCardLength(written)
	if card == 0 {
		t.Fatalf("the daemon's own account names no card length: %q", written)
	}
	if card <= telegram.MessageTextMaxLen {
		t.Fatalf("the card the daemon named is %d characters, which fits the %d it is measured against", card, telegram.MessageTextMaxLen)
	}
	if card < utf8.RuneCountInString(prompt) {
		t.Fatalf("the card length the daemon named is shorter than the question it carries: %d against %d", card, utf8.RuneCountInString(prompt))
	}
	if !strings.Contains(line, strconv.Itoa(telegram.MessageTextMaxLen)) {
		t.Fatalf("the line the daemon wrote does not name the budget the card went over: %q", line)
	}
}

// TestAQuestionCardWithinTheMessageCeilingIsDrawnWhole: the ceiling is a ceiling and not a shorter habit.
// A question several times longer than the bound the ask tool used to invent is drawn as one message, on
// one keyboard, with every numbered line the options were given.
func TestAQuestionCardWithinTheMessageCeilingIsDrawnWhole(t *testing.T) {
	prompt := strings.Repeat("A question paragraph that reads whole. ", 70)
	card := utf8.RuneCountInString(prompt)
	if card < 2000 || card > telegram.MessageTextMaxLen {
		t.Fatalf("the prompt of this case is %d characters and is not the shape this row asks about", card)
	}
	b, ft, h := questionCardBridge(t, prompt)
	captureDaemonLog(t)

	b.renderQuestion(context.Background(), questionCardChat, questionCardToken, prompt, []string{"the first", "the second", "the third"}, "")

	asked := plainDeliveries(ft)
	if len(asked) != 1 {
		t.Fatalf("the question reached the chat %d times, want one message carrying it whole: %s", len(asked), describeDeliveries(asked))
	}
	if !asked[0].menu {
		t.Fatalf("the reader was shown a question with no control to answer it with: %s", describeDeliveries(asked))
	}
	if !strings.Contains(asked[0].text, prompt) {
		t.Fatalf("the question was not delivered whole (%d characters read back)", utf8.RuneCountInString(asked[0].text))
	}
	for i, option := range []string{"the first", "the second", "the third"} {
		want := strconv.Itoa(i+1) + ") " + option
		if !strings.Contains(asked[0].text, want) {
			t.Fatalf("the numbered line %q is missing from the question the reader was shown", want)
		}
	}
	if len(h.refused) != 0 {
		t.Fatalf("a question that fits one message was refused: %v", h.refused)
	}
}
