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
	edgeGap   = 4
	rowPitch  = boxHeight + edgeGap
	columnGap = 6
)

// layoutMetrics carries the units the layout works in: the width a node's box takes, the
// gap between sibling boxes, and the rows or pixels one band takes. The char layout and
// the pixel layout share the algorithm through it.
type layoutMetrics struct {
	width     func(n *node) int
	columnGap int
	rowPitch  int
}

// layout places every node in the character grid the ASCII renderer draws.
func layout(g *graph) {
	layoutWith(g, layoutMetrics{
		width: func(n *node) int {
			w := utf8.RuneCountInString(n.label) + 4
			if w < 8 {
				w = 8
			}
			return w
		},
		columnGap: columnGap,
		rowPitch:  rowPitch,
	})
}

// layoutWith places every node: a row band by the longest path from the sources, a column
// by centring each node over the nodes it points at and giving the leaves the next free
// slot, so a chain stacks and a branch spreads side by side.
func layoutWith(g *graph, m layoutMetrics) {
	for _, n := range g.nodes {
		n.width = m.width(n)
	}

	// A cycle closes on a back edge: the DFS in backEdges names it, and the layout assigns
	// levels and columns without it - what remains is a DAG, every arrow reaches a lower
	// band, and the back edge itself is the one the renderer draws rising.
	back := backEdges(g)
	children := map[string][]string{}
	indegree := map[string]int{}
	for i, e := range g.edges {
		if back[i] {
			continue
		}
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

	// Columns: top-down. Every node wants the mean column of the parents pointing at it and
	// the roots want the centre of the canvas, so a fan spreads symmetric around the root, a
	// merge lands at the mean of the nodes converging on it, and the root ends over the centre
	// of the graph's mass instead of the left edge. A band is then swept apart from both ends
	// at once and the two answers averaged, so nodes wanting one column stand symmetric around
	// it instead of one being pushed off it. Bands run top down and a parent's level always
	// sits above its child's, so a node's parents already stand when its column is wanted.
	parents := map[string][]string{}
	for i, e := range g.edges {
		if back[i] {
			continue
		}
		parents[e.to] = append(parents[e.to], e.from)
	}
	centre := map[string]float64{}
	// spread sorts a band by column and keeps neighbouring boxes columnGap apart. The sweep
	// runs from both ends: forward it pushes each right node past the last, backward it pulls
	// each left node before the next, and the average of the two keeps the gap while leaving a
	// symmetric group centred on the column it wanted.
	spread := func(lv int) {
		nodes := byLevel[lv]
		sort.Slice(nodes, func(i, j int) bool {
			if centre[nodes[i].id] != centre[nodes[j].id] {
				return centre[nodes[i].id] < centre[nodes[j].id]
			}
			return nodes[i].order < nodes[j].order
		})
		if len(nodes) == 0 {
			return
		}
		fwd := make([]float64, len(nodes))
		bwd := make([]float64, len(nodes))
		fwd[0] = centre[nodes[0].id]
		bwd[len(nodes)-1] = centre[nodes[len(nodes)-1].id]
		for k := 1; k < len(nodes); k++ {
			minSep := float64(nodes[k-1].width+nodes[k].width)/2 + float64(m.columnGap)
			fwd[k] = math.Max(centre[nodes[k].id], fwd[k-1]+minSep)
		}
		for k := len(nodes) - 2; k >= 0; k-- {
			minSep := float64(nodes[k].width+nodes[k+1].width)/2 + float64(m.columnGap)
			bwd[k] = math.Min(centre[nodes[k].id], bwd[k+1]-minSep)
		}
		for k := range nodes {
			centre[nodes[k].id] = (fwd[k] + bwd[k]) / 2
		}
	}
	for lv := 0; lv <= maxLevel; lv++ {
		for _, n := range byLevel[lv] {
			if len(parents[n.id]) == 0 {
				centre[n.id] = 0
				continue
			}
			sum := 0.0
			for _, p := range parents[n.id] {
				sum += centre[p]
			}
			centre[n.id] = sum / float64(len(parents[n.id]))
		}
		spread(lv)
	}
	for _, n := range g.nodes {
		n.x = int(math.Round(centre[n.id]))
		n.y = n.level * m.rowPitch
	}
}

// edgeWordCols answers, for every edge, the logical column its word starts at: the words of
// the edges off one parent spread along the row just below the box - the right words to the
// right of the line, the left words to the left - each its own span, so a node with several
// children on one side keeps its words apart instead of piling them onto one span where they
// overlap. The row sits above the arrow's connector line, so a word never sits on the line.
func edgeWordCols(g *graph, back []bool) []int {
	cols := make([]int, len(g.edges))
	type word struct {
		idx    int
		childX int
		length int
		left   bool
	}
	byParent := map[string][]word{}
	for i, e := range g.edges {
		if e.label == "" || (i < len(back) && back[i]) {
			continue
		}
		p, c := g.byID[e.from], g.byID[e.to]
		byParent[e.from] = append(byParent[e.from], word{
			idx: i, childX: c.x, length: utf8.RuneCountInString(e.label), left: c.x < p.x,
		})
	}
	for from, list := range byParent {
		px := g.byID[from].x
		var right, left []word
		for _, w := range list {
			if w.left {
				left = append(left, w)
			} else {
				right = append(right, w)
			}
		}
		sort.Slice(right, func(i, j int) bool { return right[i].childX < right[j].childX })
		sort.Slice(left, func(i, j int) bool { return left[i].childX > left[j].childX })
		x := px + 2
		for _, w := range right {
			cols[w.idx] = x
			x += w.length + 1
		}
		x = px - 1
		for _, w := range left {
			cols[w.idx] = x - w.length
			x -= w.length + 1
		}
	}
	return cols
}

// render draws the laid out graph onto a character grid and answers the art: boxes for
// the nodes, arrows and words for the edges, trailing blank columns and lines taken off.
func render(g *graph) string {
	back := backEdges(g)
	// the group stands four rows above the box it wraps: the graph sits lower when a group
	// would rise above the first band
	rowShift := 0
	for i := range g.edges {
		if !back[i] {
			continue
		}
		if g.byID[g.edges[i].from].y < 4 {
			rowShift = 4
		}
	}
	// a subgraph box stands one row above its members for the wall and the title carried on
	// it: the tree rises when the first band would leave the wall off the picture
	for _, c := range g.clusters {
		for _, id := range c.members {
			n := g.byID[id]
			if n != nil && n.y-1 < 0 && rowShift < 1 {
				rowShift = 1
			}
		}
	}
	if rowShift > 0 {
		for _, n := range g.nodes {
			n.y += rowShift
		}
	}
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
	// the subgraph walls stand two columns outside their members and one row below their
	// feet, so the grid makes room for the frame
	for _, c := range g.clusters {
		for _, id := range c.members {
			n := g.byID[id]
			if n == nil {
				continue
			}
			if left := n.x - n.width/2 - 2; left < minX {
				minX = left
			}
			if right := n.x + n.width/2 + 2; right > maxX {
				maxX = right
			}
			if bottom := n.y + boxHeight + 1; bottom > maxY {
				maxY = bottom
			}
		}
	}
	// Edge words hang beside the arrows, spread along the row below each parent, so the
	// grid widens for them on both sides. The words of a back edge ride its rising run
	// instead, so they do not widen the grid here.
	cols := edgeWordCols(g, back)
	for i, e := range g.edges {
		if e.label == "" || back[i] {
			continue
		}
		if left := cols[i]; left < minX {
			minX = left
		}
		if right := cols[i] + utf8.RuneCountInString(e.label) - 1; right > maxX {
			maxX = right
		}
	}
	// A cycle draws its loop the way the reader sketched it: a framed group stands around the
	// box that closes the cycle, in the tree's own place, carrying the caption; the loop
	// leaves that box through the gap row above, runs right to a lane at the picture's right
	// margin, rises the lane to the parent's band and enters the parent's right side with the
	// head pointing left. No box stands twice.
	lanes := make([]int, len(g.edges))
	laneBase := maxX + 4
	ord := 0
	for i := range g.edges {
		if !back[i] {
			continue
		}
		lanes[i] = laneBase + 4*ord
		child := g.byID[g.edges[i].from]
		caption := []rune("цикл: " + g.edges[i].label)
		if left := child.x - child.width/2 - 2; left < minX {
			minX = left
		}
		if left := child.x - len(caption)/2 - 2; left < minX {
			minX = left
		}
		if right := child.x + child.width/2 + 2; right > maxX {
			maxX = right
		}
		if right := child.x + len(caption)/2 + 2; right > maxX {
			maxX = right
		}
		if right := lanes[i] + 2 + utf8.RuneCountInString(g.edges[i].label); right > maxX {
			maxX = right
		}
		ord++
	}
	offsetX := 0
	if minX < 0 {
		offsetX = -minX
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
	for _, c := range g.clusters {
		drawCluster(grid, c, g.byID, offsetX)
	}
	for _, n := range g.nodes {
		drawBox(grid, n, offsetX)
	}
	for i, e := range g.edges {
		if back[i] {
			continue // the cycle draws its loop up the right margin, not across the tree
		}
		drawEdge(grid, g, g.byID[e.from], g.byID[e.to], e.label, offsetX, cols[i])
	}
	for _, c := range g.clusters {
		drawClusterTitle(grid, c, g.byID, offsetX)
	}
	for i, e := range g.edges {
		if !back[i] {
			continue
		}
		child, parent := g.byID[e.from], g.byID[e.to]
		region := cycleRegion(g, back, child, func(n *node) int { return 3 })
		drawCycleGroup(grid, child, e.label, region, offsetX)
		drawCycleLoop(grid, child, parent, e.label, offsetX, lanes[i])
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

// crossesBody answers whether a row of a connector's column stands inside another node's
// box: a straight ride never draws through a body it passes on its way to its child.
func crossesBody(g *graph, parent, child *node, col, row, offsetX int) bool {
	nc := col - offsetX
	for _, n := range g.nodes {
		if n == parent || n == child {
			continue
		}
		if row < n.y || row > n.y+boxHeight-1 {
			continue
		}
		if nc >= n.x-n.width/2 && nc <= n.x+n.width/2 {
			return true
		}
	}
	return false
}

// drawClusterTitle redraws a subgraph's title on its top edge after the arrows have run:
// a connector crossing the wall leaves the title readable where it passed.
func drawClusterTitle(grid [][]rune, c cluster, byID map[string]*node, offsetX int) {
	if c.title == "" {
		return
	}
	left, right, top := 0, 0, 0
	have := false
	for _, id := range c.members {
		n := byID[id]
		if n == nil {
			continue
		}
		if !have {
			left = n.x - n.width/2 - 2
			right = n.x + n.width/2 + 2
			top = n.y - 1
			have = true
			continue
		}
		if l := n.x - n.width/2 - 2; l < left {
			left = l
		}
		if r := n.x + n.width/2 + 2; r > right {
			right = r
		}
		if t := n.y - 1; t < top {
			top = t
		}
	}
	if !have {
		return
	}
	left += offsetX
	right += offsetX
	title := []rune(" " + c.title + " ")
	if len(title) > right-left-1 {
		title = title[:max(right-left-1, 0)]
	}
	start := left + 1 + (right-left-1-len(title))/2
	for i, r := range title {
		put(grid, top, start+i, r)
	}
}

// drawEdge draws the arrow from one box to another: a line down from the parent, across
// when the columns differ, and down to the child with a head just above it. The word rides
// beside the line below the parent at the column edgeWordCols gave it - a node with several
// children spreads its words along that row instead of piling them onto one span where they
// overlap, and the row sits above the connector line so no word sits on it.
func drawEdge(grid [][]rune, g *graph, parent, child *node, label string, offsetX int, wordCol int) {
	pc := parent.x + offsetX
	cc := child.x + offsetX
	bottom := parent.y + boxHeight - 1
	top := child.y
	if pc == cc {
		for r := bottom + 1; r < top; r++ {
			if crossesBody(g, parent, child, pc, r, offsetX) {
				continue
			}
			put(grid, r, pc, '│')
		}
		put(grid, top-1, pc, '▼')
	} else {
		// The connector drops from the parent to a mid row, runs across to the child's column,
		// then falls the rest of the way with a vertical stick so the head sits on a line that
		// reaches it - the head never hangs bare under the cross line. The stick occupies the
		// rows below mid down to just above the head, and the head closes the fall at top-1.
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
			if crossesBody(g, parent, child, cc, r, offsetX) {
				continue
			}
			put(grid, r, cc, '│')
		}
		put(grid, top-1, cc, '▼')
	}
	// The word rides the row just below the parent, at the column edgeWordCols gave it.
	if label != "" {
		lr := parent.y + boxHeight
		word := []rune(label)
		start := wordCol + offsetX
		for i, r := range word {
			put(grid, lr, start+i, r)
		}
	}
}

// drawCycleGroup draws the framed group that stands around the box closing a cycle, in the
// tree's own place: the frame wraps the box and the caption naming the cycle's word above
// it, open at the bottom where the tree's arrows run.
// cycleRegion returns the column span and the lowest box bottom of the cycle's whole
// subtree: the closing box and everything the tree's forward arrows lead down to from it, so
// a cycle's frame wraps the branch the cycle closes and not only the box that closes it.
func cycleRegion(g *graph, back []bool, child *node, heightOf func(*node) int) [4]int {
	region := [4]int{child.x - child.width/2, child.x + child.width/2, child.y, child.y + heightOf(child)}
	seen := map[string]bool{child.id: true}
	frontier := []string{child.id}
	for len(frontier) > 0 {
		id := frontier[len(frontier)-1]
		frontier = frontier[:len(frontier)-1]
		for i := range g.edges {
			if back[i] || g.edges[i].from != id || seen[g.edges[i].to] {
				continue
			}
			n := g.byID[g.edges[i].to]
			seen[n.id] = true
			frontier = append(frontier, n.id)
			if n.x-n.width/2 < region[0] {
				region[0] = n.x - n.width/2
			}
			if n.x+n.width/2 > region[1] {
				region[1] = n.x + n.width/2
			}
			if bottom := n.y + heightOf(n); bottom > region[3] {
				region[3] = bottom
			}
		}
	}
	return region
}

// drawCycleGroup frames the cycle's whole subtree: a captioned lid above the closing box and
// two sides running down to the deepest box of the branch, open at the bottom where the
// tree's arrows leave the territory.
func drawCycleGroup(grid [][]rune, child *node, label string, region [4]int, offsetX int) {
	left := region[0] + offsetX - 1
	right := region[1] + offsetX + 1
	top := child.y - 3
	caption := []rune("цикл: " + label)
	if left+1+len(caption)+1 > right {
		right = left + 1 + len(caption) + 1
	}
	put(grid, top, left, '┌')
	put(grid, top, right, '┐')
	for i := left + 1; i < right; i++ {
		put(grid, top, i, '─')
	}
	for i, r := range caption {
		put(grid, top, left+1+i, r)
	}
	for r := top + 1; r <= region[3]; r++ {
		put(grid, r, left, '│')
		put(grid, r, right, '│')
	}
}

// drawCycleLoop draws the cycle's loop the way the reader sketched it: a stub up from the
// closing box into the gap row above, across the gap to the lane at the picture's right
// margin, up the lane to the parent's band and left into the parent's right side with the
// head pointing left. The runs live in the gap rows and at the margin, so no box is cut.
func drawCycleLoop(grid [][]rune, child, parent *node, label string, offsetX, laneX int) {
	gap := child.y - 2
	xs := child.x + child.width/4 + offsetX
	for r := gap; r <= child.y-1; r++ {
		put(grid, r, xs, '│')
	}
	for c := xs; c <= laneX+offsetX; c++ {
		put(grid, gap, c, '─')
	}
	row := parent.y + 1
	for r := row; r <= gap; r++ {
		put(grid, r, laneX+offsetX, '│')
	}
	right := parent.x + parent.width/2 + offsetX
	put(grid, row, right+1, '◄')
	for c := right + 2; c <= laneX+offsetX; c++ {
		put(grid, row, c, '─')
	}
	// the word rides the lane at the middle of the rise, where nothing stands
	if label != "" {
		word := []rune(label)
		midRow := (gap + row) / 2
		for i, r := range word {
			put(grid, midRow, laneX+offsetX+2+i, r)
		}
	}
}

// drawCluster draws one subgraph as a framed group around its members: walls two columns
// outside the members' boxes and the title carried on the top edge.
func drawCluster(grid [][]rune, c cluster, byID map[string]*node, offsetX int) {
	left, right, top, bottom := 0, 0, 0, 0
	have := false
	for _, id := range c.members {
		n := byID[id]
		if n == nil {
			continue
		}
		if !have {
			left = n.x - n.width/2 - 2
			right = n.x + n.width/2 + 2
			top = n.y - 1
			bottom = n.y + boxHeight + 1
			have = true
			continue
		}
		if l := n.x - n.width/2 - 2; l < left {
			left = l
		}
		if r := n.x + n.width/2 + 2; r > right {
			right = r
		}
		if t := n.y - 1; t < top {
			top = t
		}
		if b := n.y + boxHeight + 1; b > bottom {
			bottom = b
		}
	}
	if !have || c.title == "" {
		return
	}
	left += offsetX
	right += offsetX
	for col := left; col <= right; col++ {
		put(grid, top, col, '─')
	}
	put(grid, top, left, '┌')
	put(grid, top, right, '┐')
	title := []rune(" " + c.title + " ")
	if len(title) > right-left-1 {
		title = title[:max(right-left-1, 0)]
	}
	start := left + 1 + (right-left-1-len(title))/2
	for i, r := range title {
		put(grid, top, start+i, r)
	}
	for row := top + 1; row < bottom; row++ {
		put(grid, row, left, '│')
		put(grid, row, right, '│')
	}
	for col := left; col <= right; col++ {
		put(grid, bottom, col, '─')
	}
	put(grid, bottom, left, '└')
	put(grid, bottom, right, '┘')
}

// put writes one rune into the grid when the cell exists, so a word that runs past the
// edge is cut rather than crashing the draw.
func put(grid [][]rune, row, col int, r rune) {
	if row < 0 || row >= len(grid) || col < 0 || col >= len(grid[0]) {
		return
	}
	grid[row][col] = r
}
