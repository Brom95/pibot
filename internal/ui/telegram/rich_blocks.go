package telegram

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
func RichBlockList(items []any) map[string]any {
	return map[string]any{"type": "list", "items": items}
}

// RichBlockTable builds a native rich table block (InputRichBlockTable): cells
// is an array of rows, each row an array of RichBlockTableCell entries. A
// cell carrying is_header=true renders as a header cell.
func RichBlockTable(cells [][]any) map[string]any {
	return map[string]any{"type": "table", "cells": cells}
}
