package telegram

import (
	"regexp"
	"strconv"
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
	return InlineRichWith(nil, s)
}

// InlineRichWith resolves the same prose when the answer it belongs to carries footnote definitions: a marker
// `[^id]` is a link only when a definition of that id exists somewhere in the answer, and the number it shows is
// the order in which the marker first appeared. A resolver without the table cannot know either, so it leaves the
// marker as the agent wrote it - which is the reading row 4.7 asks for.
func InlineRichWith(f *Footnotes, s string) any {
	runs := inlineRuns(f, s)
	switch len(runs) {
	case 0:
		return ""
	case 1:
		return runs[0]
	default:
		return runs
	}
}

// Footnotes are the definitions the block reader took out of the answer, in the order the agent wrote them, with
// the number each marker gets on its first use.
type Footnotes struct {
	Order  []string
	Text   map[string]string
	Number map[string]int
}

func NewFootnotes() *Footnotes {
	return &Footnotes{Text: map[string]string{}, Number: map[string]int{}}
}

// Has reports whether the answer defines this footnote at all.
func (f *Footnotes) Has(id string) bool {
	if f == nil {
		return false
	}
	_, ok := f.Text[id]
	return ok
}

// NumberOf hands out the marker's number: the order of first appearance, not the digits the agent wrote, because
// the agent writes [^note] and [^1] in the same answer and the reader counts what they see.
func (f *Footnotes) NumberOf(id string) string {
	if f == nil {
		return ""
	}
	if n, ok := f.Number[id]; ok {
		return strconv.Itoa(n)
	}
	f.Number[id] = len(f.Number) + 1
	return strconv.Itoa(f.Number[id])
}

// The three constructs whose open and close differ, or whose span is delivered as written when the reading
// declines it. Each is read before the marker table, because `[a](b)` and `$x$` start with characters no marker
// in that table uses.
var (
	richLinkRe = regexp.MustCompile(`(!?)\[([^\]]*)\]\(([^)\s]*)\)`)
	footnoteRe = regexp.MustCompile(`\[\^([^\]\s]+)\]`)
	dollarRe   = regexp.MustCompile(`\$([^$\n]*)\$`)
	// mathOperatorRe is one half of the reading that tells a formula from money: an operator standing between two
	// digits. Design decision 7 of the change rejects minting a formula from any pair of dollars for exactly the
	// measured answer "It costs $5 and $6 today."
	mathOperatorRe = regexp.MustCompile(`[0-9]\s*[=+\-*/<>]\s*[0-9]`)
)

// isFormula reads design decision 7: the span has no space at either edge and carries a mathematical marker - a
// LaTeX command, a superscript or subscript, braces, or an operator between numbers.
func isFormula(inner string) bool {
	if inner == "" || inner != strings.TrimSpace(inner) {
		return false
	}
	return strings.ContainsAny(inner, "\\^_{}") || mathOperatorRe.MatchString(inner)
}

// unescapedSubmatch finds the first match the agent did not write as a literal and returns it with its groups.
func unescapedSubmatch(re *regexp.Regexp, s string) []string {
	for start := 0; start < len(s); {
		loc := re.FindStringIndex(s[start:])
		if loc == nil {
			return nil
		}
		from, to := start+loc[0], start+loc[1]
		if from > 0 && s[from-1] == '\\' {
			start = from + 1
			continue
		}
		return re.FindStringSubmatch(s[from:to])
	}
	return nil
}

// inlineKind is one construct the resolver reads: the marker it is written with, the run the transport styles
// it as, and where the finder reports the span of one such construct. A verbatim kind carries its content as
// the agent wrote it: markup characters inside a code span are content, and taking the backslash off them would
// change the text the reader is meant to copy.
type inlineKind struct {
	marker   string
	runType  string
	find     func(string) []int
	verbatim bool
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
func inlineRuns(f *Footnotes, s string) []any {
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
		irSpan, irRun := firstIrregularSpan(f, rest)
		if irSpan != nil && (span == nil || irSpan[0] < span[0] || (irSpan[0] == span[0] && irSpan[1]-irSpan[0] > span[1]-span[0])) {
			if irSpan[0] > 0 {
				add(unescapeInline(rest[:irSpan[0]]))
			}
			if irRun == nil {
				// The reading declined the construct, so the span is the agent's own text: an image with no
				// address, a pair of dollars around money, a marker with no definition.
				add(rest[irSpan[0]:irSpan[1]])
			} else {
				add(irRun)
			}
			rest = rest[irSpan[1]:]
			continue
		}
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
		add(map[string]any{"type": kind.runType, "text": InlineRichWith(f, inner)})
		rest = rest[span[1]:]
	}
	return out
}

// firstIrregularSpan reads the constructs the marker table cannot express: a link with its address, an image
// rendered as its text (design decision 6: no media path exists in this bridge, so the description or the address
// arrives and no stray marker does), a formula when the span reads as one, and a footnote marker whose definition
// the answer carries. A nil run means the span was read and declined: the text arrives exactly as written.
func firstIrregularSpan(f *Footnotes, s string) ([]int, any) {
	var best []int
	var bestRun any
	take := func(span []int, run any) {
		if span == nil {
			return
		}
		if best == nil || span[0] < best[0] || (span[0] == best[0] && span[1]-span[0] > best[1]-best[0]) {
			best, bestRun = span, run
		}
	}
	if m := unescapedSubmatch(richLinkRe, s); m != nil {
		loc := []int{strings.Index(s, m[0]), strings.Index(s, m[0]) + len(m[0])}
		label, addr := m[2], m[3]
		if m[1] == "!" {
			// An image link renders as text: the description when the agent wrote one, the address when they
			// did not, and never the exclamation or the brackets.
			if label == "" {
				take(loc, addr)
			} else {
				take(loc, InlineRichWith(f, label))
			}
		} else {
			text := label
			if text == "" {
				text = addr
			}
			take(loc, map[string]any{"type": "url", "text": InlineRichWith(f, text), "url": addr})
		}
	}
	if m := unescapedSubmatch(dollarRe, s); m != nil {
		loc := []int{strings.Index(s, m[0]), strings.Index(s, m[0]) + len(m[0])}
		if isFormula(m[1]) {
			take(loc, map[string]any{"type": "mathematical_expression", "expression": m[1]})
		} else {
			take(loc, nil)
		}
	}
	if m := unescapedSubmatch(footnoteRe, s); m != nil && f.Has(m[1]) {
		loc := []int{strings.Index(s, m[0]), strings.Index(s, m[0]) + len(m[0])}
		take(loc, map[string]any{"type": "reference_link", "text": f.NumberOf(m[1]), "reference_name": m[1]})
	}
	return best, bestRun
}

// carriedImage is one image link the block reader lifts out of prose: an image whose address is an
// HTTP address the send carries as a native photo block (row 1.3 of telegram-rich-surfaces). An image
// whose address is not HTTP stays in the text - the resolver's own image reading delivers it as its
// description or its address, exactly as before.
type carriedImage struct {
	label string
	addr  string
}

// splitCarriedImages cuts prose into ordered segments: plain text and the carried images between them.
// A link the agent wrote as a literal (a backslash in front of it) is not carried, and neither is an
// image whose address is not HTTP: both stay text and the resolver reads them as it reads today.
func splitCarriedImages(s string) []any {
	matches := richLinkRe.FindAllStringSubmatchIndex(s, -1)
	var segs []any
	prev := 0
	for _, m := range matches {
		from, to := m[0], m[1]
		if from > 0 && s[from-1] == '\\' {
			continue
		}
		isImage := m[2] < m[3] && s[m[2]] == '!'
		addr := s[m[6]:m[7]]
		if !isImage || (!strings.HasPrefix(addr, "http://") && !strings.HasPrefix(addr, "https://")) {
			continue
		}
		if from > prev {
			segs = append(segs, s[prev:from])
		}
		segs = append(segs, carriedImage{label: s[m[4]:m[5]], addr: addr})
		prev = to
	}
	if prev < len(s) {
		segs = append(segs, s[prev:])
	}
	return segs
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
