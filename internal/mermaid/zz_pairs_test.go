//go:build images

package mermaid

import (
	"os"
	"testing"

	"github.com/golang/freetype/truetype"
)

func TestProbePairs(t *testing.T) {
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
		rs := p.L.routes()
		for i := range rs {
			for j := i + 1; j < len(rs); j++ {
				n := 0
				for a := 0; a+1 < len(rs[i].pts); a++ {
					for b := 0; b+1 < len(rs[j].pts); b++ {
						if segsCross(rs[i].pts[a], rs[i].pts[a+1], rs[j].pts[b], rs[j].pts[b+1]) {
							n++
						}
					}
				}
				if n > 0 {
					fi, ti := "", ""
					if i < len(p.L.chains) {
						fi = p.L.chains[i].from + "->" + p.L.chains[i].to
					}
					if j < len(p.L.chains) {
						ti = p.L.chains[j].from + "->" + p.L.chains[j].to
					}
					t.Logf("PAIR %s x %s = %d", fi, ti, n)
				}
			}
		}
	}
}
