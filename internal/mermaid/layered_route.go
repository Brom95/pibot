package mermaid

import (
	"math"
	"os"
	"sort"
	"strings"
)

// corridorRoom is the room a backward edge's corridor keeps outside the bodies: the
// vertical ride of a cycle stands clear of the paper's edge and of every box.
const corridorRoom = 70.0

// bandBounds answers the free room between two rows: below the lower edge of the upper
// row's bodies and above the top of the lower row, the band where no box stands and a
// curve may ride sideways.
func (L *layered) bandBounds(from, to int) (float64, float64) {
	// the bands above the first row and below the last stand in the room of the picture
	// itself: the indices clamp to the rows that exist
	if from < 0 {
		from = 0
	}
	if to > len(L.layers)-1 {
		to = len(L.layers) - 1
	}
	low := L.layers[from][0].y
	for _, n := range L.layers[from] {
		if !n.dummy && n.y+n.h > low {
			low = n.y + n.h
		}
	}
	top := L.layers[to][0].y
	for _, n := range L.layers[to] {
		if !n.dummy && n.y < top {
			top = n.y
		}
	}
	return low, top
}

// bandSpan weighs the band across the x-span the ride actually crosses: the floor
// is the deepest bottom of the row above touching the span, the roof the highest
// top of the row below touching it - stair steps enter the weigh only where they
// stand in the chain's own path
func (L *layered) bandSpan(from, to int, xLo, xHi float64) (float64, float64) {
	low, top := 0.0, 0.0
	hasLow, hasTop := false, false
	for _, n := range L.nodes {
		if n.dummy || n.x+n.w/2 < xLo-4 || n.x-n.w/2 > xHi+4 {
			continue
		}
		if n.layer == from && (!hasLow || n.y+n.h > low) {
			low, hasLow = n.y+n.h, true
		}
		if n.layer == to && (!hasTop || n.y-n.h/2 < top) {
			top, hasTop = n.y-n.h/2, true
		}
	}
	if !hasLow || !hasTop {
		return L.bandBounds(from, to)
	}
	return low, top
}

// route is one edge as the renderer draws it: the points it walks, from the source
// through the dummy channels to the target, with its label and whether it closes a
// cycle. A backward edge walks its corridor outside the bodies, so its direction stands
// plain instead of flying through the rows.
type route struct {
	pts   [][2]float64
	label string
	back  bool
}

// slots answers where each box's arrows leave and meet: the arrows of a box stand apart
// along its edge instead of merging on one point, so branches keep their own heads from
// the first step.
func (L *layered) slots() (map[string]float64, map[string]float64) {
	exits := map[string][]string{}
	entries := map[string][]string{}
	for _, ch := range L.chains {
		if ch.back {
			continue
		}
		exits[ch.ids[0]] = append(exits[ch.ids[0]], ch.to)
		entries[ch.to] = append(entries[ch.to], ch.from)
	}
	exitX := map[string]float64{}
	entryX := map[string]float64{}
	for id, tos := range exits {
		n := L.byID[id]
		sort.Slice(tos, func(a, b int) bool {
			if L.byID[tos[a]].x != L.byID[tos[b]].x {
				return L.byID[tos[a]].x < L.byID[tos[b]].x
			}
			return tos[a] < tos[b]
		})
		for k, to := range tos {
			exitX[id+"->"+to] = L.clampPort(n, n.x-n.w/2+(float64(k)+1)*n.w/float64(len(tos)+1), id+"->"+to)
		}
	}
	for id, froms := range entries {
		n := L.byID[id]
		sort.Slice(froms, func(a, b int) bool {
			if L.byID[froms[a]].x != L.byID[froms[b]].x {
				return L.byID[froms[a]].x < L.byID[froms[b]].x
			}
			return froms[a] < froms[b]
		})
		for k, from := range froms {
			entryX[from+"->"+id] = L.clampPort(n, n.x-n.w/2+(float64(k)+1)*n.w/float64(len(froms)+1), from+"->"+id)
		}
	}
	return exitX, entryX
}

// clampPort answers the stand of a port: the shift of the settle walks it along the
// face, and the face's own margins hold it inside the box
func (L *layered) clampPort(n *lNode, x float64, key string) float64 {
	x += L.portShift[key]
	lo, hi := n.x-n.w/2+6, n.x+n.w/2-6
	if x < lo {
		x = lo
	}
	if x > hi {
		x = hi
	}
	return x
}

// settlePorts walks the ports of every ribbon along its face and keeps the stand
// that pulls the crossings down: a port standing nearer a clear column carries its
// vertical ride away from the neighbours, and the paper's port rule puts the ports
// where the rides cost least
func (L *layered) settlePorts() {
	if L.portShift == nil {
		L.portShift = map[string]float64{}
	}
	best := L.countRouteCrossings()
	for pass := 0; pass < 2 && best > 0; pass++ {
		improved := false
		keys := []string{}
		seen := map[string]bool{}
		for _, ch := range L.chains {
			k := ch.from + "->" + ch.to
			if seen[k] {
				continue
			}
			seen[k] = true
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			srcID := k[:strings.Index(k, "->")]
			n := L.byID[srcID]
			if n == nil {
				continue
			}
			bestC, bestSh := L.countRouteCrossings(), L.portShift[k]
			for _, f := range []float64{0, -0.25, -0.12, 0.12, 0.25} {
				cand := f * n.w
				if cand == L.portShift[k] {
					continue
				}
				L.portShift[k] = cand
				if c := L.countRouteCrossings(); c < bestC {
					bestC, bestSh = c, cand
				}
			}
			L.portShift[k] = bestSh
			if bestC < best {
				best = bestC
				improved = true
			}
		}
		if !improved {
			break
		}
	}
}

// lanesIsGone keeps the file honest: the lane spread died with the orthogonal jogs.

// sampleArc answers the points of the smooth arc between two stands: the curve leaves
// its point upright, leans over at the half way of the fall, and meets its answer
// upright, so curves stand apart and nested rides keep their distance.
func sampleArc(p, q [2]float64) [][2]float64 {
	mid := (p[1] + q[1]) / 2
	return sampleArcMid(p, q, mid)
}

// sampleArcMid walks the same cubic between the two stands with a chosen mid level.
func sampleArcMid(p, q [2]float64, mid float64) [][2]float64 {
	const steps = 16
	out := make([][2]float64, 0, steps)
	for s := 1; s <= steps; s++ {
		t := float64(s) / steps
		mt := 1 - t
		x := mt*mt*mt*p[0] + 3*mt*mt*t*p[0] + 3*mt*t*t*q[0] + t*t*t*q[0]
		y := mt*mt*mt*p[1] + 3*mt*mt*t*mid + 3*mt*t*t*mid + t*t*t*q[1]
		out = append(out, [2]float64{x, y})
	}
	return out
}

// routes walks every original chain end to end: a real end touches the slot its arrow
// leaves or meets on the box edge, a dummy sits at the middle of its row slot, so the
// curve stays in the free bands between rows and never flies through a body.
// realRects lists the boxes of the picture as [xlo, ylo, xhi, yhi] for the
// routing probes and the shelf weigh.
func (L *layered) realRects() [][4]float64 {
	rs := make([][4]float64, 0, len(L.nodes))
	for _, n := range L.nodes {
		if n.dummy {
			continue
		}
		rs = append(rs, [4]float64{n.x - n.w/2, n.y - n.h/2, n.x + n.w/2, n.y + n.h/2})
	}
	return rs
}

// strictBoxHits counts the links of a polyline that cut into a box: an entry
// is real when a point of the link lies strictly inside the box or the link
// crosses one of its edges.
func strictBoxHits(pts [][2]float64, rs [][4]float64) int {
	segs := 0
	for _, r := range rs {
		for i := 0; i+1 < len(pts); i++ {
			a, b := pts[i], pts[i+1]
			hit := false
			for _, p := range [][2]float64{a, b} {
				if p[0] > r[0]+0.5 && p[0] < r[2]-0.5 && p[1] > r[1]+0.5 && p[1] < r[3]-0.5 {
					hit = true
				}
			}
			corners := [4][2]float64{{r[0], r[1]}, {r[2], r[1]}, {r[2], r[3]}, {r[0], r[3]}}
			for k := 0; k < 4 && !hit; k++ {
				o, p := corners[k], corners[(k+1)%4]
				d1 := (p[0]-o[0])*(a[1]-o[1]) - (p[1]-o[1])*(a[0]-o[0])
				d2 := (p[0]-o[0])*(b[1]-o[1]) - (p[1]-o[1])*(b[0]-o[0])
				d3 := (b[0]-a[0])*(o[1]-a[1]) - (b[1]-a[1])*(o[0]-a[0])
				d4 := (b[0]-a[0])*(p[1]-a[1]) - (b[1]-a[1])*(p[0]-a[0])
				if ((d1 > 0) != (d2 > 0)) && ((d3 > 0) != (d4 > 0)) {
					hit = true
				}
			}
			if hit {
				segs++
			}
		}
	}
	return segs
}

// jogCandidates lists the shelves a fan arm may sit on: offsets below the
// exit stand and the middle corridors between rows, where a horizontal run
// never smears along the top or bottom of a block. Every candidate that fits
// between the stands comes back.
func (L *layered) jogCandidates(fromY, toY float64, _ int) []float64 {
	ys := []float64{fromY + 16, fromY + 30, fromY + 44}
	for k := 0; k < len(L.layers)-1; k++ {
		low := L.layers[k][0].y
		for _, n := range L.layers[k] {
			if !n.dummy && n.y+n.h/2 > low {
				low = n.y + n.h/2
			}
		}
		top := L.layers[k+1][0].y
		for _, n := range L.layers[k+1] {
			if !n.dummy && n.y-n.h/2 < top {
				top = n.y - n.h/2
			}
		}
		ctr := (low + top) / 2
		ys = append(ys, ctr, ctr-18, ctr+18)
	}
	var out []float64
	for _, y := range ys {
		if y > fromY+8 && y < toY-12 {
			out = append(out, y)
		}
	}
	return out
}

func (L *layered) routes() []route {
	exitX, entryX := L.slots()
	L.backLane = map[int]int{}
	L.corLane = map[string]int{}
	gLo, gHi := math.MaxFloat64, -math.MaxFloat64
	for _, n := range L.nodes {
		if n.dummy {
			continue
		}
		if n.x-n.w/2 < gLo {
			gLo = n.x - n.w/2
		}
		if n.x+n.w/2 > gHi {
			gHi = n.x + n.w/2
		}
	}
	cx := (gLo + gHi) / 2
	lanes := map[float64]int{}
	out := make([]route, 0, len(L.chains))
	fanDirect := map[string]int{}
	type fanArm struct {
		key string
		d   float64
	}
	armLane := map[string]int{}
	{
		bySrc := map[string][]fanArm{}
		for _, ch := range L.chains {
			if !ch.back && len(ch.ids) == 2 {
				bySrc[ch.from] = append(bySrc[ch.from], fanArm{ch.from + "->" + ch.to, L.byID[ch.to].x})
				fanDirect[ch.from]++
			}
		}
		for _, as := range bySrc {
			for i := 1; i < len(as); i++ {
				for j := i; j > 0 && as[j].d < as[j-1].d; j-- {
					as[j], as[j-1] = as[j-1], as[j]
				}
			}
			for i, a := range as {
				armLane[a.key] = i
			}
		}
	}
	for ci, ch := range L.chains {
		var pts [][2]float64
		// a rank the edges walk upward is a backward edge by the ranks' own word, whether
		// the cycle-breaking named it so or not: it rides the backward family
		backNow := ch.back
		if !backNow {
			backNow = L.byID[ch.ids[len(ch.ids)-1]].layer < L.byID[ch.ids[0]].layer
		}
		if backNow {
			// the backward edge keeps to a corridor outside the bodies: it leaves its
			// target's side, rides the corridor past the rows, and meets its source's
			// side, so the arrow's direction stands plain and nothing crosses the rows
			src := L.byID[ch.ids[len(ch.ids)-1]]
			tgt := L.byID[ch.ids[0]]
			left := (src.x+tgt.x)/2 < cx
			corX := gLo - corridorRoom
			if !left {
				corX = gHi + corridorRoom
			}
			// the corridor meets the rows in their free bands: below the target and above
			// the source, the rooms where no box stands, so no sideways ride crosses a body
			belowTgt, _ := L.bandBounds(tgt.layer, tgt.layer+1)
			aboveSrc, _ := L.bandBounds(src.layer-1, src.layer)
			// each backward ribbon rides its own lane in the bands and its own column outside:
			// ribbons of one family standing on one stand cross each other instead of the rows
			lane := L.backLane[tgt.layer]
			L.backLane[tgt.layer]++
			offB := 6.0 + 6.0*float64(lane)
			if !L.backLanes {
				offB = 0
			}
			corDir := -1.0
			if corX > cx {
				corDir = 1.0
			}
			corX += corDir * float64(offB)
			// an upward edge meets its target by the side: the ride comes down the corridor
			// and turns into the face the arrow can point at without flying over the box
			srcSide := src.x - src.w/2
			if corX > src.x {
				srcSide = src.x + src.w/2
			}
			if aboveSrc-belowTgt >= 40 && src.layer > tgt.layer {
				pts = append(pts,
					[2]float64{tgt.x, tgt.y + tgt.h}, [2]float64{tgt.x, belowTgt + offB},
					[2]float64{corX, belowTgt + offB}, [2]float64{corX, aboveSrc - offB},
					[2]float64{src.x, aboveSrc - offB}, [2]float64{src.x, src.y})
			} else if aboveSrc-belowTgt >= 40 {
				pts = append(pts,
					[2]float64{tgt.x, tgt.y + tgt.h}, [2]float64{tgt.x, belowTgt + offB},
					[2]float64{corX, belowTgt + offB}, [2]float64{corX, src.y + src.h/2},
					[2]float64{srcSide, src.y + src.h/2})
			} else {
				// neighbouring rows leave no band for the corridor to turn in: the loop
				// rides the sides of the two boxes at their heart lines, instead of
				// collapsing into one strip that leads nowhere
				side := -1.0
				if corX > cx {
					side = 1.0
				}
				// the target leaves by its side at its heart line, the ride turns in the free
				// band between the rows, and the source is met upright: the sideways rides
				// stand in rooms where no box stands
				low, top := L.bandBounds(tgt.layer, src.layer)
				ym := (low + top) / 2
				// the heart line's ride crosses the boxes of the target's own row when the ranks
				// stand them side by side: then the ride drops under the row's bottom, where the
				// band is empty, and climbs the corridor from there
				botT := tgt.y + tgt.h/2
				for _, o := range L.nodes {
					if o.dummy || o.y != tgt.y {
						continue
					}
					if o.y+o.h/2 > botT {
						botT = o.y + o.h/2
					}
				}
				nxt := low
				for _, o := range L.nodes {
					if o.dummy || o.layer != tgt.layer+1 {
						continue
					}
					if o.y-o.h/2 < nxt {
						nxt = o.y - o.h/2
					}
				}
				if L.bottomCorridor && !L.spanClear(tgt.y+tgt.h/2, tgt.x+side*tgt.w/2, corX, tgt.layer, tgt.layer+1, tgt) && botT+8 <= nxt-4 {
					if src.layer < tgt.layer {
						// an upward edge meets its target by the side: the ride turns into the
						// face the arrow can point at without flying over the box
						srcSide2 := src.x - src.w/2
						if corX > src.x {
							srcSide2 = src.x + src.w/2
						}
						pts = append(pts,
							[2]float64{tgt.x, tgt.y + tgt.h/2}, [2]float64{tgt.x, botT + 8},
							[2]float64{corX, botT + 8}, [2]float64{corX, src.y + src.h/2},
							[2]float64{srcSide2, src.y + src.h/2})
					} else {
						pts = append(pts,
							[2]float64{tgt.x, tgt.y + tgt.h/2}, [2]float64{tgt.x, botT + 8},
							[2]float64{corX, botT + 8}, [2]float64{corX, ym},
							[2]float64{src.x, ym}, [2]float64{src.x, src.y})
					}
				} else {
					pts = append(pts,
						[2]float64{tgt.x + side*tgt.w/2, tgt.y + tgt.h/2}, [2]float64{corX, tgt.y + tgt.h/2},
						[2]float64{corX, ym}, [2]float64{src.x, ym},
						[2]float64{src.x, src.y})
				}
			}
			// the arrow's head and the leaving foot stand on a face of their box: the ends
			// snap to the face the ride comes from, so no head floats over the body
			if len(pts) > 1 {
				snapFace(&pts[0], pts[1], tgt)
				snapFace(&pts[len(pts)-1], pts[len(pts)-2], src)
			}
			out = append(out, route{pts: pts, label: ch.label, back: true})
			continue
		}
		// a dummy keeps the stand of its real neighbours: the order moves the bodies and
		// the channel between them follows, instead of standing where the packing left it
		for i, id := range ch.ids {
			if !L.byID[id].dummy {
				continue
			}
			var px, qx float64
			found := false
			for j := i - 1; j >= 0; j-- {
				if !L.byID[ch.ids[j]].dummy {
					px = L.byID[ch.ids[j]].x
					found = true
					break
				}
			}
			for j := i + 1; j < len(ch.ids); j++ {
				if !L.byID[ch.ids[j]].dummy {
					qx = L.byID[ch.ids[j]].x
					found = true
					break
				}
			}
			if found {
				nd0 := L.byID[id]
				// a channel the search has chosen keeps its stand: the midpoint is only
				// the first hint, and placeChannels has weighed the gaps by the crossings
				nx := nd0.x
				if !nd0.channel {
					nx = (px + qx) / 2
				}
				// the channel stands in the free room of its row: a midpoint under a body
				// would fly the arc through it, so it leans to the nearer gap
				nd := L.byID[id]
				for _, o := range L.nodes {
					if o.dummy {
						continue
					}
					if nd.y < o.y || nd.y > o.y+o.h {
						continue
					}
					lo, hi := o.x-o.w/2-8, o.x+o.w/2+8
					if nx > lo && nx < hi {
						if nx-lo < hi-nx {
							nx = lo
						} else {
							nx = hi
						}
					}
				}
				nd.x = nx
			}
		}
		src := L.byID[ch.ids[0]]
		cur := [2]float64{exitX[ch.from+"->"+ch.to], src.y + src.h}
		pts = append(pts, cur)
		corridor := false
		tgtN0 := L.byID[ch.ids[len(ch.ids)-1]]
		if tgtN0.layer-src.layer >= 3 {
			var gLoN, gHiN, minY float64 = 1e18, -1e18, 1e18
			for _, n := range L.nodes {
				if n.x-n.w/2 < gLoN {
					gLoN = n.x - n.w/2
				}
				if n.x+n.w/2 > gHiN {
					gHiN = n.x + n.w/2
				}
				if n.y < minY {
					minY = n.y
				}
			}
			ent := entryX[ch.from+"->"+ch.to]
			cx := (gLoN + gHiN) / 2
			corX := gLoN - corridorRoom
			if (src.x+tgtN0.x)/2 > cx {
				corX = gHiN + corridorRoom
			}
			// each corridor of the family rides its own column outside the sheet: two
			// ribbons on one stand weld into one
			ln := 0.0
			if corX > cx {
				ln = 14.0 * float64(L.corLane["R"])
				corX += ln
				L.corLane["R"]++
			} else {
				ln = 14.0 * float64(L.corLane["L"])
				corX -= ln
				L.corLane["L"]++
			}
			// the entry band is weighed across the span the ride actually crosses,
			// not the whole of the neighbouring rows: stair steps stand in that span
			// only where they touch the x-range of the chain
			xa, xb := corX, ent
			if xa > xb {
				xa, xb = xb, xa
			}
			loB, hiB := L.bandBounds(tgtN0.layer-1, tgtN0.layer)
			yB := (loB + hiB) / 2
			_, _ = minY, ln
			// each corridor comes to its target on its own height: two horizontal runs
			// on one level weld into one line and their arrowheads point at each other
			yB += ln
			// the far ribbon leaves its source downward, with the flow of the graph: it
			// drops into the free band under the source row, rides the outside column on
			// the way down and comes to its target from above - nothing climbs over the sheet
			botS := src.y + src.h/2
			for _, o := range L.nodes {
				if o.dummy || o.y != src.y {
					continue
				}
				if o.y+o.h/2 > botS {
					botS = o.y + o.h/2
				}
			}
			nxtS := math.MaxFloat64
			sxa, sxb := src.x, corX
			if sxa > sxb {
				sxa, sxb = sxb, sxa
			}
			for _, o := range L.nodes {
				if o.dummy || o.layer != src.layer+1 {
					continue
				}
				if o.x+o.w/2 < sxa-4 || o.x-o.w/2 > sxb+4 {
					continue
				}
				if o.y-o.h/2 < nxtS {
					nxtS = o.y - o.h/2
				}
			}
			if nxtS == math.MaxFloat64 {
				nxtS = botS + 40
			}
			if yB > loB && botS+8+ln <= nxtS-4 && L.spanClear(yB, corX, ent, tgtN0.layer-1, tgtN0.layer, tgtN0) {
				pts = pts[:len(pts)-1]
				pts = append(pts, [2]float64{src.x, src.y + src.h/2}, [2]float64{src.x, botS + 8 + ln},
					[2]float64{corX, botS + 8 + ln}, [2]float64{corX, yB},
					[2]float64{ent, yB}, [2]float64{ent, tgtN0.y})
				corridor = true
			}
		}
		if !corridor {
			for i := 1; i < len(ch.ids); i++ {
				n := L.byID[ch.ids[i]]
				last := i == len(ch.ids)-1
				anchor := n.x
				if last {
					anchor = entryX[ch.from+"->"+ch.to]
				}
				y := n.y + n.h/2
				if last {
					y = n.y
				}
				if !last && n.dummy {
					// the channel drops through its row in a straight vertical at the gap it
					// stands in: the arc leans over above the row and meets the channel upright
					q1 := [2]float64{n.x, n.y}
					q2 := [2]float64{n.x, n.y + n.h}
					// the channel leaves its row only under the row: a sideways lean inside the
					// row's own band would graze the bodies standing beside it
					rowBot := n.y
					for _, o := range L.nodes {
						if o.dummy || n.y < o.y || n.y > o.y+o.h {
							continue
						}
						if o.y+o.h > rowBot {
							rowBot = o.y + o.h
						}
					}
					lane := lanes[n.y]
					lanes[n.y]++
					// each channel of a row rides its own lane under the row: arrows leaving the
					// same band stand apart by a stroke's room instead of merging into one line
					// the lanes stay inside the gap above the next row: a lane sinking into
					// the next row's band flies through the boxes standing in it
					q3 := [2]float64{n.x, rowBot + 6 + 12*float64(lane)}
					pts = append(pts, sampleArc(cur, q1)...)
					pts = append(pts, sampleArc(q1, q2)...)
					pts = append(pts, sampleArc(q2, q3)...)
					cur = q3
					continue
				}
				q := [2]float64{anchor, y}
				if last && len(ch.ids) == 2 && (fanDirect[ch.from] >= 4 || os.Getenv("PIBOT_GREEDY") != "") && os.Getenv("PIBOT_GREEDY") != "" {
					// the arm of a wide fan takes a shelf of its own in the band under
					// the parent: the shelf is weighed against the neighbours it crosses,
					// not against the whole row, so it stands above any body that
					// stair-stepped into the band
					minTop := math.MaxFloat64
					xa, xb := cur[0], q[0]
					if xa > xb {
						xa, xb = xb, xa
					}
					for _, o := range L.nodes {
						if o.dummy || o.id == ch.from || o.id == ch.to {
							continue
						}
						t := o.y - o.h/2
						if t <= cur[1]+6 || t >= q[1]-6 {
							continue
						}
						if o.x+o.w/2 > xa+2 && o.x-o.w/2 < xb-2 && t < minTop {
							minTop = t
						}
					}
					// rip-up and reroute, the way boards are routed: the arm walks
					// every track of the channel and the arc as well, and keeps the
					// shape that crosses the fewest rides already laid
					bestPts := [][2]float64{}
					bestC := -1
					score := func(cand [][2]float64) int {
						c := 0
						for k := range out {
							c += polyStrictCross(cand, out[k].pts)
							if polyMinTouch(cand, out[k].pts) < 2 {
								c += 8
							}
						}
						// a link that smears along the border of a block without entering it
						// is what the eye reads as "the arrow goes through the box"; an actual
						// entry into a body is weighed heavy
						for _, r := range L.realRects() {
							c += 100 * strictBoxHits(cand, [][4]float64{{r[0] + 2, r[1] + 2, r[2] - 2, r[3] - 2}})
							rr := [4]float64{r[0] - 14, r[1] - 14, r[2] + 14, r[3] + 14}
							c += strictBoxHits(cand, [][4]float64{rr}) - strictBoxHits(cand, [][4]float64{r})
						}
						return c
					}
					{
						jog := cur[1] + 16 + 14*float64(armLane[ch.from+"->"+ch.to])
						if jog > q[1]-26 {
							jog = q[1] - 26
						}
						if jog < cur[1]+14 {
							jog = cur[1] + 14
						}
						cand := make([][2]float64, len(pts), len(pts)+3)
						copy(cand, pts)
						cand = append(cand, [2]float64{cur[0], jog}, [2]float64{q[0], jog}, q)
						bestC, bestPts = score(cand), cand
					}
					for l := 0; l < fanDirect[ch.from]; l++ {
						jog := cur[1] + 16 + 14*float64(l)
						if minTop < math.MaxFloat64 && jog > minTop-26 {
							jog = minTop - 26
						}
						if jog > q[1]-26 {
							jog = q[1] - 26
						}
						if jog < cur[1]+14 {
							jog = cur[1] + 14
						}
						cand := make([][2]float64, len(pts), len(pts)+3)
						copy(cand, pts)
						cand = append(cand, [2]float64{cur[0], jog}, [2]float64{q[0], jog}, q)
						c := score(cand)
						if bestC < 0 || c < bestC {
							bestC, bestPts = c, cand
						}
					}
					// the middle corridors between rows join the weigh: a shelf there
					// runs between the rows instead of along a block edge, and the reroute
					// takes it only when the whole picture agrees
					for _, jog := range L.jogCandidates(cur[1], q[1], 0) {
						if minTop < math.MaxFloat64 && jog > minTop-26 {
							continue
						}
						cand := make([][2]float64, len(pts), len(pts)+3)
						copy(cand, pts)
						cand = append(cand, [2]float64{cur[0], jog}, [2]float64{q[0], jog}, q)
						if c := score(cand); bestC < 0 || c < bestC {
							bestC, bestPts = c, cand
						}
					}
					arcCand := make([][2]float64, len(pts), len(pts)+16)
					copy(arcCand, pts)
					arcCand = append(arcCand, sampleArc(cur, q)...)
					if c := score(arcCand); bestC < 0 || c < bestC {
						bestC, bestPts = c, arcCand
					}
					// a side entry joins the weigh as well: when a shelf would enter
					// the top of a block from far away, smearing along the roofs of
					// the neighbours, the arm can instead meet the near face of the
					// block in the free column beside it
					tn := L.byID[ch.to]
					for _, side := range []float64{-1, 1} {
						ex := tn.x + side*(tn.w/2+16)
						if ex < 20 || ex > gHi+20 {
							continue
						}
						ny := tn.y + tn.h/2
						cand := make([][2]float64, len(pts), len(pts)+5)
						copy(cand, pts)
						cand = append(cand, [2]float64{cur[0], cur[1] + 10}, [2]float64{ex, cur[1] + 10}, [2]float64{ex, ny}, [2]float64{tn.x + side*tn.w/2, ny})
						if c := score(cand); bestC < 0 || c < bestC {
							bestC, bestPts = c, cand
						}
					}
					pts = bestPts
					cur = q
					continue
				}
				// the ride is a smooth arc between the two stands: every ribbon walks
				// the same curve, so the picture reads with one kind of arrow and the
				// fan into one box stays a fan and not a knot
				mid := (cur[1] + q[1]) / 2
				xlo, xhi := cur[0], q[0]
				if xlo > xhi {
					xlo, xhi = xhi, xlo
				}
				// a stair step can sink a target below its neighbours: the arc then
				// dips under their bodies instead of through them
				for _, rc := range L.realRects() {
					if rc[1] > cur[1]+4 && rc[3] < q[1]-4 && rc[2] > xlo-4 && rc[0] < xhi+4 {
						if m := rc[3] + 20; m > mid && m < q[1]-14 {
							mid = m
						}
					}
				}
				pts = append(pts, sampleArcMid(cur, q, mid)...)
				cur = q
			}
		}
		if L.sidePass && !backNow {
			if sp, ok := L.sideCache[ci]; ok && !L.sideFinal {
				pts = sp
			} else if L.sideFinal || !L.sideDone[ci] {
				if L.sideDone == nil {
					L.sideDone = map[int]bool{}
				}
				if L.sideCache == nil {
					L.sideCache = map[int][][2]float64{}
				}
				if L.sideIdx == nil {
					L.sideIdx = map[int]bool{}
				}
				if L.defSave == nil {
					L.defSave = map[int][][2]float64{}
				}
				if L.sideFinal {
					// the final weigh stands on the objective itself: a side shape is taken
					// only when it crosses fewer stands than the upright ride and touches
					// none of them, so the side family never buys crossings with touches
					if sp2, ok2 := L.sideShape(ch, entryX[ch.from+"->"+ch.to], out); ok2 {
						touch := false
						for j := range out {
							if j != ci && polyMinTouch(sp2, out[j].pts) < 2 {
								touch = true
								break
							}
						}
						if !touch {
							cDef, cSide := 0, 0
							for j := range out {
								if j == ci {
									continue
								}
								if polyStrictCross(pts, out[j].pts) > 0 {
									cDef++
								}
								if polyStrictCross(sp2, out[j].pts) > 0 {
									cSide++
								}
							}
							if cSide < cDef {
								L.defSave[ci] = pts
								L.sideIdx[ci] = true
								pts = sp2
							}
						}
					}
				} else {
					L.sideDone[ci] = true
					if sp2, ok2 := L.sideShape(ch, entryX[ch.from+"->"+ch.to], out); ok2 {
						L.sideCache[ci] = sp2
						L.defSave[ci] = pts
						L.sideIdx[ci] = true
						pts = sp2
					}
				}
			}
		}
		out = append(out, route{pts: pts, label: ch.label, back: false})
	}
	// rip-up and reroute, the chip-router way: every fan arm re-weighs the tracks
	// of its channel and the arc against the whole completed picture, and the pass
	// repeats until no shape improves
	for pass := 0; pass < 3 && os.Getenv("PIBOT_REROUTE") != ""; pass++ {
		improved := false
		leftMost, rightMost := math.Inf(1), math.Inf(-1)
		for _, n := range L.nodes {
			if n.dummy {
				continue
			}
			if n.x-n.w/2 < leftMost {
				leftMost = n.x - n.w/2
			}
			if n.x+n.w/2 > rightMost {
				rightMost = n.x + n.w/2
			}
		}
		scoreCand := func(cand [][2]float64) [2]int {
			xy := [2]int{}
			c := 0
			for _, n := range L.nodes {
				if n.dummy {
					continue
				}
				rc := geomRect{x0: n.x - n.w/2, y0: n.y - n.h/2, x1: n.x + n.w/2, y1: n.y + n.h/2}
				for k := 0; k+1 < len(cand); k++ {
					if segHitsRect(cand[k], cand[k+1], rc) {
						c += 20
					}
				}
			}
			for j := range out {
				c += polyStrictCross(cand, out[j].pts)
				if polyMinTouch(cand, out[j].pts) < 2 {
					xy[0] += 8
				}
			}
			xy[1] += c
			return xy
		}
		xyLess := func(a, b [2]int) bool {
			return a[0] < b[0] || (a[0] == b[0] && a[1] < b[1])
		}
		for ci, ch := range L.chains {
			if ch.back || len(ch.ids) != 2 || fanDirect[ch.from] < 4 || ci >= len(out) {
				continue
			}
			r := out[ci]
			if len(r.pts) < 2 {
				continue
			}
			p0, pn := r.pts[0], r.pts[len(r.pts)-1]
			if math.Abs(p0[0]-pn[0]) < 1 {
				continue
			}
			curScore := scoreCand(r.pts)
			bestPts, bestC := r.pts, curScore
			for l := 0; l < fanDirect[ch.from]+5; l++ {
				y := p0[1] + 16 + 14*float64(l)
				if l >= fanDirect[ch.from] {
					y = pn[1] - 12 - 14*float64(l-fanDirect[ch.from])
				}
				if y > pn[1]-12 || y < p0[1]+8 {
					continue
				}
				cand := [][2]float64{p0, {p0[0], y}, {pn[0], y}, pn}
				if c := scoreCand(cand); xyLess(c, bestC) {
					bestC, bestPts = c, cand
				}
			}
			arcCand := [][2]float64{p0}
			arcCand = append(arcCand, sampleArc(p0, pn)...)
			arcCand = append(arcCand, pn)
			if c := scoreCand(arcCand); xyLess(c, bestC) && os.Getenv("PIBOT_NOARC") == "" {
				bestC, bestPts = c, arcCand
			}
			if math.Abs(pn[0]-p0[0]) > 500 && os.Getenv("PIBOT_NOSIDE") == "" {
				for _, cx := range []float64{leftMost - 40, rightMost + 40} {
					cand := [][2]float64{
						p0, {p0[0], p0[1] + 28}, {cx, p0[1] + 28},
						{cx, pn[1] - 28}, {pn[0], pn[1] - 28}, pn,
					}
					if c := scoreCand(cand); xyLess(c, bestC) {
						bestC, bestPts = c, cand
					}
				}
			}
			if xyLess(bestC, curScore) {
				out[ci].pts = bestPts
				improved = true
			}
		}
		if !improved {
			break
		}
	}
	out = refineBackShapes(L, out)
	// whichever shape the refine chose, the arrow's head and the leaving foot stand on a
	// face of their box: the ends snap to the face the ride comes from
	for i := range out {
		if i >= len(L.chains) || !L.chains[i].back || len(out[i].pts) < 2 {
			continue
		}
		f, l := L.byID[L.chains[i].from], L.byID[L.chains[i].to]
		if f == nil || l == nil {
			continue
		}
		snapFace(&out[i].pts[0], out[i].pts[1], f)
		snapFace(&out[i].pts[len(out[i].pts)-1], out[i].pts[len(out[i].pts)-2], l)
	}
	// the repair pass hands a side shape that touches another ride back its upright
	// stand: the gate counts two rides closer than two pixels as one ribbon, and a
	// side shape weighed against half the field may meet a stand built after it
	for ci := range L.sideIdx {
		for j := range out {
			if j == ci {
				continue
			}
			if polyMinTouch(out[ci].pts, out[j].pts) < 2 {
				out[ci].pts = L.defSave[ci]
				delete(L.sideIdx, ci)
				break
			}
		}
	}
	return out
}

// shapeScore answers the measure a backward edge's stand is weighed by: the rides it
// touches, the rides it crosses, the rides it merges with, and the length it rides.
// Touches lead because a ribbon that touches another reads as a defect the eye finds
// before the count, and the count stays minimal among the touch-free shapes.
type shapeScore struct {
	touch, body, cross, merge int
	length                    float64
}

func (s shapeScore) better(o shapeScore) bool {
	if s.touch != o.touch {
		return s.touch < o.touch
	}
	if s.body != o.body {
		return s.body < o.body
	}
	if s.cross != o.cross {
		return s.cross < o.cross
	}
	if s.merge != o.merge {
		return s.merge < o.merge
	}
	return s.length < o.length
}

// polyStrictCross counts the places two polylines cross away from their ends.
func polyStrictCross(a, b [][2]float64) int {
	cross := func(o, p, q [2]float64) float64 {
		return (p[0]-o[0])*(q[1]-o[1]) - (p[1]-o[1])*(q[0]-o[0])
	}
	hits := 0
	for i := 0; i+1 < len(a); i++ {
		for j := 0; j+1 < len(b); j++ {
			d1, d2 := cross(b[j], b[j+1], a[i]), cross(b[j], b[j+1], a[i+1])
			d3, d4 := cross(a[i], a[i+1], b[j]), cross(a[i], a[i+1], b[j+1])
			if ((d1 > 0 && d2 < 0) || (d1 < 0 && d2 > 0)) && ((d3 > 0 && d4 < 0) || (d3 < 0 && d4 > 0)) {
				hits++
			}
		}
	}
	return hits
}

// pointSegDist answers the room between a point and a segment.
func pointSegDist(p, a, b [2]float64) float64 {
	dx, dy := b[0]-a[0], b[1]-a[1]
	l := dx*dx + dy*dy
	if l == 0 {
		return math.Hypot(p[0]-a[0], p[1]-a[1])
	}
	t := ((p[0]-a[0])*dx + (p[1]-a[1])*dy) / l
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	return math.Hypot(p[0]-(a[0]+dx*t), p[1]-(a[1]+dy*t))
}

// polyMinTouch answers the least room between two polylines: a ribbon standing on
// another at this distance reads as one ribbon, not two.
func polyMinTouch(a, b [][2]float64) float64 {
	m := math.MaxFloat64
	for _, p := range a {
		for i := 0; i+1 < len(b); i++ {
			if d := pointSegDist(p, b[i], b[i+1]); d < m {
				m = d
			}
		}
	}
	for _, p := range b {
		for i := 0; i+1 < len(a); i++ {
			if d := pointSegDist(p, a[i], a[i+1]); d < m {
				m = d
			}
		}
	}
	return m
}

func polyLen(pts [][2]float64) float64 {
	l := 0.0
	for i := 0; i+1 < len(pts); i++ {
		l += math.Hypot(pts[i+1][0]-pts[i][0], pts[i+1][1]-pts[i][1])
	}
	return l
}

// refineBackShapes walks the stands of every backward edge — corridor, entry face, exit
// face, band — and keeps the shape that touches least, crosses least, merges least and
// rides shortest: the corridor of a cycle is a choice with a measure, not a default
// standing on the row lines and the paper's edge.
func refineBackShapes(L *layered, out []route) []route {
	var rects []geomRect
	gLo, gHi := math.MaxFloat64, -math.MaxFloat64
	for _, n := range L.nodes {
		if n.dummy {
			continue
		}
		rects = append(rects, geomRect{id: n.id, x0: n.x - n.w/2, y0: n.y, x1: n.x + n.w/2, y1: n.y + n.h})
		if n.x-n.w/2 < gLo {
			gLo = n.x - n.w/2
		}
		if n.x+n.w/2 > gHi {
			gHi = n.x + n.w/2
		}
	}
	corXs := []float64{gLo - corridorRoom, gHi + corridorRoom}
	cuts := []float64{}
	for _, r := range rects {
		cuts = append(cuts, r.x0, r.x1)
	}
	sort.Float64s(cuts)
	for k := 0; k+1 < len(cuts); k++ {
		mx := (cuts[k] + cuts[k+1]) / 2
		if cuts[k+1]-cuts[k] < 40 {
			continue
		}
		clear := true
		for _, r := range rects {
			if mx > r.x0 && mx < r.x1 {
				clear = false
				break
			}
		}
		if clear {
			corXs = append(corXs, mx)
		}
	}
	bbox := func(pts [][2]float64) (float64, float64, float64, float64) {
		x0, y0, x1, y1 := math.MaxFloat64, math.MaxFloat64, -math.MaxFloat64, -math.MaxFloat64
		for _, p := range pts {
			if p[0] < x0 {
				x0 = p[0]
			}
			if p[1] < y0 {
				y0 = p[1]
			}
			if p[0] > x1 {
				x1 = p[0]
			}
			if p[1] > y1 {
				y1 = p[1]
			}
		}
		return x0, y0, x1, y1
	}
	score := func(pts [][2]float64) shapeScore {
		x0, y0, x1, y1 := bbox(pts)
		s := shapeScore{length: polyLen(pts)}
		// a ride flying through a body is a defect the default shape may carry but a
		// candidate never may: the measure weighs the default by the same rod
		for k := 0; k+1 < len(pts); k++ {
			for _, rc := range rects {
				if segHitsRect(pts[k], pts[k+1], geomRect{id: rc.id, x0: rc.x0 + 1, y0: rc.y0 + 1, x1: rc.x1 - 1, y1: rc.y1 - 1}) {
					s.body++
					break
				}
			}
		}
		for k := range out {
			o := out[k]
			if len(o.pts) == len(pts) && &o.pts[0] == &pts[0] {
				continue
			}
			ox0, oy0, ox1, oy1 := bbox(o.pts)
			if ox1+90 < x0 || ox0-90 > x1 || oy1+90 < y0 || oy0-90 > y1 {
				continue
			}
			x := polyStrictCross(pts, o.pts)
			s.cross += x
			d := polyMinTouch(pts, o.pts)
			// a pair that crosses is weighed by the count: a touch is the ribbon that
			// meets without crossing, the stand the eye reads as one ribbon
			if x == 0 && d < 2 {
				s.touch++
			} else if x == 0 && d < corridorRoom {
				s.merge++
			}
		}
		return s
	}
	heavyBacks := 0
	for j := range out {
		if out[j].back {
			heavyBacks++
		}
	}
	facesT, facesS := []int{0, 1, 3, 4}, []int{2, 3, 4}
	if heavyBacks > 6 {
		facesT, facesS = []int{0, 3}, []int{3, 4}
	}
	for i := range out {
		if !out[i].back {
			continue
		}
		// the chain names the stands: the shape walks from the target's face to the
		// source's face, and the arrow's head rides the target, never the source
		ch := L.chains[i]
		src := L.byID[ch.ids[len(ch.ids)-1]]
		tgt := L.byID[ch.ids[0]]
		if src == nil || tgt == nil {
			continue
		}
		onFace := func(p [2]float64, n *lNode) bool {
			rc := geomRect{x0: n.x - n.w/2, y0: n.y, x1: n.x + n.w/2, y1: n.y + n.h}
			return pointSegDist(p, [2]float64{rc.x0, rc.y0}, [2]float64{rc.x1, rc.y0}) == 0 ||
				pointSegDist(p, [2]float64{rc.x0, rc.y1}, [2]float64{rc.x1, rc.y1}) == 0 ||
				pointSegDist(p, [2]float64{rc.x0, rc.y0}, [2]float64{rc.x0, rc.y1}) == 0 ||
				pointSegDist(p, [2]float64{rc.x1, rc.y0}, [2]float64{rc.x1, rc.y1}) == 0
		}
		pts := out[i].pts
		best := score(pts)
		bestPts := pts
		// the corridor may stand over the source's own stand: the elbow that turns
		// once at the source's column is the shortest loop a cycle can draw
		edgeCorXs := append([]float64{}, corXs...)

		// the sheet's own columns offer stands too: a gap between the boxes of the
		// edge's own rows is a corridor the band can carry, and the measure weighs it
		// against the outer corridors by the same rod, so a cycle whose two rows stand
		// near each other rides the short way instead of looping the margin
		lo, hi := src.layer, tgt.layer
		if lo > hi {
			lo, hi = hi, lo
		}
		var band []geomRect
		for _, n := range L.nodes {
			if n.dummy {
				continue
			}
			if n.layer >= lo && n.layer <= hi {
				band = append(band, geomRect{id: n.id, x0: n.x - n.w/2, y0: n.y, x1: n.x + n.w/2, y1: n.y + n.h})
			}
		}
		bcuts := []float64{}
		for _, rc := range band {
			bcuts = append(bcuts, rc.x0, rc.x1)
		}
		sort.Float64s(bcuts)
		for k := 0; k+1 < len(bcuts); k++ {
			mx := (bcuts[k] + bcuts[k+1]) / 2
			if bcuts[k+1]-bcuts[k] < 24 {
				continue
			}
			clear := true
			for _, rc := range band {
				if mx > rc.x0 && mx < rc.x1 {
					clear = false
					break
				}
			}
			if clear {
				edgeCorXs = append(edgeCorXs, mx)
			}
		}
		edgeCorXs = append(edgeCorXs, src.x-src.w/4, src.x, src.x+src.w/4)
		// a heavy family of backward edges thins its stands: the weigh of every shape
		// walks the whole family, and a sheet of upward edges would pay it many times
		if heavyBacks > 6 && len(edgeCorXs) > 6 {
			th := make([]float64, 0, 6)
			st := float64(len(edgeCorXs)) / 6
			for k := 0; k < 6; k++ {
				th = append(th, edgeCorXs[int(float64(k)*st)])
			}
			edgeCorXs = th
		}
		tgtBands := func() []float64 {
			low, top := L.bandBounds(tgt.layer, tgt.layer+1)
			return []float64{(low + top) / 2, low + 10, top - 10}
		}
		srcBands := func() []float64 {
			low, top := L.bandBounds(src.layer-1, src.layer)
			return []float64{(low + top) / 2, low + 10, top - 10}
		}
		// the corridor family walks a hook around the sheet: a cyclic graph pays that
		// hook to keep the cycle's direction, but a DAG has no cycle to pay for, and
		// its upward edges ride the clear column of the sheet instead
		if !L.acyclic {
			for _, corX := range edgeCorXs {
				// the stand walks the side hearts and the bottom quarters: the stands a
				// cycle can carry without flying through a body
				for _, tf := range facesT {
					var tgtPt [2]float64
					var tgtB []float64
					switch tf {
					case 0:
						tgtPt = [2]float64{tgt.x - tgt.w/2, tgt.y + tgt.h/2}
						tgtB = []float64{tgt.y + tgt.h/2}
					case 1:
						tgtPt = [2]float64{tgt.x + tgt.w/2, tgt.y + tgt.h/2}
						tgtB = []float64{tgt.y + tgt.h/2}
					case 2:
						tgtPt = [2]float64{tgt.x, tgt.y + tgt.h}
						tgtB = tgtBands()
					case 3:
						tgtPt = [2]float64{tgt.x - tgt.w/4, tgt.y + tgt.h}
						tgtB = tgtBands()
					default:
						tgtPt = [2]float64{tgt.x + tgt.w/4, tgt.y + tgt.h}
						tgtB = tgtBands()
					}
					// the source leaves by its top: the center or a quarter, so the ride does
					// not stand on the anchor where a forward edge lands in the same box
					for _, sf := range facesS {
						var srcPt [2]float64
						var srcB []float64
						switch sf {
						case 0:
							srcPt = [2]float64{src.x - src.w/2, src.y + src.h/2}
							srcB = []float64{src.y + src.h/2}
						case 1:
							srcPt = [2]float64{src.x + src.w/2, src.y + src.h/2}
							srcB = []float64{src.y + src.h/2}
						case 2:
							srcPt = [2]float64{src.x, src.y}
							srcB = srcBands()
						case 3:
							srcPt = [2]float64{src.x - src.w/4, src.y}
							srcB = srcBands()
						default:
							srcPt = [2]float64{src.x + src.w/4, src.y}
							srcB = srcBands()
						}
						for _, tb := range tgtB {
							for _, sb := range srcB {
								var cand [][2]float64
								cand = append(cand, tgtPt)
								if tf == 2 || tf == 3 || tf == 4 {
									cand = append(cand, [2]float64{tgtPt[0], tb})
								}
								cand = append(cand, [2]float64{corX, tb})
								cand = append(cand, [2]float64{corX, sb})
								if sf == 2 || sf == 3 || sf == 4 {
									cand = append(cand, [2]float64{srcPt[0], sb})
								}
								cand = append(cand, srcPt)
								body := false
								for k := 0; k+1 < len(cand) && !body; k++ {
									for _, rc := range rects {
										if segHitsRect(cand[k], cand[k+1], geomRect{id: rc.id, x0: rc.x0 + 1, y0: rc.y0 + 1, x1: rc.x1 - 1, y1: rc.y1 - 1}) {
											body = true
											break
										}
									}
								}
								if body {
									continue
								}
								if !onFace(cand[0], tgt) || !onFace(cand[len(cand)-1], src) {
									continue
								}
								s := score(cand)
								if s.better(best) {
									best, bestPts = s, cand
								}
							}
						}
					}
				}
			}
		}
		// a cycle between neighbouring rows can be walked directly: the forward ride
		// has already turned at its own line, so an elbow riding above that turn passes
		// between the forward ride's two verticals without standing on either, and the
		// backward edge needs no corridor at all
		if src.layer == tgt.layer+1 || tgt.layer == src.layer+1 {
			hiNode, loNode := tgt, src
			if tgt.layer > src.layer {
				hiNode, loNode = src, tgt
			}

			// the direct stand walks the straight ribbon between the two quarters: the
			// measure tries every side pairing and keeps the one that stands clearest,
			// so a cycle between neighbouring rows rides the short way when the band
			// has room for it. The forward ride's own faces are read first: a pairing
			// opposite them stands apart from the forward ribbon instead of meeting it
			// at the box, which is the touch the measure weighs first
			for _, sHi := range []float64{1, -1} {
				for _, sLo := range []float64{1, -1} {
					// the stand sits at the eighth of the width, not at the quarter the
					// forward ride takes: a stand apart from the forward ribbon's own
					// faces is a stand that meets it nowhere, and the measure weighs the
					// meeting before the crossing
					for _, q := range []float64{8, 6, 5} {
						cand := [][2]float64{
							{hiNode.x + sHi*hiNode.w/q, hiNode.y + hiNode.h},
							{loNode.x + sLo*loNode.w/q, loNode.y},
						}
						if s := score(cand); s.better(best) {
							best, bestPts = s, cand
						}
					}
				}
			}
		} else {
			// a backward edge walking across several rows rides a clear column of the
			// sheet: the vertical stands in a gap where no box stands, the stubs meet
			// the two faces, and the measure weighs it against the corridor by the
			// same rod
			// a DAG buys no hook: the measure stands on the clear column from the
			// first candidate, so the hook can never win by being the default
			if L.acyclic {
				for _, gx := range edgeCorXs {
					if gx <= gLo || gx >= gHi {
						continue
					}
					c0 := [][2]float64{
						{tgt.x, tgt.y + tgt.h},
						{gx, tgt.y + tgt.h},
						{gx, src.y},
						{src.x, src.y},
					}
					if s := score(c0); s.touch == 0 && s.body == 0 {
						best, bestPts = s, c0
						break
					}
				}
			}
			for _, gx := range edgeCorXs {
				cand := [][2]float64{
					{tgt.x, tgt.y + tgt.h},
					{gx, tgt.y + tgt.h},
					{gx, src.y},
					{src.x, src.y},
				}
				if s := score(cand); s.better(best) {
					best, bestPts = s, cand
				}
			}
		}
		out[i].pts = bestPts
	}
	return out
}

// sideShape gives a ribbon a side stand: it leaves its source by the side face at
// the heart line, rides a clear column of the crossed rows, turns above the target
// and is met upright on its top face. The column walks outward from the pair's
// midpoint and the first stand that crosses no body and touches no ribbon already
// routed wins, so a side ride never lands on a neighbour's wire or a box's face.
func (L *layered) sideShape(ch *chain, entry float64, built []route) ([][2]float64, bool) {
	src := L.byID[ch.from]
	tgt := L.byID[ch.to]
	if src == nil || tgt == nil || src.dummy || tgt.dummy {
		return nil, false
	}
	// a pair standing in one column needs no side stand: its default ride is already
	// upright, and a side ride for it would leave the source by a face nothing clears
	if math.Abs(tgt.x-src.x) < 30 {
		return nil, false
	}
	sgn := 1.0
	if tgt.x < src.x {
		sgn = -1.0
	}
	sideX := src.x + sgn*src.w/2
	heart := src.y + src.h/2
	mid := (src.x + tgt.x) / 2
	topY := tgt.y - tgt.h/2 - 10
	// the candidates walk in two families: the gap column beside the source first, where
	// the heart ride stays inside the gap between two boxes, then the outward walk from
	// the pair's midpoint for rows that leave a clear column further away
	cands := make([]float64, 0, 64)
	for d := 4.0; d <= 90; d += 4 {
		cands = append(cands, sideX+sgn*d)
	}
	for d := 0.0; d <= 2000; d += 20 {
		cands = append(cands, mid+d, mid-d)
	}
	for _, x := range cands {
		// the column is weighed over the rows the ride actually crosses: it turns above
		// the target, so the target's own row is not in its way
		// the rows the ride crosses stand in the pair's own order: an edge the ranks turn
		// upward crosses the rows between the target and the source, not the empty span
		// between the source and a target above it
		loR, hiR := src.layer, tgt.layer-1
		if src.layer > tgt.layer {
			loR, hiR = tgt.layer+1, src.layer-1
		}
		if !L.colClear(x, loR, hiR) {
			continue
		}
		if !L.spanClear(heart, sideX, x, src.layer, src.layer, src) {
			continue
		}
		if !L.spanClear(topY, x, entry, tgt.layer-1, tgt.layer, tgt) {
			continue
		}
		if !L.spanClear(heart, sideX, x, src.layer, src.layer, src) {
			continue
		}
		// the target is met upright on its top face, or by its side at its heart line
		// when its top stands congested: both stands are weighed and the cheaper wins
		tgtHeart := tgt.y + tgt.h/2
		sgnT := 1.0
		if x < tgt.x {
			sgnT = -1.0
		}
		var bestPts [][2]float64
		bestC := 1 << 30
		for _, cand := range [][][2]float64{
			{{sideX, heart}, {x, heart}, {x, topY}, {entry, topY}, {entry, tgt.y - tgt.h/2}},
			{{sideX, heart}, {x, heart}, {x, tgtHeart}, {tgt.x + sgnT*tgt.w/2, tgtHeart}},
		} {
			if len(cand) == 5 && !L.spanClear(topY, x, entry, tgt.layer-1, tgt.layer, tgt) {
				continue
			}
			if !L.ribbonsClear(cand, built) {
				continue
			}
			c := 0
			for j := range built {
				if polyStrictCross(cand, built[j].pts) > 0 {
					c++
				}
			}
			if c < bestC {
				bestC = c
				bestPts = cand
			}
		}
		if bestPts != nil {
			return bestPts, true
		}
	}
	return nil, false
}

// colClear reports whether a column stands free of bodies in the crossed rows, with
// a hand's room on each side, so the ride beside the boxes keeps its distance.
func (L *layered) colClear(x float64, lo, hi int) bool {
	for lay := lo; lay <= hi; lay++ {
		if lay < 0 || lay >= len(L.layers) {
			continue
		}
		for _, n := range L.layers[lay] {
			if n.dummy {
				continue
			}
			if x > n.x-n.w/2-3 && x < n.x+n.w/2+3 {
				return false
			}
		}
	}
	return true
}

// spanClear reports whether a horizontal ride at height y keeps its distance from
// every body of the rows it walks: the column may stand clear while the ride to it
// crosses a box's face, and the gate weighs exactly that.
func (L *layered) spanClear(y, x0, x1 float64, lo, hi int, skip ...*lNode) bool {
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	for lay := lo; lay <= hi; lay++ {
		if lay < 0 || lay >= len(L.layers) {
			continue
		}
		for _, n := range L.layers[lay] {
			if n.dummy {
				continue
			}
			skipIt := false
			for _, s := range skip {
				if s == n {
					skipIt = true
				}
			}
			if skipIt {
				continue
			}
			if y < n.y-2 || y > n.y+n.h+2 {
				continue
			}
			if x1 > n.x-n.w/2-2 && x0 < n.x+n.w/2+2 {
				return false
			}
		}
	}
	return true
}

// ribbonsClear reports whether a candidate ride keeps its distance from every ribbon
// already routed, segment against segment, so the side stand adds no crossing and no
// touch to the stands around it.
func (L *layered) ribbonsClear(cand [][2]float64, built []route) bool {
	for _, r := range built {
		if len(r.pts) < 2 {
			continue
		}
		for i := 0; i+1 < len(cand); i++ {
			for j := 0; j+1 < len(r.pts); j++ {
				if segSegDist(cand[i], cand[i+1], r.pts[j], r.pts[j+1]) < 3 {
					return false
				}
			}
		}
	}
	return true
}

// segSegDist is the distance between two segments: the least of the four point-to-
// segment distances, which is the true distance when the segments do not cross, and
// zero-adjacent readings stand close enough for the touch room to weigh.
func segSegDist(p, q, r, s [2]float64) float64 {
	return math.Min(math.Min(
		math.Min(ptSegDist(p, r, s), ptSegDist(q, r, s)),
		math.Min(ptSegDist(r, p, q), ptSegDist(s, p, q))),
		segCrossGap(p, q, r, s))
}

// ptSegDist is the distance from a point to a segment.
func ptSegDist(pt, a, b [2]float64) float64 {
	dx, dy := b[0]-a[0], b[1]-a[1]
	ln := dx*dx + dy*dy
	if ln == 0 {
		return math.Hypot(pt[0]-a[0], pt[1]-a[1])
	}
	t := ((pt[0]-a[0])*dx + (pt[1]-a[1])*dy) / ln
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	return math.Hypot(pt[0]-(a[0]+t*dx), pt[1]-(a[1]+t*dy))
}

// segCrossGap returns zero when the two segments cross and a large room otherwise,
// so a crossing always fails the touch room.
func segCrossGap(p, q, r, s [2]float64) float64 {
	cross := func(a, b, c [2]float64) float64 {
		return (b[0]-a[0])*(c[1]-a[1]) - (b[1]-a[1])*(c[0]-a[0])
	}
	d1, d2 := cross(r, s, p), cross(r, s, q)
	d3, d4 := cross(p, q, r), cross(p, q, s)
	if ((d1 > 0 && d2 < 0) || (d1 < 0 && d2 > 0)) && ((d3 > 0 && d4 < 0) || (d3 < 0 && d4 > 0)) {
		return 0
	}
	return 1e9
}

// snapFace puts a ride's end on a face of the box it meets: the face the neighbouring
// point comes from carries the end, so an arrow's head stands on the body and never over
// the air beside it.
func snapFace(end *[2]float64, near [2]float64, n *lNode) {
	// the end slides to the nearest face of its box and keeps its stand along that
	// face: pulling both ends to the heart of a face would weld two rides into one
	_ = near
	x0, y0 := n.x-n.w/2, n.y
	x1, y1 := n.x+n.w/2, n.y+n.h
	best, face := math.Abs(end[0]-x0), [2]float64{x0, end[1]}
	if d := math.Abs(x1 - end[0]); d < best {
		best, face = d, [2]float64{x1, end[1]}
	}
	if d := math.Abs(end[1] - y0); d < best {
		best, face = d, [2]float64{end[0], y0}
	}
	if d := math.Abs(y1 - end[1]); d < best {
		face = [2]float64{end[0], y1}
	}
	if face[1] < y0 {
		face[1] = y0
	}
	if face[1] > y1 {
		face[1] = y1
	}
	if face[0] < x0 {
		face[0] = x0
	}
	if face[0] > x1 {
		face[0] = x1
	}
	*end = face
}
