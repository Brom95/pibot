package telegram

import (
	"bytes"
	"image"
	"image/png"

	"golang.org/x/image/draw"
)

// photoDimensionSumLimit is the ceiling Telegram's photo rule sets: a photo's width and
// height must not exceed 10000 in total. A diagram the bridge draws at the size its
// bands need can pass it - the 29-node love diagram passed it by 60 pixels, 6880 plus
// 3180 against 10000 - and sendPhoto answers PHOTO_INVALID_DIMENSIONS, which would
// leave the fence arriving as raw text instead of the photo the reader asked for.
const photoDimensionSumLimit = 10000

// fitDiagramPhoto answers the picture's bytes scaled down, keeping the ratio, until the
// width and height sum fits the photo rule, so a large diagram still arrives as a photo.
// A picture within the rule passes through untouched.
func fitDiagramPhoto(data []byte) ([]byte, error) {
	return scalePhotoToSum(data, photoDimensionSumLimit)
}

// scalePhotoToSum scales a picture down until its width and height sum to maxSum or
// less, keeping the ratio. The sum alone is what the scale fixes: a picture whose ratio
// alone breaks the rule's other half - width over height past 20 - comes back at its
// own ratio, because scaling keeps the ratio, and stands for the fence fallback rather
// than a photo Telegram would refuse.
func scalePhotoToSum(data []byte, maxSum int) ([]byte, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	sum := cfg.Width + cfg.Height
	if sum <= maxSum {
		return data, nil
	}
	scale := float64(maxSum) / float64(sum)
	w := int(float64(cfg.Width) * scale)
	h := int(float64(cfg.Height) * scale)
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, img.Bounds(), draw.Src, nil)
	var buf bytes.Buffer
	if err := png.Encode(&buf, dst); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
