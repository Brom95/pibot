//go:build images

package mermaid

import (
	"os"
	"testing"

	"github.com/golang/freetype/truetype"
)

// TestMergeMeasure counts the ride pairs that stand apart by less than the corridor
// room without crossing: those are the trunks the eye reads as one ribbon.
func TestMergeMeasure(t *testing.T) {
	fontData, err := os.ReadFile("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf")
	if err != nil {
		t.Skipf("no test font: %v", err)
	}
	tf, err := truetype.Parse(fontData)
	if err != nil {
		t.Fatalf("font: %v", err)
	}
	for _, f := range []struct{ name, path string }{
		{"love", "../../scratch/cyclefix/love-cycles.mmd"},
		{"deps", "../../scratch/deps/pibot-deps.mmd"},
	} {
		src, err := os.ReadFile(f.path)
		if err != nil {
			t.Fatalf("read %s: %v", f.name, err)
		}
		p, err := layoutPipeline(string(src), tf)
		if err != nil {
			t.Fatalf("layout %s: %v", f.name, err)
		}
		merges, worst := 0, 1e9
		for i := range p.routes {
			for j := i + 1; j < len(p.routes); j++ {
				if polyStrictCross(p.routes[i].pts, p.routes[j].pts) != 0 {
					continue
				}
				if d := polyMinTouch(p.routes[i].pts, p.routes[j].pts); d < 36 && d >= 2 {
					merges++
					if d < worst {
						worst = d
					}
					if d < 10 && i < len(p.L.chains) && j < len(p.L.chains) {
						t.Logf("WELD %s: %s->%s with %s->%s at %.0f", f.name, p.L.chains[i].from, p.L.chains[i].to, p.L.chains[j].from, p.L.chains[j].to, d)
					}
				}
			}
		}
		t.Logf("MERGE %s pairs=%d nearest=%.0f", f.name, merges, worst)
	}
}
