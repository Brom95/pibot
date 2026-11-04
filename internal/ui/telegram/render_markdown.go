package telegram

import "strings"

// Markdown to rich blocks: rendering an answer, thinking text and interim stream text
// into Telegram rich blocks, with entity encoding and paragraph splitting.
// paragraphLimit comes from the caller: Telegram imposes the budget, and the presentation may
// not import the transport, so the bridge reads the budget and passes it down (Decision 15).

// richBlocksFromMarkdown converts markdown-ish assistant text (the final
// answer, and thinking content) into Telegram rich blocks. Fenced code regions
// become preformatted blocks carrying clean code text (with the fence language
// when detected); ATX headings become section heading blocks; markdown lists
// become list blocks; prose becomes paragraph blocks with Telegram markdown
// resolved (resolveProse). Block-level constructs survive instead of being
// stripped into plain text, and over-long prose is split into several paragraph
// blocks without truncating content, so plain answers are unaffected.
func RichBlocksFromMarkdown(text string, resolveProse bool, paragraphLimit int) []map[string]any {
	answerText := strings.TrimSpace(text)
	if answerText == "" {
		return nil
	}
	resolve := func(s string) string {
		if resolveProse {
			return ToTelegram(s)
		}
		return s
	}
	var blocks []map[string]any
	var prose strings.Builder
	flushProse := func() {
		paraText := strings.TrimSpace(prose.String())
		prose.Reset()
		if paraText == "" {
			return
		}
		if resolveProse {
			paraText = ToTelegram(paraText)
		}
		for _, chunk := range SplitRichText(paraText, paragraphLimit) {
			if chunk = strings.TrimSpace(chunk); chunk != "" {
				blocks = append(blocks, RichBlockParagraph(ProseRichText(chunk)))
			}
		}
	}
	var list *ListRun
	flushList := func() {
		if list == nil {
			return
		}
		if b := RichListBlock(list, resolve); b != nil {
			blocks = append(blocks, b)
		}
		list = nil
	}
	var tableRows [][]string
	flushTable := func() {
		if len(tableRows) == 0 {
			return
		}
		rows := make([][]any, 0, len(tableRows))
		for i, row := range tableRows {
			cells := make([]any, 0, len(row))
			for _, c := range row {
				cell := map[string]any{"text": ProseRichText(c)}
				if i == 0 {
					cell["is_header"] = true
				}
				cells = append(cells, cell)
			}
			rows = append(rows, cells)
		}
		blocks = append(blocks, RichBlockTable(rows))
		tableRows = nil
	}
	inFence := false
	lang := ""
	var code strings.Builder
	flushCode := func() {
		if inFence {
			flushProse()
			blocks = append(blocks, RichBlockPreformatted(lang, strings.TrimSpace(code.String())))
			code.Reset()
			inFence = false
		}
	}
	for _, line := range strings.Split(answerText, "\n") {
		trimmed := strings.TrimRight(line, " \t")
		if inFence {
			if IsFenceEnd(trimmed) {
				flushCode()
			} else {
				code.WriteString(line)
				code.WriteString("\n")
			}
			continue
		}
		if IsTableRow(trimmed) {
			flushProse()
			flushList()
			cells := TableCells(trimmed)
			if len(cells) >= 2 && !IsTableSeparatorRow(cells) {
				tableRows = append(tableRows, cells)
			}
			continue
		}
		flushTable()
		if IsFenceStart(trimmed) {
			inFence = true
			lang = FenceLanguage(trimmed)
			code.Reset()
			continue
		}
		if size := HeadingSize(trimmed); size > 0 {
			flushProse()
			flushList()
			blocks = append(blocks, RichBlockHeading(size, RichText(UnescapeRichText(resolve(strings.TrimSpace(strings.TrimLeft(trimmed[size:], " \t")))))))
			continue
		}
		if item, ok := ParseListItem(trimmed); ok {
			indent := item.Indent
			if list == nil || !list.Accepts(item, indent) {
				flushList()
				list = &ListRun{Ordered: item.Ordered, BaseIndent: indent}
			}
			list.Add(item, indent)
			continue
		}
		flushList()
		if strings.TrimSpace(trimmed) == "" {
			// A blank line terminates the current markdown paragraph.
			flushProse()
			continue
		}
		prose.WriteString(line)
		prose.WriteString("\n")
	}
	flushCode()
	flushProse()
	flushTable()
	flushList()
	return blocks
}

// richListBlock renders a finished list run as a Telegram rich list block. The run
// already holds the items, their style and their checkbox state: this is the one place
// that turns them into Telegram block dictionaries, and it stays in the bridge until 4.4
// moves the rendering itself, because these dictionaries are transport shapes.
func RichListBlock(l *ListRun, resolve func(string) string) map[string]any {
	if l == nil || len(l.Items) == 0 {
		return nil
	}
	items := make([]any, 0, len(l.Items))
	for i := range l.Items {
		if strings.TrimSpace(l.Items[i].Text) == "" {
			continue
		}
		item := map[string]any{
			"blocks": []map[string]any{RichBlockParagraph(ProseRichText(resolve(l.Items[i].Text)))},
		}
		if l.Items[i].Task {
			item["has_checkbox"] = true
			item["is_checked"] = l.Items[i].Checked
		}
		if l.Ordered {
			item["type"] = "1"
			item["value"] = i + 1
		}
		items = append(items, item)
	}
	if len(items) == 0 {
		return nil
	}
	return RichBlockList(items)
}

// isFenceEnd reports whether a line closes a code fence: a bare run of fence
// marker characters (backticks and/or tildes).
func IsFenceEnd(line string) bool {
	if line == "" {
		return false
	}
	for _, r := range line {
		if r != '`' && r != '~' {
			return false
		}
	}
	return true
}

// fenceLanguage extracts the optional language tag from a fence opening line.
func FenceLanguage(line string) string {
	s := strings.TrimSpace(line)
	s = strings.TrimLeft(s, "`~")
	return strings.TrimSpace(s)
}
