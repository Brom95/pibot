package telegram

import (
	"regexp"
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

// ListItem is one parsed markdown list item. Indent is the item's leading spaces.
type ListItem struct {
	Ordered bool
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
	ordered := false
	body := rest
	if len(rest) > 0 && (rest[0] == '-' || rest[0] == '*' || rest[0] == '+') {
		// A list marker must be followed by a space: "- item" / "* item".
		// "*PHP:*" is bold text, not a list item.
		if len(rest) < 2 || rest[1] != ' ' {
			return ListItem{}, false
		}
		body = rest[1:]
	} else if len(rest) > 2 && rest[0] >= '0' && rest[0] <= '9' && (rest[1] == '.' || rest[1] == ')') {
		if len(rest) < 3 || rest[2] != ' ' {
			return ListItem{}, false
		}
		ordered = true
		body = rest[2:]
	} else {
		return ListItem{}, false
	}
	body = strings.TrimSpace(body)
	if body == "" {
		return ListItem{}, false
	}
	return ListItem{Ordered: ordered, Indent: indent, Text: body, Task: false, Checked: false}, true
}

// ListEntry is one item of a list run, already separated from the markdown that
// produced it and waiting for the block that renders it.
type ListEntry struct {
	Text    string
	Task    bool
	Checked bool
}

// ListRun is the markdown list currently being read: its style, its base indentation
// and the items collected so far. A run is not a rendered block - rendering is a
// separate step - and a run ends before an item that changes its style or dedents.
type ListRun struct {
	Ordered    bool
	BaseIndent int
	Items      []ListEntry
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
	l.Items = append(l.Items, ListEntry{Text: item.Text, Task: item.Task, Checked: item.Checked})
}
