//go:build images

package mermaid

import (
	"fmt"
	"math"
	"os"
	"testing"

	gg "github.com/fogleman/gg"
	"github.com/golang/freetype/truetype"
)

// TestSideVis paints the deps diagram with the side family's ribbons in red, so the eye
// can see exactly what the side family changed and by how much: the count prints too.
func TestSideVis(t *testing.T) {
	fontData, err := os.ReadFile("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf")
	if err != nil {
		t.Skipf("no test font: %v", err)
	}
	tf, err := truetype.Parse(fontData)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	src, err := os.ReadFile("../../scratch/deps/pibot-deps.mmd")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	p, err := layoutPipeline(string(src), tf)
	if err != nil {
		t.Fatalf("layout: %v", err)
	}
	fmt.Printf("SIDES %d of %d routes\n", len(p.L.sideIdx), len(p.routes))

	gLo, gHi, gTop, gBot := 1e9, -1e9, 1e9, -1e9
	for _, n := range p.L.nodes {
		if n.dummy {
			continue
		}
		if n.x-n.w/2 < gLo {
			gLo = n.x - n.w/2
		}
		if n.x+n.w/2 > gHi {
			gHi = n.x + n.w/2
		}
		if n.y < gTop {
			gTop = n.y
		}
		if n.y+n.h > gBot {
			gBot = n.y + n.h
		}
	}
	W, H := int(gHi-gLo)+120, int(gBot-gTop)+120
	ox, oy := 60-gLo, 60-gTop
	ctx := gg.NewContext(W, H)
	ctx.SetRGB(1, 1, 1)
	ctx.Clear()
	ctx.SetFontFace(truetype.NewFace(tf, &truetype.Options{Size: 14, DPI: 72}))
	for _, n := range p.L.nodes {
		if n.dummy {
			continue
		}
		ctx.SetRGB(0.15, 0.15, 0.15)
		bx, by, bw, bh := n.x-n.w/2+ox, n.y+oy, n.w, n.h
		ctx.MoveTo(bx, by)
		ctx.LineTo(bx+bw, by)
		ctx.LineTo(bx+bw, by+bh)
		ctx.LineTo(bx, by+bh)
		ctx.ClosePath()
		ctx.Stroke()
		ctx.DrawStringAnchored(n.id, n.x+ox, n.y+n.h/2+oy, 0.5, 0.5)
	}
	for i, r := range p.routes {
		if len(r.pts) < 2 {
			continue
		}
		if p.L.sideIdx[i] {
			ctx.SetRGB(0.85, 0.1, 0.1)
		} else {
			ctx.SetRGB(0.45, 0.45, 0.45)
		}
		ctx.SetLineWidth(2)
		ctx.MoveTo(r.pts[0][0]+ox, r.pts[0][1]+oy)
		for _, pt := range r.pts[1:] {
			ctx.LineTo(pt[0]+ox, pt[1]+oy)
		}
		ctx.Stroke()
		end := r.pts[len(r.pts)-1]
		prev := r.pts[len(r.pts)-2]
		dx, dy := end[0]-prev[0], end[1]-prev[1]
		ln := dx*dx + dy*dy
		if ln > 0 {
			s := 10.0 / math.Sqrt(ln)
			dx, dy = dx*s, dy*s
			px, py := -dy/2, dx/2
			ctx.MoveTo(end[0]+ox, end[1]+oy)
			ctx.LineTo(end[0]-dx+px+ox, end[1]-dy+py+oy)
			ctx.LineTo(end[0]-dx-px+ox, end[1]-dy-py+oy)
			ctx.Fill()
		}
	}
	if err := ctx.SavePNG("../../scratch/deps/pibot-deps-sidevis.png"); err != nil {
		t.Fatalf("save: %v", err)
	}
}
