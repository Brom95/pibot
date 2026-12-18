package mermaid

import (
	"math"
)

// The ranking the original library holds stands ported here from Gansner et al., "A
// Technique for Drawing Directed Graphs", as dagre's network simplex: an initial
// longest path, a feasible tight tree, then pivots over negative cut values until the
// tree stands optimal. The port keeps the original's structure step for step so the
// measure of the original can be weighed against this router's own.

type rankGraph struct {
	idx    map[string]int
	ids    []string
	n      int
	edges  []rankEdge
	rank   []float64
	inAdj  [][]int
	outAdj [][]int
	pair   map[string]int
}

type rankEdge struct {
	from, to int
	minlen   float64
	weight   float64
}

func buildRankGraph(L *layered) *rankGraph {
	g := &rankGraph{idx: map[string]int{}, pair: map[string]int{}}
	for _, n := range L.nodes {
		if n.dummy {
			continue
		}
		g.idx[n.id] = g.n
		g.ids = append(g.ids, n.id)
		g.n++
	}
	g.rank = make([]float64, g.n)
	g.inAdj = make([][]int, g.n)
	g.outAdj = make([][]int, g.n)
	for _, e := range L.edges {
		a, ok1 := g.idx[e.from]
		b, ok2 := g.idx[e.to]
		if !ok1 || !ok2 || e.back {
			continue
		}
		key := e.from + "->" + e.to
		if _, has := g.pair[key]; has {
			continue
		}
		g.pair[key] = len(g.edges)
		g.edges = append(g.edges, rankEdge{from: a, to: b, minlen: 1, weight: 1})
		g.outAdj[a] = append(g.outAdj[a], len(g.edges)-1)
		g.inAdj[b] = append(g.inAdj[b], len(g.edges)-1)
	}
	return g
}

func (g *rankGraph) edgeOf(v, w int) (int, bool) {
	if i, ok := g.pair[g.ids[v]+"->"+g.ids[w]]; ok {
		return i, true
	}
	return -1, false
}

func (g *rankGraph) edgeOfRev(v, w int) (int, bool) {
	if i, ok := g.pair[g.ids[w]+"->"+g.ids[v]]; ok {
		return i, true
	}
	return -1, false
}

func (g *rankGraph) slack(e rankEdge) float64 {
	return g.rank[e.to] - g.rank[e.from] - e.minlen
}

// longestPathInit pushes every node to the lowest layer possible, the original's
// initial rank: fast, poor, and the seed the simplex pivots from.
func (g *rankGraph) longestPathInit() {
	visited := make([]bool, g.n)
	var dfs func(v int) float64
	dfs = func(v int) float64 {
		if visited[v] {
			return g.rank[v]
		}
		visited[v] = true
		best := math.Inf(1)
		for _, ei := range g.outAdj[v] {
			e := g.edges[ei]
			c := dfs(e.to) - e.minlen
			if c < best {
				best = c
			}
		}
		if math.IsInf(best, 1) {
			best = 0
		}
		g.rank[v] = best
		return best
	}
	for v := 0; v < g.n; v++ {
		if len(g.inAdj[v]) == 0 {
			dfs(v)
		}
	}
}

// components splits the graph: the simplex stands over one connected graph, and a graph
// in parts ranks part by part.
func (g *rankGraph) components() [][]int {
	seen := make([]bool, g.n)
	var comps [][]int
	for s := 0; s < g.n; s++ {
		if seen[s] {
			continue
		}
		var comp []int
		stack := []int{s}
		seen[s] = true
		for len(stack) > 0 {
			v := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			comp = append(comp, v)
			for _, ei := range g.outAdj[v] {
				w := g.edges[ei].to
				if !seen[w] {
					seen[w] = true
					stack = append(stack, w)
				}
			}
			for _, ei := range g.inAdj[v] {
				w := g.edges[ei].from
				if !seen[w] {
					seen[w] = true
					stack = append(stack, w)
				}
			}
		}
		comps = append(comps, comp)
	}
	return comps
}

// feasibleTree grows the tight tree: dfs over zero-slack edges, then the least-slack
// edge joins and shifts the tree's ranks until every node stands in.
func (g *rankGraph) feasibleTree(comp []int) map[int]int {
	inTree := make(map[int]bool, len(comp))
	tree := map[int]int{}
	inComp := make(map[int]bool, len(comp))
	for _, v := range comp {
		inComp[v] = true
	}
	tight := func() int {
		var dfs func(v int)
		dfs = func(v int) {
			for _, ei := range g.outAdj[v] {
				e := g.edges[ei]
				if !inTree[e.to] && g.slack(e) == 0 && inComp[e.to] {
					inTree[e.to] = true
					tree[e.to] = v
					dfs(e.to)
				}
			}
			for _, ei := range g.inAdj[v] {
				e := g.edges[ei]
				if !inTree[e.from] && g.slack(e) == 0 && inComp[e.from] {
					inTree[e.from] = true
					tree[e.from] = v
					dfs(e.from)
				}
			}
		}
		for _, v := range comp {
			if !inTree[v] {
				inTree[v] = true
				dfs(v)
			}
		}
		return len(inTree)
	}
	for tight() < len(comp) {
		bestI, bestS := -1, math.Inf(1)
		for ei := range g.edges {
			e := g.edges[ei]
			if inTree[e.from] == inTree[e.to] || !inComp[e.from] || !inComp[e.to] {
				continue
			}
			s := math.Abs(g.slack(e))
			if s < bestS {
				bestI, bestS = ei, s
			}
		}
		if bestI < 0 {
			break
		}
		e := g.edges[bestI]
		delta := g.slack(e)
		if inTree[e.from] {
			delta = -delta
		}
		for v := range inTree {
			g.rank[v] += delta
		}
	}
	return tree
}

func treeChildren(par []int, comp []int) map[int][]int {
	ch := map[int][]int{}
	for _, v := range comp {
		if par[v] >= 0 {
			ch[par[v]] = append(ch[par[v]], v)
		}
	}
	return ch
}

func initLowLim(par []int, low, lim []float64, root int, comp []int) {
	ch := treeChildren(par, comp)
	cnt := 1
	visited := map[int]bool{}
	var dfs func(v int)
	dfs = func(v int) {
		visited[v] = true
		low[v] = float64(cnt)
		for _, w := range ch[v] {
			if !visited[w] {
				dfs(w)
			}
		}
		lim[v] = float64(cnt)
		cnt++
	}
	dfs(root)
}

func postorderTree(par []int, root int, comp []int) []int {
	ch := treeChildren(par, comp)
	var out []int
	seen := map[int]bool{}
	var dfs func(v int)
	dfs = func(v int) {
		if seen[v] {
			return
		}
		seen[v] = true
		for _, w := range ch[v] {
			dfs(w)
		}
		out = append(out, v)
	}
	dfs(root)
	return out
}

func preorderTree(par []int, root int, comp []int) []int {
	ch := treeChildren(par, comp)
	var out []int
	seen := map[int]bool{}
	var dfs func(v int)
	dfs = func(v int) {
		if seen[v] {
			return
		}
		seen[v] = true
		out = append(out, v)
		for _, w := range ch[v] {
			dfs(w)
		}
	}
	dfs(root)
	return out[1:]
}

func (g *rankGraph) calcCutValue(par []int, cut []float64, child int) float64 {
	parent := par[child]
	if parent < 0 || parent >= g.n {
		return 0
	}
	childIsTail := true
	var weight float64
	if _, ok := g.edgeOf(child, parent); !ok {
		childIsTail = false
	}
	if ei, ok := g.edgeOf(child, parent); ok {
		weight = g.edges[ei].weight
	} else if ei, ok := g.edgeOfRev(child, parent); ok {
		weight = g.edges[ei].weight
	}
	cutValue := weight
	add := func(other int, isOut bool, ei int) {
		if other == child || other == parent {
			return
		}
		pointsToHead := isOut == childIsTail
		cutValue += map[bool]float64{true: g.edges[ei].weight, false: -g.edges[ei].weight}[pointsToHead]
		if par[child] == other || par[other] == child {
			cutValue += map[bool]float64{true: -cut[other], false: cut[other]}[pointsToHead]
		}
	}
	for _, ei := range g.inAdj[child] {
		add(g.edges[ei].from, false, ei)
	}
	for _, ei := range g.outAdj[child] {
		add(g.edges[ei].to, true, ei)
	}
	return cutValue
}

func (g *rankGraph) isDescendant(low, lim []float64, v, root int) bool {
	return low[root] <= lim[v] && lim[v] <= low[root]
}

func (g *rankGraph) enterEdge(par []int, low, lim []float64, eV, eW int, comp []int) int {
	tail := eV
	flip := false
	if lim[eV] > lim[eW] {
		tail = eW
		flip = true
	}
	bestI, bestS := -1, math.Inf(1)
	for ei := range g.edges {
		e := g.edges[ei]
		if flip == g.isDescendant(low, lim, e.from, tail) && flip != g.isDescendant(low, lim, e.to, tail) {
			if s := math.Abs(g.slack(e)); s < bestS {
				bestI, bestS = ei, s
			}
		}
	}
	return bestI
}

func simplexRank(g *rankGraph, comp []int) bool {
	if len(comp) < 2 {
		return false
	}
	par := make([]int, g.n)
	for i := range par {
		par[i] = -1
	}
	for c, p := range g.feasibleTree(comp) {
		par[c] = p
	}
	root := -1
	for _, v := range comp {
		if par[v] == -1 {
			root = v
			break
		}
	}
	if root < 0 {
		return false
	}
	low := make([]float64, g.n)
	lim := make([]float64, g.n)
	cut := make([]float64, g.n)
	initLowLim(par, low, lim, root, comp)
	for _, v := range postorderTree(par, root, comp) {
		if v == root {
			continue
		}
		cut[v] = g.calcCutValue(par, cut, v)
	}
	for iter := 0; iter < 20000; iter++ {
		leave := -1
		for _, v := range comp {
			if cut[v] < 0 {
				leave = v
				break
			}
		}
		if leave < 0 {
			break
		}
		parent := par[leave]
		if parent < 0 || parent >= g.n {
			break
		}
		eV, eW := leave, parent
		if _, ok := g.edgeOf(eV, eW); !ok {
			eV, eW = eW, eV
		}
		fI := g.enterEdge(par, low, lim, eV, eW, comp)
		if fI < 0 {
			break
		}
		fe := g.edges[fI]
		if par[leave] == parent {
			par[leave] = -1
		} else {
			par[parent] = -1
		}
		if par[fe.to] == -1 {
			par[fe.to] = fe.from
		} else {
			par[fe.from] = fe.to
		}
		initLowLim(par, low, lim, root, comp)
		for _, v := range postorderTree(par, root, comp) {
			if v == root {
				continue
			}
			cut[v] = g.calcCutValue(par, cut, v)
		}
		for _, v := range preorderTree(par, root, comp) {
			p := par[v]
			if p < 0 {
				continue
			}
			ei, ok := g.edgeOf(v, p)
			flipped := false
			if !ok {
				ei, ok = g.edgeOfRev(v, p)
				flipped = true
			}
			if !ok {
				continue
			}
			delta := g.edges[ei].minlen
			if flipped {
				delta = -delta
			}
			g.rank[v] = g.rank[p] + delta
		}
	}
	return true
}

// assignLayersOptimal stands the original's ranking in this router: the simplex over
// each connected graph, and the router's own assignLayers where the simplex cannot
// stand — a graph in parts or a graph too small to rank.
func assignLayersOptimal(L *layered) bool {
	g := buildRankGraph(L)
	if g.n < 2 {
		return false
	}
	comps := g.components()
	if len(comps) != 1 {
		return false
	}
	g.longestPathInit()
	if !simplexRank(g, comps[0]) {
		return false
	}
	minR := math.Inf(1)
	for _, v := range comps[0] {
		if g.rank[v] < minR {
			minR = g.rank[v]
		}
	}
	for _, n := range L.nodes {
		if n.dummy {
			continue
		}
		i, ok := g.idx[n.id]
		if !ok {
			return false
		}
		n.layer = int(math.Round(g.rank[i] - minR))
	}
	return true
}
