// The two status-line elements a project's work adds - the change the work stands on, and the share of its
// task rows closed - are held by the chat's own record like the five that came before them: the same canonical
// order a menu lists and a line reads in, the same defaults for a chat that chose nothing, and the same
// round-trip through the state document. What is new is what a document written before them means: a field the
// file never held is not a choice the reader made, so the two new elements read as their defaults beside old
// choices that stay exactly as they were stored.
package manager

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/ui"
)

func TestTheWorkElementsJoinTheCanonicalOrderAtItsEnd(t *testing.T) {
	want := []StatusElement{"state", "project", "context", "tokens", "session", "change", "progress", "published"}
	got := StatusElements()
	if len(got) != len(want) {
		t.Fatalf("the canonical order holds %d elements (%v), want %d (%v)", len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("position %d of the order: got %q, want %q - a menu whose rows move between openings is a menu a reader presses the wrong row of", i, got[i], want[i])
		}
	}
}

func TestTheTwoNewNamesAreElementsAndAnUnknownNameIsStillNotOne(t *testing.T) {
	for _, name := range []string{"change", "progress"} {
		if _, known := ParseStatusElement(name); !known {
			t.Errorf("%q must be an element this machine holds: %v", name, StatusElements())
		}
	}
	for _, name := range []string{"changes", "progress-share", "row", ""} {
		if _, known := ParseStatusElement(name); known {
			t.Errorf("%q is not an element and must not parse as one", name)
		}
	}
}

func TestAFreshChatHoldsTheTwoNewElementsAtTheSameDefaultsAsTheRest(t *testing.T) {
	c := NewChatState()
	for _, name := range []string{"change", "progress"} {
		el := StatusElement(name)
		if !c.Visible(el) {
			t.Errorf("a chat that chose nothing has %q hidden; every element starts visible", name)
		}
		if got := c.Position(el); got != PositionFooter {
			t.Errorf("a chat that chose nothing has %q at %q; every element starts in the footer", name, got)
		}
	}
}

// The choice the reader makes is stored in the chat document and read back by the next process.
func TestTheChatDocumentRoundTripsTheTwoNewElementsChoices(t *testing.T) {
	dir := t.TempDir()
	store := NewStateStore(filepath.Join(dir, "state.json"))
	chats := map[int64]*ChatState{7: NewChatState()}
	if !chats[7].SetVisible("progress", false) {
		t.Fatalf("the record refuses to hold a choice about the progress element")
	}
	if !chats[7].SetPosition("change", PositionHeader) {
		t.Fatalf("the record refuses to hold a position for the change element")
	}
	if err := store.Save(chats); err != nil {
		t.Fatalf("Save: %v", err)
	}
	body, err := os.ReadFile(filepath.Join(dir, "state.json"))
	if err != nil {
		t.Fatalf("read the document: %v", err)
	}
	var shape map[string]any
	if err := json.Unmarshal(body, &shape); err != nil {
		t.Fatalf("the document is not JSON: %v", err)
	}
	one, _ := chatsOf(shape)["7"].(map[string]any)
	for _, field := range []string{"statusLineShowProgress", "statusLinePositionChange"} {
		if _, ok := one[field]; !ok {
			t.Errorf("the document holds no %q, so the choice written there is lost on the next start: %s", field, body)
		}
	}
	back, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	chat := back[7]
	if chat == nil {
		t.Fatalf("chat 7 is missing from the loaded document")
	}
	if chat.Visible("progress") {
		t.Errorf("the progress element was turned off and came back visible")
	}
	if got := chat.Position("change"); got != PositionHeader {
		t.Errorf("the change element was moved to the header and came back at %q", got)
	}
	if !chat.Visible("change") {
		t.Errorf("the change element was left at its default and came back hidden")
	}
}

// A document written before these two elements existed is not a document that chose to hide them: the choices
// it does hold survive, and what it never held reads as the default.
func TestADocumentWrittenBeforeTheTwoElementsKeepsItsChoicesAndGainsTheDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")
	// The shape of a document this repository wrote before the change and progress elements existed: the five
	// elements it had, with two of them deliberately off and one moved to the header.
	old := `{"chats":{"7":{"dir":"/srv/app","session":"s-7.jsonl","statusLineEnabled":true,"statusLineShowState":true,"statusLineShowProject":false,"statusLineShowContext":true,"statusLineShowTokens":false,"statusLineShowSession":true,"statusLinePositionState":"header","statusLinePositionProject":"footer","statusLinePositionContext":"footer","statusLinePositionTokens":"footer","statusLinePositionSession":"footer","cadence":"eachBlock"}}}`
	if err := os.WriteFile(path, []byte(old), 0o644); err != nil {
		t.Fatalf("write the old document: %v", err)
	}
	store := NewStateStore(path)
	back, err := store.Load()
	if err != nil {
		t.Fatalf("Load over a document written before the new elements: %v", err)
	}
	chat := back[7]
	if chat == nil {
		t.Fatalf("chat 7 is missing")
	}
	// What the old document chose stays chosen.
	if chat.Visible("tokens") {
		t.Errorf("the old document hid the tokens element and the reader gained it back")
	}
	if chat.Visible("project") {
		t.Errorf("the old document hid the project element and the reader gained it back")
	}
	if got := chat.Position("state"); got != PositionHeader {
		t.Errorf("the old document put the state element in the header; it came back at %q", got)
	}
	// What the old document never held is not a choice: the new elements read as their defaults.
	for _, name := range []string{"change", "progress"} {
		if !chat.Visible(StatusElement(name)) {
			t.Errorf("%q reads as hidden on a document that never held a field for it - an absent field is not a choice the reader made", name)
		}
		if got := chat.Position(StatusElement(name)); got != PositionFooter {
			t.Errorf("%q reads at %q on a document that never held a field for it; the default is the footer", name, got)
		}
	}
	// And the document is written back with the new fields present, so the next start reads one shape.
	if err := store.Save(map[int64]*ChatState{7: chat}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read the document back: %v", err)
	}
	var shape map[string]any
	if err := json.Unmarshal(body, &shape); err != nil {
		t.Fatalf("the document is not JSON: %v", err)
	}
	one, _ := chatsOf(shape)["7"].(map[string]any)
	for _, field := range []string{"statusLineShowChange", "statusLineShowProgress"} {
		v, ok := one[field]
		if !ok {
			t.Errorf("the rewritten document holds no %q: %s", field, body)
			continue
		}
		if v != true {
			t.Errorf("%q reads %v where the default visible was asked for", field, v)
		}
	}
}

// chatsOf is the envelope the state file has today: one "chats" object, whose keys are the chat ids as text.
func chatsOf(doc map[string]any) map[string]any {
	inner, _ := doc["chats"].(map[string]any)
	if inner == nil {
		return map[string]any{}
	}
	return inner
}

// The refusal of a name the machine does not hold lists the names it does hold, because a press that names
// nothing is a press a reader has to be able to correct from the answer alone. Since the change and progress
// elements joined the parts, the list carries seven names; it carried five before (the order test measured
// that: "the menu lists [state project context tokens session], want [... change progress]").
func TestTheRefusalOfAnUnknownElementNamesEveryElementTheMachineHolds(t *testing.T) {
	dir := t.TempDir()
	centre := NewCentre(NewBindings(), mustDetailStore(t), &recordingReporter{}).WithChatState(NewStateStore(filepath.Join(dir, "state.json")))
	err := centre.SetStatusElementVisibility(context.Background(), statuslineConv(7), "porcelain", true)
	if err == nil {
		t.Fatalf("a status line part named \"porcelain\" was accepted")
	}
	text := err.Error()
	for _, name := range []string{"state", "project", "context", "tokens", "session", "change", "progress"} {
		if !strings.Contains(text, name) {
			t.Errorf("the refusal does not name %q: %s", name, text)
		}
	}
	if strings.Contains(text, "porcelain is") {
		t.Errorf("the refusal absorbed the unknown name instead of refusing it: %s", text)
	}
}

// A reader's press on the settings screen reaches the centre as a visibility toggle and a position choice, and
// the two work elements go through that path like the five that came before them: the centre answers them in
// its settings list, a press on each changes the setting it names, and the answer after the press is what the
// next message is drawn from.
//
// This test was written after the two names joined the record, so it did not go red first: the red measured
// before the implementation was the canonical order ("the menu lists 5 elements, want 7") and the document
// round-trip ("the record refuses to hold a choice about the progress element"). It is kept because the press
// path is the one a reader actually uses, and a new element that only worked in the record would be a settings
// row that changes nothing.
func TestTheCentreAnswersAndChangesBothNewElementsThroughTheReadersPress(t *testing.T) {
	dir := t.TempDir()
	centre := NewCentre(NewBindings(), mustDetailStore(t), &recordingReporter{}).WithChatState(NewStateStore(filepath.Join(dir, "state.json")))
	chat := statuslineConv(31)

	// The centre's own settings answer carries both elements, at the defaults.
	before, err := centre.StatusSettings(context.Background(), chat)
	if err != nil {
		t.Fatalf("StatusSettings: %v", err)
	}
	seen := map[string]ui.StatusElementState{}
	for _, el := range before.Elements {
		seen[el.Name] = el
	}
	for _, name := range []string{"change", "progress"} {
		el, ok := seen[name]
		if !ok {
			t.Fatalf("the centre's settings answer carries no %q element: %+v", name, before.Elements)
		}
		if !el.Visible || el.Position != string(PositionFooter) {
			t.Errorf("%q starts at visible=%v position=%q; every element starts visible in the footer", name, el.Visible, el.Position)
		}
	}

	// A press on each element's visibility switch and on its position row.
	for _, name := range []string{"change", "progress"} {
		if err := centre.SetStatusElementVisibility(context.Background(), chat, name, false); err != nil {
			t.Fatalf("SetStatusElementVisibility(%s): %v", name, err)
		}
		if err := centre.SetStatusElementPosition(context.Background(), chat, name, "header"); err != nil {
			t.Fatalf("SetStatusElementPosition(%s): %v", name, err)
		}
	}
	after, err := centre.StatusSettings(context.Background(), chat)
	if err != nil {
		t.Fatalf("StatusSettings after the presses: %v", err)
	}
	for _, el := range after.Elements {
		if el.Name != "change" && el.Name != "progress" {
			continue
		}
		if el.Visible {
			t.Errorf("%q is still answered visible after the reader switched it off", el.Name)
		}
		if el.Position != string(PositionHeader) {
			t.Errorf("%q sits at %q after the reader moved it to the header", el.Name, el.Position)
		}
	}
	// And the choice outlives the process that made it: a fresh Manager raised over the same document reads the
	// chat back at Init, which is the path a restarted daemon takes, and the centre raised over that Manager
	// answers the settings the presses wrote.
	restarted := NewManager("/bin/false", nil, "/tmp", 2)
	restarted.SetStateFile(filepath.Join(dir, "state.json"))
	if err := restarted.Init(context.Background()); err != nil {
		t.Fatalf("the restarted manager could not read its state document: %v", err)
	}
	if got := restarted.StatusLineVisibility(31, "change"); got {
		t.Errorf("the restarted centre answers the change element visible; the reader switched it off and the document wrote it off")
	}
	if got := restarted.StatusLinePosition(31, "progress"); got != string(PositionHeader) {
		t.Errorf("the restarted centre answers the progress element at %q; the reader moved it to the header", got)
	}
	back, err := NewCentreFor(restarted, nil).StatusSettings(context.Background(), chat)
	if err != nil {
		t.Fatalf("StatusSettings over the written document: %v", err)
	}
	for _, el := range back.Elements {
		if el.Name != "change" && el.Name != "progress" {
			continue
		}
		if el.Visible || el.Position != string(PositionHeader) {
			t.Errorf("%q came back visible=%v position=%q from the document the presses wrote", el.Name, el.Visible, el.Position)
		}
	}
}
