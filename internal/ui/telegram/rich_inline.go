package telegram

import (
	"regexp"
	"strings"
)

// The resolver that reads the markdown the agent wrote into the runs the transport styles.
//
// The prose path used to work the other way round: the text was escaped for Telegram's MarkdownV2 first, then
// markers were taken out in passes, and only bold survived as a run - so a construct with no pass of its own
// (a code span, a link, an italic run inside a bold run) reached the reader as text with its markers eaten.
// This resolver reads once, from raw markdown to runs, and a span it accepts is resolved by recursing into it:
// the run carries whatever the agent wrote inside it, runs and all.
//
// A marker this file's rules decline stays in the text. The rules it declines by are the ones the package
// already owns - EmphasisSpans applies CommonMark's flank test to underscore runs, so user_name and _x_
// survive here exactly as they did in the paths that stripped them - and nothing here invents a rule beside
// them.

// InlineRich resolves one string of raw markdown prose into rich text. Plain text comes back as a plain
// string; text that carries markup comes back as an array of runs, each run a dictionary the transport's
// RichText union accepts (RichTextBold, RichTextItalic, RichTextCode, RichTextUrl and the rest of them, whose
// "text" field is itself RichText - which is what makes nesting legal).
func InlineRich(s string) any {
	runs := inlineRuns(s)
	switch len(runs) {
	case 0:
		return ""
	case 1:
		return runs[0]
	default:
		return runs
	}
}

// inlineKind is one construct the resolver reads: the marker it is written with, the run the transport styles
// it as, and where the finder reports the span of one such construct. A verbatim kind carries its content as
// the agent wrote it: markup characters inside a code span are content, and taking the backslash off them would
// change the text the reader is meant to copy.
type inlineKind struct {
	marker    string
	runType   string
	find      func(string) []int
	verbatim  bool
}

// The double-character marker of row 4.3. Strikethrough is written twice here even though the package's own
// strikeRe reads Telegram's single-tilde form: markdown writes `~~x~~`, and matching it with the single-tilde
// rule would mint a strikethrough whose content begins with a tilde (measured on the first run of this row's
// test: `~~struck~~` came back as a run of "~struck"). Spoiler needs no new pattern - the package's spoilerRe is
// already the double-pipe form. The content class excludes the marker character, which is what keeps "~~~~" and
// "a ||| b" from minting an empty run out of punctuation the agent did not ask for.
var (
	doubleStrikeRe = regexp.MustCompile("~~([^~]+)~~")
	markedRe       = regexp.MustCompile("==([^=]+)==")
)

// inlineKinds are the inline constructs read today. The order is not the order they are found in but the
// order they win by at the same start: a longer marker at the same column is the one the agent wrote.
var inlineKinds = []inlineKind{
	{marker: "`", runType: "code", find: func(s string) []int { return unescapedMatch(s, codeRe) }, verbatim: true},
	{marker: "**", runType: "bold", find: func(s string) []int { return unescapedMatch(s, boldRe) }},
	{marker: "~~", runType: "strikethrough", find: func(s string) []int { return unescapedMatch(s, doubleStrikeRe) }},
	{marker: "||", runType: "spoiler", find: func(s string) []int { return unescapedMatch(s, spoilerRe) }},
	{marker: "==", runType: "marked", find: func(s string) []int { return unescapedMatch(s, markedRe) }},
	{marker: "__", runType: "underline", find: func(s string) []int { return firstSpan(EmphasisSpans(s, "__")) }},
	{marker: "*", runType: "bold", find: func(s string) []int { return unescapedMatch(s, boldSingleRe) }},
	{marker: "_", runType: "italic", find: func(s string) []int { return firstSpan(EmphasisSpans(s, "_")) }},
}

// unescapedMatch finds the first match of re that the agent did not write as a literal. A marker glued to a
// backslash is the character they meant, the same test EmphasisSpans applies to an underscore run with
// isEscaped; without it, "a \*literal asterisk\* here" arrived as a bold run of "literal asterisk" (measured
// in this checkout on 2026-11-16, on the first run of the resolver's own test).
func unescapedMatch(s string, re *regexp.Regexp) []int {
	for start := 0; start < len(s); {
		loc := re.FindStringIndex(s[start:])
		if loc == nil {
			return nil
		}
		span := []int{start + loc[0], start + loc[1]}
		if span[0] > 0 && s[span[0]-1] == '\\' {
			start = span[0] + 1
			continue
		}
		return span
	}
	return nil
}

// firstInlineSpan returns the earliest construct in s and the kind it is. A construct that starts where
// another starts is the shorter one only when the longer one does not fit - "**x**" is bold twice over, not
// bold and then an italic-looking run starting inside it.
func firstInlineSpan(s string) ([]int, *inlineKind) {
	var best []int
	var bestKind *inlineKind
	for i := range inlineKinds {
		kind := &inlineKinds[i]
		span := kind.find(s)
		if span == nil || span[0] < 0 {
			continue
		}
		if best == nil || span[0] < best[0] {
			best, bestKind = span, kind
			continue
		}
		if span[0] == best[0] && (span[1]-span[0]) > (best[1]-best[0]) {
			best, bestKind = span, kind
		}
	}
	return best, bestKind
}

// inlineRuns walks s from the front, taking the text before each construct as plain text and the construct as
// a run whose content is resolved by the same walk. Adjacent plain pieces are joined, so a sentence broken by
// three runs does not arrive as nine strings.
func inlineRuns(s string) []any {
	var out []any
	add := func(v any) {
		if v == nil {
			return
		}
		if plain, isPlain := v.(string); isPlain {
			if plain == "" {
				return
			}
			// A sentence broken by three runs does not arrive as nine strings: text on both sides of a run
			// belongs to one plain run.
			if n := len(out); n > 0 {
				if before, wasPlain := out[n-1].(string); wasPlain {
					out[n-1] = before + plain
					return
				}
			}
		}
		out = append(out, v)
	}
	rest := s
	for len(rest) > 0 {
		span, kind := firstInlineSpan(rest)
		if span == nil {
			add(unescapeInline(rest))
			break
		}
		if span[0] > 0 {
			add(unescapeInline(rest[:span[0]]))
		}
		inner := rest[span[0]+len(kind.marker) : span[1]-len(kind.marker)]
		if kind.verbatim {
			// A code run carries the span's content exactly as the agent wrote it: the transport reads no
			// markup inside RichTextCode, so "a*b_c" stays "a*b_c" and no recursion, no unescape.
			add(map[string]any{"type": kind.runType, "text": inner})
			rest = rest[span[1]:]
			continue
		}
		add(map[string]any{"type": kind.runType, "text": InlineRich(inner)})
		rest = rest[span[1]:]
	}
	return out
}

// unescapeInline takes the backslash off a character the agent wrote as a literal. It is the reading the
// stripping path did with UnescapeRichText over text it had already escaped for MarkdownV2; here it runs over
// the agent's own text, once.
func unescapeInline(s string) string {
	if !strings.ContainsRune(s, '\\') {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) && isEscapable(s[i+1]) {
			i++
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// isEscapable lists the characters markdown gives a meaning in prose: a backslash before any of them says the
// agent meant the character itself. A backslash before anything else is the agent's own text and stays.
func isEscapable(c byte) bool {
	return strings.IndexByte("*_`~|[]()#$+-=.!>{}\\\"", c) >= 0
}
