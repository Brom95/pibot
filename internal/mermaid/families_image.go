package mermaid

import (
	"bytes"
	"math"

	"github.com/fogleman/gg"
	"github.com/golang/freetype/truetype"
)

// entImgPlace is where a body's box stands on the picture.
type entImgPlace struct {
	x, y, w, h float64
}

// renderFamilyImage paints the family picture: the bodies as boxes with their rows, the
// links between them in the kind their dialect draws, and the start and end markers for
// the state family.
func renderFamilyImage(g *entGraph, face *truetype.Font) ([]byte, error) {
	meas := gg.NewContext(1, 1)
	meas.SetFontFace(truetype.NewFace(face, &truetype.Options{Size: imageFontPx, DPI: 72}))
	rowH := float64(imageFontPx + 8)
	ps := map[string]entImgPlace{}
	maxX := 0.0
	y := float64(imageMargin)
	x := float64(imageMargin)
	rowHMax := 0.0
	count := 0
	for _, b := range g.boxes {
		if count == 3 {
			y += rowHMax + 48
			x = float64(imageMargin)
			rowHMax = 0
			count = 0
		}
		lw, _ := meas.MeasureString(b.title)
		for _, r := range b.rows {
			rw, _ := meas.MeasureString(r)
			if rw > lw {
				lw = rw
			}
		}
		w := lw + 2*imageHPad + 16
		h := float64(len(b.rows)+2) * rowH
		ps[b.id] = entImgPlace{x: x, y: y, w: w, h: h}
		x += w + 48
		if h > rowHMax {
			rowHMax = h
		}
		count++
	}
	maxX = x
	bottom := y + rowHMax + imageMargin
	ctx := gg.NewContext(int(math.Ceil(maxX+imageMargin)), int(math.Ceil(bottom)))
	ctx.Scale(imageScale, imageScale)
	ctx.SetRGB255(255, 255, 255)
	ctx.Clear()
	ctx.SetFontFace(truetype.NewFace(face, &truetype.Options{Size: imageFontPx, DPI: 72}))
	for _, l := range g.links {
		drawEntLinkImage(ctx, ps, l)
	}
	for _, b := range g.boxes {
		p := ps[b.id]
		ctx.SetRGB255(209, 224, 242)
		ctx.DrawRoundedRectangle(p.x, p.y, p.w, p.h, imageCornerR)
		ctx.Fill()
		ctx.SetRGB255(96, 110, 128)
		ctx.SetLineWidth(3)
		ctx.DrawRoundedRectangle(p.x, p.y, p.w, p.h, imageCornerR)
		ctx.Stroke()
		ctx.SetRGB255(24, 26, 30)
		ctx.DrawStringAnchored(b.title, p.x+p.w/2, p.y+rowH/2, 0.5, 0.5)
		if len(b.rows) > 0 {
			ctx.SetLineWidth(2)
			ctx.MoveTo(p.x, p.y+rowH)
			ctx.LineTo(p.x+p.w, p.y+rowH)
			ctx.Stroke()
		}
		for i, r := range b.rows {
			ctx.DrawStringAnchored(r, p.x+p.w/2, p.y+rowH*(float64(i)+1.5), 0.5, 0.5)
		}
	}
	for _, id := range g.starts {
		p := ps[id]
		ctx.SetRGB255(24, 26, 30)
		ctx.DrawCircle(p.x+p.w/2, p.y-24, 10)
		ctx.Fill()
		ctx.SetLineWidth(2)
		ctx.MoveTo(p.x+p.w/2, p.y-14)
		ctx.LineTo(p.x+p.w/2, p.y)
		ctx.Stroke()
	}
	for _, id := range g.ends {
		p := ps[id]
		ctx.SetRGB255(24, 26, 30)
		ctx.DrawCircle(p.x+p.w/2, p.y+p.h+24, 12)
		ctx.Stroke()
		ctx.DrawCircle(p.x+p.w/2, p.y+p.h+24, 6)
		ctx.Fill()
		ctx.SetLineWidth(2)
		ctx.MoveTo(p.x+p.w/2, p.y+p.h)
		ctx.LineTo(p.x+p.w/2, p.y+p.h+12)
		ctx.Stroke()
	}
	var buf bytes.Buffer
	if err := ctx.EncodePNG(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// drawEntLinkImage draws one link in the kind its dialect draws: the elbow between the
// bodies and the head, diamond or cardinality words at the ends.
func drawEntLinkImage(ctx *gg.Context, ps map[string]entImgPlace, l entLink) {
	from, ok1 := ps[l.from]
	to, ok2 := ps[l.to]
	if !ok1 || !ok2 {
		return
	}
	ctx.SetRGB255(40, 44, 52)
	ctx.SetLineWidth(imageLineW + 2)
	if l.kind == "depend" {
		ctx.SetDash(6, 6)
	}
	fcx := from.x + from.w/2
	fcy := from.y + from.h
	tcx := to.x + to.w/2
	tcy := to.y
	if from.y == to.y {
		lo, hi := from.x+from.w, to.x
		rowY := from.y + from.h/2
		if lo > hi {
			lo, hi = to.x+to.w, from.x
			rowY = from.y + from.h/2
		}
		ctx.MoveTo(lo, rowY)
		ctx.LineTo(hi, rowY)
		ctx.Stroke()
		ctx.SetDash()
		drawEntHeadImage(ctx, to, l, rowY, from)
		return
	}
	midY := (fcy + tcy) / 2
	ctx.MoveTo(fcx, fcy)
	ctx.LineTo(fcx, midY)
	ctx.LineTo(tcx, midY)
	ctx.LineTo(tcx, tcy)
	ctx.Stroke()
	ctx.SetDash()
	drawEntHeadImage(ctx, to, l, tcy, from)
	if l.kind == "rel" {
		ctx.SetRGB255(70, 76, 86)
		ctx.DrawStringAnchored(l.lcard, from.x-14, from.y+from.h/2, 1, 0.5)
		ctx.DrawStringAnchored(l.rcard, to.x+to.w+14, to.y+to.h/2, 0, 0.5)
	}
}

// drawEntHeadImage paints the head the kind draws at the receiver: the open triangle of
// inheritance, the diamonds of composition and aggregation, the plain head of the rest.
func drawEntHeadImage(ctx *gg.Context, to entImgPlace, l entLink, rowY float64, from entImgPlace) {
	dirRight := to.x > from.x
	x := to.x - 4
	if !dirRight {
		x = to.x + to.w + 4
	}
	ctx.SetRGB255(40, 44, 52)
	switch l.kind {
	case "inherit":
		ctx.MoveTo(x, rowY)
		if dirRight {
			ctx.LineTo(x-16, rowY-8)
			ctx.LineTo(x-16, rowY+8)
		} else {
			ctx.LineTo(x+16, rowY-8)
			ctx.LineTo(x+16, rowY+8)
		}
		ctx.ClosePath()
		ctx.SetLineWidth(2)
		ctx.Stroke()
	case "compose", "aggregate":
		cx := x - (16 * 0.5)
		if !dirRight {
			cx = x + (16 * 0.5)
		}
		ctx.MoveTo(cx, rowY-8)
		ctx.LineTo(cx+10, rowY)
		ctx.LineTo(cx, rowY+8)
		ctx.LineTo(cx-10, rowY)
		ctx.ClosePath()
		if l.kind == "compose" {
			ctx.Fill()
		} else {
			ctx.SetLineWidth(2)
			ctx.Stroke()
		}
	default:
		ctx.MoveTo(x, rowY)
		if dirRight {
			ctx.LineTo(x-14, rowY-7)
			ctx.LineTo(x-14, rowY+7)
		} else {
			ctx.LineTo(x+14, rowY-7)
			ctx.LineTo(x+14, rowY+7)
		}
		ctx.ClosePath()
		ctx.Fill()
	}
}
