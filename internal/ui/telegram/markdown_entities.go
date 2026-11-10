package telegram

import (
	"regexp"
	"strings"
)

// Telegram MarkdownV2 entity patterns. Group 1 holds the inner text for
// single-entity patterns; link patterns carry label and url in groups 1 and 2.
var (
	codeRe       = regexp.MustCompile("`([^`]*)`")
	boldRe       = regexp.MustCompile("\\*\\*([^*]+)\\*\\*")
	boldSingleRe = regexp.MustCompile("\\*([^*]+)\\*")
	strikeRe     = regexp.MustCompile("~(.+?)~")
	spoilerRe    = regexp.MustCompile("\\|\\|(.+?)\\|\\|")
	linkRe       = regexp.MustCompile("\\[([^\\]]*)\\]\\(([^)]*)\\)")
)

// Underscore emphasis is not recognised by a regex pair: EmphasisSpans in
// emphasis.go decides which underscore runs are delimiters, so an identifier is
// never read as markup.

// ToTelegram converts markdown-ish assistant text into Telegram MarkdownV2
// compatible text. Telegram supports bold (*text*), italic (_text_),
// underline (__text__), strikethrough (~text~), spoiler (||text||),
// inline code (`text`), pre-formatted code blocks, block quotes and inline
// links [text](url).
func ToTelegram(text string) string {
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	inPre := false
	var preLines []string
	fenceMarker := "```"
	fenceLang := ""
	flushPre := func() {
		if inPre {
			out = append(out, fenceMarker+fenceLang)
			out = append(out, strings.Join(preLines, "\n"))
			out = append(out, fenceMarker)
			preLines = nil
			inPre = false
		}
	}
	for _, line := range lines {
		trimmed := strings.TrimRight(line, " \t")
		if IsFenceStart(line) {
			if strings.HasPrefix(trimmed, "~~~") {
				fenceMarker = "~~~"
			}
			if !inPre {
				inPre = true
				preLines = []string{}
				fenceLang = strings.TrimSpace(trimmed[len(fenceMarker):])
			} else {
				flushPre()
			}
			continue
		}
		if inPre {
			preLines = append(preLines, trimmed)
			continue
		}
		out = append(out, formatLine(line))
	}
	flushPre()
	return strings.Join(out, "\n")
}

// StripMarkdown converts markdown-ish text into plain text by removing
// block and inline formatting markers while preserving the content.
// Rich blocks (for example the final answer paragraph) carry plain text, so
// markers must not leak through as literal characters.
func StripMarkdown(text string) string {
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		t := strings.TrimRight(line, " \t")
		if n := headingLen(t); n > 0 {
			t = strings.TrimLeft(t[n:], " \t")
		}
		t = strings.TrimLeft(t, " \t")
		if strings.HasPrefix(t, ">") {
			t = strings.TrimLeft(t[1:], " \t")
		}
		if n := listMarkerLen(t); n > 0 {
			t = strings.TrimLeft(t[n:], " \t")
		}
		if horizontalRule(t) {
			continue
		}
		out = append(out, stripInlineMarkers(t))
	}
	return strings.Join(out, "\n")
}

// stripInlineMarkers removes inline markdown formatting markers, keeping content.
// Emphasis is stripped only where EmphasisSpans says a run is a real delimiter, so
// an identifier keeps its underscores, and code span content is delivered verbatim.
func stripInlineMarkers(s string) string {
	s = stripEmphasis(s, "__")
	s = stripEmphasis(s, "_")
	s = outsideCode(s, func(part string) string {
		part = linkRe.ReplaceAllString(part, "${1}")
		part = boldRe.ReplaceAllString(part, "${1}")
		part = boldSingleRe.ReplaceAllString(part, "${1}")
		part = strikeRe.ReplaceAllString(part, "${1}")
		part = spoilerRe.ReplaceAllString(part, "${1}")
		return part
	})
	return s
}

func formatLine(line string) string {
	s := line
	if i := headingLen(s); i > 0 {
		s = strings.TrimLeft(s[i:], " \t")
	}
	s = strings.TrimLeft(s, " \t")
	if strings.HasPrefix(s, ">") {
		s = strings.TrimLeft(s[1:], " \t")
		return "> " + formatInline(s)
	}
	if n := listMarkerLen(s); n > 0 {
		s = strings.TrimLeft(s[n:], " \t")
	}
	if horizontalRule(s) {
		return ""
	}
	return formatInline(s)
}

func headingLen(s string) int {
	count := 0
	for count < len(s) && s[count] == '#' {
		count++
	}
	if count == 0 || count > 6 {
		return 0
	}
	if count < len(s) && (s[count] == ' ' || s[count] == '\t') {
		return count
	}
	return 0
}

func listMarkerLen(s string) int {
	if len(s) == 0 {
		return 0
	}
	c := s[0]
	if c == '-' || c == '*' || c == '+' {
		// A bullet is the bullet and the spaces after it - nothing else. The old reading also swallowed
		// digits and the space after them, so the line of a bulleted list that opened with a number lost
		// that number on its way to the reader.
		j := 1
		for j < len(s) && (s[j] == ' ' || s[j] == '\t') {
			j++
		}
		if j > 1 {
			return j
		}
		return 0
	}
	if c >= '0' && c <= '9' {
		// A number is a list marker only with a delimiter after it - "1. item", "2) item" - which is what
		// markdown requires of an ordered list. A number and a space is prose: the line of an answer that
		// opens with a count, "2 messages of this run were refused by the transport twice", or a year, lost
		// its opening word to the old reading of this rule (row 2.2 of name-what-a-refused-delivery-lost).
		j := 0
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		if j == 0 || j >= len(s) {
			return 0
		}
		if s[j] != '.' && s[j] != ')' {
			return 0
		}
		j++
		if j == len(s) || s[j] == ' ' || s[j] == '\t' {
			return j
		}
		return 0
	}
	return 0
}

func horizontalRule(s string) bool {
	t := strings.TrimRight(s, " \t")
	if len(t) >= 3 && (strings.HasPrefix(t, "---") || strings.HasPrefix(t, "***") || strings.HasPrefix(t, "___")) {
		if len(t) <= 3 || t[3] == ' ' || t[3] == '-' || t[3] == '*' || t[3] == '_' {
			return true
		}
	}
	return false
}

func formatInline(s string) string {
	var out strings.Builder
	rest := s
	for {
		loc := earliestMatch(rest)
		if loc == nil {
			out.WriteString(escapeTelegram(rest))
			break
		}
		out.WriteString(escapeTelegram(rest[:loc[0]]))
		m := rest[loc[0]:loc[1]]
		switch {
		case strings.HasPrefix(m, "`"):
			content := codeRe.FindStringSubmatch(m)[1]
			out.WriteString("`")
			out.WriteString(escapeCode(content))
			out.WriteString("`")
		case strings.HasPrefix(m, "**"):
			content := boldRe.FindStringSubmatch(m)[1]
			out.WriteString("*")
			out.WriteString(escapeTelegram(content))
			out.WriteString("*")
		case strings.HasPrefix(m, "*"):
			content := boldSingleRe.FindStringSubmatch(m)[1]
			out.WriteString("*")
			out.WriteString(escapeTelegram(content))
			out.WriteString("*")
		case strings.HasPrefix(m, "_") && !strings.HasPrefix(m, "__"):
			content := m[1 : len(m)-1]
			out.WriteString("_")
			out.WriteString(escapeTelegram(content))
			out.WriteString("_")
		case strings.HasPrefix(m, "__"):
			content := m[2 : len(m)-2]
			out.WriteString("__")
			out.WriteString(escapeTelegram(content))
			out.WriteString("__")
		case strings.HasPrefix(m, "~"):
			content := strikeRe.FindStringSubmatch(m)[1]
			out.WriteString("~")
			out.WriteString(escapeTelegram(content))
			out.WriteString("~")
		case strings.HasPrefix(m, "||"):
			content := spoilerRe.FindStringSubmatch(m)[1]
			out.WriteString("||")
			out.WriteString(escapeTelegram(content))
			out.WriteString("||")
		case strings.HasPrefix(m, "["):
			sub := linkRe.FindStringSubmatch(m)
			out.WriteString("[" + escapeTelegram(sub[1]) + "](" + escapeUrl(sub[2]) + ")")
		}
		rest = rest[loc[1]:]
	}
	return out.String()
}

// earliestMatch returns the [start, end) span of the first entity in s, or nil.
func earliestMatch(s string) []int {
	best := []int{0, 0}
	found := false
	consider := func(loc []int) {
		if loc == nil {
			return
		}
		if !found || loc[0] < best[0] || (loc[0] == best[0] && loc[1] < best[1]) {
			best = loc
			found = true
		}
	}
	consider(codeRe.FindStringIndex(s))
	consider(boldRe.FindStringIndex(s))
	consider(boldSingleRe.FindStringIndex(s))
	consider(firstSpan(EmphasisSpans(s, "_")))
	consider(firstSpan(EmphasisSpans(s, "__")))
	consider(strikeRe.FindStringIndex(s))
	consider(spoilerRe.FindStringIndex(s))
	consider(linkRe.FindStringIndex(s))
	if !found {
		return nil
	}
	return best
}

func escapeCode(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	return strings.NewReplacer("`", "\\`").Replace(s)
}

func escapeTelegram(s string) string {
	r := strings.NewReplacer(
		"\\", "\\\\",
		"_", `\_`,
		"*", `\*`,
		"`", "\\`",
		"[", `\[`,
		"]", `\]`,
		"(", `\(`,
		")", `\)`,
		"~", `\~`,
		">", `\>`,
		"#", `\#`,
		"+", `\+`,
		"-", `\-`,
		"=", `\=`,
		"|", `\|`,
		"{", `\{`,
		"}", `\}`,
		".", `\.`,
		"!", `\!`,
	)
	return r.Replace(s)
}

// BoldSpans returns the [start, end) spans of bold text in s, where bold is
// marked with a single asterisk on each side (Telegram MarkdownV2 bold
// syntax). A double-asterisk marker is normalised away by the caller before
// spans are computed.
func BoldSpans(s string) [][]int {
	return boldSingleRe.FindAllStringIndex(s, -1)
}

// NormalizeBoldMarkers normalises double-asterisk bold markers (**text**) to
// single-asterisk (*text*) so the bold span conversion consumes them cleanly and
// the markers do not leak into the rendered rich text.
func NormalizeBoldMarkers(s string) string {
	return boldRe.ReplaceAllString(s, "*${1}*")
}

// StripProseInline removes inline markdown markers that have no rich-text
// equivalent (inline code, italics, underline, strikethrough, spoilers, links)
// from resolved prose text, preserving bold markers that the rich-text conversion
// consumes. The result therefore carries no leftover markdown syntax. Underscore
// runs that are not real delimiters are left alone, and code span content is kept
// verbatim.
func StripProseInline(s string) string {
	s = stripEmphasis(s, "__")
	s = stripEmphasis(s, "_")
	s = outsideCode(s, func(part string) string {
		part = linkRe.ReplaceAllString(part, "${1}")
		part = spoilerRe.ReplaceAllString(part, "${1}")
		part = strikeRe.ReplaceAllString(part, "${1}")
		return part
	})
	return s
}

// StripMarkdownTables removes markdown table syntax (leading and trailing
// pipes plus separator rows) from text while keeping the content of table
// rows. Constructs without a rich-text equivalent fall back to this clean text.
func StripMarkdownTables(s string) string {
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		t := strings.TrimRight(line, " \t")
		trimmed := strings.TrimSpace(t)
		if !IsTableRow(line) {
			out = append(out, t)
			continue
		}
		cells := splitTableRow(trimmed)
		if isTableSeparator(cells) {
			continue
		}
		out = append(out, strings.Join(cells, " | "))
	}
	return strings.Join(out, "\n")
}

// splitTableRow splits a markdown table row into trimmed content cells,
// dropping the empty cells produced by the wrapping pipes.
// IsTableRow reports whether a line is a markdown table row: after surrounding whitespace it
// starts with a pipe. One home for the concept, asked the same way by the renderer that turns a
// table into a Telegram rich block and by the stripper that flattens a table into text, which
// used to each write their own pipe test.
func IsTableRow(line string) bool {
	return strings.HasPrefix(strings.TrimSpace(line), "|")
}

// TableCells splits one markdown table row into its trimmed content cells, dropping the empty
// cells the wrapping pipes produce. "| a | b |" yields [a b]; "| --- | :-- |" yields [--- :--].
// A row with leading spaces is still a row: the line is trimmed before the pipes are stripped,
// which is what one of the two copies did and the other forgot to.
func TableCells(line string) []string {
	body := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(line), "|"), "|"))
	parts := strings.Split(body, "|")
	cells := make([]string, 0, len(parts))
	for _, p := range parts {
		if c := strings.TrimSpace(p); c != "" {
			cells = append(cells, c)
		}
	}
	return cells
}

// IsFenceStart reports whether a line opens a code fence: a run of three or more backticks or
// tildes, optionally tagged with a language. A single backtick is inline code, not a fence.
// Trailing spaces after the marker do not stop it being a marker.
func IsFenceStart(line string) bool {
	t := strings.TrimRight(line, " \t")
	return strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~")
}

// splitTableRow splits a markdown table row into trimmed content cells. It is TableCells under
// the name this file already used: the concept has one home.
func splitTableRow(line string) []string { return TableCells(line) }

// isTableSeparator reports whether table cells form a separator row (dashes
// with optional colons), which markdown uses to separate the header row.
func isTableSeparator(cells []string) bool {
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

// Chunk splits text into telegram-safe message chunks, preserving code blocks.
// Prose lines are word-wrapped to the limit; code fences (``` or ~~~) and their
// content are kept together as a single chunk so Telegram can parse them as
// pre-formatted blocks without balance errors.
func Chunk(text string, limit int) []string {
	if limit <= 0 {
		// No budget supplied. Chunk does not invent one: the message length Telegram
		// imposes is declared in internal/telegram, and the caller passes it.
		limit = len(text)
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	if len(text) <= limit {
		return []string{text}
	}

	lines := strings.Split(text, "\n")
	var out []string
	inCode := false
	codeBlock := []string{}
	prose := ""

	flushProse := func() {
		if strings.TrimSpace(prose) == "" {
			prose = ""
			return
		}
		for _, chunk := range wrapProse(prose, limit) {
			out = append(out, chunk)
		}
		prose = ""
	}

	for _, line := range lines {
		trimmed := strings.TrimRight(line, " \t")
		if IsFenceStart(line) {
			flushProse()
			if !inCode {
				inCode = true
				codeBlock = []string{trimmed}
			} else {
				codeBlock = append(codeBlock, trimmed)
				out = append(out, strings.Join(codeBlock, "\n"))
				codeBlock = []string{}
				inCode = false
			}
			continue
		}
		if inCode {
			codeBlock = append(codeBlock, trimmed)
			continue
		}
		if strings.TrimSpace(line) == "" {
			flushProse()
			continue
		}
		if prose == "" {
			prose = line
		} else {
			prose += "\n" + line
		}
	}
	flushProse()
	return out
}

// wrapProse word-wraps prose text (newline-separated lines) into chunks of at
// most limit characters, splitting over-long words at the limit boundary.
func wrapProse(text string, limit int) []string {
	lines := strings.Split(text, "\n")
	var out []string
	cur := ""
	for _, ln := range lines {
		words := strings.Fields(ln)
		for _, w := range words {
			if len(w) > limit {
				if cur != "" {
					out = append(out, cur)
					cur = ""
				}
				for len(w) > limit {
					out = append(out, w[:limit])
					w = w[limit:]
				}
				if w != "" {
					cur = w
				}
				continue
			}
			if cur == "" {
				cur = w
			} else if len(cur)+1+len(w) <= limit {
				cur += " " + w
			} else {
				out = append(out, cur)
				cur = w
			}
		}
		if cur != "" {
			out = append(out, cur)
			cur = ""
		}
	}
	return out
}

// escapeUrl escapes characters that would break Telegram link parsing while
// leaving ordinary characters (like dots in domains) untouched.
func escapeUrl(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	return strings.NewReplacer("[", "\\[", "]", "\\]", "(", "\\(", ")", "\\)").Replace(s)
}
