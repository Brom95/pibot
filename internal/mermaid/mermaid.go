// Package mermaid renders a mermaid flowchart into Unicode box-drawing ASCII art,
// the way lovely-mermaid does it in JavaScript, in pure Go with no browser, no node
// and no subprocess: it parses the flowchart subset the agent writes, lays the graph
// out top-down, and draws boxes, arrows and edge labels onto a character grid. The
// picture the bridge uploads to a file_id is this art rendered over a monospace font.
package mermaid

import (
	"fmt"
	"strings"
)

type nodeKind int

const (
	rect nodeKind = iota
	decision
	round
)

// node is one box the diagram carries: an identity the source names, the label the
// reader reads, the shape the brackets asked for, and the place the layout gave it.
type node struct {
	id    string
	label string
	kind  nodeKind
	level int // row band, counted from the top
	order int // first appearance, breaks ties inside a band
	x     int // grid column of the box's centre
	y     int // grid row of the box's top edge
	width int // columns the box occupies
}

// edge is one arrow: the box it leaves, the box it reaches, and the word on it.
type edge struct {
	from  string
	to    string
	label string
	arrow bool
}

type graph struct {
	nodes    []*node
	byID     map[string]*node
	edges    []edge
	dir      string
	clusters []cluster
}

// cluster is one subgraph: the identity the source names, the title the reader reads and
// the members the box wraps. Members join by the identities their statements name.
type cluster struct {
	id      string
	title   string
	members []string
}

// Render converts a mermaid flowchart into box-drawing ASCII art. It answers an error
// when the source carries no nodes or names an edge that points at nothing.
func Render(src string) (string, error) {
	if isSequenceHeader(src) {
		g, err := parseSequence(src)
		if err != nil {
			return "", err
		}
		layoutSeqASCII(g)
		return renderSeqASCII(g), nil
	}
	if isFamilyHeader(src) {
		g, err := parseFamily(src)
		if err != nil {
			return "", err
		}
		layoutFamilyASCII(g)
		return renderFamilyASCII(g), nil
	}
	if isGanttHeader(src) {
		g, err := parseGantt(src)
		if err != nil {
			return "", err
		}
		return renderGanttASCII(g), nil
	}
	if isPieHeader(src) {
		g, err := parsePie(src)
		if err != nil {
			return "", err
		}
		return renderPieASCII(g), nil
	}
	g, err := parse(src)
	if err != nil {
		return "", err
	}
	if len(g.nodes) == 0 {
		return "", fmt.Errorf("mermaid: the source carries no nodes")
	}
	for _, e := range g.edges {
		if g.byID[e.from] == nil || g.byID[e.to] == nil {
			return "", fmt.Errorf("mermaid: the edge %s points at an unknown node", e.from+"->"+e.to)
		}
	}
	layout(g)
	return render(g), nil
}

// stripComment removes a %% comment the way mermaid does: everything from the marker
// to the end of the line is not part of the graph.
func stripComment(line string) string {
	if i := strings.Index(line, "%%"); i >= 0 {
		return line[:i]
	}
	return line
}

// isDirective reports whether the line is a header or a styling instruction the
// renderer does not draw: the flowchart or graph declaration, subgraph, end, style,
// classDef, class, and the %%{init}%% front-matter.
func isDirective(line string) bool {
	t := strings.TrimSpace(line)
	lower := strings.ToLower(t)
	switch {
	case strings.HasPrefix(lower, "flowchart"), strings.HasPrefix(lower, "graph "):
		return true
	case strings.HasPrefix(lower, "subgraph"), lower == "end",
		strings.HasPrefix(lower, "style "), strings.HasPrefix(lower, "classdef "),
		strings.HasPrefix(lower, "class "), strings.HasPrefix(lower, "click "),
		strings.HasPrefix(lower, "linkstyle"), strings.HasPrefix(lower, "direction "):
		return true
	}
	return false
}

// directionOf reads the direction word a flowchart or graph header names.
func directionOf(line string) string {
	t := strings.TrimSpace(line)
	fields := strings.Fields(t)
	if len(fields) >= 2 {
		d := strings.ToUpper(fields[1])
		switch d {
		case "TB", "TD", "BT", "RL", "LR":
			return d
		}
	}
	return "TD"
}

// unsupportedTypes names the diagram families the npm renderer draws that the Go
// renderer does not: a source that opens with one of them is answered with an error,
// so the bridge falls back to the text fence instead of painting fake node boxes.
var unsupportedTypes = []string{
	"journey", "gitgraph", "mindmap", "timeline", "quadrantchart",
	"requirementdiagram", "c4", "xychart", "sankey", "block", "packet",
	"radar", "kanban", "architecture-beta", "info",
}

// parse reads the whole source into a graph: every line is either a directive, a
// statement of node and edge tokens, or blank.
func parse(src string) (*graph, error) {
	g := &graph{byID: map[string]*node{}, dir: "TD"}
	var stack []int
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(stripComment(raw))
		if line == "" {
			continue
		}
		lower := strings.ToLower(line)
		for _, kind := range unsupportedTypes {
			if strings.HasPrefix(lower, kind) {
				return nil, fmt.Errorf("unsupported diagram type %q: the Go renderer paints flowcharts only", line)
			}
		}
		if strings.HasPrefix(lower, "flowchart") || strings.HasPrefix(lower, "graph ") {
			g.dir = directionOf(line)
			continue
		}
		if strings.HasPrefix(lower, "subgraph") {
			id, title := subgraphHeader(line)
			g.clusters = append(g.clusters, cluster{id: id, title: title})
			stack = append(stack, len(g.clusters)-1)
			continue
		}
		if lower == "end" {
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
			continue
		}
		if isDirective(line) {
			continue
		}
		ids := parseStatement(g, line)
		if len(stack) > 0 {
			c := &g.clusters[stack[len(stack)-1]]
			for _, id := range ids {
				seen := false
				for _, m := range c.members {
					if m == id {
						seen = true
						break
					}
				}
				if !seen {
					c.members = append(c.members, id)
				}
			}
		}
	}
	return g, nil
}

// subgraphHeader reads the header a subgraph line carries: the identity first or the
// title in brackets, and the title in the rest of the line.
func subgraphHeader(line string) (id, title string) {
	rest := strings.TrimSpace(line[len("subgraph"):])
	if rest == "" {
		return "", ""
	}
	if i := strings.IndexAny(rest, "([{"); i >= 0 {
		id = strings.TrimSpace(rest[:i])
		open := rest[i]
		close := map[byte]byte{'}': '}', ']': ']', ')': ')'}[open]
		_ = close
		if j := strings.IndexAny(rest[i+1:], "]})"); j >= 0 {
			title = rest[i+1 : i+1+j]
			if id == "" {
				id = title
			}
			return id, title
		}
	}
	fields := strings.Fields(rest)
	if len(fields) == 1 {
		return fields[0], fields[0]
	}
	return fields[0], strings.Join(fields[1:], " ")
}

// item is one token of a statement: a node, or the edge between two nodes.
type item struct {
	node      *node
	edgeLabel string
	isEdge    bool
}

// parseStatement reads one line of node and edge tokens and wires them together. It
// answers the identities the line names, so a subgraph can claim them as its members.
func parseStatement(g *graph, line string) []string {
	var items []item
	i := 0
	for i < len(line) {
		for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
			i++
		}
		if i >= len(line) {
			break
		}
		if id, label, kind, next, ok := readNode(line, i); ok {
			items = append(items, item{node: ensureNode(g, id, label, kind)})
			i = next
			for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
				i++
			}
			if label, arrow, next, ok := readEdge(line, i); ok {
				items = append(items, item{edgeLabel: label, isEdge: true})
				_ = arrow
				i = next
			}
		} else {
			i++
		}
	}
	// Link node, edge, node triples into edges.
	for k := 0; k+2 < len(items); {
		if !items[k].isEdge && items[k+1].isEdge && !items[k+2].isEdge {
			g.edges = append(g.edges, edge{
				from:  items[k].node.id,
				to:    items[k+2].node.id,
				label: items[k+1].edgeLabel,
				arrow: true,
			})
			k += 2
		} else {
			k++
		}
	}
	ids := make([]string, 0, len(items))
	for _, it := range items {
		if !it.isEdge {
			ids = append(ids, it.node.id)
		}
	}
	return ids
}

// ensureNode finds or creates the node an identity names. A reference that carries
// brackets sets the label and the shape; a bare reference keeps whatever the node
// already carried, so a node first named with {braces} stays a decision when a later
// line points at it by identity alone.
func ensureNode(g *graph, id, label string, kind nodeKind) *node {
	if n, ok := g.byID[id]; ok {
		if label != "" {
			n.label = label
			n.kind = kind
		}
		return n
	}
	n := &node{id: id, label: label, kind: kind, order: len(g.nodes)}
	if n.label == "" {
		n.label = id
	}
	g.byID[id] = n
	g.nodes = append(g.nodes, n)
	return n
}

// readNode reads one node reference: an identity optionally carrying [label],
// {label} or (label). It answers the identity, the label, the shape and the index the
// next token starts at.
func readNode(s string, i int) (id, label string, kind nodeKind, next int, ok bool) {
	start := i
	for i < len(s) && isIdentByte(s[i]) {
		i++
	}
	if i == start {
		return "", "", rect, i, false
	}
	id = s[start:i]
	j := i
	for j < len(s) && s[j] == ' ' {
		j++
	}
	if j < len(s) && s[j] == '[' {
		if end := strings.Index(s[j+1:], "]"); end >= 0 {
			return id, strings.TrimSpace(s[j+1 : j+1+end]), rect, j + 1 + end + 1, true
		}
	}
	if j < len(s) && s[j] == '{' {
		if end := strings.Index(s[j+1:], "}"); end >= 0 {
			return id, strings.TrimSpace(s[j+1 : j+1+end]), decision, j + 1 + end + 1, true
		}
	}
	if j < len(s) && s[j] == '(' {
		if end := strings.Index(s[j+1:], ")"); end >= 0 {
			label := strings.TrimSpace(s[j+1 : j+1+end])
			// a stadium writes ([text]): the parens wrap [text], so the words inside the
			// brackets are the label, not the brackets themselves.
			if len(label) >= 2 && label[0] == '[' && label[len(label)-1] == ']' {
				label = label[1 : len(label)-1]
			}
			return id, label, round, j + 1 + end + 1, true
		}
	}
	// No brackets: the source gave this node no new label, so the label stays empty and
	// ensureNode keeps whatever the node already carried or falls back to the identity.
	return id, "", rect, i, true
}

// readEdge reads one edge operator and the |label| that may follow it. It answers the
// label, whether the edge is an arrow, and the index the next token starts at.
func readEdge(s string, i int) (label string, arrow bool, next int, ok bool) {
	ops := []struct {
		s     string
		arrow bool
	}{
		{"-->=", true}, {"==>", true}, {"-.->", true}, {"-->", true},
		{"---", false}, {"==", false}, {"-.-", false},
	}
	for _, o := range ops {
		if strings.HasPrefix(s[i:], o.s) {
			next = i + len(o.s)
			j := next
			for j < len(s) && s[j] == ' ' {
				j++
			}
			if j < len(s) && s[j] == '|' {
				if end := strings.Index(s[j+1:], "|"); end >= 0 {
					return strings.TrimSpace(s[j+1 : j+1+end]), o.arrow, j + 1 + end + 1, true
				}
			}
			return "", o.arrow, next, true
		}
	}
	// The -- text --> and -- text --- forms carry the label between the dashes: the text
	// after "--" up to the closing operator is the label, and the closing operator decides
	// whether the edge is an arrow. The ops loop above did not match these because the
	// label sits between the dashes, not after the operator.
	if strings.HasPrefix(s[i:], "--") && !strings.HasPrefix(s[i:], "-->") && !strings.HasPrefix(s[i:], "---") {
		rest := s[i+2:]
		for _, o := range []struct {
			close string
			arrow bool
		}{{"-->", true}, {"---", false}} {
			if idx := strings.Index(rest, o.close); idx >= 0 {
				return strings.TrimSpace(rest[:idx]), o.arrow, i + 2 + idx + len(o.close), true
			}
		}
	}
	return "", false, i, false
}

// isIdentByte reports whether a byte belongs to a node identity. Beyond the ASCII
// letters, digits and underscore mermaid allows, any byte of a multi-byte UTF-8 rune is
// taken: an identity the reader writes in Cyrillic or any other script is one identity,
// and the edge operators and brackets the parser watches for are all ASCII, so a byte
// above 0x80 can never be mistaken for one of them.
func isIdentByte(b byte) bool {
	if b >= 0x80 {
		return true
	}
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}
