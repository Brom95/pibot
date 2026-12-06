// The two elements a project's work adds, rendered. What this pins is the fact and its shape: the change the
// work stands on appears by name, the share of its task rows appears as a share of rows, a project with
// nothing open contributes neither element and leaves the rest of the line exactly as it was, a change whose
// checklist is missing contributes only its name, and a row closed between two messages moves the figure on
// the next one - because the figures are read when the message is composed, not remembered from the last one.
package telegram

import (
	"context"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/manager"
)

// stubWork is the planning answer the bridge reads through its work door. The answers it gives are written by
// the test, and it counts the asks so a cached figure cannot pass as a read one.
type stubWork struct {
	answer manager.WorkAnswer
	err    error
	asks   int
}

func (s *stubWork) WorkForChat(chatID int64) (manager.WorkAnswer, error) {
	s.asks++
	return s.answer, s.err
}

// workStatusLineBot raises a status-line bot over the existing harness and installs the work door on it.
// The work elements are not in the positions map unless the test puts them there, which is how the harness
// reads them: an element with no entry sits at the default region, the footer.
func workStatusLineBot(t *testing.T, work *stubWork, positions map[string]string) (*Bot, *fakeTransport) {
	t.Helper()
	b, ft, _ := newStatusLineBot(t, "running", positions)
	// The work door is the seam's ask (row 1.2 and row 1.3 of
	// the-bridge-asks-the-centre-where-it-asks-the-orchestration); the stand-in keeps the answer under the older
	// name, and seamWork is the shape the bridge asks it in.
	b.work = seamWork{ports: work}
	return b, ft
}

func footerText(t *testing.T, ft *fakeTransport) string {
	t.Helper()
	blocks := richBlocks(ft.drafts[len(ft.drafts)-1].rm)
	for _, block := range blocks {
		if block["type"] == "footer" {
			return blockText(block)
		}
	}
	t.Fatalf("the message carries no footer block: %v", blocks)
	return ""
}

func headerText(t *testing.T, ft *fakeTransport) string {
	t.Helper()
	blocks := richBlocks(ft.drafts[len(ft.drafts)-1].rm)
	if len(blocks) == 0 {
		return ""
	}
	if blocks[0]["type"] != "paragraph" {
		return ""
	}
	return blockText(blocks[0])
}

// The default case: a chat that configured nothing, one open change, both elements visible.
func TestTheStatusLineCarriesTheChangeAndTheShareOfItsRows(t *testing.T) {
	work := &stubWork{answer: manager.WorkAnswer{Change: manager.WorkChange{
		Name: "agent-works-until-the-change-closes", Closed: 12, Open: 28, Total: 40, Share: 30, HasChecklist: true,
		GoalState: "active", Holder: "01a1bbbb-0000",
	}}}
	b, ft := workStatusLineBot(t, work, nil)
	b.StreamStartHandler(context.Background(), 200)
	line := footerText(t, ft)
	if !strings.Contains(line, "agent-works-until-the-change-closes") {
		t.Errorf("the status line does not carry the change the work stands on: %q", line)
	}
	if !strings.Contains(line, "12") || !strings.Contains(line, "40") {
		t.Errorf("the status line does not carry 12 closed rows of 40: %q", line)
	}
	// The figure reads as a share of rows and not of something else: the word the table chooses names what is
	// counted.
	if !strings.Contains(line, "row") && !strings.Contains(line, "task") {
		t.Errorf("the figure in %q does not say what it counts - a number over a number could be anything", line)
	}
	// And the elements that were there before are still there, in the same order.
	for _, want := range []string{"⏳", "alpha"} {
		if !strings.Contains(line, want) {
			t.Errorf("the work elements displaced the element that shows %q: %q", want, line)
		}
	}
	if strings.Index(line, "alpha") > strings.Index(line, "agent-works") {
		t.Errorf("the change element does not sit after the project element in the fixed order: %q", line)
	}
}

// The chat's owner can put them in the header region instead, like every other element.
func TestTheWorkElementsSitInWhicheverRegionTheChatChose(t *testing.T) {
	work := &stubWork{answer: manager.WorkAnswer{Change: manager.WorkChange{Name: "beta-change", Closed: 3, Total: 7, Share: 43, HasChecklist: true}}}
	b, ft := workStatusLineBot(t, work, map[string]string{"state": "header", "change": "header", "progress": "header"})
	b.StreamStartHandler(context.Background(), 200)
	head := headerText(t, ft)
	if !strings.Contains(head, "beta-change") || !strings.Contains(head, "3") || !strings.Contains(head, "7") {
		t.Errorf("the header region does not carry the change and its share: %q", head)
	}
	foot := footerText(t, ft)
	if strings.Contains(foot, "beta-change") {
		t.Errorf("an element the chat put in the header also appears in the footer: %q", foot)
	}
}

// Both elements switch off separately: the name without the figure, and the figure without the name.
func TestTheTwoWorkElementsSwitchOffSeparately(t *testing.T) {
	work := &stubWork{answer: manager.WorkAnswer{Change: manager.WorkChange{Name: "solo-name", Closed: 12, Total: 40, Share: 30, HasChecklist: true}}}
	b, ft := workStatusLineBot(t, work, map[string]string{"progress": "footer"})
	// The harness reports visibility for every element; a chat that hid the progress element answers false for
	// it and true for the rest.
	if err := b.statusline.SetStatusElementVisibility(context.Background(), chatRef(200), "progress", false); err != nil {
		t.Fatalf("the stand-in refuses to hide the progress element: %v", err)
	}
	b.StreamStartHandler(context.Background(), 200)
	line := footerText(t, ft)
	if !strings.Contains(line, "solo-name") {
		t.Errorf("the change element was left visible and the line lost it: %q", line)
	}
	if strings.Contains(line, "40") {
		t.Errorf("the progress element was switched off and the share of rows is still in the line: %q", line)
	}
}

// A project with nothing open, and a chat bound to no project at all: neither element, and every other element
// of the line exactly where it was.
func TestAProjectWithNothingOpenContributesNeitherElement(t *testing.T) {
	baseline, baseFt := workStatusLineBot(t, &stubWork{answer: manager.WorkAnswer{None: true}}, nil)
	baseline.StreamStartHandler(context.Background(), 200)
	before := footerText(t, baseFt)

	work := &stubWork{answer: manager.WorkAnswer{Change: manager.WorkChange{Name: "later-change", Closed: 12, Total: 40, Share: 30, HasChecklist: true}}}
	after, afterFt := workStatusLineBot(t, work, nil)
	after.StreamStartHandler(context.Background(), 200)
	grown := footerText(t, afterFt)

	if strings.Contains(before, "later-change") {
		t.Errorf("a project with nothing open was answered a change name: %q", before)
	}
	if strings.Contains(before, "/40") || strings.Contains(before, "of 40") {
		t.Errorf("a project with nothing open was answered a share of rows: %q", before)
	}
	for _, want := range []string{"⏳", "alpha"} {
		if !strings.Contains(before, want) {
			t.Errorf("the quiet project's line lost %q: %q", want, before)
		}
	}
	if !strings.Contains(grown, "later-change") {
		t.Errorf("the same line with an open change does not show it: %q", grown)
	}
}

// A change whose checklist is missing answers its name and no share at all: 0 over 0 is not a figure.
func TestAChangeWithNoChecklistContributesOnlyItsName(t *testing.T) {
	work := &stubWork{answer: manager.WorkAnswer{Change: manager.WorkChange{Name: "proposal-only", HasChecklist: false}}}
	b, ft := workStatusLineBot(t, work, nil)
	b.StreamStartHandler(context.Background(), 200)
	line := footerText(t, ft)
	if !strings.Contains(line, "proposal-only") {
		t.Errorf("a change with no checklist lost its name: %q", line)
	}
	if strings.Contains(line, "0/0") || strings.Contains(line, "0%") {
		t.Errorf("a change with no checklist was answered an empty share: %q", line)
	}
}

// Several open changes with nothing naming one: the line says nothing about which one the work stands on,
// because picking one would be a claim the machine cannot make.
func TestSeveralOpenChangesWithNothingNamingOneContributeNoName(t *testing.T) {
	work := &stubWork{answer: manager.WorkAnswer{Several: true, Names: []string{"alpha-work", "beta-work"}}}
	b, ft := workStatusLineBot(t, work, nil)
	b.StreamStartHandler(context.Background(), 200)
	line := footerText(t, ft)
	for _, name := range []string{"alpha-work", "beta-work"} {
		if strings.Contains(line, name) {
			t.Errorf("the status line named %q out of several open changes nothing distinguishes: %q", name, line)
		}
	}
	for _, want := range []string{"⏳", "alpha"} {
		if !strings.Contains(line, want) {
			t.Errorf("the several-changes case lost the element that shows %q: %q", want, line)
		}
	}
}

// 10.4's other half, and 8.2's rendering side: a row closed between two messages moves the figure on the next
// one. The figures are read as the message is composed, and the same line twice would be a figure the reader
// was told twice.
func TestTheFigureMovesOnTheNextMessageAfterARowIsClosed(t *testing.T) {
	work := &stubWork{answer: manager.WorkAnswer{Change: manager.WorkChange{Name: "moving-work", Closed: 12, Total: 40, Share: 30, HasChecklist: true}}}
	b, ft := workStatusLineBot(t, work, nil)
	ctx := context.Background()
	b.StreamStartHandler(ctx, 200)
	first := footerText(t, ft)
	if !strings.Contains(first, "12") {
		t.Fatalf("the first message does not carry 12 closed rows: %q", first)
	}
	// A row closes between the two messages - the same fact the agent's own door writes.
	work.answer = manager.WorkAnswer{Change: manager.WorkChange{Name: "moving-work", Closed: 13, Total: 40, Share: 33, HasChecklist: true}}
	b.StreamUpdateHandler(ctx, 200, streamBlockForTag("thinking", "the row is closed now"))
	second := footerText(t, ft)
	if !strings.Contains(second, "13") {
		t.Errorf("a row closed and the next message still carries the old figure: %q (the first said %q)", second, first)
	}
	if work.asks < 2 {
		t.Errorf("the bridge asked the planning reader %d times over two messages; a figure kept from the first message is a figure the reader was told twice", work.asks)
	}
}

// The planning reader failing is a fact about the project, not a reason to break a message: the line loses the
// two elements and keeps everything else, and the ask count shows the bridge asked rather than assumed.
func TestAPlanningReaderFailureCostsTheTwoElementsAndNothingElse(t *testing.T) {
	work := &stubWork{err: errPlanningUnreadable}
	b, ft := workStatusLineBot(t, work, nil)
	b.StreamStartHandler(context.Background(), 200)
	line := footerText(t, ft)
	for _, want := range []string{"⏳", "alpha"} {
		if !strings.Contains(line, want) {
			t.Errorf("the planning reader failed and the line lost %q: %q", want, line)
		}
	}
	if strings.Contains(line, "%") {
		t.Errorf("a failed read was answered some share of rows: %q", line)
	}
	if work.asks == 0 {
		t.Errorf("the bridge answered the line without asking the planning reader, which is how a guess gets drawn")
	}
}

// The order a status line joins its elements in is the machine's canonical one, and the bridge does not keep a
// second copy of the list where a new element could be left out.
func TestTheBridgeDrawsEveryElementTheMachineHoldsInTheCanonicalOrder(t *testing.T) {
	got := statusElementNames()
	want := make([]string, 0, len(manager.StatusElements()))
	for _, el := range manager.StatusElements() {
		want = append(want, string(el))
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("the bridge draws %v; the machine holds %v - a status line that quietly drops an element is a settings row that changes something else", got, want)
	}
}

var errPlanningUnreadable = &planningFailure{}

type planningFailure struct{}

func (*planningFailure) Error() string { return "the planning directory could not be read" }
