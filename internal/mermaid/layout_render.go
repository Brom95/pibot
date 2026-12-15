package mermaid

import (
	"math"
	"sort"
	"strings"
	"unicode/utf8"
)

// boxHeight is the three rows every node box occupies: a top edge, the label, a bottom
// edge. rowPitch is the rows one band of the layout takes, box plus the space an arrow
// and its word need between bands.
const (
	boxHeight = 3
	edgeGap   = 3
	rowPitch  = boxHeight + edgeGap
	columnGap = 6
)

// layout places every node: a row band by the longest path from the sources, a column
// by centring each node over the nodes it points at and giving the leaves the next free
// slot, so a chain stacks and a branch spreads side by side.
func layout(g *graph) {
	maxWidth := 0
	for _, n := range g.nodes {
		n.width = utf8.RuneCountInString(n.label) + 4
		if n.width < 8 {
			n.width = 8
		}
		if n.width > maxWidth {
			maxWidth = n.width
		}
	}
	pitch := maxWidth + columnGap

	children := map[string][]string{}
	indegree := map[string]int{}
	for _, e := range g.edges {
		children[e.from] = append(children[e.from], e.to)
		indegree[e.to]++
	}

	// Levels by longest path over a topological order (Kahn). A node's level is one
	// past the deepest node that points at it, so every arrow reaches a lower band.
	level := map[string]int{}
	remaining := map[string]int{}
	queue := []string{}
	for _, n := range g.nodes {
		remaining[n.id] = indegree[n.id]
		if indegree[n.id] == 0 {
			level[n.id] = 0
			queue = append(queue, n.id)
		}
	}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		for _, c := range children[id] {
			if level[id]+1 > level[c] {
				level[c] = level[id] + 1
			}
			remaining[c]--
			if remaining[c] == 0 {
				queue = append(queue, c)
			}
		}
	}
	for _, n := range g.nodes {
		n.level = level[n.id]
	}

	maxLevel := 0
	for _, n := range g.nodes {
		if n.level > maxLevel {
			maxLevel = n.level
		}
	}
	byLevel := map[int][]*node{}
	for _, n := range g.nodes {
		byLevel[n.level] = append(byLevel[n.level], n)
	}
	for lv := range byLevel {
		sort.Slice(byLevel[lv], func(i, j int) bool { return byLevel[lv][i].order < byLevel[lv][j].order })
	}

	// Columns from the bottom band up: a leaf takes the next free slot, a node with
	// arrows leaves sits at the mean column of the nodes it reaches.
	centre := map[string]float64{}
	nextSlot := 0.0
	for lv := maxLevel; lv >= 0; lv-- {
		for _, n := range byLevel[lv] {
			if len(children[n.id]) == 0 {
				centre[n.id] = nextSlot
				nextSlot++
				continue
			}
			sum := 0.0
			for _, c := range children[n.id] {
				sum += centre[c]
			}
			centre[n.id] = sum / float64(len(children[n.id]))
		}
	}
	for _, n := range g.nodes {
		n.x = int(math.Round(centre[n.id] * float64(pitch)))
		n.y = n.level * rowPitch
	}
}

// render draws the laid out graph onto a character grid and answers the art: boxes for
// the nodes, arrows and words for the edges, trailing blank columns and lines taken off.
func render(g *graph) string {
	first := true
	minX, maxX, maxY := 0, 0, 0
	for _, n := range g.nodes {
		if left := n.x - n.width/2; first || left < minX {
			minX = left
		}
		if right := n.x + n.width/2; first || right > maxX {
			maxX = right
		}
		first = false
		if n.y+boxHeight > maxY {
			maxY = n.y + boxHeight
		}
	}
	offsetX := 0
	if minX < 0 {
		offsetX = -minX
	}
	// Edge words hang to the right of the arrow they label, so the grid widens for them.
	for _, e := range g.edges {
		if e.label == "" {
			continue
		}
		if right := g.byID[e.from].x + offsetX + 2 + utf8.RuneCountInString(e.label); right > maxX {
			maxX = right
		}
	}

	width := maxX - minX + 1
	height := maxY + 1
	grid := make([][]rune, height)
	for i := range grid {
		grid[i] = make([]rune, width)
		for j := range grid[i] {
			grid[i][j] = ' '
		}
	}
	for _, n := range g.nodes {
		drawBox(grid, n, offsetX)
	}
	for _, e := range g.edges {
		drawEdge(grid, g.byID[e.from], g.byID[e.to], e.label, offsetX)
	}

	var out strings.Builder
	for _, row := range grid {
		end := len(row)
		for end > 0 && row[end-1] == ' ' {
			end--
		}
		out.WriteString(string(row[:end]))
		out.WriteString("\n")
	}
	return strings.TrimRight(out.String(), "\n")
}

// drawBox draws one node as a three row box: top and bottom edges of dashes, the label
// centred between two bars. The shape the source asked for is carried by the label's own
// brackets in the art, so every kind draws the same rectangle.
func drawBox(grid [][]rune, n *node, offsetX int) {
	left := n.x - n.width/2 + offsetX
	top := n.y
	put(grid, top, left, '┌')
	put(grid, top, left+n.width-1, '┐')
	put(grid, top+1, left, '│')
	put(grid, top+1, left+n.width-1, '│')
	put(grid, top+2, left, '└')
	put(grid, top+2, left+n.width-1, '┘')
	for i := 1; i < n.width-1; i++ {
		put(grid, top, left+i, '─')
		put(grid, top+2, left+i, '─')
	}
	inner := n.width - 2
	label := []rune(n.label)
	if len(label) > inner {
		label = label[:inner]
	}
	start := left + 1 + (inner-len(label))/2
	for i, r := range label {
		put(grid, top+1, start+i, r)
	}
}

// drawEdge draws the arrow from one box to another: a line down from the parent, across
// when the columns differ, and down to the child with a head just above it. The word rides
// beside the line below the parent, stacked so two arrows off one node keep their words.
func drawEdge(grid [][]rune, parent, child *node, label string, offsetX int) {
	pc := parent.x + offsetX
	cc := child.x + offsetX
	bottom := parent.y + boxHeight - 1
	top := child.y
	if pc == cc {
		for r := bottom + 1; r < top; r++ {
			put(grid, r, pc, '│')
		}
		put(grid, top-1, pc, '▼')
	} else {
		mid := (bottom + top) / 2
		for r := bottom + 1; r <= mid; r++ {
			put(grid, r, pc, '│')
		}
		lo, hi := pc, cc
		if lo > hi {
			lo, hi = hi, lo
		}
		for c := lo; c <= hi; c++ {
			put(grid, mid, c, '─')
		}
		for r := mid + 1; r < top; r++ {
			put(grid, r, cc, '│')
		}
		put(grid, top-1, cc, '▼')
	}
	// The word rides the row just below the parent, on the side the arrow leaves for: a
	// child to the left gets its word to the left of the line, one to the right or straight
	// down gets it to the right, so a branch keeps да and нет apart.
	if label != "" {
		lr := parent.y + boxHeight
		word := []rune(label)
		if child.x < parent.x {
			start := pc - 1 - len(word)
			for i, r := range word {
				put(grid, lr, start+i, r)
			}
		} else {
			for i, r := range word {
				put(grid, lr, pc+2+i, r)
			}
		}
	}
}

// put writes one rune into the grid when the cell exists, so a word that runs past the
// edge is cut rather than crashing the draw.
func put(grid [][]rune, row, col int, r rune) {
	if row < 0 || row >= len(grid) || col < 0 || col >= len(grid[0]) {
		return
	}
	grid[row][col] = r
}
