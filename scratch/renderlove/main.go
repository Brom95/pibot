// Command renderlove is the console generator for the love diagram: it renders with the
// same mermaid.RenderImage the bridge paints with, over the face the bridge carries first,
// so a run can check its work before the reader ever sees it. Arguments may carry another
// source, face and file, so any diagram can be checked the same way. The quality gate
// lives in the test suite now (TestFixtureGate), not here.
package main

import (
	"fmt"
	"os"

	"github.com/brom/pibot/internal/mermaid"
	"github.com/golang/freetype/truetype"
)

const (
	mmdPath  = "/media/brom/storage/Projects/personal/pibot_project/pibot/scratch/cyclefix/love-cycles.mmd"
	fontPath = "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
	outPath  = "/media/brom/storage/Projects/personal/pibot_project/pibot/scratch/cyclefix/love-cycles.png"
)

func die(step string, err error) {
	fmt.Fprintln(os.Stderr, step+":", err)
	os.Exit(1)
}

func main() {
	srcPath, fontFile, outPath := mmdPath, fontPath, outPath
	if len(os.Args) >= 4 {
		srcPath, fontFile, outPath = os.Args[1], os.Args[2], os.Args[3]
	}
	srcBytes, err := os.ReadFile(srcPath)
	if err != nil {
		die("read source", err)
	}
	fontData, err := os.ReadFile(fontFile)
	if err != nil {
		die("read font", err)
	}
	tf, err := truetype.Parse(fontData)
	if err != nil {
		die("parse font", err)
	}
	data, err := mermaid.RenderImage(string(srcBytes), tf)
	if err != nil {
		die("render", err)
	}
	if err := os.WriteFile(outPath, data, 0o644); err != nil {
		die("write png", err)
	}
	fmt.Println("png:", outPath, len(data), "bytes")
}
