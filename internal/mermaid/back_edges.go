package mermaid

// backEdges answers, per edge of the graph, whether it closes a cycle: a depth-first
// search walks the graph marking nodes on the stack, and an edge that reaches a node
// still on the stack closes the cycle the stack names - a back edge. Every back edge
// removed leaves a DAG, so levels and columns can be assigned without them; the back
// edges themselves are the ones the renderer draws rising, because a cycle must carry
// at least one edge that goes up. A self edge is a back edge of a cycle of one.
func backEdges(g *graph) []bool {
	children := map[string][]int{}
	for i, e := range g.edges {
		children[e.from] = append(children[e.from], i)
	}
	const (
		white = 0
		gray  = 1
		black = 2
	)
	color := map[string]int{}
	isBack := make([]bool, len(g.edges))
	var visit func(id string)
	visit = func(id string) {
		color[id] = gray
		for _, ei := range children[id] {
			to := g.edges[ei].to
			switch color[to] {
			case gray:
				isBack[ei] = true
			case white:
				visit(to)
			}
		}
		color[id] = black
	}
	for _, n := range g.nodes {
		if color[n.id] == white {
			visit(n.id)
		}
	}
	return isBack
}
