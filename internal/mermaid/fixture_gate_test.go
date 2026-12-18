//go:build images

package mermaid

import (
	"fmt"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/fogleman/gg"
	"github.com/golang/freetype/truetype"
)

// strictlyInside answers whether a sampled point of a drawn curve stands within a box:
// the gate's measure of a curve flying through a body.
func (r geomRect) strictlyInside(p [2]float64) bool {
	return p[0] > r.x0 && p[0] < r.x1 && p[1] > r.y0 && p[1] < r.y1
}

// TestFixtureGate holds the quality of the picture: over a suite of fixtures - a chain,
// a fan, a cycle, a wide row and the love story - it measures node overlaps, curves
// flying through bodies, gaps below the declared room, and label collisions, and prints
// the count. Quality every time is this measurement, not a hope.
func TestFixtureGate(t *testing.T) {
	fontData, err := os.ReadFile("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf")
	if err != nil {
		t.Skipf("no test font: %v", err)
	}
	tf, err := truetype.Parse(fontData)
	if err != nil {
		t.Fatalf("parse font: %v", err)
	}
	love, err := os.ReadFile("../../scratch/cyclefix/love-cycles.mmd")
	if err != nil {
		t.Fatalf("read love fixture: %v", err)
	}
	wide := "flowchart TD\n Root[Root]"
	for i := 1; i <= 12; i++ {
		wide += fmt.Sprintf("\n Root --> N%d[n%d]", i, i)
	}
	fixtures := []struct{ name, src string }{
		{"chain", "flowchart TD\n A[Alpha] --> B[Beta]\n B --> C[Gamma]\n"},
		{"fan", "flowchart TD\n Root[Root] --> One[One]\n Root --> Two[Two]\n Root --> Three[Three]\n One --> Leaf[Leaf]\n Two --> Leaf\n"},
		{"cycle", "flowchart TD\n A[Alpha] --> B[Beta]\n B --> C[Gamma]\n C -- again --> B\n C --> D[Delta]\n"},
		{"wide", wide},
		{"love", string(love)},
		{"subgraph", "flowchart TD\n Root[Root] --> A[Alpha]\n subgraph s [Group]\n A --> B[Beta]\n A --> C[Gamma]\n B --> C\n end\n"},
		{"sequence", "sequenceDiagram\n participant A as Alice\n participant B as Bridge\n A->>B: request\n B-->>A: answer\n A->>A: hook\n Note over A,B: live ride\n"},
		{"class", "classDiagram\n class Animal {\n +str name\n }\n class Dog {\n +bark()\n }\n Animal <|-- Dog\n Dog *-- Tail\n class Tail {\n +fur\n }\n"},
		{"state", "stateDiagram-v2\n [*] --> idle\n idle --> running : start\n running --> [*] : stop\n"},
		{"er", "erDiagram\n CUSTOMER ||--o{ ORDER : has\n CUSTOMER {\n string name\n }\n ORDER {\n int id\n }\n"},
		{"gantt", "gantt\n title Plan\n section Work\n build : 0, 3d\n test : 3d, 2d\n section Ship\n release : 5d, 1d\n"},
		{"pie", "pie\n title Shares\n \"Alpha\": 40\n \"Beta\": 25\n \"Gamma\": 10\n"},
	}
	for _, f := range fixtures {
		bad := gateViolations(f.src, tf)
		fmt.Printf("gate %s: violations %d\n", f.name, len(bad))
		if len(bad) > 0 {
			for _, b := range bad {
				t.Errorf("%s: %s", f.name, b)
			}
		}
	}
}

// gateViolations measures the four defects a finished picture must not carry: overlapping
// boxes, curves flying through bodies, gaps below the declared room, and labels standing
// on boxes or on each other.
func gateViolations(src string, tf *truetype.Font) []string {
	if isSequenceHeader(src) {
		return seqGateViolations(src)
	}
	if isFamilyHeader(src) {
		return familyGateViolations(src)
	}
	if isGanttHeader(src) || isPieHeader(src) {
		return ganttPieGateViolations(src)
	}
	p, err := layoutPipeline(src, tf)
	if err != nil {
		return []string{err.Error()}
	}
	ctx := gg.NewContext(1, 1)
	ctx.SetFontFace(truetype.NewFace(tf, &truetype.Options{Size: imageFontPx, DPI: 72}))
	var bad []string
	// a picture with edges but no routes would pass every curve measure by standing empty:
	// the gate holds the routes themselves too
	if len(p.L.edges) > 0 && len(p.routes) == 0 {
		bad = append(bad, "the graph carries edges but the picture carries no routes")
	}
	var reals []geomRect
	for _, n := range p.L.nodes {
		if n.dummy {
			continue
		}
		reals = append(reals, geomRect{id: n.id, x0: n.x - n.w/2, y0: n.y, x1: n.x + n.w/2, y1: n.y + n.h})
	}
	for i := range reals {
		for j := i + 1; j < len(reals); j++ {
			if reals[i].overlaps(reals[j]) {
				bad = append(bad, fmt.Sprintf("boxes %s and %s overlap", reals[i].id, reals[j].id))
			}
		}
	}
	for _, row := range p.L.layers {
		for i := range row {
			if row[i].dummy {
				continue
			}
			for j := i + 1; j < len(row); j++ {
				if row[j].dummy {
					continue
				}
				if math.Abs(row[i].x-row[j].x) < (row[i].w+row[j].w)/2+pipelineGapX-1e-6 {
					bad = append(bad, fmt.Sprintf("boxes %s and %s stand closer than the gap", row[i].id, row[j].id))
				}
			}
		}
	}
	for ri, r := range p.routes {
		ch := p.L.chains[ri]
		for s := 0; s+1 < len(r.pts); s++ {
			a, b := r.pts[s], r.pts[s+1]
			for k := 0; k <= 16; k++ {
				f := float64(k) / 16
				pt := [2]float64{a[0] + (b[0]-a[0])*f, a[1] + (b[1]-a[1])*f}
				for _, rc := range reals {
					if rc.id == ch.from || rc.id == ch.to {
						continue
					}
					if rc.strictlyInside(pt) {
						bad = append(bad, fmt.Sprintf("route %s->%s flies through %s", ch.from, ch.to, rc.id))
					}
				}
			}
		}
	}
	gLo, gHi := math.MaxFloat64, -math.MaxFloat64
	for _, rc := range reals {
		if rc.x0 < gLo {
			gLo = rc.x0
		}
		if rc.x1 > gHi {
			gHi = rc.x1
		}
	}
	// the photo fit scales the picture back inside Telegram's rule of ten thousand pixels
	// for width plus height; the words must survive that scale, so the layout carries a
	// budget of its own: drawn at twice the scale and then fitted, the picture keeps its
	// words legible while the sum of its spans stays under the budget
	var yTop, yBot float64
	first := true
	for _, n := range p.L.nodes {
		if n.dummy {
			continue
		}
		if first || n.y < yTop {
			yTop = n.y
		}
		if first || n.y+n.h > yBot {
			yBot = n.y + n.h
		}
		first = false
	}
	if (gHi-gLo)+(yBot-yTop) > 8333 {
		bad = append(bad, fmt.Sprintf("picture too wide and tall for the photo fit to keep its words legible: %d+%d", int(gHi-gLo), int(yBot-yTop)))
	}
	type lab struct {
		id string
		r  geomRect
	}
	var labs []lab
	for i, r := range p.routes {
		if r.label == "" {
			continue
		}
		w, h := ctx.MeasureString(r.label)
		lr := geomRect{id: r.label, x0: r.lx - w/2 - 3, y0: r.ly - h/2 - 3, x1: r.lx + w/2 + 3, y1: r.ly + h/2 + 3}
		for _, rc := range reals {
			if lr.overlaps(rc) {
				bad = append(bad, fmt.Sprintf("label %q stands on box %s", r.label, rc.id))
			}
		}
		// a word standing on another ride reads as a crossed line: the gate holds it
		for j, other := range p.routes {
			if j == i {
				continue
			}
			for k := 0; k+1 < len(other.pts); k++ {
				if segHitsRect(other.pts[k], other.pts[k+1], lr) {
					bad = append(bad, fmt.Sprintf("label %q stands on ride %s->%s", r.label, p.L.chains[i].from, p.L.chains[j].to))
					break
				}
			}
		}
		labs = append(labs, lab{id: r.label, r: lr})
	}
	// a backward edge's head rides its target: the ride stands on the source's face
	// first and on the target's face last, or the arrow points the wrong way
	// the stand is weighed with the dust of floats: a face is held when the point
	// stands within the width of a stroke's room of it
	onFace := func(pt [2]float64, n *lNode) bool {
		rc := geomRect{x0: n.x - n.w/2, y0: n.y, x1: n.x + n.w/2, y1: n.y + n.h}
		return pointSegDist(pt, [2]float64{rc.x0, rc.y0}, [2]float64{rc.x1, rc.y0}) <= 0.6 ||
			pointSegDist(pt, [2]float64{rc.x0, rc.y1}, [2]float64{rc.x1, rc.y1}) <= 0.6 ||
			pointSegDist(pt, [2]float64{rc.x0, rc.y0}, [2]float64{rc.x0, rc.y1}) <= 0.6 ||
			pointSegDist(pt, [2]float64{rc.x1, rc.y0}, [2]float64{rc.x1, rc.y1}) <= 0.6
	}
	for i, c := range p.L.chains {
		if !c.back || len(p.routes[i].pts) < 2 {
			continue
		}
		src := p.L.byID[c.ids[len(c.ids)-1]]
		tgt := p.L.byID[c.ids[0]]
		if !onFace(p.routes[i].pts[0], src) || !onFace(p.routes[i].pts[len(p.routes[i].pts)-1], tgt) {
			bad = append(bad, fmt.Sprintf("back ride %s->%s points the wrong way", c.from, c.to))
		}
	}
	// a ribbon that touches another ribbon reads as one ribbon: the gate holds the
	// least room between any two rides as a defect
	for i := range p.routes {
		for j := i + 1; j < len(p.routes); j++ {
			if polyStrictCross(p.routes[i].pts, p.routes[j].pts) == 0 {
				if d := polyMinTouch(p.routes[i].pts, p.routes[j].pts); d < 2 {
					bad = append(bad, fmt.Sprintf("rides %d and %d touch at %.0f", i, j, d))
				}
			}
		}
	}
	for i := range labs {
		for j := i + 1; j < len(labs); j++ {
			if labs[i].r.overlaps(labs[j].r) {
				bad = append(bad, fmt.Sprintf("labels %q and %q collide", labs[i].id, labs[j].id))
			}
		}
	}
	return bad
}

// seqGateViolations measures the defects a sequence picture must not carry: an actor
// label or a word cut off the picture, and two events riding one row.
func seqGateViolations(src string) []string {
	g, err := parseSequence(src)
	if err != nil {
		return []string{err.Error()}
	}
	layoutSeqASCII(g)
	art := renderSeqASCII(g)
	var bad []string
	for _, a := range g.actors {
		if !strings.Contains(art, a.label) {
			bad = append(bad, "actor label cut off the picture: "+a.label)
		}
	}
	seen := map[int]string{}
	for _, ev := range g.events {
		row := ev.msg.y
		word := ev.msg.label
		if ev.isNote {
			row = ev.note.y
			word = ev.note.text
		}
		if word != "" && !strings.Contains(art, word) {
			bad = append(bad, "word cut off the picture: "+word)
		}
		if prev, ok := seen[row]; ok {
			bad = append(bad, fmt.Sprintf("events share the row %d: %q and %q", row, prev, word))
		}
		seen[row] = word
	}
	return bad
}

// familyGateViolations measures the defects a family picture must not carry: two bodies
// standing on one another, and a title or a row cut off the picture.
func familyGateViolations(src string) []string {
	g, err := parseFamily(src)
	if err != nil {
		return []string{err.Error()}
	}
	layoutFamilyASCII(g)
	art := renderFamilyASCII(g)
	var bad []string
	for i := 0; i < len(g.boxes); i++ {
		for j := i + 1; j < len(g.boxes); j++ {
			a, b := g.boxes[i], g.boxes[j]
			if a.x < b.x+b.w && b.x < a.x+a.w && a.y < b.y+b.h && b.y < a.y+a.h {
				bad = append(bad, fmt.Sprintf("bodies %s and %s overlap", a.id, b.id))
			}
		}
	}
	for _, b := range g.boxes {
		if !strings.Contains(art, b.title) {
			bad = append(bad, "title cut off the picture: "+b.title)
		}
		for _, r := range b.rows {
			if !strings.Contains(art, r) {
				bad = append(bad, "row cut off the picture: "+r)
			}
		}
	}
	return bad
}

// ganttPieGateViolations measures the defects the gantt and the pie must not carry: a
// task or a slice cut off the picture, and a gantt bar running off the axis.
func ganttPieGateViolations(src string) []string {
	var bad []string
	if isGanttHeader(src) {
		g, err := parseGantt(src)
		if err != nil {
			return []string{err.Error()}
		}
		art := renderGanttASCII(g)
		for _, s := range g.sections {
			for _, t := range s.tasks {
				if !strings.Contains(art, t.name) {
					bad = append(bad, "task cut off the picture: "+t.name)
				}
				if t.start+t.dur > g.maxEnd+1e-6 {
					bad = append(bad, fmt.Sprintf("task %s runs past the axis", t.name))
				}
			}
		}
		return bad
	}
	g, err := parsePie(src)
	if err != nil {
		return []string{err.Error()}
	}
	art := renderPieASCII(g)
	for _, s := range g.slices {
		if !strings.Contains(art, s.label) {
			bad = append(bad, "slice cut off the picture: "+s.label)
		}
	}
	if g.total <= 0 {
		bad = append(bad, "the pie carries no share")
	}
	return bad
}
