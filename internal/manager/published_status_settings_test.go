// Row 1.3 of the-status-an-extension-publishes-reaches-the-one-live-line: the reader switches the published
// status and places it the way he does every other status line element, and the choice survives a restart.
package manager

import (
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
