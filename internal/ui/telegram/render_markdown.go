package telegram

import (
	"regexp"
	"strings"
)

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
	// Footnote definitions are read out of the answer before its blocks are cut: the line that defines a note is
	// not a paragraph of its own, and a marker is a link only when the answer carries the definition it points
	// at (design decision 8).
	answerLines, footnotes := splitFootnoteDefinitions(answerText)
	// proseRich turns one piece of prose - a paragraph, a heading's text, a list item's text - into the rich
	// text the transport styles. Raw markdown goes in and runs come out, which is the order the constructs
	// need: the older reading escaped for MarkdownV2 first and then took markers out in passes, so a backtick
	// span lost its monospace on the way and a link its address. A caller that hands this text it has already
	// spoken (resolveProse false) keeps the stripping path, because no markdown is left in it to read.
	proseRich := func(s string) any {
		if !resolveProse {
			return ProseRichText(s)
		}
		return InlineRichWith(footnotes, s)
	}
	var blocks []map[string]any
	var prose strings.Builder
	flushProse := func() {
		paraText := strings.TrimSpace(prose.String())
		prose.Reset()
		if paraText == "" {
			return
		}
		for _, chunk := range SplitRichText(paraText, paragraphLimit) {
			if chunk = strings.TrimSpace(chunk); chunk != "" {
				blocks = append(blocks, RichBlockParagraph(proseRich(chunk)))
			}
		}
	}
	var list *ListRun
	// blankInsideList records that a blank line was seen while a list run was open: the next line decides
	// whether it is a paragraph inside the item or the prose that ended the list.
	blankInsideList := false
	flushList := func() {
		if list == nil {
			return
		}
		if b := RichListBlock(list, proseRich); b != nil {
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
				cell := map[string]any{"text": proseRich(c)}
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
	for _, line := range answerLines {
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
			lang = NormaliseLanguage(FenceLanguage(trimmed))
			code.Reset()
			continue
		}
		if size := HeadingSize(trimmed); size > 0 {
			flushProse()
			flushList()
			blocks = append(blocks, RichBlockHeading(size, proseRich(strings.TrimSpace(strings.TrimLeft(trimmed[size:], " \t")))))
			continue
		}
		if item, ok := ParseListItem(trimmed); ok {
			flushProse()
			indent := item.Indent
			if list == nil || !list.Accepts(item, indent) {
				flushList()
				list = &ListRun{Ordered: item.Ordered, BaseIndent: indent, Depth: 1}
			}
			list.Add(item, indent)
			blankInsideList = false
			continue
		}
		if list != nil {
			// A line that is not an item is either the item's own continuation or the end of the list. Markdown
			// reads a deeper line, and any line at the margin with no blank line above it, as the item running
			// over; with a blank line between, only a line indented into the item still belongs to it. Reading
			// every non-item line as the end of the run is what made a list of two arrive as "1." and "1.": the
			// paragraph under the first item split the list and the second item started counting again.
			if trimmed == "" {
				flushProse()
				blankInsideList = true
				continue
			}
			if !endsTheRunLine(trimmed) && list.ContinuesItem(LeadingSpaces(line), blankInsideList) {
				list.ContinueItem(trimmed, blankInsideList)
				blankInsideList = false
				continue
			}
			flushList()
			blankInsideList = false
		}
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
	// A definition becomes the reference its markers point at, delivered once at the end of the answer in the
	// order the agent wrote the definitions, under the name the marker used. A definition the answer never
	// references still arrives: the note is the agent's own text, and dropping it because no marker reached it
	// would be the renderer choosing what the reader may read.
	for _, id := range footnotes.Order {
		blocks = append(blocks, RichBlockParagraph(map[string]any{
			"type": "reference",
			"text": InlineRich(footnotes.Text[id]),
			"name": id,
		}))
	}
	return blocks
}

// footnoteDefinitionRe reads the line markdown writes a footnote definition with: the marker in brackets, a
// colon, and the note on the same line.
var footnoteDefinitionRe = regexp.MustCompile(`^\[\^([^\]\s]+)\]:\s*(.*)$`)

// splitFootnoteDefinitions takes those lines out of the answer's lines and returns the definitions with the
// order they were written in. A definition is read as the one line it is: an answer that hangs a paragraph
// under a definition line by indenting it would have that paragraph read as prose by the block loop anyway,
// and a note the agent wrote on one line is what an agent writes in practice (measured in this checkout on
// 2026-11-16 across the answers this bridge renders).
func splitFootnoteDefinitions(answerText string) ([]string, *Footnotes) {
	f := NewFootnotes()
	kept := []string{}
	for _, line := range strings.Split(answerText, "\n") {
		if m := footnoteDefinitionRe.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
			if _, seen := f.Text[m[1]]; !seen {
				f.Order = append(f.Order, m[1])
			}
			f.Text[m[1]] = strings.TrimSpace(m[2])
			continue
		}
		kept = append(kept, line)
	}
	return kept, f
}

// richListBlock renders a finished list run as a Telegram rich list block. The run
// already holds the items, their style and their checkbox state: this is the one place
// that turns them into Telegram block dictionaries, and it stays in the bridge until 4.4
// moves the rendering itself, because these dictionaries are transport shapes.
func RichListBlock(l *ListRun, resolve func(string) any) map[string]any {
	if l == nil || len(l.Items) == 0 {
		return nil
	}
	items := make([]any, 0, len(l.Items))
	for i := range l.Items {
		if strings.TrimSpace(l.Items[i].Text) == "" && len(l.Items[i].Inside) == 0 {
			continue
		}
		blocks := make([]map[string]any, 0, 1+len(l.Items[i].Inside))
		if text := strings.TrimSpace(l.Items[i].Text); text != "" {
			blocks = append(blocks, RichBlockParagraph(resolve(text)))
		}
		for _, para := range l.Items[i].Inside {
			if para = strings.TrimSpace(para); para != "" {
				blocks = append(blocks, RichBlockParagraph(resolve(para)))
			}
		}
		for _, child := range l.Items[i].Children {
			if nested := RichListBlock(child, resolve); nested != nil {
				blocks = append(blocks, nested)
			}
		}
		item := map[string]any{"blocks": blocks}
		if l.Items[i].Task {
			item["has_checkbox"] = true
			item["is_checked"] = l.Items[i].Checked
		}
		if l.Ordered {
			item["type"] = "1"
			item["value"] = l.ValueAt(i)
		}
		items = append(items, item)
	}
	if len(items) == 0 {
		return nil
	}
	return RichBlockList(items)
}

// endsTheRunLine reports a line that is not a list item and not the item's continuation either: it is a block
// construct of its own, and the list ends in front of it. A quote and a rule are the two that a lazy
// continuation would otherwise swallow into the item's text.
func endsTheRunLine(trimmed string) bool {
	if strings.HasPrefix(trimmed, ">") {
		return true
	}
	return horizontalRule(trimmed)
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
