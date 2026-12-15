package telegram

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A vector source (SVG) rasterizes to PNG through the cairosvg virtualenv, so
// the image reaches Telegram's fetcher. Skips when the venv is absent.
func TestConvertSVGToPNGRasterizesAVectorSource(t *testing.T) {
	py := os.Getenv("PI_CAIROSVG_PYTHON")
	if py == "" {
		py = filepath.Join(os.Getenv("HOME"), ".pi", "cairosvg", "venv", "bin", "python")
	}
	if _, err := os.Stat(py); err != nil {
		t.Skipf("cairosvg venv not present: %v", err)
	}
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><rect width="10" height="10" fill="red"/></svg>`
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	png, err := convertSVGToPNG(ctx, []byte(svg))
	if err != nil {
		t.Fatalf("convertSVGToPNG failed: %v", err)
	}
	if len(png) < 4 || png[0] != 0x89 || png[1] != 'P' || png[2] != 'N' || png[3] != 'G' {
		t.Fatalf("output is not PNG")
	}
}
