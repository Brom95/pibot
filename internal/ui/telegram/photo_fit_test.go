package telegram

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

// TestAPictureOverTheSumIsScaledToFit pins the fix: a picture whose width and height
// sum past the limit comes back scaled down - the sum fits and the ratio holds - the
// way the 29-node love diagram (6880 plus 3180 against 10000) must be brought inside
// the photo rule instead of Telegram refusing it with PHOTO_INVALID_DIMENSIONS.
func TestAPictureOverTheSumIsScaledToFit(t *testing.T) {
	original := solidPNG(t, 400, 300)
	fitted, err := scalePhotoToSum(original, 500)
	if err != nil {
		t.Fatalf("scale: %v", err)
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(fitted))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if sum := cfg.Width + cfg.Height; sum > 500 {
		t.Fatalf("the scaled picture still breaks the sum: %dx%d = %d > 500", cfg.Width, cfg.Height, sum)
	}
	ratioBefore := 400.0 / 300.0
	ratioAfter := float64(cfg.Width) / float64(cfg.Height)
	if d := ratioBefore - ratioAfter; d < -0.02 || d > 0.02 {
		t.Fatalf("the scale did not hold the ratio: %.3f -> %.3f", ratioBefore, ratioAfter)
	}
}

// TestAPictureWithinTheSumPassesUnchanged pins the other half: a picture already inside
// the rule is the picture the renderer drew - no re-encode, no quality lost.
func TestAPictureWithinTheSumPassesUnchanged(t *testing.T) {
	original := solidPNG(t, 100, 100)
	fitted, err := scalePhotoToSum(original, 500)
	if err != nil {
		t.Fatalf("scale: %v", err)
	}
	if !bytes.Equal(fitted, original) {
		t.Fatalf("a picture within the sum was rewritten")
	}
}

// solidPNG answers an opaque PNG of the given size, the raw material of the tests.
func solidPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 255, G: 255, B: 255, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode: %v", err)
	}
	return buf.Bytes()
}
