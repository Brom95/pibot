package telegram

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"strings"

	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// diagramFontSize is the point size the diagram's lines are laid over, and diagramMargin
// the blank border around them, so a picture is not cut at its first and last glyph.
const (
	diagramFontSize = 28
	diagramMargin   = 20
)

// diagramFontCandidates are the monospace fonts the renderer lays the diagram's lines
// over, in the order it tries them; the first the machine carries wins. They carry the
// box-drawing glyphs and the Cyrillic the diagrams are written in.
// mermaidFontCandidates are the fonts the mermaid renderer lays its own picture over,
// in the order it tries them: the proportional face the quality gate measures with, so
// the picture the reader receives is the picture the gate and the probes measure.
var mermaidFontCandidates = []string{
	"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
	"/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf",
	"/usr/share/fonts/truetype/noto/NotoSans-Regular.ttf",
}

func mermaidDiagramFont() (*truetype.Font, error) {
	tf, err := diagramFontFrom(mermaidFontCandidates)
	if err == nil {
		return tf, nil
	}
	return diagramFontFrom(diagramFontCandidates)
}

func diagramFontFrom(cands []string) (*truetype.Font, error) {
	for _, cand := range cands {
		data, err := os.ReadFile(cand)
		if err != nil {
			continue
		}
		tf, err := truetype.Parse(data)
		if err != nil {
			continue
		}
		return tf, nil
	}
	return nil, fmt.Errorf("no diagram font among %v", cands)
}

var diagramFontCandidates = []string{
	"/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf",
	"/usr/share/fonts/truetype/noto/NotoSansMono-Regular.ttf",
	"/usr/share/fonts/truetype/liberation/LiberationMono-Regular.ttf",
}

// renderDiagramToPNG renders the text of an ASCII diagram into a PNG over a monospace
// font, drawn in Go with no external interpreter: the lines are laid over the first
// monospace font the machine carries, the width follows the widest line so a wide diagram
// comes out wide and a narrow one narrow, and the bytes are a PNG the photo pipeline
// uploads to a file_id. It answers an error when no candidate font is present or the
// picture cannot be encoded, so the caller falls back to standing the diagram as text.
func renderDiagramToPNG(_ context.Context, text string) ([]byte, error) {
	lines := strings.Split(text, "\n")
	for len(lines) > 1 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) == 0 {
		lines = []string{""}
	}
	face, err := diagramFace()
	if err != nil {
		return nil, err
	}
	metrics := face.Metrics()
	ascent := int(metrics.Ascent.Round())
	lineH := int(metrics.Height.Round())
	if lineH <= ascent {
		lineH = ascent + int(metrics.Descent.Round())
	}
	widest := 0
	for _, l := range lines {
		if w := font.MeasureString(face, l).Ceil(); w > widest {
			widest = w
		}
	}
	width := widest + 2*diagramMargin
	height := lineH*len(lines) + 2*diagramMargin
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for i := range img.Pix {
		img.Pix[i] = 0xFF
	}
	d := &font.Drawer{Dst: img, Face: face, Src: image.NewUniform(color.Black)}
	y := diagramMargin
	for _, l := range lines {
		d.Dot = fixed.P(diagramMargin, y+ascent)
		d.DrawString(l)
		y += lineH
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// diagramFont answers the parsed monospace font the machine carries first, so a caller
// can size it itself - the mermaid renderer draws its own picture at its own point size.
// It errors when none of the candidates is present or parseable.
func diagramFont() (*truetype.Font, error) {
	return diagramFontFrom(diagramFontCandidates)
}

// diagramFace answers the face of the first monospace font the machine carries at the
// diagram's size. It errors when none of the candidates is present or parseable, so the
// caller falls back to standing the diagram as text.
func diagramFace() (font.Face, error) {
	tf, err := diagramFont()
	if err != nil {
		return nil, err
	}
	return truetype.NewFace(tf, &truetype.Options{Size: diagramFontSize, DPI: 72}), nil
}
