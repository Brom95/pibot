//go:build images

package mermaid

import (
	"os"
	"testing"

	"github.com/golang/freetype/truetype"
)

func TestDumpTrembleRoute(t *testing.T) {
	fontData, err := os.ReadFile("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf")
	if err != nil {
		t.Skipf("no test font: %v", err)
	}
	tf, err := truetype.Parse(fontData)
	if err != nil {
		t.Fatalf("font: %v", err)
	}
	src, err := os.ReadFile("../../scratch/cyclefix/love-cycles.mmd")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	p, err := layoutPipeline(string(src), tf)
	if err != nil {
		t.Fatalf("layout: %v", err)
	}
	for i, ch := range p.L.chains {
		if ch.from != "Tremble" || ch.to != "Realise" {
			continue
		}
		s, g := p.L.byID[ch.ids[0]], p.L.byID[ch.ids[len(ch.ids)-1]]
		t.Logf("chain back=%v ids=%v srcLayer=%d tgtLayer=%d src=(%.0f,%.0f) tgt=(%.0f,%.0f)", ch.back, ch.ids, s.layer, g.layer, s.x, s.y, g.x, g.y)
		if i < len(p.routes) {
			for _, q := range p.routes[i].pts {
				t.Logf("pt %.1f %.1f", q[0], q[1])
			}
		}
	}
	for i := range p.routes {
		if i >= len(p.L.chains) || !p.L.chains[i].back {
			continue
		}
		ch := p.L.chains[i]
		f, l := p.routes[i].pts[0], p.routes[i].pts[len(p.routes[i].pts)-1]
		s, g := p.L.byID[ch.from], p.L.byID[ch.to]
		t.Logf("back %s(%d,%.0f,%.0f)->%s(%d,%.0f,%.0f) first(%.0f,%.0f) last(%.0f,%.0f)", ch.from, s.layer, s.x, s.y, ch.to, g.layer, g.x, g.y, f[0], f[1], l[0], l[1])
	}
	for _, n := range p.L.nodes {
		if n.id == "Heart" || n.id == "Invite" || n.id == "Write" || n.id == "Tremble" || n.id == "Realise" {
			t.Logf("node %s layer=%d x=%.0f y=%.0f w=%.0f h=%.0f", n.id, n.layer, n.x, n.y, n.w, n.h)
		}
	}
}
