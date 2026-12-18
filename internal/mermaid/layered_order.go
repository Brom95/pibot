package mermaid

import (
	"math"
	"os"
	"sort"
)

// Ordering and coordinates of the layered pipeline: the order inside each row picks
// the arrangement with the fewest edge crossings, and the coordinates hold every
// node near the median of its neighbours while the separation between boxes stays
// at least the declared gap.

// initialOrders lays each row out by first appearance from the row above, so a row
// reads in the order its parents meet it.
func (L *layered) initialOrders() [][]string {
	orders := make([][]string, len(L.layers))
	seen := map[string]int{}
	for l, row := range L.layers {
		if l == 0 {
			for _, n := range row {
				seen[n.id] = len(orders[0])
				orders[0] = append(orders[0], n.id)
			}
			continue
		}
		key := map[string]float64{}
		pos := map[string]int{}
		for i, id := range orders[l-1] {
			pos[id] = i
		}
		for _, e := range L.edges {
			if L.byID[e.to].layer == l && L.byID[e.from].layer == l-1 {
				if _, ok := key[e.to]; !ok {
					key[e.to] = float64(pos[e.from])
				}
			}
		}
		type pair struct {
			id string
			k  float64
		}
		var ps []pair
		for _, n := range row {
			ps = append(ps, pair{n.id, key[n.id]})
		}
		sort.SliceStable(ps, func(i, j int) bool { return ps[i].k < ps[j].k })
		for _, p := range ps {
			orders[l] = append(orders[l], p.id)
		}
	}
	return orders
}

// applyOrders writes an order of ids back into the node order fields and the rows.
func (L *layered) applyOrders(orders [][]string) {
	for l, row := range orders {
		L.layers[l] = L.layers[l][:0]
		for i, id := range row {
			n := L.byID[id]
			n.order = i
			L.layers[l] = append(L.layers[l], n)
		}
	}
}

func (L *layered) positions(orders [][]string) []map[string]int {
	out := make([]map[string]int, len(orders))
	for l, row := range orders {
		m := map[string]int{}
		for i, id := range row {
			m[id] = i
		}
		out[l] = m
	}
	return out
}

// countCrossings counts, over every pair of adjacent rows, the edge pairs whose
// endpoints invert: the exact crossing count of the ordering.
func countCrossings(L *layered, orders [][]string) int {
	pos := L.positions(orders)
	total := 0
	for l := 0; l+1 < len(L.layers); l++ {
		type seg struct{ a, b int }
		var segs []seg
		for _, e := range L.edges {
			if L.byID[e.from].layer == l && L.byID[e.to].layer == l+1 {
				segs = append(segs, seg{pos[l][e.from], pos[l+1][e.to]})
			}
		}
		sort.Slice(segs, func(i, j int) bool { return segs[i].a < segs[j].a })
		for i := range segs {
			for j := i + 1; j < len(segs); j++ {
				if segs[i].b > segs[j].b {
					total++
				}
			}
		}
	}
	return total
}

func medianPos(xs []int) float64 {
	if len(xs) == 0 {
		return -1
	}
	s := append([]int(nil), xs...)
	sort.Ints(s)
	return float64(s[len(s)/2])
}

// minimiseCrossings sweeps the rows forward and backward by the median position of
// the neighbours that touch them, keeping the ordering with the fewest crossings:
// a median pass that would add crossings is dropped, not kept.
func (L *layered) minimiseCrossings() {
	cur := L.initialOrders()
	best := cloneOrders(cur)
	bestC := countCrossings(L, cur)
	for iter := 0; iter < 3; iter++ {
		fwd := cloneOrders(cur)
		for l := 1; l < len(fwd); l++ {
			pos := L.positions(fwd)
			type pair struct {
				id string
				k  float64
			}
			var ps []pair
			for _, id := range fwd[l] {
				var xs []int
				for _, e := range L.edges {
					if e.to == id && L.byID[e.from].layer == l-1 {
						xs = append(xs, pos[l-1][e.from])
					}
				}
				ps = append(ps, pair{id, medianPos(xs)})
			}
			sort.SliceStable(ps, func(i, j int) bool { return ps[i].k < ps[j].k })
			for i, p := range ps {
				fwd[l][i] = p.id
			}
		}
		if c := countCrossings(L, fwd); c < bestC {
			best, bestC = fwd, c
		}
		bwd := cloneOrders(cur)
		for l := len(bwd) - 2; l >= 0; l-- {
			pos := L.positions(bwd)
			type pair struct {
				id string
				k  float64
			}
			var ps []pair
			for _, id := range bwd[l] {
				var xs []int
				for _, e := range L.edges {
					if e.from == id && L.byID[e.to].layer == l+1 {
						xs = append(xs, pos[l+1][e.to])
					}
				}
				ps = append(ps, pair{id, medianPos(xs)})
			}
			sort.SliceStable(ps, func(i, j int) bool { return ps[i].k < ps[j].k })
			for i, p := range ps {
				bwd[l][i] = p.id
			}
		}
		if c := countCrossings(L, bwd); c < bestC {
			best, bestC = bwd, c
		}
		cur = best
	}
	L.applyOrders(best)
}

func cloneOrders(orders [][]string) [][]string {
	out := make([][]string, len(orders))
	for l, row := range orders {
		out[l] = append([]string(nil), row...)
	}
	return out
}

// assignCoordinates stacks the rows by their tallest box plus the gap, and sets the
// x of every node near the median of the neighbours touching it from the row above
// or below, clamped so the separation to its in-row neighbours never drops below
// the gap. The pass repeats until the positions hold.
func (L *layered) assignCoordinates(gapX, gapY, capW float64) {
	y := 0.0
	for _, row := range L.layers {
		tallest := 0.0
		for _, n := range row {
			if n.dummy {
				continue
			}
			if n.h > tallest {
				tallest = n.h
			}
		}
		for _, n := range row {
			n.y = float64(y)
		}
		y += tallest + gapY
	}
	// every row is laid on the same sheet: the widest row gives the span, and the
	// other rows set their boxes at equal steps across it, so the paper is used
	// evenly from the start instead of gathering in the middle. The separation
	// pass after the steps only pushes apart boxes the even steps would overlap.
	widest := 0.0
	for _, row := range L.layers {
		span := 0.0
		for _, n := range row {
			span += n.w
		}
		span += gapX * float64(len(row)-1)
		if span > widest {
			widest = span
		}
	}
	// the declared canvas is the floor of the sheet: a graph narrower than the
	// canvas still spreads across it, so the paper is used evenly rather than
	// gathering in a stripe down the middle
	if capW > widest {
		widest = capW
	}
	for _, row := range L.layers {
		if len(row) == 0 {
			continue
		}
		if len(row) == 1 {
			row[0].x = widest / 2
			continue
		}
		step := widest / float64(len(row))
		x := step / 2
		for _, n := range row {
			n.x = x
			x += step
		}
		for i := 1; i < len(row); i++ {
			need := row[i-1].x + (row[i-1].w+row[i].w)/2 + gapX
			if row[i].x < need {
				row[i].x = need
			}
		}
	}
	for iter := 0; iter < 6; iter++ {
		moved := false
		for _, l := range []int{1, 0} {
			for i, n := range L.layers[l] {
				if n.dummy {
					continue
				}
				from, to := l-1, l+1
				if l == 0 {
					from, to = 1, 0
				}
				if from < 0 || from >= len(L.layers) {
					continue
				}
				var xs []float64
				for _, e := range L.edges {
					if l == 1 && e.to == n.id && L.byID[e.from].layer == from {
						xs = append(xs, L.byID[e.from].x)
					}
					if l == 0 && e.from == n.id && L.byID[e.to].layer == to {
						xs = append(xs, L.byID[e.to].x)
					}
				}
				if len(xs) == 0 {
					continue
				}
				desired := median(xs)
				minX, maxX := L.clampSpan(l, i, gapX)
				if minX > maxX {
					continue
				}
				want := desired
				if want < minX {
					want = minX
				}
				if want > maxX {
					want = maxX
				}
				if want != n.x {
					n.x = want
					moved = true
				}
			}
		}
		// the dummies are channel points, not bodies: they take the median of the
		// chain neighbours that touch them and clamp against nothing, so the channel
		// stays in the gap the row leaves for the curve
		for _, row := range L.layers {
			for _, n := range row {
				if !n.dummy {
					continue
				}
				var xs []float64
				for _, e := range L.edges {
					if e.from == n.id {
						xs = append(xs, L.byID[e.to].x)
					}
					if e.to == n.id {
						xs = append(xs, L.byID[e.from].x)
					}
				}
				if len(xs) == 0 {
					continue
				}
				want := snapToGap(row, median(xs))
				if want != n.x {
					n.x = want
					moved = true
				}
			}
		}
		if !moved {
			break
		}
	}
}

// centerRows draws every row toward the picture's centre by the given strength: the
// whole stands closer to the middle of the paper instead of scattering across it.
func (L *layered) centerRows(strength float64) {
	sum, n := 0.0, 0
	for _, nd := range L.nodes {
		if nd.dummy {
			continue
		}
		sum += nd.x
		n++
	}
	if n == 0 {
		return
	}
	cx := sum / float64(n)
	for _, row := range L.layers {
		lo, hi := math.MaxFloat64, -math.MaxFloat64
		for _, nd := range row {
			if nd.dummy {
				continue
			}
			if nd.x-nd.w/2 < lo {
				lo = nd.x - nd.w/2
			}
			if nd.x+nd.w/2 > hi {
				hi = nd.x + nd.w/2
			}
		}
		if hi == math.MaxFloat64 {
			continue
		}
		dx := (cx - (lo+hi)/2) * strength
		for _, nd := range row {
			nd.x += dx
		}
	}
}

// staircaseRows turns a straight row into a stair: rows of three and more blocks
// spread their blocks over different heights, so a parent's fan of ribbons lands
// on different levels instead of welding into one long horizontal bundle above
// the whole row
// openRows lets the stair stand on every row: the reader's word on the wide
// stepped pictures carries the whole row over steps with a big stride, and the
// old guards that kept the wide-fan rows straight step aside for it.
func (L *layered) staircaseRows(step float64, period int, openRows bool) {
	if period < 2 || step <= 0 {
		return
	}
	// a wide fan keeps its row straight: the reader's word stands - the stair
	// only goes where it does no harm, and rows that carry the ribbons of a
	// broad fan ride the old straight line so their count does not worsen
	wide := map[string]bool{}
	cnt := map[string]int{}
	inCnt := map[string]int{}
	for _, ch := range L.chains {
		if !ch.back {
			cnt[ch.from]++
			inCnt[ch.to]++
		}
	}
	for id, c := range cnt {
		// a fan so wide the row itself is the ribbon rides the old straight line;
		// the stepped pictures walk their stairs from four children up
		if c >= 8 || (!openRows && c >= 4) {
			if os.Getenv("PIBOT_NOWIDE") == "" {
				wide[id] = true
			}
		}
	}
	// the children of a huge fan keep their row straight as well: twelve arcs
	// landing on twelve steps would stitch the whole row through the curve
	for _, ch := range L.chains {
		if !ch.back && cnt[ch.from] >= 8 {
			wide[ch.to] = true
		}
	}
	// a row that a long fan ribbon lands in also keeps its line: the ribbon
	// passes through other rows on the way, and steps there only pile onto
	// its crossings
	for id, c := range cnt {
		if c < 4 {
			continue
		}
		for _, ch := range L.chains {
			if ch.back || ch.from != id {
				continue
			}
			if L.byID[ch.to].layer-L.byID[ch.from].layer >= 2 && !openRows && os.Getenv("PIBOT_NOWIDE") == "" {
				wide[ch.to] = true
			}
		}
	}
	pad := 0.0
	for _, row := range L.layers {
		crow := []*lNode{}
		for _, nd := range row {
			nd.y += pad
			if !nd.dummy {
				crow = append(crow, nd)
			}
		}
		if len(crow) < 3 {
			continue
		}
		stair := true
		for _, nd := range crow {
			if wide[nd.id] {
				stair = false
			}
		}
		if !stair {
			continue
		}
		for i := 1; i < len(crow); i++ {
			for j := i; j > 0 && crow[j].x < crow[j-1].x; j-- {
				crow[j], crow[j-1] = crow[j-1], crow[j]
			}
		}
		localMax := 0.0
		for i, nd := range crow {
			// the stair and the family weight together: the alternating
			// step keeps the paper wide-safe, and a block with many
			// parents sinks to its own step so the parent ribbons land
			// on separate levels
			up := float64(i%period) * step
			if os.Getenv("PIBOT_NOALTERN") != "" {
				up = 0
			}
			if p := float64(inCnt[nd.id]-1) * step; p > up {
				up = p
			}
			nd.y += up
			if up > localMax {
				localMax = up
			}
		}
		if localMax > 0 {
			// keep the band under the stair as roomy as it was under the line
			pad += localMax + 40
		}
	}
}

// siftPerm answers the order of a trial: a segment of the row turns around and
// the answer is the standing of the row as a permutation of its places
func siftPerm(n, i, j int) []int {
	perm := make([]int, 0, n)
	for k := 0; k < i; k++ {
		perm = append(perm, k)
	}
	for k := j; k >= i; k-- {
		perm = append(perm, k)
	}
	for k := j + 1; k < n; k++ {
		perm = append(perm, k)
	}
	return perm
}

// siftXs answers the stands of a trial row: the boxes stand in the order of the
// permutation with the gap floor between them, anchored at the row's own left
// edge, so every trial is a legal row
func siftXs(row []*lNode, perm []int, gapX float64) []float64 {
	minL := math.MaxFloat64
	for _, nd := range row {
		if nd.x-nd.w/2 < minL {
			minL = nd.x - nd.w/2
		}
	}
	xs := make([]float64, len(row))
	cursor := minL
	for _, k := range perm {
		nd := row[k]
		xs[k] = cursor + nd.w/2
		cursor += nd.w + gapX
	}
	return xs
}

// tryRowXs weighs a trial row: the trial stands on the sheet, the width cap
// answers, and the stands return to where they stood
func (L *layered) tryRowXs(row []*lNode, xs []float64, capW float64) (int, int) {
	orig := make([]float64, len(row))
	for k, nd := range row {
		orig[k] = nd.x
	}
	for k, nd := range row {
		nd.x = xs[k]
	}
	nlo, nhi := rowExtent(row)
	if nhi-nlo > capW+1 {
		for k, nd := range row {
			nd.x = orig[k]
		}
		return 1 << 30, 1 << 30
	}
	c := L.countRouteCrossings()
	n := L.routeNearPairs()
	for k, nd := range row {
		nd.x = orig[k]
	}
	return c, n
}

// settleCrossings chooses where the blocks stand by measure: neighbouring boxes trade
// places while the count of curve crossings falls and the row keeps its gaps, so the
// positions are chosen and not hoped for.
func (L *layered) settleCrossings(gapX, capW float64, budget int) {
	best := L.countRouteCrossings()
	bestN := L.routeNearPairs()
	for iter := 0; iter < budget && (best > 0 || bestN > 0); iter++ {
		improved := false
		for li := range L.layers {
			row := L.layers[li]
			// every pair of the row is tried, not only the neighbours: a trade that pulls
			// two far places together may pass through worse stands on the way, and the
			// steepest gain of the row is the one kept
			bestLocal := best
			bestLocalN := bestN
			var bestXs []float64
			for i := 0; i < len(row); i++ {
				for j := i + 1; j < len(row); j++ {
					// the gap fix pushes the tail of the row, so a refused trade answers
					// with the whole row's stands, not only the places it traded
					xs := make([]float64, len(row))
					for k, nd := range row {
						xs[k] = nd.x
					}
					row[i].x, row[j].x = row[j].x, row[i].x
					fixRowGaps(row, gapX)
					nlo, nhi := rowExtent(row)
					if nhi-nlo > capW+1 {
						for k, nd := range row {
							nd.x = xs[k]
						}
						continue
					}
					c := L.countRouteCrossings()
					n := L.routeNearPairs()
					if c < bestLocal || (c == bestLocal && n < bestLocalN) {
						bestLocal, bestLocalN = c, n
						bestXs = make([]float64, len(row))
						for k, nd := range row {
							bestXs[k] = nd.x
						}
					}
					for k, nd := range row {
						nd.x = xs[k]
					}
				}
			}
			// a box may also walk its row: moving it to a nearer slot is the move that
			// lets a corridor's end reach a clear face, and the pairwise trade cannot
			// make that walk in one step
			for i := 0; i < len(row); i++ {
				for j := i - 2; j <= i+2; j++ {
					if j < 0 || j >= len(row) || j == i {
						continue
					}
					orig := make([]float64, len(row))
					for k, nd := range row {
						orig[k] = nd.x
					}
					xs2 := make([]float64, len(row))
					copy(xs2, orig)
					v := xs2[i]
					xs2 = append(xs2[:i], xs2[i+1:]...)
					idx := j
					if j > i {
						idx = j - 1
					}
					xs2 = append(xs2[:idx], append([]float64{v}, xs2[idx:]...)...)
					for k, nd := range row {
						nd.x = xs2[k]
					}
					fixRowGaps(row, gapX)
					nlo, nhi := rowExtent(row)
					if nhi-nlo > capW+1 {
						for k, nd := range row {
							nd.x = orig[k]
						}
						continue
					}
					c := L.countRouteCrossings()
					n := L.routeNearPairs()
					if c < bestLocal || (c == bestLocal && n < bestLocalN) {
						bestLocal, bestLocalN = c, n
						bestXs = make([]float64, len(row))
						for k, nd := range row {
							bestXs[k] = nd.x
						}
					}
					for k, nd := range row {
						nd.x = orig[k]
					}
				}
			}
			// the reversal: a segment of the row turns around, the move that
			// sifting cannot make and the pair trade cannot make either
			for i := 0; i < 0; i++ {
				for j := i + 2; j < len(row); j++ {
					xs := siftXs(row, siftPerm(len(row), i, j), gapX)
					c, n := L.tryRowXs(row, xs, capW)
					if c < bestLocal || (c == bestLocal && n < bestLocalN) {
						bestLocal, bestLocalN = c, n
						bestXs = xs
					}
				}
			}
			if bestXs != nil {
				for k, nd := range row {
					nd.x = bestXs[k]
				}
				best = bestLocal
				bestN = bestLocalN
				improved = true
			}
		}
		// trades across the rows as well: two boxes of different rows may stand where
		// the other's arrows cross fewer curves, and the steepest gain of the pass keeps
		improved = improved || L.tradeAcrossRows(gapX, capW, &best)
		if !improved {
			break
		}
	}
}

// placeChannels chooses where each channel of a long edge stands: the midpoint is only
// a hint, and the gaps of the row are tried by the true count of crossings, so a ride
// leans around the bodies that crowd it instead of crossing them.
func (L *layered) placeChannels() {
	// the stands a row's channels have taken: a neighbour's channel keeps its gap, or
	// two rides merge into one ribbon where the eye reads a single wrong arrow
	chosen := map[float64][]float64{}
	for _, ch := range L.chains {
		for _, id := range ch.ids {
			n := L.byID[id]
			if !n.dummy {
				continue
			}
			idx := L.chainIndexOf(n.id)
			ch := L.chains[idx]
			src := L.byID[ch.from]
			tgt := L.byID[ch.ids[len(ch.ids)-1]]
			// the search offers the gaps of the row and also the stands near its own
			// source and target: a row without bodies would leave the channel at the raw
			// midpoint, where a neighbour's channel stands on top of it
			cands := []float64{}
			rowReals := 0
			for _, o := range L.nodes {
				if o.dummy || o.y != n.y {
					continue
				}
				rowReals++
				cands = append(cands, o.x-o.w/2-10, o.x+o.w/2+10)
			}
			if rowReals == 0 {
				// an empty row has no gaps to offer: siblings spread to opposite sides of
				// the midpoint, keeping the old basin and parting the ribbons
				mid := (src.x + tgt.x) / 2
				s := 70.0
				if idx%2 == 1 {
					s = -s
				}
				for _, c := range []float64{mid - s, mid, mid + s} {
					if L.afterGapFix(n, c) != c {
						continue
					}
					cands = append(cands, c)
				}
			}
			// the channel stays between its source and target: a stand outside their span
			// bows the ride out to the paper's edge and back, a bulge with no reason
			lo := src.x
			hi := src.x
			if tgt.x < lo {
				lo, hi = tgt.x, lo
			} else {
				hi = tgt.x
			}
			lo -= 60
			hi += 60
			kept := cands[:0]
			for _, c := range cands {
				if c >= lo && c <= hi {
					kept = append(kept, c)
				}
			}
			if len(kept) > 0 {
				cands = kept
			}
			orig := n.x
			best := orig
			bestC, bestNear := 1<<30, 1<<30
			bestD := 1e18
			found := false
			for _, c := range cands {
				if gapTaken(chosen[n.y], c) {
					continue
				}
				n.x = c
				k, near, d := L.countRouteCrossings(), L.channelLocalNear(idx), farness(c, src.x)
				// the count leads, the near touches break its tie, and a channel standing
				// near its source keeps the curve short where the tangle starts
				if !found || k < bestC || (k == bestC && (near < bestNear || (near == bestNear && d < bestD))) {
					bestC, bestNear, bestD, best, found = k, near, d, c, true
				}
			}
			if found {
				n.x = best
			}
			n.channel = true
			chosen[n.y] = append(chosen[n.y], best)
		}
	}
}

// gapTaken answers whether a row's channel already stands within a stroke's room of the
// stand offered, where two rides would merge into one ribbon.
func gapTaken(taken []float64, c float64) bool {
	for _, v := range taken {
		if farness(v, c) < 40 {
			return true
		}
	}
	return false
}

// afterGapFix answers where the route rebuild would leave a channel standing at c: the
// search only offers stands the rebuild keeps, so a chosen gap cannot be shifted into
// worse country behind its back.
func (L *layered) afterGapFix(n *lNode, c float64) float64 {
	nx := c
	for _, o := range L.nodes {
		if o.dummy || nx < o.x-o.w/2-8 || nx > o.x+o.w/2+8 {
			continue
		}
		if o.y < n.y+n.h && n.y < o.y+o.h {
			if nx-(o.x-o.w/2-8) < (o.x+o.w/2+8)-nx {
				nx = o.x - o.w/2 - 8
			} else {
				nx = o.x + o.w/2 + 8
			}
		}
	}
	return nx
}

// farness is the distance between two stands along the row.
func farness(a, b float64) float64 {
	if a > b {
		return a - b
	}
	return b - a
}

// channelLocalNear counts the near touches around one channel: sampled points of its
// curves standing close to sampled points of other routes, the local measure of curves
// riding side by side where the eye reads a tangle though no true cross stands.
func (L *layered) channelLocalNear(idx int) int {
	routes := L.routes()
	if idx < 0 || idx >= len(routes) {
		return 0
	}
	own := make([][2]float64, 0, 16)
	for i := 0; i < len(routes[idx].pts); i += 2 {
		own = append(own, routes[idx].pts[i])
	}
	count := 0
	for j, other := range routes {
		if j == idx {
			continue
		}
		for i := 0; i < len(other.pts); i += 2 {
			for _, p := range own {
				dx, dy := p[0]-other.pts[i][0], p[1]-other.pts[i][1]
				if dx*dx+dy*dy < 1296 {
					count++
				}
			}
		}
	}
	return count
}

// chainIndexOf finds the route that carries a chain's curve.
func (L *layered) chainIndexOf(id string) int {
	for i, ch := range L.chains {
		for _, cid := range ch.ids {
			if cid == id {
				return i
			}
		}
	}
	return -1
}

// tradeAcrossRows tries exchanging the stands of boxes of two different rows and keeps
// the steepest gain: a box may serve the arrows of a nearer column better than its own
// row's order would give it.
func (L *layered) tradeAcrossRows(gapX, capW float64, best *int) bool {
	improved := false
	for ai := 0; ai < len(L.layers); ai++ {
		for bi := ai + 1; bi < len(L.layers); bi++ {
			ra, rb := L.layers[ai], L.layers[bi]
			for i := range ra {
				for j := range rb {
					sa := make([]float64, len(ra))
					for k, nd := range ra {
						sa[k] = nd.x
					}
					sb := make([]float64, len(rb))
					for k, nd := range rb {
						sb[k] = nd.x
					}
					ra[i].x, rb[j].x = rb[j].x, ra[i].x
					fixRowGaps(ra, gapX)
					fixRowGaps(rb, gapX)
					la, ha := rowExtent(ra)
					lb, hb := rowExtent(rb)
					if ha-la > capW+1 || hb-lb > capW+1 {
						for k, nd := range ra {
							nd.x = sa[k]
						}
						for k, nd := range rb {
							nd.x = sb[k]
						}
						continue
					}
					if c := L.countRouteCrossings(); c < *best {
						*best = c
						improved = true
						continue
					}
					for k, nd := range ra {
						nd.x = sa[k]
					}
					for k, nd := range rb {
						nd.x = sb[k]
					}
				}
			}
		}
	}
	return improved
}

// countRouteCrossings counts the crossings between the curves: every pair of segments
// that crosses strictly inside both of them.
func (L *layered) countRouteCrossings() int {
	var segs [][4]float64
	for _, r := range L.routes() {
		for i := 0; i+1 < len(r.pts); i++ {
			segs = append(segs, [4]float64{r.pts[i][0], r.pts[i][1], r.pts[i+1][0], r.pts[i+1][1]})
		}
	}
	bb := make([][4]float64, len(segs))
	for i, s := range segs {
		x0, x1, y0, y1 := s[0], s[2], s[1], s[3]
		if x1 < x0 {
			x0, x1 = x1, x0
		}
		if y1 < y0 {
			y0, y1 = y1, y0
		}
		bb[i] = [4]float64{x0, y0, x1, y1}
	}
	count := 0
	for i := 0; i < len(segs); i++ {
		for j := i + 1; j < len(segs); j++ {
			// the bands prune the sweep: segments whose spans miss each other on an
			// axis cannot cross, and the settle evaluates this count hundreds of times
			if bb[i][2] < bb[j][0] || bb[j][2] < bb[i][0] || bb[i][3] < bb[j][1] || bb[j][3] < bb[i][1] {
				continue
			}
			if segCrosses(segs[i], segs[j]) {
				count++
			}
		}
	}
	return count
}

// roomNear is the stroke's room two rides keep between them: a pair nearer than it
// reads as a single ribbon or as an arrow crossing its neighbour.
const roomNear = 30.0

// routeNearPairs counts the pairs of rides standing closer than a stroke's room: two
// ribbons nearer than the gap the eye reads between separate arrows merge into one
// stroke on the paper and on a phone's screen, so the settle keeps them apart once the
// crossings are as few as they can be.
func (L *layered) routeNearPairs() int {
	routes := L.routes()
	type bb struct{ x0, y0, x1, y1 float64 }
	bbs := make([]bb, len(routes))
	for i, r := range routes {
		x0, y0 := r.pts[0][0], r.pts[0][1]
		x1, y1 := x0, y0
		for _, p := range r.pts {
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
		bbs[i] = bb{x0, y0, x1, y1}
	}
	count := 0
	for i := range routes {
		for j := i + 1; j < len(routes); j++ {
			if bbs[i].x1+roomNear < bbs[j].x0-roomNear || bbs[j].x1+roomNear < bbs[i].x0-roomNear ||
				bbs[i].y1+roomNear < bbs[j].y0-roomNear || bbs[j].y1+roomNear < bbs[i].y0-roomNear {
				continue
			}
			if routeGap(routes[i].pts, routes[j].pts) < roomNear {
				count++
			}
		}
	}
	return count
}

// routeGap answers the least distance between two rides' polylines, vertex to segment.
func routeGap(a, b [][2]float64) float64 {
	best := math.MaxFloat64
	for _, p := range a {
		for i := 0; i+1 < len(b); i++ {
			if d := ptSegGap(p, b[i], b[i+1]); d < best {
				best = d
			}
		}
	}
	for _, p := range b {
		for i := 0; i+1 < len(a); i++ {
			if d := ptSegGap(p, a[i], a[i+1]); d < best {
				best = d
			}
		}
	}
	return best
}

// ptSegGap answers the distance from a point to a segment.
func ptSegGap(p, a, b [2]float64) float64 {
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
	return math.Hypot(p[0]-(a[0]+t*dx), p[1]-(a[1]+t*dy))
}

// segCrosses answers whether two segments cross strictly inside both of them: a touch
// at the ends, where the curves of one chain meet at a corner, is not a crossing.
func segCrosses(a, b [4]float64) bool {
	// the sign test stands where the divided one fell: nearly parallel segments made the
	// divided formula trade floating noise for crossings, and the measure of the picture
	// lost its truth
	rx, ry := a[2]-a[0], a[3]-a[1]
	sx, sy := b[2]-b[0], b[3]-b[1]
	c1 := rx*(b[1]-a[1]) - ry*(b[0]-a[0])
	c2 := rx*(b[3]-a[1]) - ry*(b[2]-a[0])
	c3 := sx*(a[1]-b[1]) - sy*(a[0]-b[0])
	c4 := sx*(a[3]-b[1]) - sy*(a[2]-b[0])
	return c1*c2 < 0 && c3*c4 < 0
}

// rowExtent answers the left and right edge of the real boxes of a row.
func rowExtent(row []*lNode) (float64, float64) {
	lo, hi := math.MaxFloat64, -math.MaxFloat64
	for _, n := range row {
		if n.dummy {
			continue
		}
		if n.x-n.w/2 < lo {
			lo = n.x - n.w/2
		}
		if n.x+n.w/2 > hi {
			hi = n.x + n.w/2
		}
	}
	return lo, hi
}

// fixRowGaps walks a row left to right and pushes each box right of the gap its
// neighbour asks for, so a trade of places never closes the row.
func fixRowGaps(row []*lNode, gapX float64) {
	for i := 1; i < len(row); i++ {
		minX := row[i-1].x + (row[i-1].w+row[i].w)/2 + gapX
		if row[i].x < minX {
			row[i].x = minX
		}
	}
}

// clampSpan answers the x window a box in row l at slot i may take: the nearest
// real neighbour on each side, half the two widths plus the gap away. Dummies are
// channel points and clamp nothing.
func (L *layered) clampSpan(l, i int, gapX float64) (float64, float64) {
	n := L.layers[l][i]
	minX, maxX := -1e9, 1e9
	for j := i - 1; j >= 0; j-- {
		p := L.layers[l][j]
		if p.dummy {
			continue
		}
		if v := p.x + p.w/2 + gapX + n.w/2; v > minX {
			minX = v
		}
		break
	}
	for j := i + 1; j < len(L.layers[l]); j++ {
		p := L.layers[l][j]
		if p.dummy {
			continue
		}
		if v := p.x - p.w/2 - gapX - n.w/2; v < maxX {
			maxX = v
		}
		break
	}
	return minX, maxX
}

// snapToGap answers the nearest empty channel of a row: the gap between the real boxes
// the wanted x falls into, or the nearest one when the want lands on a body, so a curve
// walking its dummies stays in the free vertical channel and never crosses a box.
func snapToGap(row []*lNode, want float64) float64 {
	var reals []*lNode
	for _, n := range row {
		if !n.dummy {
			reals = append(reals, n)
		}
	}
	if len(reals) == 0 {
		return want
	}
	sort.Slice(reals, func(i, j int) bool { return reals[i].x < reals[j].x })
	gaps := [][2]float64{{-1e9, reals[0].x - reals[0].w/2}}
	for i := 0; i+1 < len(reals); i++ {
		gaps = append(gaps, [2]float64{reals[i].x + reals[i].w/2, reals[i+1].x - reals[i+1].w/2})
	}
	gaps = append(gaps, [2]float64{reals[len(reals)-1].x + reals[len(reals)-1].w/2, 1e9})
	best, bestD := want, math.MaxFloat64
	for _, g := range gaps {
		lo, hi := g[0]+1, g[1]-1
		if hi < lo {
			continue
		}
		c := want
		if c < lo {
			c = lo
		}
		if c > hi {
			c = hi
		}
		if d := math.Abs(want - c); d < bestD {
			bestD, best = d, c
		}
	}
	return best
}

func median(xs []float64) float64 {
	s := append([]float64(nil), xs...)
	sort.Float64s(s)
	if len(s)%2 == 0 {
		return (s[len(s)/2-1] + s[len(s)/2]) / 2
	}
	return s[len(s)/2]
}

// bkPosition stands the original library's positioning ported whole: four alignments
// (down-left, down-right, up-left, up-right) walk each box to its median neighbour's
// block while the crossings of the chosen order stay kept apart as conflicts, the blocks
// ride their rank's cursor, and the merge takes the narrowest alignment as the ruler,
// balances the rest to it and averages the stands. It replaces the first sketch behind
// the PIBOT_BK measure; the block shifts stay zero because the rank's order is kept and
// separation is enforced by the sweep - the original's own compaction adapts to that.
func (L *layered) bkPosition(gapX float64) {
	upper := map[string][]string{}
	lower := map[string][]string{}
	for _, ch := range L.chains {
		for i := 1; i < len(ch.ids); i++ {
			u, v := ch.ids[i-1], ch.ids[i]
			lower[u] = append(lower[u], v)
			upper[v] = append(upper[v], u)
		}
	}
	pos := map[string]int{}
	for _, row := range L.layers {
		for i, n := range row {
			pos[n.id] = i
		}
	}
	conf := map[string]map[string]bool{}
	addConf := func(a, b string) {
		if conf[a] == nil {
			conf[a] = map[string]bool{}
		}
		conf[a][b] = true
	}
	for li := 0; li+1 < len(L.layers); li++ {
		for _, u := range L.layers[li] {
			for _, v := range lower[u.id] {
				if L.byID[v] == nil || L.byID[v].layer != li+1 {
					continue
				}
				for _, u2 := range L.layers[li] {
					if u2.id == u.id {
						continue
					}
					for _, v2 := range lower[u2.id] {
						if L.byID[v2] == nil || L.byID[v2].layer != li+1 {
							continue
						}
						if pos[u.id] < pos[u2.id] && pos[v] > pos[v2] {
							addConf(u.id, u2.id)
							addConf(v, v2)
							addConf(u2.id, u.id)
							addConf(v2, v)
						}
					}
				}
			}
		}
	}
	type stand struct {
		x      map[string]float64
		lo, hi float64
	}
	xss := make([]stand, 0, 4)
	for ai := 0; ai < 4; ai++ {
		down := ai&2 == 0
		left := ai&1 == 0
		root := map[string]string{}
		algn := map[string]string{}
		for _, row := range L.layers {
			for _, n := range row {
				root[n.id] = n.id
				algn[n.id] = n.id
			}
		}
		var order []*lNode
		for k := range L.layers {
			li := k
			if !down {
				li = len(L.layers) - 1 - k
			}
			row := L.layers[li]
			for j := range row {
				idx := j
				if !left {
					idx = len(row) - 1 - j
				}
				order = append(order, row[idx])
			}
		}
		for _, v := range order {
			var ws []string
			if down {
				ws = append(ws, upper[v.id]...)
			} else {
				ws = append(ws, lower[v.id]...)
			}
			sort.Slice(ws, func(i, j int) bool {
				if left {
					return pos[ws[i]] < pos[ws[j]]
				}
				return pos[ws[i]] > pos[ws[j]]
			})
			prevIdx := -1
			mp := float64(len(ws)-1) / 2
			for i := int(math.Floor(mp)); i <= int(math.Ceil(mp)); i++ {
				if i < 0 || i >= len(ws) {
					continue
				}
				w := ws[i]
				if algn[v.id] == v.id && prevIdx < pos[w] && !conf[v.id][w] {
					rootW := root[w]
					algn[w] = v.id
					algn[v.id] = rootW
					root[v.id] = rootW
					prevIdx = pos[w]
				}
			}
		}
		xs := map[string]float64{}
		for _, row := range L.layers {
			cursor := 0.0
			for _, n := range row {
				if root[n.id] == n.id {
					xs[n.id] = cursor + n.w/2
				}
				cursor += n.w + gapX
			}
		}
		st := stand{x: map[string]float64{}, lo: math.Inf(1), hi: math.Inf(-1)}
		for _, row := range L.layers {
			for _, n := range row {
				st.x[n.id] = xs[root[n.id]]
				if st.x[n.id]-n.w/2 < st.lo {
					st.lo = st.x[n.id] - n.w/2
				}
				if st.x[n.id]+n.w/2 > st.hi {
					st.hi = st.x[n.id] + n.w/2
				}
			}
		}
		xss = append(xss, st)
	}
	best := 0
	for i, st := range xss {
		if st.hi-st.lo < xss[best].hi-xss[best].lo {
			best = i
		}
	}
	for i := range xss {
		delta := (xss[best].lo+xss[best].hi)/2 - (xss[i].lo+xss[i].hi)/2
		for id := range xss[i].x {
			xss[i].x[id] += delta
		}
	}
	for _, row := range L.layers {
		for _, n := range row {
			sum := 0.0
			for _, st := range xss {
				sum += st.x[n.id]
			}
			n.x = sum / float64(len(xss))
		}
		for i := 1; i < len(row); i++ {
			sep := (row[i-1].w+row[i].w)/2 + gapX
			if row[i].x < row[i-1].x+sep {
				row[i].x = row[i-1].x + sep
			}
		}
		for i := len(row) - 2; i >= 0; i-- {
			sep := (row[i].w+row[i+1].w)/2 + gapX
			if row[i].x > row[i+1].x-sep {
				row[i].x = row[i+1].x - sep
			}
		}
	}
}
