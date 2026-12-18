package mermaid

import (
	"os"
	"testing"

	"github.com/golang/freetype/truetype"
)

// TestProbeSeq dumps the sequence picture: the ascii art and the PNG size.
func TestProbeSeq(t *testing.T) {
	src := "sequenceDiagram\n participant A as Alice\n participant B as Bridge\n A->>B: request\n B-->>A: answer\n A->>A: hook\n Note over A,B: live ride\n"
	art, err := Render(src)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	t.Logf("SEQ ART:\n%s", art)
	data, err := os.ReadFile("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf")
	if err != nil {
		t.Skipf("no font: %v", err)
	}
	tf, err := truetype.Parse(data)
	if err != nil {
		t.Fatalf("font: %v", err)
	}
	png, err := RenderImage(src, tf)
	if err != nil {
		t.Fatalf("image: %v", err)
	}
	t.Logf("SEQ PNG bytes %d", len(png))
}
