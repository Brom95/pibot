package mermaid

import (
	"bytes"
	"fmt"
	"math"

	"github.com/fogleman/gg"
	"github.com/golang/freetype/truetype"
)

// renderGanttImage paints the gantt: the title, the sections with their tasks as bars
// over the time axis, and the axis itself beneath with its ends.
func renderGanttImage(g *ganttGraph, face *truetype.Font) ([]byte, error) {
	nameW := 0.0
	meas := gg.NewContext(1, 1)
	meas.SetFontFace(truetype.NewFace(face, &truetype.Options{Size: imageFontPx, DPI: 72}))
	for _, s := range g.sections {
		for _, t := range s.tasks {
			w, _ := meas.MeasureString(t.name)
			if w > nameW {
				nameW = w
			}
		}
	}
	rowH := float64(imageFontPx + 14)
	secH := rowH + 10
	barsW := 480.0
	left := float64(imageMargin) + nameW + 32
	span := math.Max(g.maxEnd-g.minStart, 1)
	height := float64(imageMargin)
	if g.title != "" {
		height += secH
	}
	for _, s := range g.sections {
		if s.title != "" {
			height += secH
		}
		height += float64(len(s.tasks)) * rowH
	}
	height += rowH + imageMargin
	ctx := gg.NewContext(int(math.Ceil(left+barsW+imageMargin)), int(math.Ceil(height)))
	ctx.Scale(imageScale, imageScale)
	ctx.SetRGB255(255, 255, 255)
	ctx.Clear()
	ctx.SetFontFace(truetype.NewFace(face, &truetype.Options{Size: imageFontPx, DPI: 72}))
	y := float64(imageMargin)
	cw := float64(ctx.Width()) / imageScale
	if g.title != "" {
		ctx.SetRGB255(24, 26, 30)
		ctx.DrawStringAnchored(g.title, cw/2, y+rowH/2, 0.5, 0.5)
		y += secH
	}
	for _, s := range g.sections {
		if s.title != "" {
			ctx.SetRGB255(70, 76, 86)
			ctx.DrawStringAnchored(s.title, float64(imageMargin), y+rowH/2, 0, 0.5)
			y += secH
		}
		for _, t := range s.tasks {
			from := left + (t.start-g.minStart)/span*barsW
			w := math.Max(t.dur/span*barsW, 6)
			ctx.SetRGB255(120, 160, 205)
			ctx.DrawRoundedRectangle(from, y+4, w, rowH-10, 6)
			ctx.Fill()
			ctx.SetRGB255(24, 26, 30)
			ctx.DrawStringAnchored(t.name, float64(imageMargin), y+rowH/2, 0, 0.5)
			y += rowH
		}
	}
	// the axis beneath with its ends
	ctx.SetRGB255(96, 110, 128)
	ctx.SetLineWidth(2)
	ctx.MoveTo(left, y+rowH/2)
	ctx.LineTo(left+barsW, y+rowH/2)
	ctx.Stroke()
	ctx.SetRGB255(70, 76, 86)
	ctx.DrawStringAnchored(fmt.Sprint(int(g.minStart)), left, y+rowH, 0, 0)
	ctx.DrawStringAnchored(fmt.Sprint(int(g.maxEnd)), left+barsW, y+rowH, 1, 0)
	var buf bytes.Buffer
	if err := ctx.EncodePNG(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// renderPieImage paints the pie: one circle divided by the shares, each slice its own
// colour, the labels carried beneath the circle with their percentages.
func renderPieImage(g *pieGraph, face *truetype.Font) ([]byte, error) {
	r := 160.0
	legendH := float64(len(g.slices)) * (imageFontPx + 10)
	size := r*2 + 80
	ctx := gg.NewContext(int(size), int(size+legendH+60))
	ctx.Scale(imageScale, imageScale)
	ctx.SetRGB255(255, 255, 255)
	ctx.Clear()
	ctx.SetFontFace(truetype.NewFace(face, &truetype.Options{Size: imageFontPx, DPI: 72}))
	cx, cy := size/2, r+40
	a := -math.Pi / 2
	hues := [][3]float64{
		{0.42, 0.62, 0.82}, {0.85, 0.55, 0.42}, {0.55, 0.75, 0.50},
		{0.80, 0.70, 0.40}, {0.65, 0.55, 0.80}, {0.45, 0.75, 0.75},
	}
	for i, s := range g.slices {
		sweep := s.value / g.total * 2 * math.Pi
		hue := hues[i%len(hues)]
		ctx.SetRGB(hue[0], hue[1], hue[2])
		ctx.MoveTo(cx, cy)
		for k := 0; k <= 48; k++ {
			ang := a + sweep*float64(k)/48
			ctx.LineTo(cx+r*math.Cos(ang), cy+r*math.Sin(ang))
		}
		ctx.LineTo(cx, cy)
		ctx.ClosePath()
		ctx.Fill()
		a += sweep
	}
	y := size + 10
	for i, s := range g.slices {
		hue := hues[i%len(hues)]
		ctx.SetRGB(hue[0], hue[1], hue[2])
		ctx.DrawRectangle(20, y+4, 18, 18)
		ctx.Fill()
		ctx.SetRGB255(24, 26, 30)
		ctx.DrawStringAnchored(fmt.Sprintf("%s %4.0f%%", s.label, s.value/g.total*100), 48, y+13, 0, 0.5)
		y += imageFontPx + 10
	}
	var buf bytes.Buffer
	if err := ctx.EncodePNG(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
