package telegram

import "strings"

// Rich blocks: the dictionaries the interface assembles and the transport sends.
// These constructors used to live in the transport package, which forced the presentation to import it
// for every block it built. They are dictionary builders over Telegram InputRichBlock shapes, so they
// belong to the side that renders, while the transport keeps accepting them as plain payload.

// RichText returns the wire representation of rich formatted text. Plain text is
// passed through as a plain string; structured values wrap nested content.
func RichText(text string) any { return text }
func RichBlockParagraph(text any) map[string]any {
	return map[string]any{"type": "paragraph", "text": text}
}

func RichBlockHeading(size int, text any) map[string]any {
	return map[string]any{"type": "heading", "size": size, "text": text}
}

func RichBlockPreformatted(language string, text any) map[string]any {
	return map[string]any{"type": "pre", "language": language, "text": text}
}

func RichBlockFooter(text any) map[string]any {
	return map[string]any{"type": "footer", "text": text}
}

func RichBlockDivider() map[string]any {
	return map[string]any{"type": "divider"}
}

// RichBlockPhoto carries an image the send can reach at an HTTP address: the media rides at the address
// and the agent's description rides as the block's caption, left off when there is none (row 1.3 of
// openspec/changes/telegram-rich-surfaces). The block is InputRichBlockPhoto's shape: a photo media at
// the address and an optional caption carrying rich text.
func RichBlockPhoto(address string, caption any) map[string]any {
	blk := map[string]any{
		"type":  "photo",
		"photo": map[string]any{"type": "photo", "media": address},
	}
	if caption != nil {
		blk["caption"] = map[string]any{"text": caption}
	}
	return blk
}
func RichBlockList(items []any) map[string]any {
	return map[string]any{"type": "list", "items": items}
}

// RichTextPlain answers what a rich text value says, with no formatting: the words the reader sees. A site that
// recognizes a block by the text of its summary asks this, because a summary is carried as rich text in the
// transport's own schema (InputRichBlockDetails.summary is RichText) and this interface now writes the tool's
// name as a bold run inside it. Plain runs are plain strings here, runs nest, and a block of text is one of its
// paragraphs: all three are walked, and a value that is not text at all reads as the empty string.
func RichTextPlain(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case []any:
		var b strings.Builder
		for _, run := range t {
			b.WriteString(RichTextPlain(run))
		}
		return b.String()
	case []map[string]any:
		var b strings.Builder
		for _, run := range t {
			b.WriteString(RichTextPlain(run))
		}
		return b.String()
	case map[string]any:
		if inner, ok := t["text"]; ok {
			return RichTextPlain(inner)
		}
		if inner, ok := t["blocks"]; ok {
			return RichTextPlain(inner)
		}
		return ""
	default:
		return ""
	}
}

// RichBlockTable builds a native rich table block (InputRichBlockTable): cells
// is an array of rows, each row an array of RichBlockTableCell entries. A
// cell carrying is_header=true renders as a header cell.
func RichBlockTable(cells [][]any) map[string]any {
	return map[string]any{"type": "table", "cells": cells}
}
