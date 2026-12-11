package telegram

import (
	"regexp"
	"strings"
	"unicode/utf8"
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
// pullQuoteMaxRunes is the budget a closing quotation must stay inside to travel as a pull quotation:
// a pull is centered text meant for a few words, and a quotation past it reads as the block it is today.
const pullQuoteMaxRunes = 300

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
		// An image whose address is HTTP is lifted out of the prose into a native photo block (row 1.3 of
		// telegram-rich-surfaces): the text around it keeps its paragraph path, and the block travels in the
		// answer's order between the paragraphs the image cut it from. Text the bridge has already spoken
		// (resolveProse false) carries no markdown to read, so it keeps the whole path untouched.
		if !resolveProse {
			for _, chunk := range SplitRichText(paraText, paragraphLimit) {
				if chunk = strings.TrimSpace(chunk); chunk != "" {
					blocks = append(blocks, RichBlockParagraph(proseRich(chunk)))
				}
			}
			return
		}
		// photoBlock mints one carried image: the media at its address and the agent's description as the
		// caption, left off when the label carries nothing.
		photoBlock := func(img carriedImage) map[string]any {
			var caption any
			if strings.TrimSpace(img.label) != "" {
				caption = proseRich(img.label)
			}
			return RichBlockPhoto(img.addr, caption)
		}
		segs := splitCarriedImages(paraText)
		for i := 0; i < len(segs); {
			if _, isImg := segs[i].(carriedImage); isImg {
				// Carried images that stand together group into one collage keeping their order (row 1.4 of
				// telegram-rich-surfaces); a single image keeps its own photo block, and text between two
				// images keeps them apart.
				j := i
				var imgs []carriedImage
				for j < len(segs) {
					next, more := segs[j].(carriedImage)
					if more {
						imgs = append(imgs, next)
						j++
						continue
					}
					// Lines of one paragraph are joined with newlines, so the images of two lines stand
					// apart by a whitespace segment: it does not break the run, and the collage needs no
					// text of its own between its elements.
					if text, isText := segs[j].(string); isText && strings.TrimSpace(text) == "" {
						j++
						continue
					}
					break
				}
				if len(imgs) == 1 {
					blocks = append(blocks, photoBlock(imgs[0]))
				} else {
					elements := make([]map[string]any, 0, len(imgs))
					for _, img := range imgs {
						elements = append(elements, photoBlock(img))
					}
					blocks = append(blocks, map[string]any{"type": "collage", "blocks": elements})
				}
				i = j
				continue
			}
			for _, chunk := range SplitRichText(segs[i].(string), paragraphLimit) {
				if chunk = strings.TrimSpace(chunk); chunk != "" {
					blocks = append(blocks, RichBlockParagraph(proseRich(chunk)))
				}
			}
			i++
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
	// tableAlign carries what the separator row marked: one entry per column, left, center or right, empty where
	// the author wrote no colon. The separator row itself never becomes a row, but what it says about its columns
	// applies to every cell under it, headers included (design decision 5.3).
	var tableAlign []string
	flushTable := func() {
		if len(tableRows) == 0 {
			return
		}
		rows := make([][]any, 0, len(tableRows))
		for i, row := range tableRows {
			cells := make([]any, 0, len(row))
			for c, cellText := range row {
				cell := map[string]any{"text": proseRich(cellText)}
				if i == 0 {
					cell["is_header"] = true
				}
				if c < len(tableAlign) && tableAlign[c] != "" {
					cell["align"] = tableAlign[c]
				}
				cells = append(cells, cell)
			}
			rows = append(rows, cells)
		}
		blocks = append(blocks, RichBlockTable(rows))
		tableRows = nil
		tableAlign = nil
	}
	// A quotation is collected line by line and minted as one block: markdown reads consecutive `>` lines as one
	// quotation even when a bare `>` inside it separates two paragraphs. A quoted line under an open list is the
	// item's own continuation and is read there, not here.
	var quote []string
	flushQuote := func() {
		if quote == nil {
			return
		}
		var paragraphs []string
		var cur strings.Builder
		for _, q := range quote {
			if q == "" {
				if cur.String() != "" {
					paragraphs = append(paragraphs, strings.TrimSpace(cur.String()))
					cur.Reset()
				}
				continue
			}
			if cur.Len() > 0 {
				cur.WriteString("\n")
			}
			cur.WriteString(q)
		}
		if cur.String() != "" {
			paragraphs = append(paragraphs, strings.TrimSpace(cur.String()))
		}
		quote = nil
		if len(paragraphs) == 0 {
			return
		}
		inner := make([]map[string]any, 0, len(paragraphs))
		for _, p := range paragraphs {
			inner = append(inner, RichBlockParagraph(proseRich(p)))
		}
		blocks = append(blocks, map[string]any{"type": "blockquote", "blocks": inner})
	}
	inFence := false
	inMath := false
	lang := ""
	var code strings.Builder
	flushCode := func() {
		if inFence {
			flushProse()
			text := strings.TrimSpace(code.String())
			if inMath {
				// A fence tagged math is a formula, not code: the block carries the expression and no language,
				// because the word `math` is the tag the agent wrote, not a language the reader would be told.
				blocks = append(blocks, map[string]any{"type": "mathematical_expression", "expression": text})
			} else {
				blocks = append(blocks, RichBlockPreformatted(lang, text))
			}
			code.Reset()
			inFence = false
			inMath = false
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
		if quote != nil || (list == nil && strings.HasPrefix(trimmed, ">")) {
			if strings.HasPrefix(trimmed, ">") {
				if quote == nil {
					quote = []string{}
				}
				quote = append(quote, quoteBody(trimmed))
				continue
			}
			if trimmed == "" && quote != nil {
				// A bare `>` between two quoted lines is the quotation's own paragraph break.
				quote = append(quote, "")
				continue
			}
			flushQuote()
		}
		if IsTableRow(trimmed) {
			flushProse()
			flushList()
			cells := TableCells(trimmed)
			if len(cells) >= 2 {
				if IsTableSeparatorRow(cells) {
					tableAlign = TableAlignments(cells)
				} else {
					tableRows = append(tableRows, cells)
				}
			}
			continue
		}
		flushTable()
		if IsFenceStart(trimmed) {
			inFence = true
			inMath = strings.EqualFold(FenceLanguage(trimmed), "math")
			lang = NormaliseLanguage(FenceLanguage(trimmed))
			code.Reset()
			continue
		}
		if expr, ok := displayMath(trimmed); ok {
			flushProse()
			flushList()
			blocks = append(blocks, map[string]any{"type": "mathematical_expression", "expression": expr})
			continue
		}
		if level, rule := ruleLine(trimmed); rule {
			if level > 0 && strings.TrimSpace(prose.String()) != "" {
				// The rule underlines the paragraph it sits directly under: markdown reads `===` as a heading of
				// level 1 and `---` as one of level 2, and the dashes never reach the reader.
				headText := strings.TrimSpace(prose.String())
				prose.Reset()
				flushList()
				blocks = append(blocks, RichBlockHeading(level, proseRich(headText)))
				continue
			}
			flushProse()
			flushList()
			blocks = append(blocks, RichBlockDivider())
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
				// A quoted line under an item belongs to the item; its `>` is the quotation's marker, not text the
				// reader was asked to see.
				if strings.HasPrefix(trimmed, ">") {
					trimmed = quoteBody(trimmed)
				}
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
	flushQuote()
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
	// A quotation that closes the answer and is short enough to read as a pull travels as a pull
	// quotation (row 1.5 of telegram-rich-surfaces): the centered text carries the agent's closing words.
	// A quotation too long for the pull keeps the block shape it carries today, and a quotation with prose
	// after it is not a closing quotation and keeps its block too.
	if n := len(blocks); n > 0 {
		blk := blocks[n-1]
		if blk["type"] == "blockquote" {
			if inner, ok := blk["blocks"].([]map[string]any); ok && len(inner) == 1 {
				if utf8.RuneCountInString(RichTextPlain(inner[0])) <= pullQuoteMaxRunes {
					blocks[n-1] = map[string]any{"type": "pullquote", "text": inner[0]["text"]}
				}
			}
		}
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
// construct of its own, and the list ends in front of it. A rule is the one a lazy continuation would otherwise
// swallow into the item's text. A quoted line is not: an answer that quotes inside an item is one item's own text
// (row 5.1), and the marker is taken off where the continuation is read.
func endsTheRunLine(trimmed string) bool {
	return horizontalRule(trimmed)
}

// quoteBody takes the quotation markers off a line: markdown lets an author write `> >` for a quote of a quote,
// and none of those markers is text the reader was asked to see.
func quoteBody(trimmed string) string {
	body := strings.TrimSpace(trimmed)
	for strings.HasPrefix(body, ">") {
		body = strings.TrimSpace(body[1:])
	}
	return body
}

// ruleLine reads a line that is only a run of one rule character: `===` underlines as a heading of level 1,
// `---` as one of level 2, and any other run (`***`, `___`) divides without underlining, because markdown gives
// those no setext meaning.
func ruleLine(trimmed string) (int, bool) {
	s := strings.ReplaceAll(trimmed, " ", "")
	if len(s) < 3 {
		return 0, false
	}
	switch s[0] {
	case '=', '-', '*', '_':
	default:
		return 0, false
	}
	for _, r := range s {
		if r != rune(s[0]) {
			return 0, false
		}
	}
	switch s[0] {
	case '=':
		return 1, true
	case '-':
		return 2, true
	}
	return 0, true
}

// displayMath reads a display formula on a line of its own: `$$` at both ends, with something between them.
func displayMath(trimmed string) (string, bool) {
	s := strings.TrimSpace(trimmed)
	if len(s) < 5 || !strings.HasPrefix(s, "$$") || !strings.HasSuffix(s, "$$") {
		return "", false
	}
	inner := strings.TrimSpace(s[2 : len(s)-2])
	if inner == "" {
		return "", false
	}
	return inner, true
}

// TableAlignments reads what the separator row of a table says about its columns: a colon on the left edge only
// asks for left, on the right edge only for right, on both for center, and no colon asks for nothing - which is
// reported as no alignment at all, not as a guessed left.
func TableAlignments(cells []string) []string {
	out := make([]string, 0, len(cells))
	for _, c := range cells {
		s := strings.TrimSpace(c)
		left := strings.HasPrefix(s, ":")
		right := strings.HasSuffix(s, ":")
		switch {
		case left && right:
			out = append(out, "center")
		case left:
			out = append(out, "left")
		case right:
			out = append(out, "right")
		default:
			out = append(out, "")
		}
	}
	return out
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
