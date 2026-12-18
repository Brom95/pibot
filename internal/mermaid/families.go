package mermaid

import (
	"fmt"
	"strings"
)

// The class, state and er families share one shape: bodies standing in rows and links
// between them, each family drawing its links in its own kind - an open triangle for
// inheritance, a filled diamond for composition, an open one for aggregation, a plain
// head for association, a dashed head for dependency, and the cardinality words for er.
// One model carries them all; the dialects differ only in what they write.

type entBox struct {
	id    string
	title string
	rows  []string
	x     int // the column of the box's left wall
	y     int // the row of the box's top edge
	w     int
	h     int
}

type entLink struct {
	from  string
	to    string
	label string
	kind  string // inherit, compose, aggregate, assoc, depend, rel
	lcard string
	rcard string
}

type entGraph struct {
	boxes  []*entBox
	byID   map[string]*entBox
	links  []entLink
	starts []string
	ends   []string
	width  int
	height int
}

// familyKinds names the dialects the family paints.
var familyKinds = []string{"classdiagram", "statediagram", "statediagram-v2", "erdiagram"}

// isFamilyHeader answers whether a source opens one of the family's dialects.
func isFamilyHeader(src string) bool {
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(stripComment(raw))
		if line == "" {
			continue
		}
		lower := strings.ToLower(line)
		for _, kind := range familyKinds {
			if strings.HasPrefix(lower, kind) {
				return true
			}
		}
		return false
	}
	return false
}

// familyKind answers which dialect a source opens.
func familyKind(src string) string {
	for _, raw := range strings.Split(src, "\n") {
		line := strings.ToLower(strings.TrimSpace(stripComment(raw)))
		if line == "" {
			continue
		}
		for _, kind := range familyKinds {
			if strings.HasPrefix(line, kind) {
				return kind
			}
		}
		return ""
	}
	return ""
}

// parseFamily reads one of the dialects into the shared model.
func parseFamily(src string) (*entGraph, error) {
	g := &entGraph{byID: map[string]*entBox{}}
	var openBox *entBox
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(stripComment(raw))
		if line == "" {
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "classdiagram") || strings.HasPrefix(lower, "statediagram") ||
			strings.HasPrefix(lower, "erdiagram") || strings.HasPrefix(lower, "title ") ||
			lower == "end" {
			continue
		}
		if openBox != nil {
			if line == "}" {
				openBox = nil
				continue
			}
			openBox.rows = append(openBox.rows, line)
			continue
		}
		if strings.HasPrefix(lower, "class ") {
			id, _ := splitAs(strings.TrimSpace(line[len("class "):]))
			b := g.ensureBox(id)
			if strings.HasSuffix(line, "{") {
				openBox = b
			}
			continue
		}
		if strings.HasPrefix(lower, "note ") {
			continue
		}
		if strings.HasPrefix(line, "[*]") {
			if i := strings.Index(line, "-->"); i >= 0 {
				g.starts = append(g.starts, entRightId(line[i+3:]))
			}
			continue
		}
		if strings.HasSuffix(line, "[*]") {
			if i := strings.Index(line, "-->"); i > 0 {
				g.ends = append(g.ends, entLeftId(line[:i]))
				continue
			}
		}
		if link, ok := parseEntLink(g, line); ok {
			g.links = append(g.links, link)
			continue
		}
		if id, desc, ok := parseStateLine(g, line); ok {
			b := g.ensureBox(id)
			if desc != "" {
				b.rows = []string{desc}
			}
			continue
		}
		if strings.HasSuffix(line, "{") {
			id := strings.TrimSpace(strings.TrimSuffix(line, "{"))
			g.ensureBox(id)
			openBox = g.byID[id]
		}
	}
	if len(g.boxes) == 0 {
		return nil, fmt.Errorf("mermaid: no bodies in the family picture")
	}
	return g, nil
}

// ensureBox finds or creates the body an identity names.
func (g *entGraph) ensureBox(id string) *entBox {
	if b, ok := g.byID[id]; ok {
		return b
	}
	b := &entBox{id: id, title: id}
	g.byID[id] = b
	g.boxes = append(g.boxes, b)
	return b
}

// parseEntLink reads one link line of any dialect: the operator decides the kind and the
// cardinality words ride at the ends for er.
func parseEntLink(g *entGraph, line string) (entLink, bool) {
	ops := []struct {
		text string
		kind string
	}{
		{"<|--", "inherit"},
		{"*--", "compose"},
		{"o--", "aggregate"},
		{"-->", "assoc"},
		{"..>", "depend"},
	}
	for _, op := range ops {
		i := strings.Index(line, op.text)
		if i <= 0 {
			continue
		}
		from := entLeftId(line[:i])
		to := entRightId(line[i+len(op.text):])
		if from == "" || to == "" {
			return entLink{}, false
		}
		g.ensureBox(from)
		g.ensureBox(to)
		label := ""
		if j := strings.Index(line, ":"); j >= 0 {
			label = strings.TrimSpace(line[j+1:])
		}
		return entLink{from: from, to: to, label: label, kind: op.kind}, true
	}
	if i := strings.Index(line, "--"); i > 0 {
		left := line[:i]
		right := line[i+2:]
		lcard := erCards(left)
		rcard := erCards(right)
		from := entLeftId(left)
		to := entRightId(right)
		label := ""
		if j := strings.Index(line, ":"); j >= 0 {
			label = strings.TrimSpace(line[j+1:])
		}
		if from == "" || to == "" {
			return entLink{}, false
		}
		g.ensureBox(from)
		g.ensureBox(to)
		return entLink{from: from, to: to, label: label, kind: "rel", lcard: lcard, rcard: rcard}, true
	}
	if i := strings.Index(line, "-->"); i > 0 {
		from := entLeftId(line[:i])
		to := entRightId(line[i+3:])
		if from == "" || to == "" {
			return entLink{}, false
		}
		g.ensureBox(from)
		g.ensureBox(to)
		return entLink{from: from, to: to, kind: "assoc"}, true
	}
	return entLink{}, false
}

// erCards reads the cardinality words standing at an end of an er link.
func erCards(s string) string {
	out := ""
	for _, r := range strings.TrimSpace(s) {
		if strings.ContainsRune("|o{}", r) {
			out += string(r)
		}
	}
	return out
}

// entEndId reads the identity standing at an end of a link line.
func entEndId(s string) string {
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return ""
	}
	last := fields[len(fields)-1]
	if i := strings.Index(last, ":"); i >= 0 {
		last = last[:i]
	}
	return last
}

// entLeftId reads the identity at the sender's end: the last field that is not a
// cardinality word, so an er left end keeps its entity and not its bars.
func entLeftId(s string) string {
	fields := strings.Fields(s)
	for i := len(fields) - 1; i >= 0; i-- {
		f := fields[i]
		if f == "" || isCardWord(f) {
			continue
		}
		if j := strings.Index(f, ":"); j >= 0 {
			f = f[:j]
		}
		if f != "" {
			return f
		}
	}
	return ""
}

// entRightId reads the identity at the receiver's end: the first field that is not a
// cardinality word, so an er right end keeps its entity and not its braces.
func entRightId(s string) string {
	for _, f := range strings.Fields(s) {
		if f == "" || isCardWord(f) {
			continue
		}
		if j := strings.Index(f, ":"); j >= 0 {
			f = f[:j]
		}
		if f != "" {
			return f
		}
	}
	return ""
}

// isCardWord answers whether a field is made only of cardinality marks.
func isCardWord(f string) bool {
	for _, r := range f {
		if !strings.ContainsRune("|o{}", r) {
			return false
		}
	}
	return len(f) > 0
}

// parseStateLine reads a state declaration: the identity and its description.
func parseStateLine(g *entGraph, line string) (id, desc string, ok bool) {
	if i := strings.Index(line, ":"); i > 0 {
		id = strings.TrimSpace(line[:i])
		desc = strings.TrimSpace(line[i+1:])
		return id, desc, id != ""
	}
	return "", "", false
}
