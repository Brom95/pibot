package telegram

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// renderDiagramToPNG renders the text of an ASCII diagram into a PNG over a
// monospace font through a python seam - Pillow, the picture produced locally with
// no HTTP fetch. The interpreter is PI_DIAGRAM_PYTHON when the machine names it,
// else the cairosvg virtualenv's python (which carries Pillow), else the system
// python3. The bytes are a PNG the photo pipeline uploads to a file_id.
func renderDiagramToPNG(ctx context.Context, text string) ([]byte, error) {
	py := os.Getenv("PI_DIAGRAM_PYTHON")
	if py == "" {
		py = filepath.Join(os.Getenv("HOME"), ".pi", "cairosvg", "venv", "bin", "python")
		if _, err := os.Stat(py); err != nil {
			py = "python3"
		}
	}
	cmd := exec.CommandContext(ctx, py, "-c", diagramRenderScript)
	cmd.Stdin = strings.NewReader(text)
	var out, errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("diagram render failed: %w: %s", err, strings.TrimSpace(errBuf.String()))
	}
	if len(out.Bytes()) == 0 {
		return nil, fmt.Errorf("diagram render answered no picture")
	}
	return out.Bytes(), nil
}

// diagramRenderScript is the python the renderer runs: it reads the diagram text on
// stdin, lays its lines over the first monospace font the machine carries, and
// answers the PNG on stdout. The width follows the widest line, so a wide diagram
// comes out wide and a narrow one narrow.
const diagramRenderScript = `
import sys, io, os
from PIL import Image, ImageDraw, ImageFont
data = sys.stdin.buffer.read().decode("utf-8", "replace")
lines = data.split("\n")
while len(lines) > 1 and lines[-1] == "":
    lines = lines[:-1]
if not lines:
    lines = [""]
font = None
for cand in ("/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf",
             "/usr/share/fonts/truetype/noto/NotoSansMono-Regular.ttf",
             "/usr/share/fonts/truetype/liberation/LiberationMono-Regular.ttf"):
    if os.path.exists(cand):
        font = ImageFont.truetype(cand, 28)
        break
if font is None:
    font = ImageFont.load_default()
tmp = Image.new("RGB", (16, 16))
probe = ImageDraw.Draw(tmp)
widths = [probe.textlength(l, font=font) for l in lines]
asc, desc = font.getmetrics()
lineH = asc + desc
W = int(max(widths)) + 40
H = lineH * len(lines) + 40
img = Image.new("RGB", (W, H), "white")
d = ImageDraw.Draw(img)
y = 20
for l in lines:
    d.text((20, y), l, font=font, fill="black")
    y += lineH
out = io.BytesIO()
img.save(out, "PNG")
sys.stdout.buffer.write(out.getvalue())
`
