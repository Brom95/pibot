package telegram

// The send path counts what it is about to hand the transport, and an answer that will not fit one rich message
// goes out as two or more messages instead of collecting a refusal.
//
// Row 7.2 of openspec/changes/render-agent-markdown-whole-in-telegram. Both budgets are Telegram's own and are
// declared in the transport package (internal/telegram/limits.go, since row 7.1 of this change): RichMessageMaxBlocks,
// which the saved page states as "Up to **500 blocks**, including nested blocks, list items, ordered list items,
// table rows, quotation blocks, and details blocks", and RichMessageMaxChars, stated as "Up to **32768 UTF-8
// characters** in the rich message text, including custom emoji alternative text and formula source"
// (reference/telegram/core_telegram_org_bots_api_rich_messages.md lines 19 to 21, read 2026-11-16).
//
// Counting only the blocks at the top of the payload is the mistake this file exists to avoid: an answer of one
// list block holding three hundred items, each carrying a paragraph of its own, is 601 blocks to Telegram, and the
// bridge would have offered it and been refused.

import (
	"github.com/brom/pibot/internal/telegram"
)

// richTextBlockKeys names the fields that carry the characters Telegram counts for a block: the words a reader is
// shown, a formula's LaTeX source, a quotation's credit, a table's caption, a details summary and a heading or a
// map pin title. The markup the bridge sent is not counted, and neither is a field the bridge never sends.
var richTextBlockKeys = []string{"text", "expression", "credit", "caption", "title", "summary"}

// richNestedBlockKeys names the fields a block holds other blocks in: the paragraphs of a quotation or a details
// block, the content of a collapsible region.
var richNestedBlockKeys = []string{"blocks", "content"}

// countRichPayloadBlocks counts a payload the way Telegram counts it: every block, every list item, every table
// row, and every block nested inside any of them.
func countRichPayloadBlocks(blocks []map[string]any) int {
	n := 0
	for _, blk := range blocks {
		n++
		n += nestedRichPayloadBlocks(blk)
	}
	return n
}

// nestedRichPayloadBlocks adds what one block holds inside it. A list item joins the count as a block of its own,
// as does a table row; the cells inside a row do not, which is what the page's own wording says ("including nested
// blocks, list items, ordered list items, table rows, quotation blocks, and details blocks").
func nestedRichPayloadBlocks(blk map[string]any) int {
	n := 0
	for _, key := range richNestedBlockKeys {
		if inner, ok := blk[key].([]map[string]any); ok {
			n += countRichPayloadBlocks(inner)
		}
	}
	if items, ok := blk["items"].([]any); ok {
		for _, raw := range items {
			n++
			if item, ok := raw.(map[string]any); ok {
				n += nestedRichPayloadBlocks(item)
			}
		}
	}
	if rows, ok := blk["cells"].([][]any); ok {
		n += len(rows)
	}
	return n
}

// countRichPayloadChars counts the characters Telegram counts for a message: the text the reader is shown and a
// formula's source, in Unicode code points, which is how the Bot API counts its lengths.
func countRichPayloadChars(blocks []map[string]any) int {
	n := 0
	for _, blk := range blocks {
		n += richBlockChars(blk)
	}
	return n
}

// richBlockChars counts one block's own text fields and everything nested under them.
func richBlockChars(blk map[string]any) int {
	n := 0
	for _, key := range richTextBlockKeys {
		if v, ok := blk[key]; ok {
			n += telegram.Characters(RichTextPlain(v))
		}
	}
	for _, key := range richNestedBlockKeys {
		if inner, ok := blk[key].([]map[string]any); ok {
			n += countRichPayloadChars(inner)
		}
	}
	if items, ok := blk["items"].([]any); ok {
		for _, raw := range items {
			if item, ok := raw.(map[string]any); ok {
				n += richBlockChars(item)
			}
		}
	}
	if rows, ok := blk["cells"].([][]any); ok {
		for _, row := range rows {
			for _, cell := range row {
				if m, ok := cell.(map[string]any); ok {
					n += richBlockChars(m)
				}
			}
		}
	}
	return n
}

// richPayloadParts packs a block list into the payloads the transport will take, in the order the agent wrote
// them. The packing never cuts a block in half: half a table is not a table. A block whose own contents pass the
// budget is opened up first, so its contents still reach the reader.
func richPayloadParts(blocks []map[string]any) [][]map[string]any {
	parts := [][]map[string]any{}
	var current []map[string]any
	currentBlocks, currentChars := 0, 0
	flush := func() {
		if len(current) == 0 {
			return
		}
		parts = append(parts, current)
		current, currentBlocks, currentChars = nil, 0, 0
	}
	add := func(blk map[string]any) {
		b := countRichPayloadBlocks([]map[string]any{blk})
		c := countRichPayloadChars([]map[string]any{blk})
		if len(current) > 0 && (currentBlocks+b > telegram.RichMessageMaxBlocks || currentChars+c > telegram.RichMessageMaxChars) {
			flush()
		}
		current = append(current, blk)
		currentBlocks += b
		currentChars += c
	}
	for _, blk := range blocks {
		if countRichPayloadBlocks([]map[string]any{blk}) <= telegram.RichMessageMaxBlocks &&
			countRichPayloadChars([]map[string]any{blk}) <= telegram.RichMessageMaxChars {
			add(blk)
			continue
		}
		for _, piece := range splitOversizedBlock(blk) {
			add(piece)
		}
	}
	flush()
	return parts
}

// splitOversizedBlock opens one block that will not fit on its own, so the answer can still reach the reader: a
// list becomes several lists over its items, a table becomes several tables over its rows, and a quotation, a
// details block or a collapsible region becomes the same block over its inner blocks. Every copy carries the
// block's own fields, so a numbered list is still numbered and a bordered table is still bordered.
//
// A block with nothing inside it to divide - a paragraph, a code block, a formula - comes back as itself: its text
// was already cut to the paragraph budget on the way in, and the send names in the journal any part it still has
// to offer over Telegram's budget.
func splitOversizedBlock(blk map[string]any) []map[string]any {
	if items, ok := blk["items"].([]any); ok && len(items) > 1 {
		return splitRichContainer(blk, "items", items, richItemPayload)
	}
	if rows, ok := blk["cells"].([][]any); ok && len(rows) > 1 {
		return splitRichContainer(blk, "cells", toAnyRows(rows), richRowPayload)
	}
	for _, key := range richNestedBlockKeys {
		if inner, ok := blk[key].([]map[string]any); ok && len(inner) > 1 {
			return splitRichContainer(blk, key, toAnyBlocks(inner), richBlockPayload)
		}
	}
	return []map[string]any{blk}
}

// splitRichContainer divides one block's inner sequence into copies of that block, each holding as much of the
// sequence as Telegram's budget takes. The size of one entry is measured with size, which counts the entry itself
// the way Telegram would.
func splitRichContainer(blk map[string]any, key string, entries []any, size func(any) (int, int)) []map[string]any {
	out := []map[string]any{}
	var group []any
	groupBlocks, groupChars := 1, 0 // the block itself is counted once per part
	for _, entry := range entries {
		b, c := size(entry)
		if len(group) > 0 && (groupBlocks+b > telegram.RichMessageMaxBlocks || groupChars+c > telegram.RichMessageMaxChars) {
			out = append(out, richCopyWith(blk, key, group))
			group, groupBlocks, groupChars = nil, 1, 0
		}
		group = append(group, entry)
		groupBlocks += b
		groupChars += c
	}
	if len(group) > 0 {
		out = append(out, richCopyWith(blk, key, group))
	}
	if len(out) == 0 {
		return []map[string]any{blk}
	}
	return out
}

// richCopyWith is a shallow copy of a block with one of its inner sequences replaced: the fields that say what the
// block is stay exactly as they were.
func richCopyWith(blk map[string]any, key string, entries any) map[string]any {
	cp := make(map[string]any, len(blk))
	for k, v := range blk {
		cp[k] = v
	}
	if key == "cells" {
		rows := make([][]any, 0, len(entries.([]any)))
		for _, row := range entries.([]any) {
			rows = append(rows, row.([]any))
		}
		cp[key] = rows
		return cp
	}
	// The copy keeps the type the block carried its inner sequence in. A block holding nested
	// blocks - a details block around the calls a script made, a quotation around its paragraphs - holds
	// them as []map[string]any, and that is the shape the counter recurses into: turn the sequence into
	// []any here and the copy counts as one block, so a divided block stops being counted as the payload
	// it is.
	if _, wasTyped := blk[key].([]map[string]any); wasTyped {
		inner := make([]map[string]any, 0, len(entries.([]any)))
		for _, entry := range entries.([]any) {
			if blkMap, ok := entry.(map[string]any); ok {
				inner = append(inner, blkMap)
			}
		}
		cp[key] = inner
		return cp
	}
	cp[key] = entries
	return cp
}

// richItemPayload, richRowPayload and richBlockPayload size one entry of a divided container the way Telegram
// counts it: the entry itself, plus whatever sits inside it.
func richItemPayload(entry any) (int, int) {
	item, ok := entry.(map[string]any)
	if !ok {
		return 1, 0
	}
	return 1 + nestedRichPayloadBlocks(item), richBlockChars(item)
}

func richRowPayload(entry any) (int, int) {
	row, ok := entry.([]any)
	if !ok {
		return 1, 0
	}
	n := 1
	chars := 0
	for _, cell := range row {
		if m, ok := cell.(map[string]any); ok {
			chars += richBlockChars(m)
		}
	}
	return n, chars
}

func richBlockPayload(entry any) (int, int) {
	blk, ok := entry.(map[string]any)
	if !ok {
		return 1, 0
	}
	return countRichPayloadBlocks([]map[string]any{blk}), countRichPayloadChars([]map[string]any{blk})
}

func toAnyBlocks(blocks []map[string]any) []any {
	out := make([]any, 0, len(blocks))
	for _, blk := range blocks {
		out = append(out, blk)
	}
	return out
}

func toAnyRows(rows [][]any) []any {
	out := make([]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, row)
	}
	return out
}
