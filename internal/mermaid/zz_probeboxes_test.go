//go:build images

package mermaid

import (
	"os"
	"testing"

	"github.com/golang/freetype/truetype"
)

// TestProbeBoxes lists route segments that pass through real boxes.
func TestProbeBoxes(t *testing.T) {
	for _, path := range []string{"../../scratch/deps/pibot-deps.mmd"} {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read: %v", err)
		}
		data, err := os.ReadFile("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf")
		if err != nil {
			t.Fatalf("font: %v", err)
		}
		face, err := truetype.Parse(data)
		if err != nil {
			t.Fatalf("font: %v", err)
		}
		p, err := layoutPipeline(string(src), face)
		if err != nil {
			t.Fatalf("pipeline: %v", err)
		}
		for i, r := range p.routes {
			if i >= len(p.L.chains) {
				break
			}
			ch := p.L.chains[i]
			for _, n := range p.L.nodes {
				if n.dummy {
					continue
				}
				rc := geomRect{x0: n.x - n.w/2 - 20, y0: n.y - n.h/2 - 20, x1: n.x + n.w/2 + 20, y1: n.y + n.h/2 + 20}
				rf := geomRect{x0: n.x - n.w/2 - 14, y0: n.y - n.h/2 - 14, x1: n.x + n.w/2 + 14, y1: n.y + n.h/2 + 14}
				for k := 0; k+1 < len(r.pts); k++ {
					a, b := r.pts[k], r.pts[k+1]
					if nearBox(a, n) || nearBox(b, n) {
						continue
					}
					// an arrow meeting the face from straight above or beside is not a
					// graze: when one end stands within 14 of the face and over the
					// face span, the segment is the legitimate entry itself
					inFace := func(p [2]float64) bool {
						return p[0] > rf.x0 && p[0] < rf.x1 && p[1] > rf.y0 && p[1] < rf.y1
					}
					if (inFace(a) && !segHitsRect(a, b, geomRect{x0: n.x - n.w/2, y0: n.y - n.h/2, x1: n.x + n.w/2, y1: n.y + n.h/2})) ||
						(inFace(b) && !segHitsRect(a, b, geomRect{x0: n.x - n.w/2, y0: n.y - n.h/2, x1: n.x + n.w/2, y1: n.y + n.h/2})) {
						continue
					}
					if segHitsRect(a, b, rc) {
						t.Logf("THROUGH %s->%s via %s seg %d (%.0f,%.0f)-(%.0f,%.0f)", ch.from, ch.to, n.id, k, a[0], a[1], b[0], b[1])
					}
				}
			}
		}
	}
}

func nearBox(p [2]float64, n *lNode) bool {
	return p[0] > n.x-n.w/2-2 && p[0] < n.x+n.w/2+2 && p[1] > n.y-n.h/2-2 && p[1] < n.y+n.h/2+2
}
