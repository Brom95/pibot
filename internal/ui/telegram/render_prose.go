package telegram

import (
	"strings"
)

// These are the prose and rich-text rendering rules of the interface side, moved out of
// internal/bot/bot.go by 4.4 after the markdown and entity rules moved here first. They use the
// standard library and this package only: the budgets Telegram imposes stay declared in
// internal/telegram and reach them as numbers the caller passes.

// splitRichText splits s into chunks of at most limit characters, preferring
// line boundaries, so over-long content becomes several blocks instead of one
// over-limit rich text.
func SplitRichText(s string, limit int) []string {
	if limit <= 0 || len(s) <= limit {
		return []string{s}
	}
	var chunks []string
	for len(s) > limit {
		cut := limit
		if idx := strings.LastIndexByte(s[:limit], '\n'); idx >= 0 {
			cut = idx + 1
		}
		chunks = append(chunks, strings.TrimSpace(s[:cut]))
		s = s[cut:]
	}
	chunks = append(chunks, strings.TrimSpace(s))
	return chunks
}

// proseRichText converts resolved prose into rich text: plain runs stay plain
// strings and bold spans become bold rich text objects, so a final rich message
// carries rich text instead of markdown markers such as "*bold*".
func ProseRichText(s string) any {
	// Single resolve + unescape pass over resolved prose: strip markdown that
	// has no rich-text equivalent (inline code, tables, leftovers) and convert
	// bold markers into bold rich text. The result carries no raw markdown.
	s = StripMarkdownTables(s)
	s = StripProseInline(s)
	s = NormalizeBoldMarkers(s)
	spans := BoldSpans(s)
	if len(spans) == 0 {
		// Escapes are removed last: while they are still in the text they mark which
		// characters are literals, so stripping cannot invent emphasis from them.
		return UnescapeRichText(s)
	}
	runs := make([]any, 0, len(spans)*2+1)
	prev := 0
	for _, sp := range spans {
		if sp[0] > prev {
			runs = append(runs, UnescapeRichText(StripProseInline(s[prev:sp[0]])))
		}
		content := UnescapeRichText(StripProseInline(s[sp[0]+1 : sp[1]-1]))
		runs = append(runs, map[string]any{"type": "bold", "text": content})
		prev = sp[1]
	}
	if prev < len(s) {
		runs = append(runs, UnescapeRichText(StripProseInline(s[prev:])))
	}
	if len(runs) == 1 {
		return runs[0]
	}
	return runs
}

// isTableSeparatorRow reports whether the cells form a GFM separator row:
// every cell holds only dashes and alignment colons (for example --- or :--).
func IsTableSeparatorRow(cells []string) bool {
	if len(cells) == 0 {
		return false
	}
	for _, c := range cells {
		if c == "" {
			return false
		}
		for _, r := range c {
			if r != '-' && r != ':' && r != '_' {
				return false
			}
		}
	}
	return true
}

// headingSize reports the ATX markdown heading level (1-6) of a line, or 0
// when the line is not a heading. A heading marker must be followed by a space
// (or end of line) and carry non-empty content.
func HeadingSize(line string) int {
	level := 0
	i := 0
	for i < len(line) && line[i] == '#' && level < 6 {
		level++
		i++
	}
	if level == 0 || (i < len(line) && line[i] != ' ' && line[i] != '\t') || strings.TrimSpace(line[i:]) == "" {
		return 0
	}
	return level
}

// unescapeRichText strips markdown escape backslashes from plain rich text, so
// a final rich message carries literal characters instead of "\!"/"\*" markers.
func UnescapeRichText(s string) string {
	if !strings.ContainsRune(s, '\\') {
		return s
	}
	runes := []rune(s)
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(runes); i++ {
		if runes[i] == '\\' && i+1 < len(runes) {
			i++
		}
		b.WriteRune(runes[i])
	}
	return b.String()
}
