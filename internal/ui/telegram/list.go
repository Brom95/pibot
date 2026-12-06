package telegram

import (
	"regexp"
	"strconv"
	"strings"
)

// LeadingSpaces counts the leading spaces of a line, i.e. its indentation. A list run
// needs the count to decide whether a line continues the item above it or starts a new
// one, so the count belongs to the presentation layer rather than to a caller.
func LeadingSpaces(line string) int {
	n := 0
	for n < len(line) && line[n] == ' ' {
		n++
	}
	return n
}

// ListItem is one parsed markdown list item. Indent is the item's leading spaces and Number is the digits an
// ordered marker carried - the number the agent wrote, which is where the list starts counting, not the item's
// place in it. ContentAt is the column the item's own text begins at, which is how deep a line has to be
// indented to belong under this item rather than beside it. Marker is the marker as it was written, kept so that
// an item too deep to nest still reaches the reader with the marker it has.
type ListItem struct {
	Ordered   bool
	Number    int
	Indent    int
	ContentAt int
	Marker    string
	Text      string
	Task      bool
	Checked   bool
}

// taskListRe matches a task-list item: "- [ ] do thing" / "- [x] done".
var taskListRe = regexp.MustCompile(`^[-*+]\s+\[([ xX])\]\s+(.*)$`)

// ParseListItem reports whether a line is a markdown list item and describes it: text,
// checkbox state, ordered flag and indentation. A marker must be followed by a space,
// which is the rule that keeps "*PHP:*" bold text instead of a bullet.
func ParseListItem(line string) (ListItem, bool) {
	t := strings.TrimRight(line, " \t")
	indent := LeadingSpaces(t)
	rest := strings.TrimSpace(t[indent:])
	if rest == "" {
		return ListItem{}, false
	}
	if loc := taskListRe.FindStringSubmatchIndex(rest); loc != nil {
		body := strings.TrimSpace(rest[loc[4]:loc[5]])
		if body == "" {
			return ListItem{}, false
		}
		// The box belongs to the marker for indentation, not to the item's text: "- [ ] " stands where a
		// bullet's "- " does, and a child of this item is written at the same depth under it as under a bullet.
		// Reading the box as text would demand two more spaces of indent from every nested task list than an
		// answer carries.
		markerEnd := strings.LastIndex(rest[:loc[4]], "]") + 1
		return ListItem{
			Ordered:   false,
			Indent:    indent,
			ContentAt: indent + loc[2] - 1,
			Marker:    rest[:markerEnd],
			Text:      body,
			Task:      true,
			Checked:   rest[loc[2]] == 'x' || rest[loc[2]] == 'X',
		}, true
	}
	marker, ordered, number, ok := ListMarkerLen(rest)
	if !ok {
		return ListItem{}, false
	}
	body := strings.TrimSpace(rest[marker:])
	if body == "" {
		return ListItem{}, false
	}
	contentAt := indent + marker
	for contentAt-indent < len(rest) && (rest[contentAt-indent] == ' ' || rest[contentAt-indent] == '\t') {
		contentAt++
	}
	return ListItem{
		Ordered:   ordered,
		Number:    number,
		Indent:    indent,
		ContentAt: contentAt,
		Marker:    strings.TrimRight(rest[:marker], " \t"),
		Text:      body,
	}, true
}

// ListMarkerLen reports how many bytes the list marker at the head of a line takes, whether it is an ordered
// marker, and the number it carries. It is the one reading of what a list marker is, shared by the block parser
// that mints list items and by the prose paths that strip a marker from an item or keep it in a line of prose:
// the reading that read a marker as one digit left "10. ten" to prose, where the other reading then ate the
// number, and the two are one rule.
//
// A marker is the marker plus its delimiter plus the space after it: "- item", "1. item", "23) item". A number
// and a space is prose - the line that counts things, the year a line opens with - and a marker with nothing
// after it is nothing.
func ListMarkerLen(s string) (markerLen int, ordered bool, number int, ok bool) {
	if s == "" {
		return 0, false, 0, false
	}
	if c := s[0]; c == '-' || c == '*' || c == '+' {
		if len(s) < 2 || (s[1] != ' ' && s[1] != '\t') {
			return 0, false, 0, false
		}
		return 1, false, 0, true
	}
	if s[0] < '0' || s[0] > '9' {
		return 0, false, 0, false
	}
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == 0 || i >= len(s) {
		return 0, false, 0, false
	}
	if s[i] != '.' && s[i] != ')' {
		return 0, false, 0, false
	}
	if i+1 < len(s) && s[i+1] != ' ' && s[i+1] != '\t' {
		return 0, false, 0, false
	}
	n, err := strconv.Atoi(s[:i])
	if err != nil {
		// A run of digits the reader wrote as a marker but no parser can hold a number for: it stays prose.
		return 0, false, 0, false
	}
	return i + 1, true, n, true
}

// listNestingMax is how deep the bridge nests one list inside another. Telegram allows 16 levels of nested
// formatting and blocks in one rich message - the transport declares that number - and the bridge stays inside
// it with room for the blocks a list arrives inside: the collapsible of a thinking or tool block, the quotation
// an item may carry. An item deeper than this ceiling reaches the reader inside the deepest block allowed, with
// the marker it was written with in front of its text, so nothing is lost to the ceiling.
const listNestingMax = 8

// ListEntry is one item of a list run, already separated from the markdown that
// produced it and waiting for the block that renders it.
type ListEntry struct {
	Text    string
	Task    bool
	Checked bool
	// Inside holds the paragraphs the agent wrote inside this item after its own line - a paragraph set off
	// from the item by a blank line and indented into it. A list item carries an array of blocks precisely so
	// that they have somewhere to live; before they did, the paragraph ended the list and the item after it
	// began counting again at the number of its own marker.
	Inside []string
	// Children are the lists the agent wrote under this item. An item's blocks are an array for exactly this:
	// a nested list has somewhere to live inside its parent, so the children keep their own bullets, numbers
	// and checkboxes instead of folding into their parent's sentence as a run of lines.
	Children []*ListRun
}

// ListRun is the markdown list currently being read: its style, its base indentation
// and the items collected so far. A run is not a rendered block - rendering is a
// separate step - and a run ends before an item that changes its style or dedents.
type ListRun struct {
	Ordered    bool
	BaseIndent int
	Items      []ListEntry
	// Start is the number the first ordered marker of this run carried. Markdown reads the number of the
	// first item as where the list begins and counts one past each item after it, ignoring the later markers:
	// an answer that writes "1." on every item is one list counted 1, 2, 3, and a list opened "3." is counted
	// from 3.
	Start int
	// ContentAt is the column the text of this run's items begins at, taken from its first item: a line
	// indented at least that deep belongs under the item above it, and a shallower line belongs beside it.
	// Two spaces under a "- " bullet is a child; one space is a sibling the reader did not mean to nest.
	ContentAt int
	// Depth is how deep this run sits: 1 for a run at the top level of an answer, one deeper for every run
	// nested inside an item. It is what keeps the minted payload inside the transport's nesting budget.
	Depth int
}

// ValueAt is the number the item at i carries: where the run started, counted one past the item before it.
func (l *ListRun) ValueAt(i int) int {
	return l.Start + i
}

// Accepts reports whether an item belongs to this run. A change of style (ordered
// against unordered) or an indent shallower than the run's base ends the run, so the
// caller has to flush what it holds before starting a new one.
func (l *ListRun) Accepts(item ListItem, indent int) bool {
	return l.Ordered == item.Ordered && indent >= l.BaseIndent
}

// Add folds one parsed item into the run. An item indented at least to the column its run's text begins at is a
// child of the item above it, and becomes an item of a list run nested under that item - which is where its own
// bullets, numbers and checkboxes live. An item at the run's own indent is appended. The old reading folded a
// deeper item into its parent's sentence, so "- top" with two children under it arrived as one item whose text
// was three lines, and a nested task item lost its box into its parent's box.
func (l *ListRun) Add(item ListItem, indent int) {
	if len(l.Items) > 0 && indent > l.BaseIndent && indent >= l.ContentAt {
		last := &l.Items[len(l.Items)-1]
		if n := len(last.Children); n > 0 {
			child := last.Children[n-1]
			if child.Ordered == item.Ordered && child.BaseIndent <= indent {
				// The same nested list: at its own indent the item is another item of it, and deeper still it
				// nests again inside that list's last item.
				child.Add(item, indent)
				return
			}
		}
		if l.Depth >= listNestingMax {
			// Past the ceiling the transport allows, the item cannot become a block of its own. It joins its
			// parent's text with the marker it was written with, set a space and a bit in from the margin so the
			// prose path reads it as the item's own text and not as the start of a list it cannot draw: the
			// marker the agent wrote is what the reader sees, only indented.
			nested := strings.Repeat("\u00a0", 2) + item.Marker + " " + item.Text
			last.Text = strings.TrimSpace(last.Text + "\n" + nested)
			return
		}
		child := &ListRun{Ordered: item.Ordered, BaseIndent: indent, ContentAt: item.ContentAt, Depth: l.Depth + 1}
		last.Children = append(last.Children, child)
		child.Add(item, indent)
		return
	}
	if l.Ordered && len(l.Items) == 0 {
		l.Start = item.Number
	}
	if len(l.Items) == 0 {
		l.ContentAt = item.ContentAt
	}
	l.Items = append(l.Items, ListEntry{Text: item.Text, Task: item.Task, Checked: item.Checked})
}

// ContinuesItem reports whether a line that is not itself a list item belongs to the item the run is on.
// Markdown answers this twice: a line indented deeper than the run's base is the item's own continuation, and
// a line at the margin with no blank line above it is a lazy continuation of the same item. With a blank line
// between, only an indented line still belongs to the item - a paragraph at the margin is the answer's prose,
// and the list ends there.
func (l *ListRun) ContinuesItem(indent int, afterBlankLine bool) bool {
	if len(l.Items) == 0 {
		return false
	}
	if afterBlankLine {
		return indent > l.BaseIndent
	}
	return true
}

// ContinueItem folds a continuation line into the item the run is on. A paragraph set off by a blank line
// becomes a block of its own inside the item; anything else joins the item's own text, so a wrapped item stays
// one item with one checkbox.
func (l *ListRun) ContinueItem(text string, asParagraph bool) {
	if len(l.Items) == 0 {
		return
	}
	last := &l.Items[len(l.Items)-1]
	if asParagraph {
		last.Inside = append(last.Inside, text)
		return
	}
	last.Text = strings.TrimSpace(last.Text + "\n" + text)
}
