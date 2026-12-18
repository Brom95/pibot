package main

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png"
	"os"

	"github.com/brom/pibot/internal/mermaid"
	"github.com/golang/freetype/truetype"
)

func main() {
	data, err := os.ReadFile("/media/brom/storage/Projects/personal/pibot_project/pibot/scratch/cyclefix/love-cycles.mmd")
	if err != nil {
		die("read", err)
	}
	fontData, err := os.ReadFile("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf")
	if err != nil {
		die("font", err)
	}
	tf, err := truetype.Parse(fontData)
	if err != nil {
		die("parse", err)
	}
	pngData, err := mermaid.RenderImage(string(data), tf)
	if err != nil {
		die("render", err)
	}
	if err := os.WriteFile("/media/brom/storage/Projects/personal/pibot_project/pibot/scratch/cyclefix/love-cycles.png", pngData, 0o644); err != nil {
		die("write", err)
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(pngData))
	if err != nil {
		die("decode", err)
	}
	fmt.Printf("png: %dx%d, %d bytes\n", cfg.Width, cfg.Height, len(pngData))
	img, _, err := image.Decode(bytes.NewReader(pngData))
	if err != nil {
		die("decode", err)
	}
	scan(img, "green", 56, 115, 56)
	scan(img, "blue", 51, 89, 158)
}

func die(what string, err error) {
	fmt.Fprintln(os.Stderr, what+":", err)
	os.Exit(1)
}

// scan reports how many pixels carry a frame's stroke hue and the box they span, so nested
// frames can be checked for presence and nesting without seeing the picture.
func scan(img image.Image, name string, rr, gg2, bb int) {
	b := img.Bounds()
	count := 0
	minX, minY, maxX, maxY := b.Dx(), b.Dy(), 0, 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			cr, cg, cb, _ := img.At(x, y).RGBA()
			if abs(int(cr/257)-rr) <= 24 && abs(int(cg/257)-gg2) <= 24 && abs(int(cb/257)-bb) <= 24 {
				count++
				minX, maxX = minInt(minX, x), maxInt(maxX, x)
				minY, maxY = minInt(minY, y), maxInt(maxY, y)
			}
		}
	}
	fmt.Printf("%s: %d px, box %d..%d x %d..%d\n", name, count, minX, maxX, minY, maxY)
	for start := 0; start < b.Dy(); start += 400 {
		n := 0
		for y := start; y < start+400 && y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				cr, cg, cb, _ := img.At(x, y).RGBA()
				if abs(int(cr/257)-rr) <= 24 && abs(int(cg/257)-gg2) <= 24 && abs(int(cb/257)-bb) <= 24 {
					n++
				}
			}
		}
		if n > 0 {
			fmt.Printf("  y %4d..%4d: %d\n", start, start+400, n)
		}
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
