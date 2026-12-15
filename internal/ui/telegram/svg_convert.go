package telegram

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// convertSVGToPNG rasterizes SVG bytes into PNG bytes through the cairosvg
// virtualenv, so a vector source reaches Telegram's fetcher, which takes
// images as PNG, JPEG, or WebP and not SVG. The interpreter is the venv's
// python; PI_CAIROSVG_PYTHON overrides its location.
func convertSVGToPNG(ctx context.Context, svg []byte) ([]byte, error) {
	py := os.Getenv("PI_CAIROSVG_PYTHON")
	if py == "" {
		py = filepath.Join(os.Getenv("HOME"), ".pi", "cairosvg", "venv", "bin", "python")
	}
	if _, err := os.Stat(py); err != nil {
		return nil, fmt.Errorf("cairosvg interpreter not found at %s: %w", py, err)
	}
	const script = "import sys,cairosvg; cairosvg.svg2png(sys.stdin.buffer.read(), write_to=sys.stdout.buffer)"
	cmd := exec.CommandContext(ctx, py, "-c", script)
	cmd.Stdin = bytes.NewReader(svg)
	var out, errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("svg to png conversion failed: %w: %s", err, errBuf.String())
	}
	return out.Bytes(), nil
}
