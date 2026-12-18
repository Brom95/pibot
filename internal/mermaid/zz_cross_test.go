//go:build images

package mermaid

import (
	"fmt"
	"os"
	"testing"

	"github.com/golang/freetype/truetype"
)

func TestProbeCross(t *testing.T) {
	for _, path := range []string{"../../scratch/cyclefix/love-cycles.mmd", "../../scratch/deps/pibot-deps.mmd"} {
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
		touches := 0
		for i, r := range p.L.routes() {
			for _, n := range p.L.nodes {
				if n.dummy {
					continue
				}
				ends := [2][2]float64{r.pts[0], r.pts[len(r.pts)-1]}
				skip := false
				for _, e := range ends {
					if n.x-n.w/2-2 <= e[0] && e[0] <= n.x+n.w/2+2 && n.y-2 <= e[1] && e[1] <= n.y+n.h+2 {
						skip = true
					}
				}
				if skip {
					continue
				}
				rect := [][2]float64{{n.x - n.w/2, n.y}, {n.x + n.w/2, n.y}, {n.x + n.w/2, n.y + n.h}, {n.x - n.w/2, n.y + n.h}, {n.x - n.w/2, n.y}}
				if polyMinTouch(r.pts, rect) < 2 {
					touches++
				}
			}
			_ = i
		}
		fmt.Printf("CROSS %s crossings=%d touches=%d\n", path, p.L.countRouteCrossings(), touches)
	}
}
