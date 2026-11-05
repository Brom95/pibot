package pi

import (
	"strings"
	"testing"

	"github.com/brom/pibot/internal/agent"
)

// TestAQuestionOnACarrierNameThisAdapterHasNeverSeenIsStillCarried is the gap the Master decided on
// 2026-11-05: the layers have to understand a question to the user as one concept, and the agent level has
// to hand such a call upward already as a question entity. The measurement is the journal of 2026-11-01..05,
// dialogFromRequest refused every method name it had never met before it read the payload, so a call that
// asked the reader for a choice, a yes or no, or a line of text stopped at its name. The live count of that
// refusal is not measured (see this change's proposal.md: an unfiltered journal grep on this daemon counts
// the agent own words about the phrase, because the daemon logs them); the path is what the decision is
// about.
func TestAQuestionOnACarrierNameThisAdapterHasNeverSeenIsStillCarried(t *testing.T) {
	choice, carried := dialogFromRequest(map[string]any{
		"id":      "q-1",
		"method":  "ask_user_question",
		"title":   "Where must the completion criterion live?",
		"options": []any{"the centre", "an extension"},
	})
	if !carried {
		t.Fatal("a call that offered the reader two options was refused for the name of its carrier: the options are the question, and the name is not")
	}
	if choice.Kind != agent.DialogChoice {
		t.Fatalf("the carried question is %q, and a reader offered a list is offered a choice", choice.Kind)
	}
	if choice.Prompt != "Where must the completion criterion live?" {
		t.Fatalf("the carried question dropped the prompt the asking side wrote: %q", choice.Prompt)
	}
	if len(choice.Options) != 2 || choice.Options[0] != "the centre" || choice.Options[1] != "an extension" {
		t.Fatalf("the carried question holds %v: the reader answers by position, so the order the asking side gave is the answer", choice.Options)
	}

	text, carried := dialogFromRequest(map[string]any{
		"id":          "q-2",
		"method":      "prompt_text",
		"title":       "Paste the bot token",
		"placeholder": "64 hex characters",
	})
	if !carried {
		t.Fatal("a call that asked the reader to type text was refused for the name of its carrier")
	}
	if text.Kind != agent.DialogText || text.Placeholder != "64 hex characters" {
		t.Fatalf("the carried question is %+v: the slot the reader fills is a text slot", text)
	}

	yesNo, carried := dialogFromRequest(map[string]any{
		"id":     "q-3",
		"method": "user_question",
		"title":  "Restart the service now?",
		"yes_no": true,
	})
	if !carried {
		t.Fatal("a call that stated a yes-or-no answer was refused for the name of its carrier")
	}
	if yesNo.Kind != agent.DialogYesNo {
		t.Fatalf("the carried question is %q, and the call stated a yes-or-no answer", yesNo.Kind)
	}
}

// TestTheQuestionCarriedByNameShapeAndSlotCarriesNoCarrierName keeps the mapping inside the adapter: what
// travels upward is this project own question concept, and a foreign method name is not part of it.
func TestTheQuestionCarriedByNameShapeAndSlotCarriesNoCarrierName(t *testing.T) {
	dialog, carried := dialogFromRequest(map[string]any{
		"id":      "q-4",
		"method":  "ask_user_question",
		"title":   "Which row first?",
		"options": []any{"2.2", "2.4"},
	})
	if !carried {
		t.Fatal("the question was not carried, so there is nothing to inspect for a foreign name")
	}
	if strings.Contains(dialog.ID+dialog.Prompt+string(dialog.Kind), "ask_user_question") {
		t.Fatalf("the carried question holds the name of the carrier that produced it: %+v", dialog)
	}
}

// TestACallThatNamesNoAnswerSlotIsStillRefusedByName keeps the honest refusal in place: a record that asks
// for no answer from the reader, or asks for one this chat cannot supply, is named and never answered. Row
// 3.4 of the earlier change is the same rule, and TestADialogThisTransportCannotCarryIsNamedAndNeverAnswered
// is its existing proof.
func TestACallThatNamesNoAnswerSlotIsStillRefusedByName(t *testing.T) {
	for _, raw := range []map[string]any{
		{"id": "q-5", "method": "secretPanel", "title": "pick a panel"},
		{"id": "q-6", "method": "notify", "title": "the run finished", "options": []any{"ok"}},
		{"id": "q-7", "method": "setWidget", "title": "progress", "options": []any{"a", "b"}},
	} {
		if dialog, carried := dialogFromRequest(raw); carried {
			t.Fatalf("%q was carried as a question (%+v): a record that shows something is not a question, and a title with no answer slot is not a question either", raw["method"], dialog)
		}
	}
}
