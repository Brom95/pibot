// dagreview paints the original dagre engine's stand of a graph and counts the
// crossings of its edges, so the reader's question "how would the copy look" answers
// with a picture and a measure instead of a claim.
package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"

	gg "github.com/fogleman/gg"
	"github.com/golang/freetype/truetype"
)

type node struct {
	ID string  `json:"id"`
	X  float64 `json:"x"`
	Y  float64 `json:"y"`
	W  float64 `json:"w"`
	H  float64 `json:"h"`
}

type stand struct {
	Nodes []node      `json:"nodes"`
	Edges [][2]string `json:"edges"`
}

func main() {
	raw, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var s stand
	if err := json.Unmarshal(raw, &s); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fontData, err := os.ReadFile("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	face, err := truetype.Parse(fontData)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	maxX, maxY := 0.0, 0.0
	for _, n := range s.Nodes {
		if n.X+n.W/2 > maxX {
			maxX = n.X + n.W/2
		}
		if n.Y+n.H/2 > maxY {
			maxY = n.Y + n.H/2
		}
	}
	ctx := gg.NewContext(int(maxX)+60, int(maxY)+60)
	ctx.SetRGB255(255, 255, 255)
	ctx.Clear()
	ctx.SetFontFace(truetype.NewFace(face, &truetype.Options{Size: 15, DPI: 72}))
	byID := map[string]node{}
	for _, n := range s.Nodes {
		byID[n.ID] = n
	}
	// edges first, straight between the stands: dagre's order and ranks are what this
	// picture measures, and a straight line between two boxes reads that order plainly
	cross := 0
	var lines [][2][2]float64
	for _, e := range s.Edges {
		a, b := byID[e[0]], byID[e[1]]
		lines = append(lines, [2][2]float64{{a.X, a.Y}, {b.X, b.Y}})
	}
	for i := range lines {
		for j := i + 1; j < len(lines); j++ {
			if segHit(lines[i], lines[j]) {
				cross++
			}
		}
	}
	ctx.SetRGB255(40, 44, 52)
	ctx.SetLineWidth(2)
	for _, l := range lines {
		ctx.MoveTo(l[0][0]+30, l[0][1]+30)
		ctx.LineTo(l[1][0]+30, l[1][1]+30)
	}
	ctx.Stroke()
	for _, n := range s.Nodes {
		cx, cy := n.X+30, n.Y+30
		ctx.SetRGB255(235, 238, 244)
		ctx.DrawRectangle(cx-n.W/2, cy-n.H/2, n.W, n.H)
		ctx.Fill()
		ctx.SetRGB255(40, 44, 52)
		ctx.SetLineWidth(2)
		ctx.DrawRectangle(cx-n.W/2, cy-n.H/2, n.W, n.H)
		ctx.Stroke()
		ctx.SetRGB255(24, 26, 30)
		ctx.DrawStringAnchored(n.ID, cx, cy, 0.5, 0.5)
	}
	out := os.Args[2]
	f, err := os.Create(out)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer f.Close()
	img := image.NewRGBA(ctx.Image().Bounds())
	_ = img
	if err := png.Encode(f, ctx.Image()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("DAGRE %s crossings=%d size=%dx%d\n", os.Args[1], cross, int(maxX)+60, int(maxY)+60)
}

func segHit(a, b [2][2]float64) bool {
	r := [2]float64{a[1][0] - a[0][0], a[1][1] - a[0][1]}
	s := [2]float64{b[1][0] - b[0][0], b[1][1] - b[0][1]}
	den := r[0]*s[1] - r[1]*s[0]
	if math.Abs(den) < 1e-12 {
		return false
	}
	t := ((b[0][0]-a[0][0])*s[1] - (b[0][1]-a[0][1])*s[0]) / den
	u := ((b[0][0]-a[0][0])*r[1] - (b[0][1]-a[0][1])*r[0]) / den
	return t > 0.02 && t < 0.98 && u > 0.02 && u < 0.98
}
