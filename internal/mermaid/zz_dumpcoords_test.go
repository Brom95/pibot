//go:build images

package mermaid

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/golang/freetype/truetype"
)

type dumpNode struct {
	ID    string  `json:"id"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	W     float64 `json:"w"`
	H     float64 `json:"h"`
	Layer int     `json:"layer"`
	Dummy bool    `json:"dummy"`
}

type dumpRoute struct {
	From string       `json:"from"`
	To   string       `json:"to"`
	Pts  [][2]float64 `json:"pts"`
}

func TestDumpCoords(t *testing.T) {
	for _, path := range []string{"../../scratch/deps/pibot-deps.mmd"} {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read: %v", err)
		}
		data, err := os.ReadFile("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf")
		if err != nil {
			t.Fatalf("font: %v", err)
		}
		tf, err := truetype.Parse(data)
		if err != nil {
			t.Fatalf("parse: %v", err)
		}
		p, err := layoutPipeline(string(src), tf)
		if err != nil {
			t.Fatalf("pipeline: %v", err)
		}
		type dump struct {
			Nodes []dumpNode  `json:"nodes"`
			Edges []dumpRoute `json:"edges"`
		}
		d := dump{}
		for _, n := range p.L.nodes {
			if n.dummy {
				continue
			}
			d.Nodes = append(d.Nodes, dumpNode{ID: n.id, X: n.x, Y: n.y, W: n.w, H: n.h, Layer: n.layer})
		}
		for i, r := range p.L.routes() {
			if i >= len(p.L.chains) {
				break
			}
			ch := p.L.chains[i]
			d.Edges = append(d.Edges, dumpRoute{From: ch.from, To: ch.to, Pts: r.pts})
		}
		b, _ := json.Marshal(d)
		if err := os.WriteFile("../../scratch/deps/ours-coords.json", b, 0o644); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
}
