package mermaid

import "testing"

func sizedGraph(pairs [][2]string) *graph {
	g := buildGraph(nil, nil, "TD")
	g.nodes = nil
	g.edges = nil
	g.byID = map[string]*node{}
	seen := map[string]bool{}
	add := func(id string) {
		if seen[id] {
			return
		}
		seen[id] = true
		n := &node{id: id, label: id, width: 10}
		g.nodes = append(g.nodes, n)
		g.byID[id] = n
	}
	for _, p := range pairs {
		add(p[0])
		add(p[1])
		g.edges = append(g.edges, edge{from: p[0], to: p[1]})
	}
	return g
}

func flatSize(n *node) (float64, float64) { return float64(n.width), 40 }

// TestLayeredModel guards the pipeline model: the back edges of a cycle are reversed
// so the layered graph is a DAG, and an edge spanning many layers walks single-row
// segments through dummy nodes, so no curve ever flies over a row it does not touch.
func TestLayeredModel(t *testing.T) {
	g := sizedGraph([][2]string{{"A", "B"}, {"B", "C"}, {"C", "A"}, {"A", "D"}, {"D", "E"}, {"E", "F"}, {"A", "F"}})
	L := buildLayered(g, flatSize)
	for _, e := range L.edges {
		if e.from == "C" && e.to == "A" {
			t.Fatalf("back edge C->A stayed forward")
		}
	}
	found := false
	for _, e := range L.edges {
		if e.back {
			found = true
		}
	}
	if !found {
		t.Fatalf("no back edge survived the model, the cycle lost its rising edge")
	}
	dummies := 0
	for _, n := range L.nodes {
		if n.dummy {
			dummies++
		}
	}
	// A->F spans three rows and the reversed back edge C->A lands on A at layer 0
	// under a layer-2 head, so the model walks two plus one dummies
	if dummies != 3 {
		t.Fatalf("the two spanning edges need three dummies, got %d", dummies)
	}
	for _, e := range L.edges {
		a, b := L.byID[e.from], L.byID[e.to]
		if b.layer-a.layer != 1 {
			t.Fatalf("edge %s->%s spans %d rows, every segment must span one", e.from, e.to, b.layer-a.layer)
		}
	}
}

// TestLayeringLongestPath guards the layering: a node with parents at different
// depths sits below the deepest one, so every row is a cut of the drawing and no
// edge ever rises into its own row.
func TestLayeringLongestPath(t *testing.T) {
	g := sizedGraph([][2]string{{"P", "Q"}, {"Q", "R"}, {"P", "R"}, {"R", "S"}})
	L := buildLayered(g, flatSize)
	want := map[string]int{"P": 0, "Q": 1, "R": 2, "S": 3}
	for id, layer := range want {
		if got := L.byID[id].layer; got != layer {
			t.Fatalf("%s sits at layer %d, the longest path asks %d", id, got, layer)
		}
	}
}
