package mermaid

import (
	"strings"
	"testing"
)

// TestTheDashLabelFormKeepsTheLabelAndTheEdge pins the parser fix: an edge written
// -- label --> carries its label between the dashes and joins the two nodes it names, so
// the label is an edge word and not a spurious node of its own.
func TestTheDashLabelFormKeepsTheLabelAndTheEdge(t *testing.T) {
	src := "flowchart TD\n" +
		"    A[Старт] --> B{Развилка}\n" +
		"    B -- да --> C[Дальше]\n" +
		"    B -- нет --> D[Стоп]\n"
	art, err := Render(src)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	for _, want := range []string{"Старт", "Развилка", "Дальше", "Стоп", "да", "нет"} {
		if !strings.Contains(art, want) {
			t.Fatalf("the art lacks %q:\n%s", want, art)
		}
	}
	if n := strings.Count(art, "┌"); n != 4 {
		t.Fatalf("expected 4 boxes, got %d - the dash label became a node:\n%s", n, art)
	}
}

// TestAMergeSpreadsItsSiblings pins the layout fix: two nodes pointing at a third stand in
// separate columns and the merge target sits under them between the two, not collapsed onto
// one column.
func TestAMergeSpreadsItsSiblings(t *testing.T) {
	src := "flowchart TD\n" +
		"    A[Ветвь] --> B[Левая]\n" +
		"    A[Ветвь] --> C[Правая]\n" +
		"    B[Левая] --> D[Слияние]\n" +
		"    C[Правая] --> D[Слияние]\n"
	art, err := Render(src)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	for _, want := range []string{"Ветвь", "Левая", "Правая", "Слияние"} {
		if !strings.Contains(art, want) {
			t.Fatalf("the art lacks %q:\n%s", want, art)
		}
	}
	l, r, m := colOf(art, "Левая"), colOf(art, "Правая"), colOf(art, "Слияние")
	if l == r {
		t.Fatalf("the siblings collapsed onto one column:\n%s", art)
	}
	lo, hi := l, r
	if lo > hi {
		lo, hi = hi, lo
	}
	if m <= lo || m >= hi {
		t.Fatalf("the merge target does not sit between the siblings (left=%d right=%d merge=%d):\n%s", lo, hi, m, art)
	}
}

// TestAThreeWayBranchKeepsEveryEdgeWordApart pins the layout fix: a node with three children
// keeps all three edge words in the picture. The words of the edges off one parent stack down
// the rows beside the arrows, so a child straight down and a child to the right no longer
// share one row where their words overlap and one is lost.
func TestAThreeWayBranchKeepsEveryEdgeWordApart(t *testing.T) {
	src := "flowchart TD\n" +
		"    K{Выбор} -- кофе --> A[Кофе]\n" +
		"    K -- прогулка --> B[Прогулка]\n" +
		"    K -- сериал --> C[Сериал]\n"
	art, err := Render(src)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	for _, want := range []string{"кофе", "прогулка", "сериал", "Кофе", "Прогулка", "Сериал"} {
		if !strings.Contains(art, want) {
			t.Fatalf("the art lacks %q:\n%s", want, art)
		}
	}
	if n := strings.Count(art, "┌"); n != 4 {
		t.Fatalf("expected 4 boxes, got %d:\n%s", n, art)
	}
	// The three words of one parent stand on one row - the row below the box, above the
	// connector line - so none sits on the line and none overlaps another.
	lines := strings.Split(art, "\n")
	row := -1
	for i, line := range lines {
		if strings.Contains(line, "кофе") {
			row = i
			break
		}
	}
	if row < 0 {
		t.Fatalf("the word кофе is missing:\n%s", art)
	}
	for _, want := range []string{"прогулка", "сериал"} {
		if !strings.Contains(lines[row], want) {
			t.Fatalf("the word %q is not on the row of the other words (row %d):\n%s", want, row, art)
		}
	}
}

// TestTheRootSitsOverTheCentreOfTheGraphsMass pins the layout fix: a branching diagram whose
// paths converge on a single sink lays out with the root block over the centre of the graph's
// mass, not cascaded onto the left edge. The centre of the mass is the mean of every node's
// column; the root must stand within one box width of it. A layout that still cascades to the
// left edge parks the root over the leftmost child, far from the mean, and fails here.
func TestTheRootSitsOverTheCentreOfTheGraphsMass(t *testing.T) {
	src := "flowchart TD\n" +
		"    Root --> A\n" +
		"    Root --> B\n" +
		"    Root --> C\n" +
		"    A --> Sink\n" +
		"    B --> Sink\n" +
		"    C --> Sink\n"
	g, err := parse(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	layout(g)
	sum := 0
	for _, n := range g.nodes {
		sum += n.x
	}
	mean := float64(sum) / float64(len(g.nodes))
	root := g.byID["Root"]
	tolerance := float64(root.width)
	if d := float64(root.x) - mean; d < -tolerance || d > tolerance {
		t.Fatalf("the root does not sit over the centre of the graph's mass (root=%d mean=%.1f tolerance=%d):\n%s",
			root.x, mean, int(tolerance), artOf(g))
	}
}

// TestACycleLaysOutWithoutCollapse pins the layout fix: a diagram whose paths form a cycle
// lays out with every node in its own band and no boxes overlapping. The cycle's nodes no
// longer collapse onto one band while Kahn cannot settle them: the back edge that closes
// the cycle is carried aside, the rest of the graph is the DAG the levels are assigned over.
func TestACycleLaysOutWithoutCollapse(t *testing.T) {
	src := "flowchart TD\n" +
		"    A[Начало] --> B{Выбор}\n" +
		"    B --> C[Действие]\n" +
		"    C --> B\n" +
		"    C --> D[Финал]\n"
	g, err := parse(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	layout(g)
	back := backEdges(g)
	// Every forward edge reaches a strictly lower band: the cycle's arrows no longer point
	// up into the bands above them while the nodes collapse onto one.
	for i, e := range g.edges {
		if back[i] {
			continue
		}
		if g.byID[e.from].level >= g.byID[e.to].level {
			t.Fatalf("the forward edge %s->%s does not reach a lower band (%d -> %d):\n%s",
				e.from, e.to, g.byID[e.from].level, g.byID[e.to].level, artOf(g))
		}
	}
	// The cycle's own nodes stand in three distinct bands - they do not collapse onto one.
	bands := map[int]bool{}
	for _, id := range []string{"A", "B", "C"} {
		bands[g.byID[id].level] = true
	}
	if len(bands) != 3 {
		t.Fatalf("the cycle's nodes collapse onto %d bands:\n%s", len(bands), artOf(g))
	}
	// No two boxes in a band overlap.
	byLevel := map[int][]*node{}
	for _, n := range g.nodes {
		byLevel[n.level] = append(byLevel[n.level], n)
	}
	for lv, list := range byLevel {
		for i := 0; i < len(list); i++ {
			for j := i + 1; j < len(list); j++ {
				a, b := list[i], list[j]
				gap := absInt(a.x-b.x) - (a.width+b.width)/2
				if gap < 0 {
					t.Fatalf("band %d: boxes %q and %q overlap by %d columns:\n%s", lv, a.label, b.label, -gap, artOf(g))
				}
			}
		}
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// artOf renders a laid out graph to its art, so a failing layout test can show the picture.
func artOf(g *graph) string { return render(g) }

// colOf answers the column a label first stands at, found by row so a test can compare
// where nodes sit across the picture.
func colOf(art, label string) int {
	for _, line := range strings.Split(art, "\n") {
		if idx := strings.Index(line, label); idx >= 0 {
			return idx
		}
	}
	return -1
}
