package manager

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestAStoredRecordSaysWhatItSaysAndAnUnknownNameKeepsTheDefault states the two rules
// that were previously re-derived at six separate places, in one place: a record that
// exists reports what it holds — a hidden element stays hidden, an unset position reads
// as the default — and a name this record cannot hold falls back to the default rather
// than hiding something or moving it somewhere arbitrary. A chat with no record at all is
// the reader's starting point, and that decision belongs to whoever looks the chat up.
func TestAStoredRecordSaysWhatItSaysAndAnUnknownNameKeepsTheDefault(t *testing.T) {
	c := &ChatState{}
	if c.IsEnabled() {
		t.Fatal("a record that never set the switch reads as on")
	}
	// The five elements this record shape stores as a plain flag: an absent flag is a stored false, and a
	// stored false reads as hidden - the record says what it says.
	storedFlags := []StatusElement{ElementState, ElementProject, ElementContext, ElementTokens, ElementSession}
	for _, el := range storedFlags {
		if c.Visible(el) {
			t.Fatalf("element %q reads as visible in a record that does not show it", el)
		}
		if got := c.Position(el); got != StatusLineDefaultPosition {
			t.Fatalf("element %q sits at %q when the record stores no position; want %q", el, got, StatusLineDefaultPosition)
		}
	}
	// The two elements a project's work adds are held as "did this chat choose?" rather than as a flag,
	// because a chat document written before them existed holds no field for them and an absent field is not
	// a reader who asked for something to be hidden (statusline-element-placement, "A record written before
	// the new elements existed keeps its settings"). So here, where no choice was ever made, they read as
	// their defaults, and a chat that wants them off says so once.
	for _, el := range []StatusElement{ElementChange, ElementProgress} {
		if !c.Visible(el) {
			t.Fatalf("element %q reads as hidden where no choice about it was ever made", el)
		}
		if got := c.Position(el); got != StatusLineDefaultPosition {
			t.Fatalf("element %q sits at %q where no choice about it was ever made; want %q", el, got, StatusLineDefaultPosition)
		}
	}
	for _, el := range StatusElements() {
		c.SetVisible(el, true)
	}
	c.SetEnabled(true)
	for _, el := range StatusElements() {
		if !c.Visible(el) {
			t.Fatalf("element %q is still hidden after the record said to show it", el)
		}
	}
	if got := c.Visible("model"); got != StatusLineDefaultVisible {
		t.Fatalf("an element this record cannot hold reads as %v instead of the default", got)
	}
	if !StatusLineDefaultEnabled || !StatusLineDefaultVisible {
		t.Fatal("the stated defaults for a chat that never chose are no longer on-and-visible")
	}
}

// TestANewRecordStartsFromTheDocumentedShape is what a chat that never configured anything
// looks like: the reader knows in advance how a chat's output reads, so a record written
// while binding a project starts on-and-visible-at-the-footer rather than empty. An older
// stored document is read verbatim; this is only what a new record starts as.
func TestANewRecordStartsFromTheDocumentedShape(t *testing.T) {
	c := NewChatState()
	if !c.IsEnabled() {
		t.Fatal("a brand-new record starts with the status line off")
	}
	for _, el := range StatusElements() {
		if !c.Visible(el) {
			t.Fatalf("element %q starts hidden in a chat nobody hid it in", el)
		}
		if got := c.Position(el); got != StatusLineDefaultPosition {
			t.Fatalf("element %q starts at %q, want %q", el, got, StatusLineDefaultPosition)
		}
	}
	// A choice made on such a record is stored, not remembered only in memory.
	c.SetVisible(ElementContext, false)
	c.SetPosition(ElementTokens, PositionHeader)
	raw, err := json.Marshal(c)
	if err != nil {
		t.Fatalf("the record cannot be stored: %v", err)
	}
	var back ChatState
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatalf("the stored record cannot be read back: %v", err)
	}
	if back.Visible(ElementContext) || back.Position(ElementTokens) != PositionHeader {
		t.Fatalf("the choices made on a new record were not stored: context visible=%v, tokens position=%s", back.Visible(ElementContext), back.Position(ElementTokens))
	}
	if !back.Visible(ElementProject) {
		t.Fatal("hiding one element hid the elements nobody hid")
	}
}

// TestTheStatusLineMenuOrderIsFixed pins the order a reader sees the elements in, and
// the names the settings menu sends. A menu whose rows move, or an element renamed on
// one side only, is a press that changes something else. The two elements a project's work
// adds (agent-works-until-the-change-closes, 10.1) join the order at its end, so the five
// rows a reader already learned keep the places they had.
func TestTheStatusLineMenuOrderIsFixed(t *testing.T) {
	want := []StatusElement{ElementState, ElementProject, ElementContext, ElementTokens, ElementSession, ElementChange, ElementProgress, ElementPublished}
	got := StatusElements()
	if len(got) != len(want) {
		t.Fatalf("the menu lists %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("the menu lists %v, want %v", got, want)
		}
	}
	if names := []string{string(ElementState), string(ElementProject), string(ElementContext), string(ElementTokens), string(ElementSession), string(ElementChange), string(ElementProgress), string(ElementPublished)}; strings.Join(names, ",") != "state,project,context,tokens,session,change,progress,published" {
		t.Fatalf("the element names the menu sends are %v", names)
	}
	if pos := StatusPositions(); len(pos) != 2 || pos[0] != PositionHeader || pos[1] != PositionFooter {
		t.Fatalf("the positions a reader can choose are %v", pos)
	}
}

// TestAnUnknownElementNameIsReportedNotGuessed keeps a settings press that names nothing
// from quietly becoming a default: the caller has to be able to say no.
func TestAnUnknownElementNameIsReportedNotGuessed(t *testing.T) {
	c := &ChatState{}
	if _, ok := ParseStatusElement("model"); ok {
		t.Fatal("an element the centre does not have was accepted")
	}
	if c.SetVisible("model", false) {
		t.Fatal("an unknown element was written to")
	}
	if c.SetPosition("model", PositionHeader) {
		t.Fatal("an unknown element was moved")
	}
	if _, ok := ParseStatusPosition("middle"); ok {
		t.Fatal("a position that is neither header nor footer was accepted")
	}
	if got := c.Visible("model"); !got {
		t.Fatal("an unrecognised element was hidden instead of left at the default")
	}
}

// TestAStoredEmptyPositionReadsAsTheDefault is the real storage case: a state file
// written before positions existed reads back with empty strings, and that must mean the
// default rather than an element that sits nowhere.
func TestAStoredEmptyPositionReadsAsTheDefault(t *testing.T) {
	c := &ChatState{StatusLinePositionState: "", StatusLinePositionProject: "header", StatusLinePositionTokens: "nonsense"}
	if got := c.Position(ElementState); got != StatusLineDefaultPosition {
		t.Fatalf("an empty stored position reads as %q", got)
	}
	if got := c.Position(ElementTokens); got != StatusLineDefaultPosition {
		t.Fatalf("an unrecognisable stored position reads as %q instead of the default", got)
	}
	if got := c.Position(ElementProject); got != PositionHeader {
		t.Fatalf("a stored position was not read back: %q", got)
	}
}

// TestAReadersChoiceSurvivesTheDocumentIsWrittenAndReadBack proves the settings are
// durable in the shape the daemon actually stores, and pins the key names the state
// document uses, so a rename in the centre trips a test here and not only in the
// reader.
func TestAReadersChoiceSurvivesTheDocumentIsWrittenAndReadBack(t *testing.T) {
	c := &ChatState{Dir: "/srv/work", StatusLineEnabled: true}
	c.SetEnabled(true)
	for _, el := range StatusElements() {
		c.SetVisible(el, true)
	}
	c.SetVisible(ElementContext, false)
	c.SetPosition(ElementTokens, PositionHeader)
	raw, err := json.Marshal(c)
	if err != nil {
		t.Fatalf("the record cannot be stored: %v", err)
	}
	document := string(raw)
	for _, key := range []string{
		`"dir"`, `"session"`, `"statusLineEnabled"`, `"statusLineShowContext"`, `"statusLinePositionTokens"`,
	} {
		if !strings.Contains(document, key) {
			t.Fatalf("the stored record no longer carries %s: %s", key, document)
		}
	}
	var back ChatState
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatalf("the stored record cannot be read back: %v", err)
	}
	if back.Dir != "/srv/work" || !back.IsEnabled() {
		t.Fatalf("the binding or the switch was lost: dir=%q, enabled=%v", back.BoundDir(), back.IsEnabled())
	}
	if back.Visible(ElementContext) {
		t.Fatal("the reader hid the context element and the choice did not survive the document")
	}
	if !back.Visible(ElementState) {
		t.Fatal("the element the reader left visible came back hidden")
	}
	if got := back.Position(ElementTokens); got != PositionHeader {
		t.Fatalf("the element the reader moved to the header reads back at %q", got)
	}
}
