package mermaid

import (
	"sort"
	"testing"
)

// TestOrderingCrossings guards the ordering sweep: the initial order may carry a
// crossing, and the median passes must not leave more crossings than they found -
// a pass that adds crossings is dropped, not kept.
func TestOrderingCrossings(t *testing.T) {
	g := sizedGraph([][2]string{{"r1", "v"}, {"r2", "v"}, {"r1", "u"}})
	L := buildLayered(g, flatSize)
	before := countCrossings(L, L.initialOrders())
	L.minimiseCrossings()
	after := countCrossings(L, func() [][]string {
		out := make([][]string, len(L.layers))
		for l, row := range L.layers {
			for _, n := range row {
				out[l] = append(out[l], n.id)
			}
		}
		return out
	}())
	if after > before {
		t.Fatalf("the sweep left %d crossings where it found %d", after, before)
	}
	if after != 0 {
		t.Fatalf("the fixture holds one crossing in the initial order, the sweep fixed none")
	}
}

// TestCoordinatesGaps guards the coordinates: the sheet packs each row at equal
// steps, the centering pass then pulls a chain of single neighbours under its
// neighbour's column, and the separation between boxes in a row never drops
// below the declared gap.
func TestCoordinatesGaps(t *testing.T) {
	g := sizedGraph([][2]string{{"A", "B"}, {"B", "C"}, {"A", "D"}, {"A", "E"}})
	L := buildLayered(g, flatSize)
	L.minimiseCrossings()
	L.assignCoordinates(40, 60, pipelineWidthCap)
	L.centerRows(0.6)
	// the row sets its boxes at equal steps: every neighbour stands the same
	// step from its neighbour, and the step never drops below the gap
	row := append([]*lNode{}, L.layers[1]...)
	sort.Slice(row, func(i, j int) bool { return row[i].x < row[j].x })
	step := row[1].x - row[0].x
	if step < 50-1e-9 {
		t.Fatalf("the row's step is %v, the gap asks at least 50", step)
	}
	if next := row[2].x - row[1].x; next < 50-1e-9 || next < step-1e-9 || next > step+1e-9 {
		t.Fatalf("the row's steps differ: %v against %v", next, step)
	}
	// and the centering pass stands every row on the sheet's middle
	sum, n := 0.0, 0
	for _, nd := range L.nodes {
		if nd.dummy {
			continue
		}
		sum += nd.x
		n++
	}
	cx := sum / float64(n)
	mid := (row[0].x + row[2].x) / 2
	if mid-cx > 1e-6 || cx-mid > 1e-6 {
		t.Fatalf("the row's middle sits at %v against the sheet's %v", mid, cx)
	}
}
