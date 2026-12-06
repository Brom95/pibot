package telegram

// The journal record of one send names what that send carried. Row 6.19 of
// openspec/changes/the-bridge-says-everything-in-english-and-says-less-on-a-restart wrote this file: the
// duplication the reader reported on 2026-12-04 - the same system sentence of one run reaching the chat
// twice - could not be read out of the journal, because bot: send chat said only that a send happened. A
// record of a send that names the characters the reader was shown, the leading words of them, and a stamp
// over the whole answers that question from the journal alone: two sends that carried the same content carry
// the same stamp, and a reader comparing two lines does not have to trust his eye for the words.

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/brom/pibot/internal/telegram"
)

// sendRecordTextBudget is how many characters of the shown text a journal line quotes. The whole text of a
// delivered answer can run past Telegram own per-message budget, and a journal line is read in a terminal
// alongside thousands of others: the leading words are what a human matches by eye, and the stamp below is
// what a count is taken from.
const sendRecordTextBudget = 120

// richShownText collects the characters a rich payload shows a reader, in the order the payload shows them,
// over the same fields countRichPayloadChars counts (rich_split.go). A stamp over this text is a stamp over
// what the reader was shown, not over the JSON that carried it: the same words wrapped in a different block
// shape are the same content for the question this record answers.
func richShownText(blocks []map[string]any) string {
	var out strings.Builder
	var walk func([]map[string]any)
	walk = func(bs []map[string]any) {
		for _, blk := range bs {
			for _, key := range richTextBlockKeys {
				if v, ok := blk[key]; ok {
					out.WriteString(RichTextPlain(v))
				}
			}
			for _, key := range richNestedBlockKeys {
				if inner, ok := blk[key].([]map[string]any); ok {
					walk(inner)
				}
			}
			if items, ok := blk["items"].([]any); ok {
				for _, raw := range items {
					if item, ok := raw.(map[string]any); ok {
						walk([]map[string]any{item})
					}
				}
			}
			if rows, ok := blk["cells"].([][]any); ok {
				for _, row := range rows {
					for _, cell := range row {
						if m, ok := cell.(map[string]any); ok {
							walk([]map[string]any{m})
						}
					}
				}
			}
		}
	}
	walk(blocks)
	return out.String()
}

// contentRecord words the content of one send for the journal: the number of characters Telegram counts for
// it, the leading words quoted as written, and a stamp over the whole text. The stamp is cut to 12 hex
// digits - long enough that two different texts do not collide by accident in one chat journal, short enough
// to be read and compared by hand.
func contentRecord(shown string) string {
	sum := sha256.Sum256([]byte(shown))
	runes := []rune(shown)
	excerpt := shown
	if len(runes) > sendRecordTextBudget {
		excerpt = string(runes[:sendRecordTextBudget]) + "\u2026"
	}
	return fmt.Sprintf("chars=%d text=%q sha=%s", telegram.Characters(shown), excerpt, hex.EncodeToString(sum[:])[:12])
}

// richContentRecord names what a rich send carried.
func richContentRecord(blocks []map[string]any) string {
	return contentRecord(richShownText(blocks))
}

// richMessageContentRecord names what a send built from a finished rich message carried. A payload whose
// blocks this door cannot read as a block list is recorded by its own JSON, because the journal still has
// to say something about what went out rather than nothing.
func richMessageContentRecord(richMessage map[string]any) string {
	if blocks, ok := richMessage["blocks"].([]map[string]any); ok {
		return richContentRecord(blocks)
	}
	return contentRecord(fmt.Sprintf("%v", richMessage))
}

// plainContentRecord names what a plain MarkdownV2 send carried, over the text the transport was handed.
func plainContentRecord(text string) string {
	return contentRecord(text)
}
