//go:build images

package mermaid

import (
	"fmt"
	"os"
	"testing"

	"github.com/golang/freetype/truetype"
)

// TestAppVis prints the ride of the app->contract chain and its neighbours, so the
// convoluted stand the reader sees can be read point by point.
func TestAppVis(t *testing.T) {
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
	for i, ch := range p.L.chains {
		if ch.from != "app" && ch.to != "contract" {
			continue
		}
		side := p.L.sideIdx[i]
		fmt.Printf("RIDE %s->%s side=%v\n", ch.from, ch.to, side)
		for _, pt := range p.routes[i].pts {
			fmt.Printf("  %.0f,%.0f\n", pt[0], pt[1])
		}
	}
	for _, n := range p.L.nodes {
		if n.id == "app" || n.id == "contract" {
			fmt.Printf("BOX %s x=%.0f y=%.0f w=%.0f h=%.0f lay=%d\n", n.id, n.x, n.y, n.w, n.h, n.layer)
		}
	}
}
