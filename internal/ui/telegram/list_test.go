package telegram

import "testing"

// TestParseListItemSeparatesAMarkerFromBoldText pins the rule the streaming renderer
// depends on: a list marker needs a space after it, so bold text that opens a line is
// not a bullet. This is the difference between a list and a paragraph in a run answer.
func TestParseListItemSeparatesAMarkerFromBoldText(t *testing.T) {
	for _, line := range []string{"- item", "* item", "+ item", "1. item", "2) item"} {
		item, ok := ParseListItem(line)
		if !ok {
			t.Fatalf("%q is a list item and was refused", line)
		}
		if item.Text != "item" {
			t.Fatalf("%q parsed as text %q, not the item text", line, item.Text)
		}
	}
	for _, line := range []string{"1. item", "2) item"} {
		item, _ := ParseListItem(line)
		if !item.Ordered {
			t.Fatalf("%q is an ordered item and lost the flag", line)
		}
	}
	if item, _ := ParseListItem("  - nested"); item.Indent != 2 {
		t.Fatalf("a nested item reports indent %d, want 2", item.Indent)
	}
	for _, line := range []string{"*PHP:*", "-item", "1.item", "-", "1.", "plain text", "   ", "**bold**"} {
		if item, ok := ParseListItem(line); ok {
			t.Fatalf("%q is not a list item and parsed as %q", line, item.Text)
		}
	}
}

// TestParseListItemCarriesTheCheckboxState keeps a task list a task list: the box and its
// tick are what Telegram renders as a checkbox, so losing them loses the meaning.
func TestParseListItemCarriesTheCheckboxState(t *testing.T) {
	open, ok := ParseListItem("- [ ] buy milk")
	if !ok || !open.Task || open.Checked {
		t.Fatalf("an open box reads task=%v checked=%v", open.Task, open.Checked)
	}
	done, ok := ParseListItem("- [X] buy milk")
	if !ok || !done.Task || !done.Checked {
		t.Fatalf("a ticked box reads task=%v checked=%v", done.Task, done.Checked)
	}
	if open.Text != "buy milk" || done.Text != open.Text {
		t.Fatalf("the two boxes read %q and %q", open.Text, done.Text)
	}
}

// TestAListRunEndsWhenTheStyleChangesOrTheLineDedents states when the caller has to flush
// the list it is holding: a numbered item inside a bulleted list, or a line that comes
// back to the left margin, starts a new run.
func TestAListRunEndsWhenTheStyleChangesOrTheLineDedents(t *testing.T) {
	run := &ListRun{Ordered: false, BaseIndent: 2}
	if run.Accepts(ListItem{Ordered: true}, 2) {
		t.Fatal("an ordered item fits an unordered run")
	}
	if run.Accepts(ListItem{Ordered: false}, 0) {
		t.Fatal("a dedented item fits a run based at indent 2")
	}
	if !run.Accepts(ListItem{Ordered: false}, 2) || !run.Accepts(ListItem{Ordered: false}, 4) {
		t.Fatal("the same style at the base indent or deeper must stay in the run")
	}
}

// TestADeeperLineContinuesTheItemAboveItAndKeepsOneCheckbox states the two different things a deeper line is.
// A line that is not itself a list item continues the item above it, and the item keeps one checkbox - that is a
// wrapped sentence, not a second item. A line that IS an item, written at the depth a child is written at, is a
// child: it becomes an item of a list nested under its parent, with a checkbox of its own. The second half is
// what row 3.1 of render-agent-markdown-whole-in-telegram changed: the old reading folded a deeper item into its
// parent's text, so a parent with two children arrived as one item of three lines and a nested task item lost its
// box into its parent's.
func TestADeeperLineContinuesTheItemAboveItAndKeepsOneCheckbox(t *testing.T) {
	run := &ListRun{Ordered: false, BaseIndent: 0, Depth: 1}
	run.Add(ListItem{Text: "first item", ContentAt: 2}, 0)
	run.ContinueItem("wrapped tail", false)
	if len(run.Items) != 1 {
		t.Fatalf("a wrapped line made %d items, want one", len(run.Items))
	}
	if run.Items[0].Text != "first item\nwrapped tail" {
		t.Fatalf("the merged item reads %q", run.Items[0].Text)
	}
	if run.Items[0].Task {
		t.Fatal("the continuation line's box replaced the item's own")
	}
	run.Add(ListItem{Text: "second item", Task: true, Checked: true, ContentAt: 2}, 0)
	if len(run.Items) != 2 || !run.Items[1].Task || !run.Items[1].Checked {
		t.Fatalf("a new item at the base indent made %d items with box=%v", len(run.Items), run.Items[1].Task)
	}
	// A deeper item is a child, not a wrapped tail.
	run.Add(ListItem{Text: "child task", Task: true, Indent: 2, ContentAt: 4}, 2)
	if len(run.Items) != 2 {
		t.Fatalf("the child made a second item at the top level: %d", len(run.Items))
	}
	children := run.Items[1].Children
	if len(children) != 1 || len(children[0].Items) != 1 {
		t.Fatalf("the parent carries %d nested runs, want one run with one item", len(children))
	}
	child := children[0].Items[0]
	if !child.Task || child.Checked || child.Text != "child task" {
		t.Fatalf("the child reads %+v, want its own open checkbox", child)
	}
	if children[0].Depth != 2 {
		t.Fatalf("the nested run sits at depth %d, want 2", children[0].Depth)
	}
}
