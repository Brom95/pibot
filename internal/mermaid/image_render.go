package mermaid

import (
	"bytes"
	"math"

	"github.com/fogleman/gg"
	"github.com/golang/freetype/truetype"
)

// image render metrics, in pixels at the logical scale. The font size sets the text, the
// pads the room a label keeps inside its shape, and the gaps the space an arrow and its
// word need between bands and between siblings.
const (
	imageFontPx  = 30
	imageHPad    = 30
	imageVPad    = 20
	imageEdgeGap = 88
	imageColGap  = 120
	imageMargin  = 30
	imageScale   = 2
	imageLineW   = 2
	imageArrowW  = 12
	imageArrowH  = 14
	imageCornerR = 14

	// clusterPadX is the room a subgraph's frame keeps outside its members' boxes and
	// clusterPadTop the title's height the frame stands above the members' tops
	clusterPadX   = 16
	clusterPadTop = imageFontPx + 14

	// imageLaneStep is the rows two connectors' horizontal jogs stand apart inside one band;
	// imageLaneMargin is the room a jog keeps from the parent's foot and from the arrowhead.
	imageLaneStep   = 12
	imageLaneMargin = 6
)

// RenderImage draws the diagram src into a PNG, honouring each node's shape - a diamond
// for a decision, a rounded box for a parenthesis node, a square box for the rest - with
// orthogonal connectors and arrowheads and the edge words beside them. The face is the
// font the bridge already loaded, so the picture carries the same type as the ascii art.
func RenderImage(src string, face *truetype.Font) ([]byte, error) {
	if isSequenceHeader(src) {
		g, err := parseSequence(src)
		if err != nil {
			return nil, err
		}
		return renderSeqImage(g, face)
	}
	if isFamilyHeader(src) {
		g, err := parseFamily(src)
		if err != nil {
			return nil, err
		}
		return renderFamilyImage(g, face)
	}
	if isGanttHeader(src) {
		g, err := parseGantt(src)
		if err != nil {
			return nil, err
		}
		return renderGanttImage(g, face)
	}
	if isPieHeader(src) {
		g, err := parsePie(src)
		if err != nil {
			return nil, err
		}
		return renderPieImage(g, face)
	}
	p, err := layoutPipeline(src, face)
	if err != nil {
		return nil, err
	}
	ctx := gg.NewContext(int(math.Ceil(p.cw))*imageScale, int(math.Ceil(p.ch))*imageScale)
	ctx.Scale(imageScale, imageScale)
	ctx.SetRGB255(255, 255, 255)
	ctx.Clear()
	ctx.SetFontFace(truetype.NewFace(face, &truetype.Options{Size: imageFontPx, DPI: 72}))
	// the subgraph frames stand behind everything: a rounded wall with its title on the
	// top edge, so the members and their ribbons paint over the frame
	for _, c := range p.clusters {
		drawClusterBox(ctx, c, p.L)
	}
	// the arrows first, so a box paints over the line that meets it: each ribbon leaps
	// the crossings with the ribbons before it on small bridges, the way mermaid's
	// lineHops read a crossing, so the stand keeps its line
	hops := make([][][2]float64, len(p.routes))
	for i := range p.routes {
		for j := 0; j < i; j++ {
			for ci := 0; ci+1 < len(p.routes[i].pts); ci++ {
				for cj := 0; cj+1 < len(p.routes[j].pts); cj++ {
					if pt, ok := segCrossPt(p.routes[i].pts[ci], p.routes[i].pts[ci+1], p.routes[j].pts[cj], p.routes[j].pts[cj+1]); ok {
						hops[i] = append(hops[i], pt)
					}
				}
			}
		}
	}
	for i, r := range p.routes {
		drawPipelineRoute(ctx, r, hops[i])
	}
	for _, n := range p.L.nodes {
		if n.dummy {
			continue
		}
		if hue, ok := p.hues[n.id]; ok {
			drawLeaf(ctx, p.orig[n.id], n.x, n.y, p.shapeH, hue)
			continue
		}
		drawNodeAt(ctx, p.orig[n.id], n.x, n.y, p.shapeH, [3]float64{0.82, 0.88, 0.95})
	}
	var buf bytes.Buffer
	if err := ctx.EncodePNG(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// drawNode paints one box in its shape and centres its label. A decision is a diamond, a
// parenthesis node a rounded box, the rest a square box.

// drawClusterBox paints one subgraph as a framed group: rounded walls a pad outside the
// members' boxes and the title anchored on the top edge, behind the members and ribbons.
func drawClusterBox(ctx *gg.Context, c cluster, L *layered) {
	minX, maxX, minY, maxY := math.MaxFloat64, -math.MaxFloat64, math.MaxFloat64, -math.MaxFloat64
	have := false
	for _, id := range c.members {
		n := L.byID[id]
		if n == nil || n.dummy {
			continue
		}
		have = true
		if l := n.x - n.w/2 - clusterPadX; l < minX {
			minX = l
		}
		if r := n.x + n.w/2 + clusterPadX; r > maxX {
			maxX = r
		}
		if t := n.y - clusterPadTop; t < minY {
			minY = t
		}
		if b := n.y + n.h + clusterPadX; b > maxY {
			maxY = b
		}
	}
	if !have || c.title == "" {
		return
	}
	ctx.SetRGB255(120, 132, 148)
	ctx.SetLineWidth(2)
	ctx.DrawRoundedRectangle(minX, minY, maxX-minX, maxY-minY, imageCornerR)
	ctx.Stroke()
	ctx.SetRGB255(60, 66, 76)
	ctx.DrawStringAnchored(c.title, (minX+maxX)/2, minY+imageFontPx/2+4, 0.5, 0.5)
}

// drawNodeAt paints one box centred on the given picture point, so a panel can stand a node
// anywhere without moving the tree.
func drawNodeAt(ctx *gg.Context, n *node, cx, top float64, shapeH func(*node) int, fill [3]float64) {
	w := float64(n.width)
	h := float64(shapeH(n))
	left := cx - w/2

	ctx.SetRGB(fill[0], fill[1], fill[2])
	switch n.kind {
	case decision:
		ctx.MoveTo(cx, top)
		ctx.LineTo(cx+w/2, top+h/2)
		ctx.LineTo(cx, top+h)
		ctx.LineTo(cx-w/2, top+h/2)
		ctx.ClosePath()
	case round:
		ctx.DrawRoundedRectangle(left, top, w, h, imageCornerR)
	default:
		ctx.DrawRectangle(left, top, w, h)
	}
	ctx.FillPreserve()
	ctx.SetRGB255(12, 14, 18)
	ctx.SetLineWidth(imageLineW + 6)
	ctx.Stroke()

	ctx.SetRGB255(24, 26, 30)
	ctx.DrawStringAnchored(n.label, cx, top+h/2, 0.5, 0.5)
}

// connectorRoute carries the geometry a connector's jog needs: the parent's bottom edge,
// the child's top edge and the child's centre column, all in picture pixels.

// buildGraph gathers boxes and arrows into a graph the layout can take.
func buildGraph(nodes []*node, edges []edge, dir string) *graph {
	by := make(map[string]*node, len(nodes))
	for _, n := range nodes {
		by[n.id] = n
	}
	return &graph{nodes: nodes, byID: by, edges: edges, dir: dir}
}

// firstStep returns the first hop of the tree's branch from one box down to another, empty
// when the tree carries none.

// firstStep returns the first hop of the tree's branch from one box down to another, empty
// when the tree carries none.
func firstStep(g *graph, back []bool, from, to string) string {
	prev := map[string]string{from: from}
	queue := []string{from}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		for j := range g.edges {
			if back[j] || g.edges[j].from != id {
				continue
			}
			if _, ok := prev[g.edges[j].to]; ok {
				continue
			}
			prev[g.edges[j].to] = id
			queue = append(queue, g.edges[j].to)
		}
	}
	if _, ok := prev[to]; !ok || to == from {
		return ""
	}
	hop := to
	for prev[hop] != from {
		hop = prev[hop]
	}
	return hop
}

// splitCycles lifts each cycle's closed subtree out of the graph: the subtree rooted at the
// cycle's first step and grown only while nothing outside feeds into it, so what unfolds
// beneath the leaf is a true subtree. The parent tree keeps a collapsed leaf per cycle, the
// arrow from the parent to the leaf, and the arrows that leave the subtree for the tree.

// splitCycles lifts each cycle's closed subtree out of the graph: the subtree rooted at the
// cycle's first step and grown only while nothing outside feeds into it, so what unfolds
// beneath the leaf is a true subtree. The parent tree keeps a collapsed leaf per cycle, the
// arrow from the parent to the leaf, and the arrows that leave the subtree for the tree.
func splitCycles(g *graph) (*graph, []cycleSpec) {
	back := backEdges(g)
	member := map[string]bool{}
	var specs []cycleSpec
	for i, e := range g.edges {
		if !back[i] {
			continue
		}
		root := firstStep(g, back, e.to, e.from)
		if root == "" {
			continue
		}
		m := map[string]bool{root: true}
		queue := []string{root}
		for len(queue) > 0 {
			id := queue[0]
			queue = queue[1:]
			for j := range g.edges {
				if back[j] || g.edges[j].from != id || m[g.edges[j].to] {
					continue
				}
				m[g.edges[j].to] = true
				queue = append(queue, g.edges[j].to)
			}
		}
		// the set only shrinks from here: a box fed by an arrow from outside the set leaves
		// it, and leaving it can feed others out, so the growth cannot turn in a circle
		for changed := true; changed; {
			changed = false
			for j := range g.edges {
				if back[j] || !m[g.edges[j].to] || m[g.edges[j].from] {
					continue
				}
				if g.edges[j].from == e.to && g.edges[j].to == root {
					continue // the parent's arrow to the root becomes the leaf's
				}
				m[g.edges[j].to] = false
				changed = true
			}
		}
		// the cycle's own box stands in the parent tree as its node: the box the loop closes
		// onto, with the cycle's rest unfolding beneath it
		m[e.to] = false
		subNodes := []*node{}
		for _, n := range g.nodes {
			if m[n.id] {
				subNodes = append(subNodes, n)
			}
		}
		subEdges := []edge{}
		for j := range g.edges {
			if back[j] || !m[g.edges[j].from] || !m[g.edges[j].to] {
				continue
			}
			subEdges = append(subEdges, g.edges[j])
		}
		specs = append(specs, cycleSpec{
			leaf:    g.byID[e.to],
			sub:     buildGraph(subNodes, subEdges, g.dir),
			parent:  g.byID[e.to],
			closing: g.byID[e.from],
			label:   e.label,
			color:   cyclePalette[len(specs)%len(cyclePalette)],
		})
		for id, in := range m {
			if in {
				member[id] = true
			}
		}
	}
	nodes := []*node{}
	for _, n := range g.nodes {
		if member[n.id] {
			continue
		}
		nodes = append(nodes, n)
	}
	edges := []edge{}
	for i, e := range g.edges {
		if back[i] || member[e.from] || member[e.to] {
			continue
		}
		edges = append(edges, e)
	}
	for k := range specs {
		for j := range g.edges {
			if back[j] || !member[g.edges[j].from] || member[g.edges[j].to] {
				continue
			}
			specs[k].out = append(specs[k].out, outArrow{
				from:  g.byID[g.edges[j].from],
				to:    g.byID[g.edges[j].to],
				label: g.edges[j].label,
			})
		}
	}
	return buildGraph(nodes, edges, g.dir), specs
}

// arrowEnds answers where an arrow leaves its source and meets its target: a downward
// arrow leaves the source's bottom and enters the target's top, stepping sideways along
// the edge so converging arrows land apart; an upward arrow keeps the edge ray.

// drawLeaf paints a cycle's collapsed leaf: the parent tree's box standing for the subtree
// that unfolds beneath it, in the cycle's own hue.
func drawLeaf(ctx *gg.Context, n *node, cx, top float64, shapeH func(*node) int, color [3]float64) {
	w := float64(n.width)
	h := float64(shapeH(n))
	ctx.SetRGB(0.38+0.62*color[0], 0.38+0.62*color[1], 0.38+0.62*color[2])
	ctx.DrawRoundedRectangle(cx-w/2, top, w, h, imageCornerR)
	ctx.Fill()
	ctx.SetRGB(color[0]*0.6, color[1]*0.6, color[2]*0.6)
	ctx.SetLineWidth(5)
	ctx.DrawRoundedRectangle(cx-w/2, top, w, h, imageCornerR)
	ctx.Stroke()
	ctx.SetRGB255(24, 26, 30)
	ctx.DrawStringAnchored(n.label, cx, top+h/2, 0.5, 0.5)
}

// cyclePalette gives each cycle its own hue, so a cycle nested inside another reads as its
// own coloured territory standing inside the outer one.
var cyclePalette = [][3]float64{
	{0.22, 0.45, 0.22}, // green
	{0.20, 0.35, 0.62}, // blue
	{0.62, 0.38, 0.12}, // amber
	{0.50, 0.24, 0.52}, // purple
	{0.15, 0.45, 0.48}, // teal
	{0.55, 0.20, 0.25}, // wine
}

// outArrow is an arrow that leaves a cycle's subtree for the parent tree: it rides a lane
// just outside the frame's side so it never runs across the subtree's own boxes.
type outArrow struct {
	from  *node
	to    *node
	label string
}

// cycleSpec is one cycle standing as a leaf of the parent tree: the collapsed box the
// parent tree carries, the closed subtree it unfolds into beneath it, the parent box the
// closing arrow returns to and the box the arrow leaves.
type cycleSpec struct {
	leaf    *node
	sub     *graph
	parent  *node
	closing *node
	out     []outArrow
	label   string
	color   [3]float64
}

// buildGraph gathers boxes and arrows into a graph the layout can take.
