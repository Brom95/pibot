package mermaid

import (
	"os"
	"testing"

	"github.com/golang/freetype/truetype"
)

// TestProbeFam dumps the family pictures.
func TestProbeFam(t *testing.T) {
	srcs := map[string]string{
		"state": "stateDiagram-v2\n [*] --> idle\n idle --> running : start\n running --> [*] : stop\n",
		"er":    "erDiagram\n CUSTOMER ||--o{ ORDER : has\n CUSTOMER {\n string name\n }\n ORDER {\n int id\n }\n",
	}
	for name, src := range srcs {
		art, err := Render(src)
		t.Logf("FAM %s err=%v art:\n%s", name, err, art)
		data, ferr := os.ReadFile("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf")
		if ferr != nil {
			t.Logf("FAM %s no font: %v", name, ferr)
			continue
		}
		tf, perr := truetype.Parse(data)
		if perr != nil {
			t.Fatalf("font: %v", perr)
		}
		png, rerr := RenderImage(src, tf)
		t.Logf("FAM %s png %d err=%v", name, len(png), rerr)
	}
}
