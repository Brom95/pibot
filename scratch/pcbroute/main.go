// Command pcbroute is the prototype of a board-router for diagram arrows: the boxes stand
// as obstacles on a grid, every arrow is a net routed by A* over cells whose price carries
// the number of earlier nets that rode the cell, and whole passes are ripped up and routed
// again so crossings price themselves out of the field. It measures its crossings against
// the plain elbow baseline on the same seed, so the reader sees a number, not a promise.
package main

import (
	"container/heap"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"

	"github.com/fogleman/gg"
	"github.com/golang/freetype/truetype"
)

type node struct {
	id, label string
	w, h      float64
	x, y      float64
	layer     int
}

type ph struct {
	i int
	f float64
}

type pq []ph

func (q pq) Len() int            { return len(q) }
func (q pq) Less(i, j int) bool  { return q[i].f < q[j].f }
func (q pq) Swap(i, j int)       { q[i], q[j] = q[j], q[i] }
func (q *pq) Push(x interface{}) { *q = append(*q, x.(ph)) }
func (q *pq) Pop() interface{}   { old := *q; n := len(old); it := old[n-1]; *q = old[:n-1]; return it }

func die(step string, err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "pcbroute: %s: %v\n", step, err)
		os.Exit(1)
	}
}

// parseSide reads one side of an edge line: the id and, when written, the quoted label
func parseSide(s string) (string, string) {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '['); i >= 0 {
		lab := s[i+1:]
		if j := strings.LastIndexByte(lab, ']'); j >= 0 {
			lab = lab[:j]
		}
		lab = strings.Trim(lab, "\"")
		return strings.TrimSpace(s[:i]), lab
	}
	return s, ""
}

func main() {
	if len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, "usage: pcbroute src.mmd font.ttf out.png")
		os.Exit(1)
	}
	srcB, err := os.ReadFile(os.Args[1])
	die("read", err)
	fontB, err := os.ReadFile(os.Args[2])
	die("font", err)
	face, err := truetype.Parse(fontB)
	die("parse font", err)

	meas := gg.NewContext(1, 1)
	meas.SetFontFace(truetype.NewFace(face, &truetype.Options{Size: 24, DPI: 72}))

	type raw struct{ id, label string }
	var order []raw
	seen := map[string]bool{}
	type pair struct{ a, b string }
	var edges []pair
	for _, line := range strings.Split(string(srcB), "\n") {
		i := strings.Index(line, "-->")
		if i < 0 {
			continue
		}
		ai, al := parseSide(line[:i])
		bi, bl := parseSide(line[i+3:])
		if ai == "" || bi == "" {
			continue
		}
		for _, p := range []struct{ id, lab string }{{ai, al}, {bi, bl}} {
			if !seen[p.id] {
				seen[p.id] = true
				order = append(order, raw{p.id, p.lab})
			}
		}
		edges = append(edges, pair{ai, bi})
	}
	if len(edges) == 0 {
		fmt.Fprintln(os.Stderr, "pcbroute: no edges")
		os.Exit(1)
	}

	nodes := map[string]*node{}
	nodeSlice := make([]*node, 0, len(order))
	for _, r := range order {
		lab := r.label
		if lab == "" {
			lab = r.id
		}
		tw, _ := meas.MeasureString(lab)
		n := &node{id: r.id, label: lab, w: tw + 48, h: 52}
		nodes[r.id] = n
		nodeSlice = append(nodeSlice, n)
	}
	preds := map[string][]string{}
	for _, e := range edges {
		preds[e.b] = append(preds[e.b], e.a)
	}
	layer := map[string]int{}
	for pass := 0; pass < len(order)+2; pass++ {
		for _, e := range edges {
			if d := layer[e.a] + 1; d > layer[e.b] {
				layer[e.b] = d
			}
		}
	}
	rows := map[int][]*node{}
	maxRow := 0
	for _, r := range order {
		n := nodes[r.id]
		n.layer = layer[r.id]
		rows[n.layer] = append(rows[n.layer], n)
		if n.layer > maxRow {
			maxRow = n.layer
		}
	}
	xOf := map[string]float64{}
	for r := 0; r <= maxRow; r++ {
		for i, n := range rows[r] {
			xOf[n.id] = float64(i)
		}
	}
	for pass := 0; pass < 2; pass++ {
		for r := 1; r <= maxRow; r++ {
			sort.SliceStable(rows[r], func(i, j int) bool {
				bc := func(n *node) float64 {
					s, c := 0.0, 0
					for _, p := range preds[n.id] {
						s += xOf[p]
						c++
					}
					if c == 0 {
						return 1e9
					}
					return s / float64(c)
				}
				return bc(rows[r][i]) < bc(rows[r][j])
			})
			for i, n := range rows[r] {
				xOf[n.id] = float64(i)
			}
		}
	}
	const gapCol, rowGap = 70, 120
	maxW := 0.0
	for r := 0; r <= maxRow; r++ {
		wid := 0.0
		for _, n := range rows[r] {
			wid += n.w
		}
		wid += gapCol * float64(len(rows[r])-1)
		if wid > maxW {
			maxW = wid
		}
		cursor := -wid / 2
		for _, n := range rows[r] {
			n.x = cursor
			n.y = float64(r) * (52 + rowGap)
			cursor += n.w + gapCol
		}
	}

	const cell, clearance, margin = 12.0, 8.0, 200.0
	sidePortMode := os.Getenv("PCBPORT") == "1"
	// the free stand: the rows give way to the graph's own shape. Repulsion keeps
	// the boxes apart, springs along the edges pull neighbours together and
	// overlaps are refused, so the field carries the graph rather than the grid
	freeMode := os.Getenv("PCBFREE") == "1"
	if freeMode {
		for it := 0; it < 400; it++ {
			for i := 0; i < len(nodeSlice); i++ {
				for j := i + 1; j < len(nodeSlice); j++ {
					a, b := nodeSlice[i], nodeSlice[j]
					dx, dy := a.x+a.w/2-(b.x+b.w/2), a.y+a.h/2-(b.y+b.h/2)
					d := math.Hypot(dx, dy)
					if d < 1 {
						d, dx, dy = 1, 1, 0
					}
					if d < 500 {
						f := 90000 / (d * d)
						a.x += dx / d * f
						a.y += dy / d * f
						b.x -= dx / d * f
						b.y -= dy / d * f
					}
				}
			}
			for _, ed := range edges {
				a, b := nodes[ed.a], nodes[ed.b]
				dx, dy := b.x+b.w/2-(a.x+a.w/2), b.y+b.h/2-(a.y+a.h/2)
				d := math.Hypot(dx, dy)
				if d < 1 {
					continue
				}
				f := (d - 260) * 0.02
				a.x += dx / d * f
				a.y += dy / d * f
				b.x -= dx / d * f
				b.y -= dy / d * f
			}
			for _, n := range nodeSlice {
				n.x += (0 - n.x) * 0.002
				n.y += (0 - n.y) * 0.002
			}
			for i := 0; i < len(nodeSlice); i++ {
				for j := i + 1; j < len(nodeSlice); j++ {
					a, b := nodeSlice[i], nodeSlice[j]
					ox := math.Min(a.x+a.w, b.x+b.w) - math.Max(a.x, b.x)
					oy := math.Min(a.y+a.h, b.y+b.h) - math.Max(a.y, b.y)
					if ox > -30 && oy > -30 {
						if ox < oy {
							s := 1.0
							if a.x < b.x {
								s = -1
							}
							a.x += s * (ox + 30) / 2
							b.x -= s * (ox + 30) / 2
						} else {
							s := 1.0
							if a.y < b.y {
								s = -1
							}
							a.y += s * (oy + 30) / 2
							b.y -= s * (oy + 30) / 2
						}
					}
				}
			}
		}
		if os.Getenv("PCBYSNAP") == "1" {
			// the snapped stand: the free field walks back to coarse rows, so the
			// picture keeps the flow of rows and the spans keep their short fall
			for _, n := range nodeSlice {
				n.y = math.Round(n.y/140) * 140
			}
			for i := 0; i < 200; i++ {
				for a := 0; a < len(nodeSlice); a++ {
					for b := a + 1; b < len(nodeSlice); b++ {
						p, q := nodeSlice[a], nodeSlice[b]
						ox := math.Min(p.x+p.w, q.x+q.w) - math.Max(p.x, q.x)
						oy := math.Min(p.y+p.h, q.y+q.h) - math.Max(p.y, q.y)
						if ox > -30 && oy > -30 {
							s := 1.0
							if p.x < q.x {
								s = -1
							}
							p.x += s * (ox + 30) / 2
							q.x -= s * (ox + 30) / 2
						}
					}
				}
			}
		}
		loX, loY := math.MaxFloat64, math.MaxFloat64
		for _, n := range nodeSlice {
			if n.x < loX {
				loX = n.x
			}
			if n.y < loY {
				loY = n.y
			}
		}
		for _, n := range nodeSlice {
			n.x += margin - loX
			n.y += margin - loY
		}
	}
	// the field is shifted into the sheet: the rows stand centered on zero,
	// and the canvas begins at zero, so every box carries the margin onto the
	// field before the grid is cut
	var W, H float64
	if freeMode {
		hiX, hiY := 0.0, 0.0
		for _, n := range nodeSlice {
			if n.x+n.w > hiX {
				hiX = n.x + n.w
			}
			if n.y+n.h > hiY {
				hiY = n.y + n.h
			}
		}
		W, H = hiX+margin, hiY+margin
	} else {
		for _, n := range nodes {
			n.x += margin
			n.y += margin
		}
		W = maxW + 2*margin
		H = float64(maxRow)*(52+rowGap) + 52 + 2*margin
	}
	cols, rowsN := int(W/cell)+2, int(H/cell)+2
	blocked := make([]bool, cols*rowsN)
	for _, n := range nodes {
		x0 := int((n.x - clearance) / cell)
		x1 := int((n.x + n.w + clearance) / cell)
		y0 := int((n.y - clearance) / cell)
		y1 := int((n.y + n.h + clearance) / cell)
		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				if x >= 0 && x < cols && y >= 0 && y < rowsN {
					blocked[y*cols+x] = true
				}
			}
		}
	}
	cellOf := func(x, y float64) (int, int) { return int(x / cell), int(y / cell) }

	type net struct {
		sx, sy, ex, ey float64
		lo, hi         int
		ss, es         int
		a, b           *node
	}
	// the port stand: the ends of a ribbon sit on the faces of their boxes chosen
	// by the position of the pair: a pair walking sideways leaves and meets through
	// the side faces, a pair walking down keeps the bottom and the top
	portOf := func(a, b *node) (ss, es int, sx, sy, ex, ey float64) {
		dx := b.x + b.w/2 - (a.x + a.w/2)
		dy := b.y + b.h/2 - (a.y + a.h/2)
		switch {
		case !sidePortMode || math.Abs(dx) <= math.Abs(dy):
			return 0, 0, a.x + a.w/2, a.y + a.h, b.x + b.w/2, b.y
		case dx > 0:
			ss, es = 2, 1
		default:
			ss, es = 1, 2
		}
		if ss == 2 {
			sx, sy = a.x+a.w, a.y+a.h/2
		} else {
			sx, sy = a.x, a.y+a.h/2
		}
		if es == 1 {
			ex, ey = b.x, b.y+b.h/2
		} else {
			ex, ey = b.x+b.w, b.y+b.h/2
		}
		return ss, es, sx, sy, ex, ey
	}
	var nets []net
	for _, e := range edges {
		a, b := nodes[e.a], nodes[e.b]
		lo, hi := a.layer, b.layer
		if lo > hi {
			lo, hi = hi, lo
		}
		ss, es, sx, sy, ex, ey := portOf(a, b)
		nets = append(nets, net{sx, sy, ex, ey, lo, hi, ss, es, a, b})
	}

	const bendW, overW, histW = 2.0, 14.0, 10.0
	// the reader's road: a path that walks over another ribbon pays a high weight, so
	// the search bends around the stands instead of paying the crossing
	crossMode := os.Getenv("PCBCROSS") == "1"
	crossW := 30.0
	if v := os.Getenv("PCBW"); v != "" {
		var f float64
		if _, err := fmt.Sscanf(v, "%f", &f); err == nil {
			crossW = f
		}
	}
	hist := map[int]int{}
	route := func(nt net, over map[int]int, others [][][2]float64) [][2]float64 {
		var segs [][4]float64
		if crossMode {
			for _, o := range others {
				for a := 0; a+1 < len(o); a++ {
					segs = append(segs, [4]float64{o[a][0], o[a][1], o[a+1][0], o[a+1][1]})
				}
			}
		}
		sx0, sy0 := cellOf(nt.sx, nt.sy+cell*1.5)
		rx0, ry0 := cellOf(nt.ex, nt.ey-cell*1.5)
		if nt.ss == 1 {
			sx0, sy0 = cellOf(nt.sx-cell*1.5, nt.sy)
		}
		if nt.ss == 2 {
			sx0, sy0 = cellOf(nt.sx+cell*1.5, nt.sy)
		}
		if nt.es == 1 {
			rx0, ry0 = cellOf(nt.ex-cell*1.5, nt.ey)
		}
		if nt.es == 2 {
			rx0, ry0 = cellOf(nt.ex+cell*1.5, nt.ey)
		}
		s0, s1 := sy0*cols+sx0, ry0*cols+rx0
		g := map[int]float64{s0: 0}
		prev := map[int]int{}
		dir := map[int]int{}
		q := &pq{{s0, 0}}
		dxs := []int{1, -1, 0, 0}
		dys := []int{0, 0, 1, -1}
		for q.Len() > 0 {
			cur := heap.Pop(q).(ph).i
			if cur == s1 {
				break
			}
			for d := 0; d < 4; d++ {
				nx := cur%cols + dxs[d]
				ny := cur/cols + dys[d]
				if nx < 0 || ny < 0 || nx >= cols || ny >= rowsN {
					continue
				}
				ni := ny*cols + nx
				if blocked[ni] && ni != s1 {
					continue
				}
				cost := 1.0 + float64(over[ni])*overW + float64(hist[ni])*histW
				if crossMode && len(segs) > 0 {
					if nearSegs(float64(nx)*cell+cell/2, float64(ny)*cell+cell/2, segs, float64(cell)) {
						cost += crossW
					}
				}
				if old, ok := dir[cur]; ok && old != d {
					cost += bendW
				}
				h := math.Abs(float64(nx-rx0)) + math.Abs(float64(ny-ry0))
				ng := g[cur] + cost
				if old, ok := g[ni]; ok && ng >= old {
					continue
				}
				g[ni] = ng
				prev[ni] = cur
				dir[ni] = d
				heap.Push(q, ph{ni, ng + h})
			}
		}
		if _, ok := g[s1]; !ok {
			return nil
		}
		var cells []int
		for c := s1; ; {
			cells = append(cells, c)
			if c == s0 {
				break
			}
			c = prev[c]
		}
		pts := [][2]float64{{nt.sx, nt.sy}}
		for i := len(cells) - 1; i >= 0; i-- {
			pts = append(pts, [2]float64{float64(cells[i]%cols)*cell + cell/2, float64(cells[i]/cols)*cell + cell/2})
		}
		pts = append(pts, [2]float64{nt.ex, nt.ey})
		return pts
	}
	// the elbow stand picks its column from the clear columns of the rows it
	// crosses: a vertical in a column a box owns would fly through the body,
	// so the stand walks outward from the midpoint of its two faces until a
	// column stands clear of every box of the crossed rows
	const stub = 18.0
	clearAt := func(x float64, lo, hi int) bool {
		for _, n := range nodeSlice {
			if n.layer < lo || n.layer > hi {
				continue
			}
			if x > n.x-clearance-2 && x < n.x+n.w+clearance+2 {
				return false
			}
		}
		return true
	}
	elbow := func(nt net, lo, hi int) [][2]float64 {
		mid := (nt.sx + nt.ex) / 2
		bestX := -1.0
		if clearAt(mid, lo, hi) {
			bestX = mid
		} else {
			for d := cell; d < W && bestX < 0; d += cell {
				for _, x := range []float64{mid - d, mid + d} {
					if x > margin+4 && x < W-margin-4 && clearAt(x, lo, hi) {
						bestX = x
						break
					}
				}
			}
		}
		if bestX < 0 {
			bestX = margin + 6
		}
		return [][2]float64{{nt.sx, nt.sy}, {nt.sx, nt.sy + stub}, {bestX, nt.sy + stub},
			{bestX, nt.ey - stub}, {nt.ex, nt.ey - stub}, {nt.ex, nt.ey}}
	}
	// the touch measure: a ribbon flying through a body is a defect the gate
	// must see before the reader does
	countTouches := func(list [][][2]float64) int {
		n := 0
		for _, p := range list {
			for _, nd := range nodeSlice {
				hit := false
				for a2 := 0; a2+1 < len(p) && !hit; a2++ {
					p1, p2 := p[a2], p[a2+1]
					if p1[0] == p2[0] {
						x := p1[0]
						vy1, vy2 := math.Min(p1[1], p2[1]), math.Max(p1[1], p2[1])
						hit = x > nd.x+1 && x < nd.x+nd.w-1 && vy1 > nd.y+1 && vy2 < nd.y+nd.h-1
					} else {
						y := p1[1]
						hx1, hx2 := math.Min(p1[0], p2[0]), math.Max(p1[0], p2[0])
						hit = y > nd.y+1 && y < nd.y+nd.h-1 && hx1 > nd.x+1 && hx2 < nd.x+nd.w-1
					}
				}
				if hit {
					n++
				}
			}
		}
		return n
	}
	countCross := func(list [][][2]float64) int {
		n := 0
		for i := range list {
			for j := i + 1; j < len(list); j++ {
				for a := 0; a+1 < len(list[i]); a++ {
					for b := 0; b+1 < len(list[j]); b++ {
						p1, p2 := list[i][a], list[i][a+1]
						p3, p4 := list[j][b], list[j][b+1]
						if (p1[0] == p2[0]) != (p3[0] == p4[0]) {
							vx := p1[0]
							vy1, vy2 := math.Min(p1[1], p2[1]), math.Max(p1[1], p2[1])
							hy := p3[1]
							hx1, hx2 := math.Min(p3[0], p4[0]), math.Max(p3[0], p4[0])
							if vx > hx1+0.5 && vx < hx2-0.5 && hy > vy1+0.5 && hy < vy2-0.5 {
								n++
							}
						} else if p1[0] == p2[0] && p3[0] == p4[0] && p1[0] == p3[0] {
							y1, y2 := math.Min(p1[1], p2[1]), math.Max(p1[1], p2[1])
							y3, y4 := math.Min(p3[1], p4[1]), math.Max(p3[1], p4[1])
							if math.Min(y2, y4)-math.Max(y1, y3) > 0.5 {
								n++
							}
						}
					}
				}
			}
		}
		return n
	}
	base := make([][][2]float64, 0, len(nets))
	for _, nt := range nets {
		base = append(base, elbow(nt, nt.lo, nt.hi))
	}
	fmt.Printf("PCB elbow baseline crossings=%d touches=%d\n", countCross(base), countTouches(base))

	cur := make([][][2]float64, len(nets))
	var best [][][2]float64
	bestN := 1 << 30
	// the elbow stand seeds the history: a net keeps its elbow unless the
	// history prices a cell of it as congested, so the router only ever
	// repairs the elbow stand instead of replacing it
	seedUses := map[int]int{}
	for k := range nets {
		if freeMode {
			// the free stand has no rows for the elbow to pick its column from:
			// the router walks the first stand itself
			continue
		}
		cur[k] = elbow(nets[k], nets[k].lo, nets[k].hi)
		for a2 := 0; a2+1 < len(cur[k]); a2++ {
			p1, p2 := cur[k][a2], cur[k][a2+1]
			steps := int(math.Max(math.Abs(p1[0]-p2[0]), math.Abs(p1[1]-p2[1])) / cell)
			if steps < 1 {
				steps = 1
			}
			for s := 0; s <= steps; s++ {
				cx := p1[0] + (p2[0]-p1[0])*float64(s)/float64(steps)
				cy := p1[1] + (p2[1]-p1[1])*float64(s)/float64(steps)
				gx, gy := cellOf(cx, cy)
				if gx >= 0 && gy >= 0 && gx < cols && gy < rowsN {
					seedUses[gy*cols+gx]++
				}
			}
		}
	}
	for c, u := range seedUses {
		if u > 1 {
			hist[c] += u - 1
		}
	}
	for it := 0; it < 12; it++ {
		// each pass prices the cells by their use inside the pass: a cell an
		// earlier net already rode costs more, so the next net walks around it;
		// cells that stayed congested keep a history price into the next pass
		over := map[int]int{}
		uses := map[int]int{}
		for k := range nets {
			others := make([][][2]float64, 0, len(nets)-1)
			for j := range nets {
				if j != k && len(cur[j]) > 0 {
					others = append(others, cur[j])
				}
			}
			p := route(nets[k], over, others)
			if p == nil {
				p = elbow(nets[k], nets[k].lo, nets[k].hi)
			}
			cur[k] = p
			for a := 0; a+1 < len(p); a++ {
				p1, p2 := p[a], p[a+1]
				steps := int(math.Max(math.Abs(p1[0]-p2[0]), math.Abs(p1[1]-p2[1])) / cell)
				if steps < 1 {
					steps = 1
				}
				for s := 0; s <= steps; s++ {
					cx := p1[0] + (p2[0]-p1[0])*float64(s)/float64(steps)
					cy := p1[1] + (p2[1]-p1[1])*float64(s)/float64(steps)
					gx, gy := cellOf(cx, cy)
					if gx >= 0 && gy >= 0 && gx < cols && gy < rowsN {
						over[gy*cols+gx]++
						uses[gy*cols+gx]++
					}
				}
			}
		}
		for c, u := range uses {
			if u > 1 {
				hist[c] += u - 1
			}
		}
		n := countCross(cur)
		if best == nil || n < bestN {
			bestN = n
			best = cur
		}
		fmt.Printf("PCB pass %d crossings=%d\n", it, n)
	}

	paint := func(list [][][2]float64, path string) {
		ctx := gg.NewContext(int(W), int(H))
		ctx.SetRGB(1, 1, 1)
		ctx.Clear()
		ctx.SetLineWidth(2)
		ctx.SetRGB(0.25, 0.3, 0.4)
		for _, p := range list {
			ctx.MoveTo(p[0][0], p[0][1])
			for i := 1; i < len(p); i++ {
				ctx.LineTo(p[i][0], p[i][1])
			}
			ctx.Stroke()
			last := p[len(p)-1]
			prv := p[len(p)-2]
			ang := math.Atan2(last[1]-prv[1], last[0]-prv[0])
			ctx.MoveTo(last[0], last[1])
			ctx.LineTo(last[0]-14*math.Cos(ang-0.4), last[1]-14*math.Sin(ang-0.4))
			ctx.LineTo(last[0]-14*math.Cos(ang+0.4), last[1]-14*math.Sin(ang+0.4))
			ctx.ClosePath()
			ctx.Fill()
		}
		ctx.SetFontFace(truetype.NewFace(face, &truetype.Options{Size: 24, DPI: 72}))
		for _, n := range nodes {
			ctx.SetRGB(0.85, 0.9, 1)
			ctx.DrawRectangle(n.x, n.y, n.w, n.h)
			ctx.SetRGB(0.2, 0.25, 0.35)
			ctx.Stroke()
			ctx.SetRGB(0.1, 0.1, 0.1)
			ctx.DrawStringAnchored(n.label, n.x+n.w/2, n.y+n.h/2, 0.5, 0.5)
		}
		out, err := os.Create(path)
		die("create", err)
		if err := ctx.EncodePNG(out); err != nil {
			die("encode", err)
		}
		out.Close()
	}
	if os.Getenv("PCBAND") == "1" {
		// the band-horizontal side shape: the side port drops at its box's face into
		// the free band under the row, the horizontal stands in the band where no
		// body stands, the column is a clear column of the crossed rows, and the
		// target is met upright on its top face
		shapes := make([][][2]float64, 0, len(nets))
		for _, nt := range nets {
			sgn := 1.0
			if nt.b.x < nt.a.x {
				sgn = -1.0
			}
			sideX := nt.a.x
			if sgn > 0 {
				sideX = nt.a.x + nt.a.w
			}
			heart := nt.a.y + nt.a.h/2
			bandY := nt.a.y + nt.a.h + rowGap/2
			mid := (nt.a.x + nt.b.x) / 2
			col := -1.0
			if clearAt(mid, nt.lo, nt.hi) {
				col = mid
			} else {
				for d := cell; d < W && col < 0; d += cell {
					for _, cx := range []float64{mid - d, mid + d} {
						if cx > margin+4 && cx < W-margin-4 && clearAt(cx, nt.lo, nt.hi) {
							col = cx
							break
						}
					}
				}
			}
			if col < 0 {
				col = mid
			}
			topY := nt.b.y - 20
			shapes = append(shapes, [][2]float64{
				{sideX, heart}, {sideX, bandY}, {col, bandY},
				{col, topY}, {nt.ex, topY}, {nt.ex, nt.ey},
			})
		}
		fmt.Printf("PCB band crossings=%d touches=%d\n", countCross(shapes), countTouches(shapes))
		paint(shapes, os.Args[3])
		return
	}
	paint(best, os.Args[3])
	paint(base, os.Args[3]+".elbow.png")
	fmt.Printf("PCB wrote %s best=%d touches=%d elbow=%d touches=%d\n", os.Args[3], bestN, countTouches(best), countCross(base), countTouches(base))
}

// nearSegs answers whether a point stands within the room of any of the segments:
// the cell a ribbon already rides, which the crossing weight then prices high.
func nearSegs(x, y float64, segs [][4]float64, r float64) bool {
	for _, s := range segs {
		dx, dy := s[2]-s[0], s[3]-s[1]
		ln := dx*dx + dy*dy
		t := 0.0
		if ln > 0 {
			t = ((x-s[0])*dx + (y-s[1])*dy) / ln
			if t < 0 {
				t = 0
			}
			if t > 1 {
				t = 1
			}
		}
		if math.Hypot(x-(s[0]+t*dx), y-(s[1]+t*dy)) < r {
			return true
		}
	}
	return false
}
