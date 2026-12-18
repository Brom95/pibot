package mermaid

import (
	"bytes"
	"math"

	"github.com/fogleman/gg"
	"github.com/golang/freetype/truetype"
)

// seqPlace is where a participant's box stands on the picture.
type seqPlace struct {
	x float64
	w float64
}

// renderSeqImage paints the sequence picture: the participants as boxes in the top band,
// their lifelines falling beneath them as dashes, the messages as arrows with heads at
// the receivers and their words above the rides, and the notes as framed boxes over the
// lifelines they name.
func renderSeqImage(g *seqGraph, face *truetype.Font) ([]byte, error) {
	meas := gg.NewContext(1, 1)
	meas.SetFontFace(truetype.NewFace(face, &truetype.Options{Size: imageFontPx, DPI: 72}))
	xs := map[string]seqPlace{}
	cursor := float64(imageMargin)
	actorH := float64(imageFontPx + 2*imageVPad)
	maxX := 0.0
	for _, a := range g.actors {
		lw, _ := meas.MeasureString(a.label)
		w := lw + 2*imageHPad
		x := cursor + w/2
		xs[a.id] = seqPlace{x: x, w: w}
		cursor = x + w/2 + 48
		if x+w/2 > maxX {
			maxX = x + w/2
		}
	}
	y := float64(imageMargin) + actorH + 34
	type row struct {
		ev seqEvent
		y  float64
		h  float64
	}
	rows := make([]row, 0, len(g.events))
	for _, ev := range g.events {
		if ev.isNote {
			h := float64(imageFontPx + 2*imageVPad)
			rows = append(rows, row{ev: ev, y: y, h: h})
			y += h + 22
			continue
		}
		rows = append(rows, row{ev: ev, y: y, h: 0})
		y += 46
		if ev.msg.self {
			y += 26
		}
	}
	bottom := y + imageMargin
	ctx := gg.NewContext(int(math.Ceil(maxX+imageMargin)), int(math.Ceil(bottom)))
	ctx.Scale(imageScale, imageScale)
	ctx.SetRGB255(255, 255, 255)
	ctx.Clear()
	ctx.SetFontFace(truetype.NewFace(face, &truetype.Options{Size: imageFontPx, DPI: 72}))
	// the lifelines first, so the boxes and arrows paint over them
	ctx.SetRGB255(150, 156, 166)
	ctx.SetLineWidth(2)
	ctx.SetDash(6, 6)
	for _, a := range g.actors {
		p := xs[a.id]
		ctx.MoveTo(p.x, float64(imageMargin)+actorH)
		ctx.LineTo(p.x, bottom-imageMargin)
		ctx.Stroke()
	}
	ctx.SetDash()
	for _, r := range rows {
		if r.ev.isNote {
			drawSeqNoteImage(ctx, xs, r.ev.note, r.y, r.h)
			continue
		}
		drawSeqMsgImage(ctx, xs, r.ev.msg, r.y)
	}
	for _, a := range g.actors {
		p := xs[a.id]
		ctx.SetRGB255(209, 224, 242)
		ctx.DrawRoundedRectangle(p.x-p.w/2, float64(imageMargin), p.w, actorH, imageCornerR)
		ctx.Fill()
		ctx.SetRGB255(96, 110, 128)
		ctx.SetLineWidth(3)
		ctx.DrawRoundedRectangle(p.x-p.w/2, float64(imageMargin), p.w, actorH, imageCornerR)
		ctx.Stroke()
		ctx.SetRGB255(24, 26, 30)
		ctx.DrawStringAnchored(a.label, p.x, float64(imageMargin)+actorH/2, 0.5, 0.5)
	}
	var buf bytes.Buffer
	if err := ctx.EncodePNG(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// drawSeqMsgImage paints one message arrow with its head at the receiver and the word
// above the ride; a self message loops beside its own lifeline.
func drawSeqMsgImage(ctx *gg.Context, xs map[string]seqPlace, m seqMsg, y float64) {
	from := xs[m.from]
	to := xs[m.to]
	ctx.SetRGB255(40, 44, 52)
	ctx.SetLineWidth(imageLineW + 2)
	if m.dotted {
		ctx.SetDash(6, 6)
	}
	head := 12.0
	if m.self {
		ctx.MoveTo(from.x, y)
		ctx.LineTo(from.x+52, y)
		ctx.LineTo(from.x+52, y+26)
		ctx.LineTo(from.x+head, y+26)
		ctx.Stroke()
		ctx.SetDash()
		drawSeqHead(ctx, from.x+head-2, y+26, -1)
		ctx.SetRGB255(70, 76, 86)
		ctx.DrawStringAnchored(m.label, from.x+60, y-14, 0, 0.5)
		return
	}
	if to.x > from.x {
		ctx.MoveTo(from.x, y)
		ctx.LineTo(to.x-head, y)
		ctx.Stroke()
		ctx.SetDash()
		drawSeqHead(ctx, to.x-2, y, 1)
		ctx.SetRGB255(70, 76, 86)
		ctx.DrawStringAnchored(m.label, (from.x+to.x)/2, y-14, 0.5, 0.5)
		return
	}
	ctx.MoveTo(from.x, y)
	ctx.LineTo(to.x+head, y)
	ctx.Stroke()
	ctx.SetDash()
	drawSeqHead(ctx, to.x+2, y, -1)
	ctx.SetRGB255(70, 76, 86)
	ctx.DrawStringAnchored(m.label, (from.x+to.x)/2, y-14, 0.5, 0.5)
}

// drawSeqHead paints the arrowhead triangle at a lifeline, pointing left or right.
func drawSeqHead(ctx *gg.Context, x, y float64, dir float64) {
	ctx.MoveTo(x, y)
	ctx.LineTo(x-12*dir, y-7)
	ctx.LineTo(x-12*dir, y+7)
	ctx.ClosePath()
	ctx.Fill()
}

// drawSeqNoteImage paints one note as a framed box over the lifelines it names.
func drawSeqNoteImage(ctx *gg.Context, xs map[string]seqPlace, n seqNote, y, h float64) {
	minX := math.MaxFloat64
	maxX := -math.MaxFloat64
	for i, id := range n.actors {
		p := xs[id]
		if i == 0 || p.x-24 < minX {
			minX = p.x - 24
		}
		if i == 0 || p.x+24 > maxX {
			maxX = p.x + 24
		}
	}
	tw, _ := ctx.MeasureString(n.text)
	if maxX-minX < tw+32 {
		mid := (minX + maxX) / 2
		minX = mid - (tw+32)/2
		maxX = mid + (tw+32)/2
	}
	ctx.SetRGB255(250, 246, 224)
	ctx.DrawRoundedRectangle(minX, y-h/2, maxX-minX, h, imageCornerR)
	ctx.Fill()
	ctx.SetRGB255(190, 178, 120)
	ctx.SetLineWidth(2)
	ctx.DrawRoundedRectangle(minX, y-h/2, maxX-minX, h, imageCornerR)
	ctx.Stroke()
	ctx.SetRGB255(60, 56, 30)
	ctx.DrawStringAnchored(n.text, (minX+maxX)/2, y, 0.5, 0.5)
}
