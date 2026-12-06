// Row 1.3 of the-status-an-extension-publishes-reaches-the-one-live-line: the reader switches the published
// status and places it the way he does every other status line element, and the choice survives a restart.
package manager

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// TestTheChatRecordHoldsAChoiceAboutThePublishedElement is the settings half of the row: the published
// element is one the record can hold, so a press naming it is answered and it moves no other element.
func TestTheChatRecordHoldsAChoiceAboutThePublishedElement(t *testing.T) {
	c := NewChatState()
	if !c.SetVisible(ElementPublished, false) {
		t.Fatal("the record refused a choice about the published element: it is not one it can hold")
	}
	if c.Visible(ElementPublished) {
		t.Fatal("the reader hid the published element and the record still reports it visible")
	}
	if !c.SetPosition(ElementPublished, PositionHeader) {
		t.Fatal("the record refused to move the published element into the header")
	}
	if got := c.Position(ElementPublished); got != PositionHeader {
		t.Fatalf("the published element reads at %q, want the header the reader chose", got)
	}
	for _, el := range []StatusElement{ElementState, ElementProject, ElementContext, ElementTokens, ElementSession, ElementChange, ElementProgress} {
		if !c.Visible(el) {
			t.Fatalf("switching the published element off also hid %q", el)
		}
	}
}

// TestAPublishedElementChoiceWrittenToADocumentIsReadAfterARestart is the restart half: the choice is a
// field of the chat document, so the daemon that reads the document back answers with it.
func TestAPublishedElementChoiceWrittenToADocumentIsReadAfterARestart(t *testing.T) {
	c := NewChatState()
	c.SetVisible(ElementPublished, false)
	c.SetPosition(ElementPublished, PositionHeader)
	raw, err := json.Marshal(c)
	if err != nil {
		t.Fatalf("the record cannot be stored: %v", err)
	}
	for _, key := range []string{"statusLineShowPublished", "statusLinePositionPublished"} {
		if !strings.Contains(string(raw), key) {
			t.Fatalf("the stored record does not carry %s, and a choice that is not written is a choice that is lost: %s", key, raw)
		}
	}
	var back ChatState
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatalf("the stored record cannot be read back: %v", err)
	}
	back.SettleElementDefaults()
	if back.Visible(ElementPublished) {
		t.Fatal("the reader hid the published element and the restart brought it back")
	}
	if got := back.Position(ElementPublished); got != PositionHeader {
		t.Fatalf("after the restart the published element reads at %q, want the header he chose", got)
	}
}

// TestAChatDocumentWrittenBeforeThisElementExistedLeavesThePublishedElementVisible is the other half of
// the restart promise: a document that never held the field is not a reader who asked for it hidden.
func TestAChatDocumentWrittenBeforeThisElementExistedLeavesThePublishedElementVisible(t *testing.T) {
	var back ChatState
	if err := json.Unmarshal([]byte(`{"dir":"/srv/old","statusLineEnabled":true}`), &back); err != nil {
		t.Fatalf("an old-shaped document cannot be read: %v", err)
	}
	back.SettleElementDefaults()
	if !back.Visible(ElementPublished) {
		t.Fatal("a document that never held the published element hid it, which no reader asked for")
	}
	if got := back.Position(ElementPublished); got != StatusLineDefaultPosition {
		t.Fatalf("the published element sits at %q, want the default every element starts at", got)
	}
}

// TestEveryElementTheSettingsListResolvesFromTheNameTheirOwnMenuSends is the guard for the class the
// published element fell into: the name a menu row carries and the name a setting resolves are one name,
// so an element cannot join the list a reader is shown and stay unreachable to the door that keeps his
// choice.
func TestEveryElementTheSettingsListResolvesFromTheNameTheirOwnMenuSends(t *testing.T) {
	for _, held := range StatusElements() {
		got, ok := ParseStatusElement(string(held))
		if !ok {
			t.Errorf("%q is listed among the elements a status line is made of and refused as a name a press may carry: the row is shown to the reader and the choice he makes on it reaches nothing", held)
			continue
		}
		if got != held {
			t.Errorf("the name %q resolved to %q", held, got)
		}
	}
}

// TestAPressOnThePublishedElementReachesTheCentreDoorAndStands is the reader's own path measured end to
// end: the menu sends the element name, the centre's door resolves it, and the choice is read back after a
// restart. Written after a reader pressed Published status -> off twice and the element stayed in his line.
func TestAPressOnThePublishedElementReachesTheCentreDoorAndStands(t *testing.T) {
	centre, store := statuslineTestCentre(t, 118)
	ctx := context.Background()
	conv := statuslineConv(118)

	if err := centre.SetStatusElementVisibility(ctx, conv, string(ElementPublished), false); err != nil {
		t.Fatalf("the centre refused a press naming the element it itself lists: %v", err)
	}
	if err := centre.SetStatusElementPosition(ctx, conv, string(ElementPublished), string(PositionHeader)); err != nil {
		t.Fatalf("the centre refused to move the element it itself lists: %v", err)
	}

	restarted := NewCentre(NewBindings(), mustDetailStore(t), &recordingReporter{}).WithChatState(NewStateStore(store.Path()))
	restarted.Bindings().Replace(mustReloadChats(t, store))
	got, err := restarted.StatusSettings(ctx, conv)
	if err != nil {
		t.Fatalf("the restarted centre refused StatusSettings: %v", err)
	}
	var seen bool
	for _, element := range got.Elements {
		if element.Name != string(ElementPublished) {
			continue
		}
		seen = true
		if element.Visible {
			t.Errorf("the reader hid the published element and the settings answer it as shown: %+v", element)
		}
		if element.Position != string(PositionHeader) {
			t.Errorf("the reader put the published element in the header and it reads at %q: %+v", element.Position, element)
		}
	}
	if !seen {
		t.Errorf("the settings answer carries no published element at all: %+v", got.Elements)
	}
}
