package format

import (
	"regexp"
	"strings"
)

const MaxMessageLength = 4096

// Telegram MarkdownV2 entity patterns. Group 1 holds the inner text for
// single-entity patterns; link patterns carry label and url in groups 1 and 2.
var (
	codeRe      = regexp.MustCompile("`([^`]*)`")
	boldRe      = regexp.MustCompile("\\*\\*([^*]+)\\*\\*")
	italicRe    = regexp.MustCompile("_([^_]+)_")
	underlineRe = regexp.MustCompile("__(.+?)__")
	strikeRe    = regexp.MustCompile("~(.+?)~")
	spoilerRe   = regexp.MustCompile("\\|\\|(.+?)\\|\\|")
	linkRe      = regexp.MustCompile("\\[([^\\]]*)\\]\\(([^)]*)\\)")
)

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
	flushPre := func() {
		if inPre {
			out = append(out, "```")
			out = append(out, strings.Join(preLines, "\n"))
			out = append(out, "```")
			preLines = nil
			inPre = false
		}
	}
	for _, line := range lines {
		trimmed := strings.TrimRight(line, " \t")
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			if !inPre {
				inPre = true
				preLines = []string{}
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
		j := 1
		for j < len(s) && (s[j] == ' ' || (s[j] >= '0' && s[j] <= '9')) {
			j++
		}
		if j > 1 && (j >= 2 || s[1] == ' ') {
			return j
		}
	}
	if c >= '0' && c <= '9' {
		j := 0
		for j < len(s) && (s[j] == ' ' || (s[j] >= '0' && s[j] <= '9')) {
			j++
		}
		if j > 1 && s[j-1] == ' ' {
			return j
		}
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
		case strings.HasPrefix(m, "_") && !strings.HasPrefix(m, "__"):
			content := italicRe.FindStringSubmatch(m)[1]
			out.WriteString("_")
			out.WriteString(escapeTelegram(content))
			out.WriteString("_")
		case strings.HasPrefix(m, "__"):
			content := underlineRe.FindStringSubmatch(m)[1]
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
	consider(italicRe.FindStringIndex(s))
	consider(underlineRe.FindStringIndex(s))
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

// Chunk splits text into telegram-safe message chunks.
func Chunk(text string, limit int) []string {
	if limit <= 0 {
		limit = MaxMessageLength
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	if len(text) <= limit {
		return []string{text}
	}
	var out []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimRight(line, " \t")
		words := strings.Fields(line)
		if len(words) == 0 {
			continue
		}
		cur := ""
		flushLine := func() {
			if cur != "" {
				out = append(out, cur)
				cur = ""
			}
		}
		for _, w := range words {
			if len(w) > limit {
				flushLine()
				for len(w) > limit {
					out = append(out, w[:limit])
					w = w[limit:]
				}
				if w != "" {
					out = append(out, w)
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
		flushLine()
	}
	return out
}

// escapeUrl escapes characters that would break Telegram link parsing while
// leaving ordinary characters (like dots in domains) untouched.
func escapeUrl(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	return strings.NewReplacer("[", "\\[", "]", "\\]", "(", "\\(", ")", "\\)").Replace(s)
}
