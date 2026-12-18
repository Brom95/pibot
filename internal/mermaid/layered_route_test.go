package mermaid

import "testing"

// TestRoutingClear guards the router: sampled points of every curve stay out of the
// bodies of the real boxes, so an arrow never flies through a block by construction.
func TestRoutingClear(t *testing.T) {
	g := sizedGraph([][2]string{{"A", "B"}, {"B", "C"}, {"C", "A"}, {"A", "D"}, {"D", "E"}, {"E", "F"}, {"A", "F"}, {"H", "I"}, {"H", "J"}})
	L := buildLayered(g, flatSize)
	L.minimiseCrossings()
	L.assignCoordinates(40, 60, pipelineWidthCap)
	rs := L.routes()
	if len(rs) != len(g.edges) {
		t.Fatalf("%d routes for %d edges", len(rs), len(g.edges))
	}
	bodies := map[string]bool{}
	for _, n := range L.nodes {
		if !n.dummy {
			bodies[n.id] = true
		}
	}
	inside := func(p [2]float64, id string, skip bool) bool {
		n := L.byID[id]
		return p[0] > n.x-n.w/2 && p[0] < n.x+n.w/2 && p[1] > n.y && p[1] < n.y+n.h
	}
	for ri, r := range rs {
		ch := L.chains[ri]
		for s := 0; s+1 < len(r.pts); s++ {
			p, q := r.pts[s], r.pts[s+1]
			for k := 1; k < 16; k++ {
				f := float64(k) / 16
				pt := [2]float64{p[0] + (q[0]-p[0])*f, p[1] + (q[1]-p[1])*f}
				for id := range bodies {
					if id == ch.from || id == ch.to {
						continue
					}
					if inside(pt, id, true) {
						t.Fatalf("route %d point %v flies through body %s", ri, pt, id)
					}
				}
			}
		}
	}
}
