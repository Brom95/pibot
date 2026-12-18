package mermaid

import (
	"fmt"
	"math"
	"os"
	"strconv"

	"github.com/fogleman/gg"
	"github.com/golang/freetype/truetype"
)

// The gaps the pipeline keeps between boxes and between rows, in pixels at the logical
// scale: the room a curve and its word need to stand clear of the bodies.
const (
	pipelineGapX = 50
	pipelineGapY = 50
	// pipelineChunkGap is the room a box keeps inside a row while the row is packed,
	// and pipelineWidthCap the width the layout weighs against when it trades
	// crossings for span
	pipelineWidthCap = 2400.0
)

// pipelineRoute is one edge as the renderer walks it: the points from the source edge
// through the dummy channels to the target edge, with the label near the source.
// geomRect is a box on the paper: the gate of the fixtures and the layout's label stand
// both measure against it.
type geomRect struct {
	id             string
	x0, y0, x1, y1 float64
}

func (r geomRect) overlaps(o geomRect) bool {
	return r.x0 < o.x1 && o.x0 < r.x1 && r.y0 < o.y1 && o.y0 < r.y1
}

type pipelineRoute struct {
	pts    [][2]float64
	label  string
	src    string
	lx, ly float64
}

// pipelinePlacement is the picture the pipeline hands the renderer: the laid out model,
// the boxes behind its ids, the cycle hues, the shapes' measures and the canvas size.
type pipelinePlacement struct {
	L        *layered
	orig     map[string]*node
	hues     map[string][3]float64
	shapeH   func(*node) int
	routes   []pipelineRoute
	cw, ch   float64
	clusters []cluster
}

// layoutPipeline lays the picture by the layered pipeline: the model with back edges
// reversed and dummy channels, the order with fewest crossings, the coordinates at the
// neighbour medians with the gap clamped, and the routes walking the channels.
// fanDirectOf counts the plain edges leaving a node without an intermediate rank
func fanDirectOf(L *layered, id string) int {
	c := 0
	for _, ch := range L.chains {
		if !ch.back && len(ch.ids) == 2 && ch.from == id {
			c++
		}
	}
	return c
}

func layoutPipeline(src string, face *truetype.Font) (*pipelinePlacement, error) {
	g, err := parse(src)
	if err != nil {
		return nil, err
	}
	if len(g.nodes) == 0 {
		return nil, fmt.Errorf("mermaid: no nodes")
	}
	meas := gg.NewContext(1, 1)
	meas.SetFontFace(truetype.NewFace(face, &truetype.Options{Size: imageFontPx, DPI: 72}))
	shapeW := func(n *node) int {
		w, _ := meas.MeasureString(n.label)
		wi := int(math.Ceil(w))
		if n.kind == decision {
			return 2*wi + 2*imageHPad
		}
		return wi + 2*imageHPad
	}
	shapeH := func(n *node) int {
		_, h := meas.MeasureString(n.label)
		hi := int(math.Ceil(h))
		if n.kind == decision {
			return 2*hi + 2*imageVPad
		}
		return hi + 2*imageVPad
	}
	// the boxes carry their measured width: the shapes draw from n.width
	for _, n := range g.nodes {
		n.width = shapeW(n)
	}
	L := buildLayered(g, func(n *node) (float64, float64) {
		return float64(shapeW(n)), float64(shapeH(n))
	})
	L.minimiseCrossings()
	// a graph that forks four and more times from one box needs air between the rows:
	// the fan of ribbons parts in the wide band and each branch stands readable, while
	// the tighter graphs keep the old band
	fan := 0
	{
		cnt := map[string]int{}
		for _, ch := range L.chains {
			if !ch.back {
				cnt[ch.ids[0]]++
			}
		}
		for _, c := range cnt {
			if c > fan {
				fan = c
			}
		}
	}
	gapY := float64(pipelineGapY)
	if fan >= 4 {
		gapY = 160
	}
	// a graph that closes loops needs the old air between its rows: the side corridor
	// and the word of a cycle ride stand readable there, while loop-free graphs ride
	// the tight bands of the original
	hasBack := false
	for _, ch := range L.chains {
		if ch.back {
			hasBack = true
			break
		}
	}
	if hasBack && gapY < 112 {
		gapY = 112
	}
	gapX := float64(pipelineGapX)
	wideRow := false
	if v := os.Getenv("PIBOT_GAPX"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f > 0 {
			gapX = f
		}
	} else if fan >= 4 && !hasBack && os.Getenv("PIBOT_NOSTAIR") == "" {
		// the reader's word on the stepped pictures: the rows stand wide and the
		// stair takes a big step, so the ribbons land on their own levels; the span
		// shrinks with the count of rows, so a tall picture keeps a sane width
		rows := float64(len(L.layers))
		if rows < 6 {
			rows = 6
		}
		gapX = 200 * math.Min(1.0, 6.0/rows)
		wideRow = true
	}
	L.assignCoordinates(gapX, gapY, pipelineWidthCap)
	L.centerRows(0.6)
	// the neighbours of a row turn around when the routed picture says
	// so: the swap is tried on the true crossings, not on the graph guess
	if os.Getenv("PIBOT_SWAPS") != "" {
		improveRowSwapsByRoutes(L, gapX, gapY, pipelineWidthCap)
	}
	if L.acyclic && fan >= 4 && os.Getenv("PIBOT_NOSTAIR") == "" {
		step := 15.0
		if wideRow {
			step = 60 * math.Min(1.0, 6.0/math.Max(6.0, float64(len(L.layers))))
		}
		if v := os.Getenv("PIBOT_STAIRSTEP"); v != "" {
			if f, err := strconv.ParseFloat(v, 64); err == nil && f > 0 {
				step = f
			}
		}
		L.staircaseRows(step, 3, wideRow)
	}
	if os.Getenv("PIBOT_BK") != "" {
		L.bkPosition(gapX)
	}
	L.settleCrossings(gapX, pipelineWidthCap, 6)
	L.settlePorts()
	// the field stands complete: the side shapes are weighed after the settle, against
	// all the stands, and taken only where the objective falls and no ride touches
	L.sidePass = true
	L.sideFinal = true
	L.placeChannels()
	// the cycle members stand in their cycle's hue, the parent tree's boxes on paper
	_, specs := splitCycles(g)
	hues := map[string][3]float64{}
	for _, s := range specs {
		hues[s.leaf.id] = s.color
		for _, sn := range s.sub.nodes {
			hues[sn.id] = s.color
		}
	}
	// the drawing stands in the paper's margins
	minX := math.MaxFloat64
	for _, n := range L.nodes {
		if !n.dummy && n.x-n.w/2 < minX {
			minX = n.x - n.w/2
		}
	}
	for _, c := range g.clusters {
		for _, id := range c.members {
			if n := L.byID[id]; n != nil && !n.dummy && n.x-n.w/2-clusterPadX < minX {
				minX = n.x - n.w/2 - clusterPadX
			}
		}
	}
	for _, n := range L.nodes {
		n.x += imageMargin - minX
	}
	// the paper keeps the same margin above the first row as beside it: a box standing
	// on the edge of the canvas reads as a line lost outside it
	minY := math.MaxFloat64
	for _, n := range L.nodes {
		if !n.dummy && n.y < minY {
			minY = n.y
		}
	}
	if dy := imageMargin - minY; dy > 0 {
		for _, n := range L.nodes {
			n.y += dy
		}
	}
	// a back edge rises: its route walks from its source up to its target
	var routes []pipelineRoute
	for i, r := range L.routes() {
		pts := r.pts
		if r.back {
			pts = append([][2]float64(nil), pts...)
			for i, j := 0, len(pts)-1; i < j; i, j = i+1, j-1 {
				pts[i], pts[j] = pts[j], pts[i]
			}
		}
		routes = append(routes, pipelineRoute{pts: pts, label: r.label, src: L.chains[i].from})
	}
	// the corridor of a backward edge stands outside the bodies: the paper takes the
	// route's stand with it, so the corridor is not cut off at the edge of the sheet
	minPt := math.MaxFloat64
	for _, r := range routes {
		for _, p := range r.pts {
			if p[0] < minPt {
				minPt = p[0]
			}
		}
	}
	if dx := imageMargin - minPt; dx > 0 {
		for _, n := range L.nodes {
			n.x += dx
		}
		for i := range routes {
			for j := range routes[i].pts {
				routes[i].pts[j][0] += dx
			}
		}
	}
	// the same room stands above the first row for a corridor that turns over it: the
	// paper takes the ride's top with it, so no arrow enters from outside the sheet
	minPtY := math.MaxFloat64
	for _, r := range routes {
		for _, p := range r.pts {
			if p[1] < minPtY {
				minPtY = p[1]
			}
		}
	}
	if dy := imageMargin - minPtY; dy > 0 {
		for _, n := range L.nodes {
			n.y += dy
		}
		for i := range routes {
			for j := range routes[i].pts {
				routes[i].pts[j][1] += dy
			}
		}
	}
	// the subgraph frame stands a title's height above its members: the paper takes that
	// height too, so the frame never rises off the sheet
	clusterTop := math.MaxFloat64
	for _, c := range g.clusters {
		for _, id := range c.members {
			if n := L.byID[id]; n != nil && !n.dummy && n.y-clusterPadTop < clusterTop {
				clusterTop = n.y - clusterPadTop
			}
		}
	}
	if clusterTop < 0 {
		for _, n := range L.nodes {
			n.y += -clusterTop
		}
		for i := range routes {
			for j := range routes[i].pts {
				routes[i].pts[j][1] += -clusterTop
			}
		}
	}
	maxX, maxY := 0.0, 0.0
	for _, n := range L.nodes {
		if n.dummy {
			continue
		}
		if n.x+n.w/2 > maxX {
			maxX = n.x + n.w/2
		}
		if n.y+n.h > maxY {
			maxY = n.y + n.h
		}
	}
	for _, c := range g.clusters {
		for _, id := range c.members {
			n := L.byID[id]
			if n == nil || n.dummy {
				continue
			}
			if n.x+n.w/2+clusterPadX > maxX {
				maxX = n.x + n.w/2 + clusterPadX
			}
			if n.y+n.h+clusterPadX > maxY {
				maxY = n.y + n.h + clusterPadX
			}
		}
	}
	for _, r := range routes {
		for _, p := range r.pts {
			if p[0] > maxX {
				maxX = p[0]
			}
			if p[1] > maxY {
				maxY = p[1]
			}
		}
	}
	// the labels take their stand now, while the bodies are known: a word stands near its
	// source, on the side of the curve that keeps clear of every box and every other word
	reals := map[string]geomRect{}
	for _, n := range L.nodes {
		if n.dummy {
			continue
		}
		reals[n.id] = geomRect{x0: n.x - n.w/2, y0: n.y, x1: n.x + n.w/2, y1: n.y + n.h}
	}
	var placed []geomRect
	for i := range routes {
		r := &routes[i]
		if r.label == "" {
			continue
		}
		w, h := meas.MeasureString(r.label)
		clearAt := func(lx, ly float64) (geomRect, bool) {
			lr := geomRect{x0: lx - w/2 - 3, y0: ly - h/2 - 3, x1: lx + w/2 + 3, y1: ly + h/2 + 3}
			// a word cut by the edge of the sheet is not a stand: the sheet's own
			// bounds refuse it
			if lr.x0 < 0 || lr.y0 < 0 || lr.x1 > maxX+imageMargin || lr.y1 > maxY+imageMargin {
				return lr, false
			}
			for _, rc := range reals {
				if lr.overlaps(rc) {
					return lr, false
				}
			}
			for _, pl := range placed {
				if lr.overlaps(pl) {
					return lr, false
				}
			}
			// a word standing on another ride reads as a crossed line: the stand is
			// refused while any other curve passes through it
			for j := range routes {
				if j == i {
					continue
				}
				for k := 0; k+1 < len(routes[j].pts); k++ {
					if segHitsRect(routes[j].pts[k], routes[j].pts[k+1], lr) {
						return lr, false
					}
				}
			}
			return lr, true
		}
		// the first horizontal ride of the curve runs through a free band, where no box
		// stands: the word takes its stand at the ride's middle, close to the source
		done := false
		for s := 0; s+1 < len(r.pts) && !done; s++ {
			pa, pb := r.pts[s], r.pts[s+1]
			if pa[1] != pb[1] || math.Abs(pb[0]-pa[0]) < 30 {
				continue
			}
			// the word stands near the i stone: at the head of the ride, close to the drop
			// from the source; the middle of the ride only when the head is crowded
			sign := 1.0
			if pb[0] < pa[0] {
				sign = -1.0
			}
			if lr, ok := clearAt(pa[0]+sign*26, pa[1]); ok {
				r.lx, r.ly = pa[0]+sign*26, pa[1]
				placed = append(placed, lr)
				done = true
				continue
			}
			if lr, ok := clearAt((pa[0]+pb[0])/2, pa[1]); ok {
				r.lx, r.ly = (pa[0]+pb[0])/2, pa[1]
				placed = append(placed, lr)
				done = true
			}
		}
		// a vertical edge keeps no ride of its own: its word steps to the side of its
		// own curve below the source box, at the head of the outgoing arrow and never
		// above the box where the incoming arrow's head stands
		if done {
			continue
		}
		bx, by, nx, ny := labelAnchor(r.pts, 46)
	cand:
		for _, d := range []float64{46, 64, 84, 104, 128, 156, 188, 220, 252} {
			if d != 46 {
				// a crowded band lets the word ride a little farther down its own curve,
				// still at the head of the ride near the i stone
				bx, by, nx, ny = labelAnchor(r.pts, d)
			}
			// the walk grows the step away from the line before it walks the side: a
			// word beside a narrow gap stands close to its own ride instead of flying
			// across the sheet on the first clear stand the wide side offers
			for _, off := range []float64{14, 30, 46, 62, 80, 100, 124, 150, 180, 210, 240, 270} {
				for _, side := range []float64{1, -1} {
					if lr, ok := clearAt(bx+nx*off*side, by+ny*off*side); ok {
						r.lx, r.ly = bx+nx*off*side, by+ny*off*side
						placed = append(placed, lr)
						break cand
					}
				}
			}
		}
		if r.lx == 0 && r.ly == 0 {
			r.lx, r.ly = bx+nx*14, by+ny*14
		}
	}
	return &pipelinePlacement{L: L, orig: g.byID, hues: hues, shapeH: shapeH, routes: routes, cw: maxX + imageMargin, ch: maxY + imageMargin, clusters: g.clusters}, nil
}

// segHitsRect answers whether a segment stands on a rectangle: an endpoint inside it or
// the segment crossing one of its sides, so a word never stands on another ride.
func segHitsRect(p1, p2 [2]float64, rc geomRect) bool {
	inside := func(p [2]float64) bool {
		return p[0] >= rc.x0 && p[0] <= rc.x1 && p[1] >= rc.y0 && p[1] <= rc.y1
	}
	if inside(p1) || inside(p2) {
		return true
	}
	corners := [4][2]float64{{rc.x0, rc.y0}, {rc.x1, rc.y0}, {rc.x1, rc.y1}, {rc.x0, rc.y1}}
	for k := 0; k < 4; k++ {
		if segsCross(p1, p2, corners[k], corners[(k+1)%4]) {
			return true
		}
	}
	return false
}

// segsCross answers whether two segments meet away from their shared endpoints.
func segsCross(a, b, c, d [2]float64) bool {
	cross := func(o, p, q [2]float64) float64 {
		return (p[0]-o[0])*(q[1]-o[1]) - (p[1]-o[1])*(q[0]-o[0])
	}
	d1, d2 := cross(c, d, a), cross(c, d, b)
	d3, d4 := cross(a, b, c), cross(a, b, d)
	return ((d1 > 0 && d2 < 0) || (d1 < 0 && d2 > 0)) && ((d3 > 0 && d4 < 0) || (d3 < 0 && d4 > 0))
}

// drawPipelineRoute paints one route: a smooth curve through its points, the head riding
// the last segment into the target's edge, and the label near the source over a white
// halo so it reads where the arrow passes near other lines.
const hopR = 5.0

// hopOnSeg reports whether a hop point stands on the body of a segment: the hop leaps
// the crossing where the two rides truly cross, not at their ends.
func hopOnSeg(p, a, b [2]float64) bool {
	dx, dy := b[0]-a[0], b[1]-a[1]
	if dx*dx+dy*dy < 1e-18 {
		return false
	}
	t := ((p[0]-a[0])*dx + (p[1]-a[1])*dy) / (dx*dx + dy*dy)
	if t < 0.02 || t > 0.98 {
		return false
	}
	qx, qy := a[0]+t*dx, a[1]+t*dy
	return (p[0]-qx)*(p[0]-qx)+(p[1]-qy)*(p[1]-qy) < 0.25
}

// segCrossPt is the point where two segments truly cross: parallel or touching stands
// return nothing, and a crossing at a segment's end belongs to neither hop.
func segCrossPt(a, b, c, d [2]float64) ([2]float64, bool) {
	rx, ry := b[0]-a[0], b[1]-a[1]
	sx, sy := d[0]-c[0], d[1]-c[1]
	den := rx*sy - ry*sx
	if math.Abs(den) < 1e-12 {
		return [2]float64{}, false
	}
	t := ((c[0]-a[0])*sy - (c[1]-a[1])*sx) / den
	u := ((c[0]-a[0])*ry - (c[1]-a[1])*rx) / den
	if t <= 0.02 || t >= 0.98 || u <= 0.02 || u >= 0.98 {
		return [2]float64{}, false
	}
	return [2]float64{a[0] + t*rx, a[1] + t*ry}, true
}

func drawPipelineRoute(ctx *gg.Context, r pipelineRoute, hops [][2]float64) {
	if len(r.pts) < 2 {
		return
	}
	// the drawn line is the polyline itself: every segment rides the free bands and the
	// gaps, and a smoothed curve would round the corners back into the boxes; where an
	// earlier ribbon crosses, a hop stands: the line leaps the crossing on a small
	// bridge, so the stand keeps its line and the crossing reads as a bridge — the
	// lineHops convention taken from mermaid and adapted to this router
	ctx.SetRGB255(40, 44, 52)
	ctx.SetLineWidth(imageLineW + 3)
	ctx.MoveTo(r.pts[0][0], r.pts[0][1])
	for k := 1; k < len(r.pts); k++ {
		a, b := r.pts[k-1], r.pts[k]
		for _, h := range hops {
			if !hopOnSeg(h, a, b) {
				continue
			}
			dx, dy := b[0]-a[0], b[1]-a[1]
			l := math.Hypot(dx, dy)
			if l < 1e-9 {
				continue
			}
			tx, ty := dx/l, dy/l
			nx, ny := -ty, tx
			for s := 0; s <= 8; s++ {
				a := math.Pi - math.Pi*float64(s)/8
				px := h[0] + (math.Cos(a)*-tx+math.Sin(a)*nx)*hopR
				py := h[1] + (math.Cos(a)*-ty+math.Sin(a)*ny)*hopR
				ctx.LineTo(px, py)
			}
		}
		ctx.LineTo(b[0], b[1])
	}
	last, prev := r.pts[len(r.pts)-1], r.pts[len(r.pts)-2]
	ctx.LineTo(last[0], last[1])
	ctx.Stroke()
	dx, dy := last[0]-prev[0], last[1]-prev[1]
	n := math.Hypot(dx, dy)
	if n < 1 {
		return
	}
	ux, uy := dx/n, dy/n
	bx, by := last[0]-ux*imageArrowH, last[1]-uy*imageArrowH
	hx, hy := -uy, ux
	ctx.MoveTo(last[0], last[1])
	ctx.LineTo(bx+hx*imageArrowW/2, by+hy*imageArrowW/2)
	ctx.LineTo(bx-hx*imageArrowW/2, by-hy*imageArrowW/2)
	ctx.ClosePath()
	ctx.Fill()
	if r.label == "" {
		return
	}
	// the label stands where the layout placed it, clear of every box and every other
	// word: the layout knew the bodies, the painter does not
	w, h := ctx.MeasureString(r.label)
	ctx.SetRGB255(255, 255, 255)
	ctx.DrawRectangle(r.lx-w/2-3, r.ly-h/2-3, w+6, h+6)
	ctx.Fill()
	ctx.SetRGB255(24, 26, 30)
	ctx.DrawStringAnchored(r.label, r.lx, r.ly, 0.5, 0.5)
}

// labelAnchor answers the stand of a route's word near the arrow's source: a fixed
// distance along the walk from its first stand, with the normal that steps it clear, so
// a long ride keeps its word at the i stone instead of carrying it to the far end.
func labelAnchor(pts [][2]float64, left0 float64) (float64, float64, float64, float64) {
	if len(pts) == 0 {
		return 0, 0, 0, -1
	}
	left := left0
	cur := pts[0]
	for i := 1; i < len(pts); i++ {
		dx, dy := pts[i][0]-cur[0], pts[i][1]-cur[1]
		l := math.Hypot(dx, dy)
		if l == 0 {
			continue
		}
		if l <= left {
			left -= l
			cur = pts[i]
			continue
		}
		t := left / l
		return cur[0] + dx*t, cur[1] + dy*t, -dy / l, dx / l
	}
	return cur[0], cur[1], 0, -1
}

// improveRowSwapsByRoutes tries turning neighbours in each row around and
// keeps the turn only when the routed picture crosses itself less.
func improveRowSwapsByRoutes(L *layered, gapX, gapY, capW float64) {
	count := func() int {
		shift := map[string]float64{}
		for k, v := range L.portShift {
			shift[k] = v
		}
		rs := L.routes()
		c := 0
		for i := range rs {
			for j := i + 1; j < len(rs); j++ {
				c += polyStrictCross(rs[i].pts, rs[j].pts)
			}
		}
		L.portShift = shift
		return c
	}
	best := count()
	for round := 0; round < 3; round++ {
		changed := false
		for li, row := range L.layers {
			for j := 0; j+1 < len(row); j++ {
				L.layers[li][j], L.layers[li][j+1] = L.layers[li][j+1], L.layers[li][j]
				L.assignCoordinates(gapX, gapY, capW)
				L.centerRows(0.6)
				c := count()
				if c < best {
					best = c
					changed = true
				} else {
					L.layers[li][j], L.layers[li][j+1] = L.layers[li][j+1], L.layers[li][j]
					L.assignCoordinates(gapX, gapY, capW)
					L.centerRows(0.6)
				}
			}
		}
		if !changed {
			break
		}
	}
}
