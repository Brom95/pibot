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
	data, _ := os.ReadFile("/media/brom/storage/Projects/personal/pibot_project/pibot/scratch/cyclefix/love-cycles.mmd")
	fontData, _ := os.ReadFile("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf")
	tf, _ := truetype.Parse(fontData)
	pngData, err := mermaid.RenderImage(string(data), tf)
	if err != nil {
		fmt.Fprintln(os.Stderr, "render:", err)
		os.Exit(1)
	}
	img, _, err := image.Decode(bytes.NewReader(pngData))
	if err != nil {
		fmt.Fprintln(os.Stderr, "decode:", err)
		os.Exit(1)
	}
	b := img.Bounds()
	fmt.Printf("size %dx%d\n", b.Dx(), b.Dy())
	// vertical dark runs of 100px or more, reported per column
	for x := b.Min.X; x < b.Max.X; x++ {
		run, start := 0, -1
		for y := b.Min.Y; y < b.Max.Y; y++ {
			r0, g0, bl0, _ := img.At(x, y).RGBA()
			if (int(r0)+int(g0)+int(bl0))/3/257 < 128 {
				if run == 0 {
					start = y
				}
				run++
			} else {
				if run >= 300 {
					fmt.Printf("lane col %d rows %d..%d (run %d)\n", x, start, start+run-1, run)
				}
				run = 0
			}
		}
		if run >= 300 {
			fmt.Printf("lane col %d rows %d..%d (run %d)\n", x, start, start+run-1, run)
		}
	}
}
