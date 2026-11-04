package telegram

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// This file holds the one rule that decides which underscore runs are emphasis
// delimiters, so every conversion path makes the same decision.
//
// CommonMark §6.2 restricts `_` emphasis to delimiters that are left-flanking
// when they open and right-flanking when they close, precisely so that intraword
// underscores — identifiers, tool names, command names, file names — stay
// literal. Telegram applies styling from entities the sender computes
// (core.telegram.org/api/entities), so this side owns that decision.

// EmphasisSpans returns the [start, end) byte spans of genuine emphasis in s for
// the given marker: "_" for italic, "__" for underline. A run of underscores is
// only a delimiter when its length matches the marker, it is not glued to a
// letter or digit on the side that would open or close it, and it does not reach
// into an inline code span. Spans are reported in order and never overlap.
func EmphasisSpans(s, marker string) [][]int {
	if len(marker) == 0 || len(marker) > 2 {
		return nil
	}
	code := codeRe.FindAllStringIndex(s, -1)
	overlapsCode := func(start, end int) bool {
		for _, sp := range code {
			if start < sp[1] && end > sp[0] {
				return true
			}
		}
		return false
	}

	var spans [][]int
	i := 0
	for i < len(s) {
		if s[i] != '_' {
			i++
			continue
		}
		start := i
		for i < len(s) && s[i] == '_' {
			i++
		}
		if i-start != len(marker) {
			continue // a longer or shorter run is literal text
		}
		if isEscaped(s, start) {
			continue // \_ is an escaped literal, never a delimiter
		}
		if prevIsWord(s, start) {
			continue // glued to a word: intraword, so not a delimiter
		}
		end, ok := closingRun(s, i, len(marker))
		if !ok {
			continue
		}
		if overlapsCode(start, end) {
			continue // code span content is never markup
		}
		if nextIsWord(s, end) {
			continue // closing run glued to the word it would end
		}
		if !hasEmphasisContent(s, start+len(marker), end) {
			continue
		}
		spans = append(spans, []int{start, end})
		i = end
	}
	return spans
}

// closingRun finds the first underscore run at or after from whose length matches
// markerLen and which is not glued to the following word. It returns the offset
// just past that run.
func closingRun(s string, from, markerLen int) (int, bool) {
	i := from
	for i < len(s) {
		if s[i] != '_' {
			i++
			continue
		}
		start := i
		for i < len(s) && s[i] == '_' {
			i++
		}
		if i-start != markerLen {
			continue
		}
		if isEscaped(s, start) {
			continue
		}
		if nextIsWord(s, i) {
			continue
		}
		return i, true
	}
	return 0, false
}

// hasEmphasisContent rejects empty emphasis and emphasis opened or closed against
// whitespace, which CommonMark does not allow.
func hasEmphasisContent(s string, contentStart, contentEnd int) bool {
	if contentStart >= contentEnd {
		return false
	}
	r, _ := utf8.DecodeRuneInString(s[contentStart:])
	if unicode.IsSpace(r) {
		return false
	}
	r, _ = utf8.DecodeLastRuneInString(s[:contentEnd])
	return !unicode.IsSpace(r)
}

// isEscaped reports whether the underscore run at i was written as an escaped
// literal (\_), which the conversion produces for a literal underscore so that it
// cannot be read as emphasis.
func isEscaped(s string, i int) bool {
	return i > 0 && s[i-1] == '\\'
}

// prevIsWord reports whether the character just before i continues a word. The
// underscore itself counts, so a run never borders another run.
func prevIsWord(s string, i int) bool {
	if i == 0 {
		return false
	}
	if b := s[i-1]; b < utf8.RuneSelf {
		return isASCIILetterOrDigit(b) || b == '_'
	}
	r, _ := utf8.DecodeLastRuneInString(s[:i])
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

// nextIsWord reports whether the character at i continues a word.
func nextIsWord(s string, i int) bool {
	if i >= len(s) {
		return false
	}
	if b := s[i]; b < utf8.RuneSelf {
		return isASCIILetterOrDigit(b) || b == '_'
	}
	r, _ := utf8.DecodeRuneInString(s[i:])
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

func isASCIILetterOrDigit(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
}

// replaceSpans replaces each reported span with its inner text, keeping every
// other byte verbatim. It is how the stripping passes remove delimiters the
// finder accepted and nothing else.
func replaceSpans(s string, spans [][]int, inner func(start, end int) string) string {
	if len(spans) == 0 {
		return s
	}
	var b strings.Builder
	prev := 0
	for _, sp := range spans {
		b.WriteString(s[prev:sp[0]])
		b.WriteString(inner(sp[0], sp[1]))
		prev = sp[1]
	}
	b.WriteString(s[prev:])
	return b.String()
}

// stripEmphasis removes the delimiters EmphasisSpans reported for marker, keeping
// the text between them and leaving literal underscores alone.
func stripEmphasis(s, marker string) string {
	markerLen := len(marker)
	return replaceSpans(s, EmphasisSpans(s, marker), func(start, end int) string {
		return s[start+markerLen : end-markerLen]
	})
}

// outsideCode applies fn to every part of s that is not inside an inline code
// span, and inlines the code text verbatim, so the characters inside backticks
// are delivered as content and never read as markup.
func outsideCode(s string, fn func(string) string) string {
	spans := codeRe.FindAllStringIndex(s, -1)
	if len(spans) == 0 {
		return fn(s)
	}
	var b strings.Builder
	prev := 0
	for _, sp := range spans {
		b.WriteString(fn(s[prev:sp[0]]))
		b.WriteString(s[sp[0]+1 : sp[1]-1])
		prev = sp[1]
	}
	b.WriteString(fn(s[prev:]))
	return b.String()
}

// firstSpan returns the first reported span, or nil when there is none.
func firstSpan(spans [][]int) []int {
	if len(spans) == 0 {
		return nil
	}
	return spans[0]
}
