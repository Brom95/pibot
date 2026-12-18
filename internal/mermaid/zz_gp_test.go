package mermaid

import (
	"os"
	"testing"

	"github.com/golang/freetype/truetype"
)

// TestProbeGP dumps the gantt and the pie: the ascii art and the PNG size.
func TestProbeGP(t *testing.T) {
	srcs := map[string]string{
		"gantt": "gantt\n title Plan\n section Work\n build : 0, 3d\n test : 3d, 2d\n section Ship\n release : 5d, 1d\n",
		"pie":   "pie\n title Shares\n \"Alpha\": 40\n \"Beta\": 25\n \"Gamma\": 10\n",
	}
	data, ferr := os.ReadFile("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf")
	if ferr != nil {
		t.Skipf("no font: %v", ferr)
	}
	tf, perr := truetype.Parse(data)
	if perr != nil {
		t.Fatalf("font: %v", perr)
	}
	for name, src := range srcs {
		art, err := Render(src)
		t.Logf("GP %s err=%v art:\n%s", name, err, art)
		png, rerr := RenderImage(src, tf)
		t.Logf("GP %s png %d err=%v", name, len(png), rerr)
	}
}
