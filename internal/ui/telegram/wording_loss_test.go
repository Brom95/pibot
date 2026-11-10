package telegram

// The sentence a run carries about what its reader was not given.
//
// The words live in the table and nowhere else: the count and the kinds of block arrive as data, so the
// bridge that lost the message spells no word of the sentence itself. Both numbers of English are held, and
// an empty count answers with no sentence at all - a run that lost nothing has nothing to say about loss.
//
// openspec/changes/name-what-a-refused-delivery-lost, rows 2.2 and 3.1.

import (
	"strings"
	"testing"
)

func TestTheLossSentenceNamesTheCountAndTheShapes(t *testing.T) {
	if got := LostDeliveriesNotice(0, []string{"paragraph"}); got != "" {
		t.Fatalf("a run that lost nothing was given a sentence: %q", got)
	}

	one := LostDeliveriesNotice(1, []string{"details", "paragraph"})
	if !strings.Contains(one, "One message of this run was refused by the transport twice") {
		t.Fatalf("one lost message does not read as one: %q", one)
	}
	if strings.Contains(one, "messages of this run") {
		t.Fatalf("one lost message reads as several: %q", one)
	}
	if !strings.Contains(one, "what they held: details, paragraph.") {
		t.Fatalf("the sentence does not name the shapes the refused payload held: %q", one)
	}

	three := LostDeliveriesNotice(3, nil)
	if !strings.Contains(three, "3 messages of this run were refused by the transport twice") {
		t.Fatalf("three lost messages do not read as three: %q", three)
	}
	if strings.Contains(three, "what they held") {
		t.Fatalf("a loss the bridge could not read shapes for still claims shapes: %q", three)
	}

	if strings.HasPrefix(one, "🛁") || strings.HasPrefix(one, "⚠") || strings.Contains(one, "\n") {
		t.Fatalf("the loss line is dressed as a notice of its own, and a run's answer is where it rides: %q", one)
	}
}
