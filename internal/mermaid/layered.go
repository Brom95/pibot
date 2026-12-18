package mermaid

import (
	"fmt"
	"os"
)

// The layered pipeline model. The pipeline lays a diagram out in rows: every node
// gains a layer (its row) and an order inside its row, and every edge spans exactly
// one row through dummy nodes, so curves route through the free channels between
// bodies instead of flying over them. The back edges of cycles are reversed here;
// the renderer draws those edges rising, because a cycle must carry at least one.

type lNode struct {
	id      string
	w, h    float64
	x, y    float64
	layer   int
	order   int
	dummy   bool
	channel bool // the stand a channel search has chosen for this ride
}

type lEdge struct {
	from  string
	to    string
	label string
	back  bool
	dummy bool // a segment that runs into or out of a dummy node
}

type layered struct {
	nodes  []*lNode
	byID   map[string]*lNode
	edges  []*lEdge
	layers [][]*lNode
	chains []*chain
	// acyclic stands when no edge closes a cycle: a hook around the margin is a
	// defect the router may not buy with a shorter ride, so the corridor family
	// stands only for a cyclic graph
	acyclic bool
	// portShift carries the walk of a ribbon's ports along its face: the key is the
	// chain's from-to pair and the value is the shift in pixels, so a port stands
	// nearer a clear column when the settle finds the ride cheaper there
	portShift map[string]float64
	// sidePass turns the side shape on: a ribbon may leave its source by its side
	// face and ride a clear column, so the settle weighs the order against the side
	// stands and the order adapts to them
	sidePass bool
	// sideCache keeps the shape the side pass chose for each chain, weighed once
	// per layout: the settle's every trial reuses it instead of walking the scan
	sideCache map[int][][2]float64
	// backLane counts the backward ribbons that leave one row, so each rides its own lane
	backLane map[int]int
	// backLanes and bottomCorridor stand behind the simplex measure: the approved pictures
	// keep their stands until the reader's eye weighs new ones
	backLanes, bottomCorridor bool
	// corLane counts the corridors that ride one side, so each keeps its own column
	corLane map[string]int
	// sideDone marks the chains the side pass has already weighed, failed or kept,
	// so a chain that found no clear column stands failed once and not again
	sideDone map[int]bool
	// sideFinal stands when the field is complete: the last routing weighs the side
	// shapes fresh against all the stands, so the gate sees the picture it is shown
	sideFinal bool
	// defSave keeps the default shape of every chain the side pass took, so the
	// repair pass can hand a touched side back its upright stand
	defSave map[int][][2]float64
	// sideIdx marks the chains whose final shape is a side shape
	sideIdx map[int]bool
}

// chain is one original edge walked through the model: its real ends and the dummy
// nodes its segments cross, so the router draws one curve from end to end.
type chain struct {
	from  string
	to    string
	label string
	back  bool
	ids   []string
}

// buildLayered builds the pipeline model from a parsed graph: the node and edge
// tables, the back edges reversed so the layered graph is a DAG, and dummy nodes
// inserted for every edge spanning more than one layer, one dummy per row between.
func buildLayered(g *graph, sizeOf func(*node) (float64, float64)) *layered {
	back := backEdges(g)
	L := &layered{byID: map[string]*lNode{}}
	anyBack := false
	for _, b := range back {
		if b {
			anyBack = true
		}
	}
	L.acyclic = !anyBack
	for _, n := range g.nodes {
		w, h := sizeOf(n)
		ln := &lNode{id: n.id, w: w, h: h}
		L.nodes = append(L.nodes, ln)
		L.byID[n.id] = ln
	}
	for i, e := range g.edges {
		from, to := e.from, e.to
		if back[i] {
			from, to = to, from
		}
		L.edges = append(L.edges, &lEdge{from: from, to: to, label: e.label, back: back[i]})
	}
	// the original's simplex ranking stands behind a measure until the reader's eye
	// weighs it: it fell deps to four crossings, while love's gate turned red and a
	// green gate is the bound of the ship
	if os.Getenv("PIBOT_SIMPLEX") != "" {
		L.backLanes = true
		L.bottomCorridor = true
		if !assignLayersOptimal(L) {
			assignLayers(L)
		}
	} else {
		assignLayers(L)
	}
	L.groupLayers()
	var spans []*lEdge
	dn := 0
	for _, e := range L.edges {
		ch := &chain{from: e.from, to: e.to, label: e.label, back: e.back, ids: []string{e.from}}
		a, b := L.byID[e.from], L.byID[e.to]
		if b.layer-a.layer > 1 {
			prev := e.from
			for layer := a.layer + 1; layer < b.layer; layer++ {
				dn++
				id := fmt.Sprintf("__dummy%d", dn)
				d := &lNode{id: id, w: 1, h: 1, layer: layer, dummy: true}
				L.nodes = append(L.nodes, d)
				L.byID[id] = d
				spans = append(spans, &lEdge{from: prev, to: id, dummy: true})
				ch.ids = append(ch.ids, id)
				prev = id
			}
		}
		spans = append(spans, &lEdge{from: ch.ids[len(ch.ids)-1], to: e.to, label: e.label, back: e.back})
		ch.ids = append(ch.ids, e.to)
		L.chains = append(L.chains, ch)
	}
	L.edges = spans
	L.groupLayers()
	return L
}

// groupLayers collects the nodes of every layer into rows, in node order.
func (L *layered) groupLayers() {
	top := 0
	for _, n := range L.nodes {
		if n.layer > top {
			top = n.layer
		}
	}
	L.layers = make([][]*lNode, top+1)
	for _, n := range L.nodes {
		L.layers[n.layer] = append(L.layers[n.layer], n)
	}
}

// assignLayers gives every node the longest path from a root: layer(v) is the
// longest chain of edges below it plus one, roots sit at layer 0, so every row is
// a cut of the drawing and no edge ever rises. Kahn's sweep over the reversed
// back-edge graph, which is a DAG by construction.
func assignLayers(L *layered) {
	indeg := map[string]int{}
	kids := map[string][]string{}
	for _, e := range L.edges {
		indeg[e.to]++
		kids[e.from] = append(kids[e.from], e.to)
	}
	var queue []string
	for _, n := range L.nodes {
		if indeg[n.id] == 0 {
			n.layer = 0
			queue = append(queue, n.id)
		}
	}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		for _, to := range kids[id] {
			if L.byID[to].layer < L.byID[id].layer+1 {
				L.byID[to].layer = L.byID[id].layer + 1
			}
			indeg[to]--
			if indeg[to] == 0 {
				queue = append(queue, to)
			}
		}
	}
}
