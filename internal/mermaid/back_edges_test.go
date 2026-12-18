package mermaid

import (
	"strings"
	"testing"
)

// TestACycleReadsAsItsOwnPanel holds the shape of the grouping: the cycle's back edge leaves
// the tree and lives in its own bordered panel in a column right of it - the caption naming
// the cycle's word, both boxes of the cycle and the upward arrow between them - while the
// tree carries no rising connector.
func TestACycleReadsAsItsOwnPanel(t *testing.T) {
	src := "flowchart TD\n A[Выбор] --> B[Действие]\n B --> C[Итог]\n C -- повтор --> B\n C --> D[Конец]\n"
	art, err := Render(src)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if !strings.Contains(art, "повтор") {
		t.Fatalf("the cycle's word stands nowhere:\n%s", art)
	}
	// the loop's head points left into the parent's side, as the reader sketched it
	if !strings.Contains(art, "◄") {
		t.Fatalf("the cycle's loop has no head at the parent's side:\n%s", art)
	}
	// no box stands twice: the group wraps the box in the tree's place
	for _, label := range []string{"Действие", "Итог"} {
		if n := strings.Count(art, label); n != 1 {
			t.Fatalf("the cycle's box %q stands %d times, not once in the tree:\n%s", label, n, art)
		}
	}
	// the panel column widens the picture against the same source without the closing edge
	srcNo := "flowchart TD\n A[Выбор] --> B[Действие]\n B --> C[Итог]\n C --> D[Конец]\n"
	artNo, err := Render(srcNo)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	widest, widestNo := 0, 0
	for _, ln := range strings.Split(art, "\n") {
		if len(ln) > widest {
			widest = len(ln)
		}
	}
	for _, ln := range strings.Split(artNo, "\n") {
		if len(ln) > widestNo {
			widestNo = len(ln)
		}
	}
	if widest <= widestNo {
		t.Fatalf("the panel did not widen the picture (%d vs %d):\n%s", widest, widestNo, art)
	}
}
