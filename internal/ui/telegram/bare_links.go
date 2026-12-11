package telegram

// A wall of bare links: when an answer's text is dominated by bare addresses, mentions or hashtags,
// Telegram's automatic entity detection would re-read them and the client would put an 'Open this'
// link?' alert in front of every one, so the send skips detection and the text the agent wrote
// reaches the reader as it was written (row 2.3 of telegram-rich-surfaces, and InputRichMessage's
// skip_entity_detection). An ordinary answer beside its links keeps detection: the flag is spent only
// on text that is mostly bare entities.

import (
	"regexp"
	"strings"
)

// bareEntityRe matches the entities Telegram detects on its own: an http(s) address, an @mention or a
// #hashtag. A line whose every word is one of them is a bare line.
var bareEntityRe = regexp.MustCompile(`^(https?://\S+|@\w+|#\w+)$`)

// dominatedByBareLinks reports whether the blocks' text is a wall of bare links: at least two bare
// lines, and bare lines covering three quarters of the answer's non-empty lines. Prose beside the
// links keeps the answer on the detecting path.
func dominatedByBareLinks(blocks []map[string]any) bool {
	total, bare := 0, 0
	for _, blk := range blocks {
		if blk == nil || blk["type"] != "paragraph" {
			continue
		}
		for _, line := range strings.Split(RichTextPlain(blk["text"]), "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			total++
			if isBareLinkLine(line) {
				bare++
			}
		}
	}
	return bare >= 2 && bare*4 >= total*3
}

// isBareLinkLine reports whether every word of the line is a bare entity.
func isBareLinkLine(line string) bool {
	for _, word := range strings.Fields(line) {
		if !bareEntityRe.MatchString(word) {
			return false
		}
	}
	return len(strings.Fields(line)) > 0
}
