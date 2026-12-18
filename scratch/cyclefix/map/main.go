package main

import (
	"fmt"
	"image"
	_ "image/png"
	"os"
)

func main() {
	f, err := os.Open("/media/brom/storage/Projects/personal/pibot_project/pibot/scratch/cyclefix/love-cycles.png")
	if err != nil {
		panic(err)
	}
	img, _, err := image.Decode(f)
	if err != nil {
		panic(err)
	}
	b := img.Bounds()
	cols, rows := 120, 46
	for r := 0; r < rows; r++ {
		line := make([]byte, 0, cols)
		for c := 0; c < cols; c++ {
			x0 := b.Min.X + c*b.Dx()/cols
			x1 := b.Min.X + (c+1)*b.Dx()/cols
			y0 := b.Min.Y + r*b.Dy()/rows
			y1 := b.Min.Y + (r+1)*b.Dy()/rows
			g, bl, dr := 0, 0, 0
			for y := y0; y < y1; y += 4 {
				for x := x0; x < x1; x += 4 {
					cr, cg, cb, _ := img.At(x, y).RGBA()
					rr, gg, bb := cr/257, cg/257, cb/257
					if rr > 200 && gg > 200 && bb > 200 {
						continue
					}
					switch {
					case gg > rr+30 && gg > bb+30:
						g++
					case bb > rr+20 && bb > gg+10:
						bl++
					default:
						dr++
					}
				}
			}
			ch := byte('.')
			switch {
			case g > dr && g > bl:
				ch = 'G'
			case bl > g && bl > dr:
				ch = 'B'
			case dr > 0:
				ch = '#'
			}
			line = append(line, ch)
		}
		fmt.Println(string(line))
	}
}
