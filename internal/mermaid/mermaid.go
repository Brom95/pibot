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
	nodes []*node
	byID  map[string]*node
	edges []edge
	dir   string
}

// Render converts a mermaid flowchart into box-drawing ASCII art. It answers an error
// when the source carries no nodes or names an edge that points at nothing.
func Render(src string) (string, error) {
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

// parse reads the whole source into a graph: every line is either a directive, a
// statement of node and edge tokens, or blank.
func parse(src string) (*graph, error) {
	g := &graph{byID: map[string]*node{}, dir: "TD"}
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(stripComment(raw))
		if line == "" {
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "flowchart") || strings.HasPrefix(lower, "graph ") {
			g.dir = directionOf(line)
			continue
		}
		if isDirective(line) {
			continue
		}
		parseStatement(g, line)
	}
	return g, nil
}

// item is one token of a statement: a node, or the edge between two nodes.
type item struct {
	node      *node
	edgeLabel string
	isEdge    bool
}

// parseStatement reads one line of node and edge tokens and wires them together.
func parseStatement(g *graph, line string) {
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
}

// ensureNode finds or creates the node an identity names, keeping the newest label
// and shape the source gave it.
func ensureNode(g *graph, id, label string, kind nodeKind) *node {
	if n, ok := g.byID[id]; ok {
		if label != "" {
			n.label = label
		}
		n.kind = kind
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
			return id, strings.TrimSpace(s[j+1 : j+1+end]), round, j + 1 + end + 1, true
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
