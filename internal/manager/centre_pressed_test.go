package manager

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/ui"
)

// A press arrives as an intent, not as a key: the key is minted where the transport's byte rules live
// (Telegram allows 1 to 64 bytes of UTF-8 for one), so the centre is handed the owner and the item, and
// answers for the owners whose meaning it holds.

// pressedCentre builds a centre that can hold a reader's settings: a chat document, a verbosity store, and
// a conversation with a chat behind it.
func pressedCentre(t *testing.T) (*Centre, contract.ConversationID) {
	t.Helper()
	bindings := NewBindings()
	bindings.Ensure(42)
	centre := NewCentre(bindings, mustDetailStore(t), &recordingReporter{})
	centre.state = NewStateStore(filepath.Join(t.TempDir(), "pibot-state.json"))
	return centre, contract.ConversationIDFromInt64(42)
}

// TestAPressOfTheDetailOwnerSetsTheLevelThisCentreReadsBack is the press answered by the centre: the
// verbosity ends up in the store the centre keeps, and the read-back through the same centre sees it.
//
// Fails when: the press is ignored, the level lands somewhere the read-back cannot see, or a press of this
// owner ends up with a second source for the same setting.
func TestAPressOfTheDetailOwnerSetsTheLevelThisCentreReadsBack(t *testing.T) {
	centre, conv := pressedCentre(t)
	if err := centre.Pressed(context.Background(), conv, ui.PressedIntent{Owner: PressedOwnerDetail, Item: "thinking:full"}); err != nil {
		t.Fatalf("the centre refused a press of an owner it names: %v", err)
	}
	if got := centre.details.Levels().Thinking; got != DetailFull {
		t.Errorf("after a detail press the thinking level is %q, want %q", got, DetailFull)
	}
}

// TestAPressOfTheDetailOwnerCarryingSomethingThatIsNotStreamAndLevelIsReported keeps a malformed item from
// being repaired into a guess: the centre says what shape it needed and changes nothing.
func TestAPressOfTheDetailOwnerCarryingSomethingThatIsNotStreamAndLevelIsReported(t *testing.T) {
	centre, conv := pressedCentre(t)
	before := centre.details.Levels().Thinking
	err := centre.Pressed(context.Background(), conv, ui.PressedIntent{Owner: PressedOwnerDetail, Item: "thinking"})
	if err == nil {
		t.Fatal("a detail press with no level was accepted")
	}
	if !strings.Contains(err.Error(), "<stream>:<level>") {
		t.Errorf("the report %q does not say the shape it needed", err.Error())
	}
	if centre.details.Levels().Thinking != before {
		t.Error("the refused press still changed the verbosity")
	}
}

// TestAPressOfTheStatuslineOwnerFlipsWhatTheDocumentSays is the reason the centre reads the value first: a
// press states an intent ("the other way"), so the value the interface believed it cannot decide the
// outcome, and two interfaces or a stale screen cannot pin a setting open.
//
// Fails when: the flip depends on a value the caller supplied, or the whole status line switch does not
// move on an "enabled" press.
func TestAPressOfTheStatuslineOwnerFlipsWhatTheDocumentSays(t *testing.T) {
	centre, conv := pressedCentre(t)
	if err := centre.SetStatusEnabled(context.Background(), conv, true); err != nil {
		t.Fatalf("the centre refused its own settings ask: %v", err)
	}
	if err := centre.Pressed(context.Background(), conv, ui.PressedIntent{Owner: PressedOwnerStatusline, Item: "enabled"}); err != nil {
		t.Fatalf("the centre refused a press of an owner it names: %v", err)
	}
	settings, err := centre.StatusSettings(context.Background(), conv)
	if err != nil {
		t.Fatalf("StatusSettings refused: %v", err)
	}
	if settings.Enabled {
		t.Error("an enabled press left the status line on")
	}

	// The same for one element: the press names the element, the centre reads its visibility and moves it.
	var tokensBefore bool
	for _, element := range settings.Elements {
		if element.Name == string(ElementTokens) {
			tokensBefore = element.Visible
		}
	}
	if err := centre.Pressed(context.Background(), conv, ui.PressedIntent{Owner: PressedOwnerStatusline, Item: "toggle:" + string(ElementTokens)}); err != nil {
		t.Fatalf("the centre refused an element press: %v", err)
	}
	after, err := centre.StatusSettings(context.Background(), conv)
	if err != nil {
		t.Fatalf("StatusSettings refused: %v", err)
	}
	var tokensAfter bool
	for _, element := range after.Elements {
		if element.Name == string(ElementTokens) {
			tokensAfter = element.Visible
		}
	}
	if tokensAfter == tokensBefore {
		t.Errorf("toggling %q left visibility at %t, which means the press did not move the document", ElementTokens, tokensAfter)
	}
}

// TestAPressOfTheStatuslineOwnerMovesAnElementToTheOtherPlace covers the second item shape: the two places
// an element can sit are the ones this package declares, and a press naming a third is reported.
func TestAPressOfTheStatuslineOwnerMovesAnElementToTheOtherPlace(t *testing.T) {
	centre, conv := pressedCentre(t)
	item := "position:" + string(ElementTokens) + ":" + string(PositionHeader)
	if err := centre.Pressed(context.Background(), conv, ui.PressedIntent{Owner: PressedOwnerStatusline, Item: item}); err != nil {
		t.Fatalf("the centre refused a position press: %v", err)
	}
	settings, err := centre.StatusSettings(context.Background(), conv)
	if err != nil {
		t.Fatalf("StatusSettings refused: %v", err)
	}
	for _, element := range settings.Elements {
		if element.Name == string(ElementTokens) && element.Position != string(PositionHeader) {
			t.Errorf("the tokens element sits at %q, want %q", element.Position, PositionHeader)
		}
	}

	if err := centre.Pressed(context.Background(), conv, ui.PressedIntent{Owner: PressedOwnerStatusline, Item: "position:" + string(ElementTokens) + ":above"}); err == nil {
		t.Error("a press naming a place a status line element cannot sit in was accepted")
	}
}

// TestAPressForAnElementThatIsNotOneOfTheElementsIsReported keeps a typo from creating a setting for an
// element nothing renders.
func TestAPressForAnElementThatIsNotOneOfTheElementsIsReported(t *testing.T) {
	centre, conv := pressedCentre(t)
	if err := centre.Pressed(context.Background(), conv, ui.PressedIntent{Owner: PressedOwnerStatusline, Item: "toggle:weather"}); err == nil {
		t.Fatal("the centre accepted a toggle for an element it does not know")
	}
	settings, err := centre.StatusSettings(context.Background(), conv)
	if err != nil {
		t.Fatalf("StatusSettings refused: %v", err)
	}
	for _, element := range settings.Elements {
		if element.Name == "weather" {
			t.Error("the refused press created an element named weather")
		}
	}
}

// TestAPressOfAnOwnerTheCentreDoesNotHoldIsRefusedNamingTheOwnersItKnows is the half that keeps the ask from
// swallowing meaning: the refusal names the owner and lists the owners that do have an answer here.
func TestAPressOfAnOwnerTheCentreDoesNotHoldIsRefusedNamingTheOwnersItKnows(t *testing.T) {
	centre, conv := pressedCentre(t)
	err := centre.Pressed(context.Background(), conv, ui.PressedIntent{Owner: "navigation", Item: "next"})
	if err == nil {
		t.Fatal("a press of an owner nothing here means anything about was accepted")
	}
	text := err.Error()
	if !strings.Contains(text, "navigation") || !strings.Contains(text, PressedOwnerDetail) || !strings.Contains(text, PressedOwnerStatusline) {
		t.Errorf("the refusal %q does not name both the owner it cannot answer and the owners it can", text)
	}
}
