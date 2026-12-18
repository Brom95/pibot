package telegram

import (
	"bytes"
	"context"
	"strings"

	"github.com/brom/pibot/internal/mermaid"
	"github.com/brom/pibot/internal/telegram"
)

// uploadPhotoBlocks gives every photo block a file_id the bridge uploaded itself
// instead of an address Telegram must fetch: it fetches the image over its own
// client, rasterizes a vector source, uploads the raster quietly, takes the upload
// message down again, and rides the file_id in the block's media (rows 1.3 and 1.4).
// A block whose image cannot be fetched, converted or uploaded is dropped, so the
// rest of the message lands (row 1.5). Collage blocks carry their elements through
// the same path.
func uploadPhotoBlocks(ctx context.Context, tg telegram.Transport, chatID int64, blocks []map[string]any) []map[string]any {
	kept := make([]map[string]any, 0, len(blocks))
	for _, block := range blocks {
		kind, _ := block["type"].(string)
		switch kind {
		case "photo":
			if next, ok := uploadOnePhotoBlock(ctx, tg, chatID, block); ok {
				kept = append(kept, next)
			}
		case "pre":
			// A fence tagged diagram or mermaid is a picture the reader asked for: the delivery
			// path renders its text into an image and rides the file_id, while the live draft
			// keeps the fence as its preformatted text. Ordinary code keeps its block untouched.
			if lang, _ := block["language"].(string); strings.EqualFold(lang, "diagram") {
				kept = append(kept, uploadOneDiagramBlock(ctx, tg, chatID, block))
			} else if strings.EqualFold(lang, "mermaid") {
				kept = append(kept, uploadOneMermaidBlock(ctx, tg, chatID, block))
			} else {
				kept = append(kept, block)
			}
		case "collage":
			elems, _ := block["blocks"].([]map[string]any)
			out := make([]map[string]any, 0, len(elems))
			for _, el := range elems {
				if next, ok := uploadOnePhotoBlock(ctx, tg, chatID, el); ok {
					out = append(out, next)
				}
			}
			if len(out) > 0 {
				kept = append(kept, map[string]any{"type": "collage", "blocks": out})
			}
		default:
			kept = append(kept, block)
		}
	}
	return kept
}

// uploadOnePhotoBlock carries one photo block through fetch, rasterize, upload and
// take-down. It answers the block with the file_id in its media, or false when the
// image cannot reach Telegram and the block is dropped.
func uploadOnePhotoBlock(ctx context.Context, tg telegram.Transport, chatID int64, block map[string]any) (map[string]any, bool) {
	photo, _ := block["photo"].(map[string]any)
	address, _ := photo["media"].(string)
	if address == "" {
		return block, true
	}
	data, contentType, err := fetchImageData(ctx, address)
	if err != nil {
		return nil, false
	}
	mime := rasterMime(contentType)
	if isVectorImage(contentType, data) {
		data, err = convertSVGToPNG(ctx, data)
		if err != nil {
			return nil, false
		}
		mime = "image/png"
	}
	fileID, messageID, err := tg.UploadPhoto(ctx, chatID, data, filenameForMime(mime), mime, "", true)
	if err != nil {
		return nil, false
	}
	if messageID != 0 {
		_ = tg.DeleteMessage(ctx, chatID, messageID)
	}
	return photoBlockWithFileID(block, fileID), true
}

// uploadOneDiagramBlock renders one diagram block's text into a picture and carries
// the file_id the bridge uploaded. When the renderer cannot run or the upload fails,
// the block stands as it came - the preformatted block carrying the diagram text -
// so the diagram still arrives as text and the rest of the message lands (row 1.4).
func uploadOneDiagramBlock(ctx context.Context, tg telegram.Transport, chatID int64, block map[string]any) map[string]any {
	text, _ := block["text"].(string)
	if strings.TrimSpace(text) == "" {
		return block
	}
	data, err := renderDiagramToPNG(ctx, text)
	if err != nil {
		return block
	}
	// A diagram drawn at the size its bands need can pass Telegram's photo rule of 10000
	// for width plus height; the scale brings it back inside so the picture, not the
	// fence's text, is what arrives.
	data, err = fitDiagramPhoto(data)
	if err != nil {
		return block
	}
	fileID, messageID, err := tg.UploadPhoto(ctx, chatID, data, "diagram.png", "image/png", "", true)
	if err != nil {
		return block
	}
	if messageID != 0 {
		_ = tg.DeleteMessage(ctx, chatID, messageID)
	}
	return photoBlockWithFileID(block, fileID)
}

// uploadOneMermaidBlock draws a mermaid fence straight into a PNG in Go - the layout and
// the shapes come from the mermaid package, the picture from the font the bridge carries -
// and carries the file_id the bridge uploaded. When the font is missing, the picture cannot
// be drawn, or the upload fails, the block stands as it came - the preformatted block
// carrying the mermaid source - so the diagram still arrives as text and the rest lands.
func uploadOneMermaidBlock(ctx context.Context, tg telegram.Transport, chatID int64, block map[string]any) map[string]any {
	text, _ := block["text"].(string)
	if strings.TrimSpace(text) == "" {
		return block
	}
	tf, err := mermaidDiagramFont()
	if err != nil {
		return block
	}
	data, err := mermaid.RenderImage(text, tf)
	if err != nil {
		return block
	}
	// The mermaid picture carries the same scale-to-fit: a fence drawn wide enough to
	// break the photo rule arrives as a scaled photo instead of as its source text.
	data, err = fitDiagramPhoto(data)
	if err != nil {
		return block
	}
	fileID, messageID, err := tg.UploadPhoto(ctx, chatID, data, "diagram.png", "image/png", "", true)
	if err != nil {
		return block
	}
	if messageID != 0 {
		_ = tg.DeleteMessage(ctx, chatID, messageID)
	}
	return photoBlockWithFileID(block, fileID)
}

// isVectorImage reports whether the fetched image is a vector source Telegram's
// fetcher cannot take: the content type says svg, or the bytes open with an svg or
// xml document.
func isVectorImage(contentType string, data []byte) bool {
	if strings.Contains(strings.ToLower(contentType), "svg") {
		return true
	}
	head := data
	if len(head) > 100 {
		head = head[:100]
	}
	s := strings.ToLower(strings.TrimSpace(string(head)))
	return strings.HasPrefix(s, "<svg") || strings.HasPrefix(s, "<?xml") || strings.Contains(s, "<svg")
}

// rasterMime names the raster a fetched image is, defaulting to jpeg when the
// content type carries nothing the upload can post.
func rasterMime(contentType string) string {
	ct := strings.ToLower(contentType)
	switch {
	case strings.Contains(ct, "png"):
		return "image/png"
	case strings.Contains(ct, "webp"):
		return "image/webp"
	case strings.Contains(ct, "jpeg"), strings.Contains(ct, "jpg"):
		return "image/jpeg"
	default:
		return "image/jpeg"
	}
}

func filenameForMime(mime string) string {
	switch mime {
	case "image/png":
		return "image.png"
	case "image/webp":
		return "image.webp"
	default:
		return "image.jpg"
	}
}

// photoBlockWithFileID rebuilds the block with the file_id in its media, keeping the
// caption the block carried.
func photoBlockWithFileID(block map[string]any, fileID string) map[string]any {
	out := map[string]any{"type": "photo", "photo": map[string]any{"type": "photo", "media": fileID}}
	if caption, ok := block["caption"]; ok {
		out["caption"] = caption
	}
	return out
}

// keep the bytes import honest for the head scan above.
var _ = bytes.MinRead
