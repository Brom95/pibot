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
// place in it.
type ListItem struct {
	Ordered bool
	Number  int
	Indent  int
	Text    string
	Task    bool
	Checked bool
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
	if m := taskListRe.FindStringSubmatch(rest); m != nil {
		return ListItem{Ordered: false, Indent: indent, Text: strings.TrimSpace(m[2]), Task: true, Checked: m[1] == "x" || m[1] == "X"}, true
	}
	marker, ordered, number, ok := ListMarkerLen(rest)
	if !ok {
		return ListItem{}, false
	}
	body := strings.TrimSpace(rest[marker:])
	if body == "" {
		return ListItem{}, false
	}
	return ListItem{Ordered: ordered, Number: number, Indent: indent, Text: body, Task: false, Checked: false}, true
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

// Add folds one parsed item into the run. An item indented deeper than the base
// continues the text of the item above it: that is how a wrapped list line keeps one
// checkbox instead of turning into a second one. Any other item is appended.
func (l *ListRun) Add(item ListItem, indent int) {
	if indent > l.BaseIndent && len(l.Items) > 0 {
		last := &l.Items[len(l.Items)-1]
		last.Text = strings.TrimSpace(last.Text + "\n" + item.Text)
		return
	}
	if l.Ordered && len(l.Items) == 0 {
		l.Start = item.Number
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
