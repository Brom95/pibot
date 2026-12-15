package telegram

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/brom/pibot/internal/contract"
)

// Interim and final rich blocks: how a run stream renders into Telegram blocks - the thinking
// placeholder, a tool action as a collapsible details block, a thinking run as a collapsible
// block, an answer paragraph, the run report footer, and the coalescing rules that keep one
// footer per message. Telegram rich block shapes are named here because this package is the
// Telegram side of the interface; it builds them without importing the transport.

// StreamTagForBlock maps a universal block onto its stream tag and text.
func StreamTagForBlock(b *contract.Block) (string, string) {
	if b == nil {
		return "", ""
	}
	switch b.Kind {
	case contract.BlockToolCall:
		// A call is named by its name and carries its arguments in its text. The short hint this path
		// used to fall back to is not shown here: it is one argument picked out of the call and cut
		// short, which is the rendering the reader refused on 2026-11-10 (openspec change
		// show-tool-calls-whole-while-they-run, Decision 1). A call whose text is empty was made with
		// no arguments, and its name is the whole of it.
		text := strings.TrimSpace(b.Text)
		if text == "" {
			text = b.ToolName
		}
		return "preformatted", text
	case contract.BlockThinking:
		return "thinking", b.Text
	case contract.BlockAnswer:
		return "paragraph", b.Text
	case contract.BlockHeading:
		return "heading", b.Text
	case contract.BlockReport:
		// The concept travels, the words are this interface's own: the bridge asks the wording table to
		// say what happened and reads no sentence out of the agent adapter. A concept this interface
		// declines to show (the agent's own status line) stops here rather than falling through to the
		// raw text the adapter handed over. A report rehydrated from a stream tag carries already-worded
		// content and no concept - the tag round trip cannot carry a concept - so that text is shown as
		// it stands, which is named as the limit of the interim path.
		line := ReportLine(b.Report)
		if line == "" {
			if b.Report.Kind != "" {
				return "", ""
			}
			line = b.Text
		}
		return "report", line
	}
	return "", ""
}

// ReportFooterBlock mints the report footer: one collapsible block labeled with
// the report marker, holding the report text as a body-size paragraph. The batch
// path and the interim stream path mint it here, so a report reads the same
// wherever it lands, and it is the only place that labels a report block.
func ReportFooterBlock(richText any) map[string]any {
	return map[string]any{
		"type":    "details",
		"summary": ReportSummary,
		"blocks":  []map[string]any{{"type": "paragraph", "text": richText}},
		"is_open": false,
	}
}

// IsReportFooterBlock reports whether a rendered block is a report footer: the
// collapsible labeled with the report marker.
func IsReportFooterBlock(block map[string]any) bool {
	if block == nil || block["type"] != "details" {
		return false
	}
	return RichTextPlain(block["summary"]) == ReportSummary
}

// FoldReportFooters keeps one report footer per message, not one per report
// block. A message can accumulate several report blocks - a compaction, a retry,
// a summarization - and each of them is minted as its own collapsible labeled
// with the report marker. The label belongs to the message: every report footer
// after the first folds its nested content into the first one, in delivery
// order, and gives up its own block.
//
// Folding never writes through a block map it was given: the same rendered block
// is shared by the draft and the buffer state, so the footer that receives the
// folded content is copied first. That also makes folding idempotent - composing
// the same list twice folds the same footer, never into itself.
func FoldReportFooters(blocks []map[string]any) []map[string]any {
	if len(blocks) < 2 {
		return blocks
	}
	out := make([]map[string]any, 0, len(blocks))
	firstIdx := -1
	folded := false
	for _, blk := range blocks {
		if !IsReportFooterBlock(blk) {
			out = append(out, blk)
			continue
		}
		if firstIdx < 0 {
			firstIdx = len(out)
			out = append(out, blk)
			continue
		}
		if !folded {
			out[firstIdx] = CopyReportFooter(out[firstIdx])
			folded = true
		}
		dst := out[firstIdx]
		nested, _ := dst["blocks"].([]map[string]any)
		extra, _ := blk["blocks"].([]map[string]any)
		merged := make([]map[string]any, 0, len(nested)+len(extra))
		merged = append(merged, nested...)
		merged = append(merged, extra...)
		dst["blocks"] = merged
	}
	return out
}

// CopyReportFooter duplicates a report footer block and its nested block slice,
// so folding writes to the copy instead of to a block map another message
// delivery still holds.
func CopyReportFooter(block map[string]any) map[string]any {
	dup := make(map[string]any, len(block))
	for k, v := range block {
		dup[k] = v
	}
	if nested, ok := block["blocks"].([]map[string]any); ok {
		cp := make([]map[string]any, len(nested))
		copy(cp, nested)
		dup["blocks"] = cp
	}
	return dup
}

// CollapseWorkingBlocks returns the history shape of a working block: a thinking or a
// tool expander arrives folded in a window message. The block is copied rather than
// mutated, because the very same map is standing open in the chat's live draft.
func CollapseWorkingBlocks(blk map[string]any) map[string]any {
	if blk == nil {
		return nil
	}
	kind, _ := blk["type"].(string)
	summary := RichTextPlain(blk["summary"])
	working := kind == "details" && (strings.Contains(summary, ThinkingHeading) || strings.Contains(summary, ToolSummaryPrefix))
	if !working {
		if nested, ok := blk["blocks"].([]map[string]any); ok {
			blk["blocks"] = CollapseWorkingBlocksIn(nested)
		}
		return blk
	}
	folded := make(map[string]any, len(blk))
	for k, v := range blk {
		folded[k] = v
	}
	folded["is_open"] = false
	if nested, ok := blk["blocks"].([]map[string]any); ok {
		folded["blocks"] = CollapseWorkingBlocksIn(nested)
	}
	return folded
}

// CollapseWorkingBlocksIn maps the collapse over a list of blocks.
func CollapseWorkingBlocksIn(blocks []map[string]any) []map[string]any {
	out := make([]map[string]any, 0, len(blocks))
	for _, blk := range blocks {
		out = append(out, CollapseWorkingBlocks(blk))
	}
	return out
}

// DraftBlocksContent renders the draft's blocks into a single string used only
// to tell whether the draft content actually changed since the last push.
func DraftBlocksContent(blocks []map[string]any) string {
	if len(blocks) == 0 {
		return ""
	}
	parts := make([]string, 0, len(blocks))
	for _, b := range blocks {
		parts = append(parts, BlockContentKey(b))
	}
	return strings.Join(parts, "|")
}

// BlockContentKey describes one block completely for the draft dedup: its type,
// its text (plain or rich runs), its summary, and every block nested under it.
// A collapsible whose summary or nested content changed is different draft
// content: describing only the type and the top-level text would call two
// thinking, tool or report blocks identical, and the draft would never be
// updated with what the agent produced.
func BlockContentKey(block map[string]any) string {
	if block == nil {
		return "<nil>"
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%T:%v", block["type"], block["text"]))
	if sum := RichTextPlain(block["summary"]); sum != "" {
		sb.WriteString("|sum:")
		sb.WriteString(sum)
	}
	switch nested := block["blocks"].(type) {
	case []map[string]any:
		if len(nested) > 0 {
			sb.WriteString("|{")
			for _, n := range nested {
				sb.WriteString(BlockContentKey(n))
			}
			sb.WriteString("}")
		}
	case []any:
		if len(nested) > 0 {
			sb.WriteString("|{")
			for _, n := range nested {
				if m, ok := n.(map[string]any); ok {
					sb.WriteString(BlockContentKey(m))
				} else {
					sb.WriteString(fmt.Sprintf("%T:%v", n, n))
				}
			}
			sb.WriteString("}")
		}
	}
	return sb.String()
}

// RichMessage builds the bare InputRichMessage content (blocks) from the
// accumulated blocks. The Telegram client places it directly as the rich_message
// field when sending, so no wrapper, version or draft_id may be added here.
func RichMessage(blocks []map[string]any) map[string]any {
	return map[string]any{"blocks": blocks}
}

// WithoutMediaBlocks returns the blocks a draft may carry, taking out the photo and
// collage blocks - the media the draft method refuses. sendRichMessageDraft answers new
// files with 400 "new files can't be uploaded using the method" (measured 2026-12-15: the
// refusals filled the morning journal and stalled the live draft), so a photo block in a
// draft is refused whole. The picture rides the delivered message through the upload
// pipeline instead, and the draft keeps its text.
func WithoutMediaBlocks(blocks []map[string]any) []map[string]any {
	kept := make([]map[string]any, 0, len(blocks))
	for _, b := range blocks {
		kind, _ := b["type"].(string)
		if kind == "photo" || kind == "collage" {
			continue
		}
		kept = append(kept, b)
	}
	return kept
}

// RichDraftMessage builds the draft payload, dropping the media blocks the draft method
// refuses. The delivered message keeps them through the upload pipeline.
func RichDraftMessage(blocks []map[string]any) map[string]any {
	return RichMessage(WithoutMediaBlocks(blocks))
}

// WorkingMarkerText is the whole of what the bridge's own working marker says. It is one
// constant because WithoutDraftOnlyBlocks tells the marker apart from thinking content by
// exactly this text, and a marker whose words moved would quietly start surviving as content.
const WorkingMarkerText = "Thinking..."

// DraftOnlyBlockType is the one block type the Bot API gives to sendRichMessageDraft and to
// nothing else: "The block may be used only in sendRichMessageDraft, therefore it can't be
// received in messages" (InputRichBlockThinking). A final message that carries it comes back
// 400 RICH_MESSAGE_BLOCK_UNSUPPORTED, which is the refusal the journal of 2026-11-10 recorded
// by its block kinds without being able to say which of them was the cause.
const DraftOnlyBlockType = "thinking"

// ThinkingBlock is the "thinking" placeholder shown at the start of a run. It renders an
// animated "Thinking..." placeholder in the draft and cannot appear in a regular message, so
// it is taken out of every payload a message is made of - see WithoutDraftOnlyBlocks.
func ThinkingBlock() map[string]any {
	return map[string]any{"type": DraftOnlyBlockType, "text": WorkingMarkerText}
}

// WithoutDraftOnlyBlocks returns the blocks a message may carry, taking out the ones only a
// draft may carry. Two things travel in that type and they are treated differently: the bridge's
// own working marker is dropped, since the opening placeholder was ruled not to be content, and
// a block carrying anything else keeps its text as a details block, which is the shape this
// package already gives thinking in a stream. dropped and rewritten count the two ways, so the
// journal can say what the message it sent no longer holds.
func WithoutDraftOnlyBlocks(blocks []map[string]any, paragraphLimit int) (kept []map[string]any, dropped, rewritten int) {
	kept = make([]map[string]any, 0, len(blocks))
	for _, blk := range blocks {
		if blk == nil || blk["type"] != DraftOnlyBlockType {
			kept = append(kept, blk)
			continue
		}
		if text, isString := blk["text"].(string); isString && strings.TrimSpace(text) == WorkingMarkerText {
			dropped++
			continue
		}
		if replacement, ok := draftOnlyBlockForMessage(blk, paragraphLimit); ok {
			rewritten++
			kept = append(kept, replacement)
			continue
		}
		dropped++
	}
	return kept, dropped, rewritten
}

// draftOnlyBlockForMessage gives a block of the draft-only type a shape a message may carry, with
// its text intact: a details block under the same heading the stream path puts thinking under.
// It declines an empty block, which would be an empty shell in front of the reader.
func draftOnlyBlockForMessage(blk map[string]any, paragraphLimit int) (map[string]any, bool) {
	if text, isString := blk["text"].(string); isString {
		return ThinkingStreamBlock(text, paragraphLimit)
	}
	text, hasText := blk["text"]
	if !hasText || text == nil {
		return nil, false
	}
	return map[string]any{
		"type":    "details",
		"summary": ThinkingHeading,
		"blocks":  []map[string]any{{"type": "paragraph", "text": text}},
		"is_open": true,
	}, true
}

// RenderBatchBlock turns one agent block of a batch into the block this interface
// shows, and declines the ones it does not show. A report whose concept this interface
// refuses to render stops here: falling through to the block own text is exactly how a
// mangled agent status line would reach the reader as a footer. A report with no concept
// behind it already holds wording, so it is shown rather than dropped. Batch prose is
// the same content kind as streamed prose, so it is marked by the same helper. The
// paragraph limit arrives as a parameter, per Decision 15.
func RenderBatchBlock(block *contract.Block, paragraphLimit int) (map[string]any, bool) {
	if block == nil {
		return nil, false
	}
	switch block.Kind {
	case contract.BlockToolCall:
		return ToolStreamBlock(block)
	case contract.BlockThinking, contract.BlockHeading:
		tag, text := StreamTagForBlock(block)
		if tag == "" {
			return nil, false
		}
		return StreamBlock(tag, text, paragraphLimit)
	case contract.BlockReport:
		line := ReportLine(block.Report)
		if line == "" {
			if block.Report.Kind != "" {
				return nil, false
			}
			line = block.Text
		}
		if line == "" {
			return nil, false
		}
		// The line is this interface's own sentence, or wording the agent side already spoke. A rich block carries
		// text as written, so no MarkdownV2 escape belongs here; the other report-footer door reaches the same plain
		// text through ProseRichText, which takes the escapes back out.
		return ReportFooterBlock(line), true
	case contract.BlockAnswer:
		text := strings.TrimSpace(block.Text)
		if text == "" {
			return nil, false
		}
		return map[string]any{"type": "paragraph", "text": ProseRichText(ToTelegram(MarkProse(text)))}, true
	}
	return nil, false
}

// ToolStreamBlock renders a tool-call block as a collapsible details block. The
// collapsed summary carries the one-line tool-action header: the bare tool
// name, without the action arguments. The nested block carries the action
// payload as a multiline code block with JSON syntax when the action carries a
// raw tool-call JSON payload, falling back to the human-readable action text.
// The block is OPEN in the run stream, by the Master's ruling of 2026-11-03: a
// reader sees what the agent side did without expanding each action, and each
// action still travels as a block of its own rather than as answer prose.
// ToolStreamBlock renders one tool call as a collapsible details block: the collapsed line says how the
// call stands, and inside it is the call itself - the tool and every argument it was carried with -
// and, once the call came back, what it returned.
//
// Two arrivals of one call reach this function: the open one, when the agent side started the call, and
// the finished one, when it reported the result. They are the same block for the reader - the interface
// places the finished rendering where the open line sits, by the handle the call was reported under -
// and this function is where the two states are told apart: Block.ResultKnown is the difference between
// a call that has not reported and a call that reported nothing.
//
// The block is OPEN in the run stream, by the ruling of 2026-11-03 the reader repeated on 2026-11-10 as
// a request to see work in progress: a reader sees what the agent side is doing without expanding each
// action, and each action still travels as a block of its own rather than as answer prose.
func ToolStreamBlock(b *contract.Block) (map[string]any, bool) {
	name := strings.TrimSpace(b.ToolName)
	call := strings.TrimSpace(b.Text)
	if name == "" {
		if LooksLikeJSONPayload(call) {
			// A call this bridge cannot name has nothing to show it: naming it is all
			// the reader would get, and the payload it carried is not the agent speaking.
			return nil, false
		}
		name = call
	}
	if name == "" {
		return nil, false
	}

	// A chat message holds a bounded amount of text. This is the most of a tool call's own text one
	// block carries, and it is a number this interface chooses: the transport's own cap of a Telegram
	// message lives in internal/telegram, which this module may not import (the architecture guard
	// refuses it), so the figure is written here with the reason for writing it. Text past it is not
	// hidden - it is stated, by the note below, with the numbers and where the whole text is kept.
	const toolBlockTextBudget = 3600

	var (
		nested  []map[string]any
		shown   int
		omitted int
		full    int
	)
	// The language of the code this call carries, named by what the call says and by nothing else: the tool it
	// runs for a shell or a JavaScript call, the file it names for one that carries a file's text. A call the
	// renderer cannot place leaves the block with no language - see code_language.go.
	callLanguage := CodeLanguage(name, call)
	resultLanguage := ResultCodeLanguage(name, call)
	add := func(text, language string) {
		text = strings.TrimSpace(text)
		if text == "" {
			return
		}
		full += len([]rune(text))
		kept, dropped := fitBlockText(text, toolBlockTextBudget-shown)
		if kept == "" {
			// No room left at all: the note below says so with its numbers, and this piece of
			// the call is not shown - silently is the one thing this function may not do.
			omitted += len([]rune(text))
			return
		}
		shown += len([]rune(kept))
		omitted += dropped
		// The text goes in as the tool said it. A preformatted rich block carries its text verbatim - the
		// rich API reads no markdown inside it - so the MarkdownV2 escaping this interface applies to
		// prose reached the reader as literal characters: a call carrying an underscore, a bracket, a dot
		// after a digit or a tab inside a Go string came out with the backslashes still on it (measured in
		// chat 123456789 on 2026-11-10, where the reader said the escapes made the tool output unreadable).
		// Prose goes through ToTelegram and then through ProseRichText, which takes the escapes back out;
		// a code block has no second pass to undo them, so it never gets the first one.
		nested = append(nested, RichBlockPreformatted(language, kept))
	}

	// The name of the tool stands in the summary line, and the collapsed body starts at the arguments: a body
	// whose first line repeats the name the reader has already read says the tool's name twice, and the reader
	// said so about the stream on 2026-11-16.
	if call != "" && call != name {
		add(strings.TrimPrefix(call, name+"\n"), callLanguage)
	}
	var shape ToolResultShape
	shapeRead := false
	if b.ResultKnown {
		shape, shapeRead = ReadToolResultShape(b.ToolName, b.ResultText)
		result := strings.TrimSpace(b.ResultText)
		if shapeRead && shape.TextFromEnvelope {
			// The result arrived as an object the agent side reports it with, and that object's content
			// items are what the tool said. The object is the carrying, the items are the saying: the
			// reader is given the saying, with nothing dropped from it and nothing added between its
			// parts - the «==> text 1/2 <==» markers and the console markup are pi's own words about the
			// step, and they travel rather than being tidied away.
			result = strings.TrimSpace(shape.Text)
		}
		if result != "" && result == call {
			// A result that repeats the payload adds nothing the block is not showing already.
			result = ""
		}
		add(result, resultLanguage)
		if shapeRead && shape.OutputFileSet && shape.OutputFile != "" {
			// The result named where it keeps its own whole text. That pointer is the agent
			// side's, and the block passes it on as the agent side spoke it.
			line := sentences[ToolStepWholeOutput]
			if slot := strings.Index(line, FileSlot); slot >= 0 {
				line = line[:slot] + shape.OutputFile + line[slot+len(FileSlot):]
			}
			nested = append(nested, RichBlockPreformatted("", line))
		}
	}
	if omitted > 0 {
		code := ToolTextCut
		if strings.TrimSpace(b.CallRef) == "" {
			code = ToolTextCutNoCall
		}
		line := sentences[code]
		line = fill(line, OmittedSlot, countedRunes(omitted))
		line = fill(line, TotalSlot, strconv.Itoa(full))
		line = fill(line, CallSlot, strings.TrimSpace(b.CallRef))
		nested = append(nested, RichBlockPreformatted("", line))
	}
	if len(nested) == 0 {
		nested = []map[string]any{{"type": "paragraph", "text": ProseRichText(ToTelegram(name))}}
	}

	state := sentences[ToolCallRunning]
	if b.ResultKnown {
		state = ToolStepSummary(shape, shapeRead, b.ResultIsError, b.ResultDurationMS, strings.TrimSpace(b.ResultText) == "")
	}
	// The name and the state are kept apart by brackets, at the reader's choice on 2026-11-10: a space
	// between them let the collapsed line read as one phrase, with the state sounding like part of the
	// tool's name (the state word stood there in Russian when the reader said so; today it is an icon). The summary of a details block is rich text in the transport's own
	// schema (InputRichBlockDetails.summary is RichText), so the tool's name is carried as a bold run and the
	// rest as plain text: the collapsed line says which tool, and the eye lands on the name.
	return map[string]any{
		"type":    "details",
		"summary": RichTextSummary(ToolSummaryPrefix, name, " ["+state+"]"),
		"blocks":  nested,
		"is_open": true,
	}, true
}

// RichTextSummary is the collapsed line of a details block: the plain words around the tool's name, and the
// name itself as a bold run.
func RichTextSummary(before, name, after string) []any {
	return []any{before, map[string]any{"type": "bold", "text": name}, after}
}

// fitBlockText keeps as much of one text as one message of this transport carries, and reports the
// characters of the source text it left out. The text is measured as it stands, because a preformatted
// block is given nothing that grows it: the characters the reader is shown are the characters that count
// against the message. (The prose path measures its fit on the escaped form, which is right for prose -
// that escaping is what the rich API is later asked to render.)
func fitBlockText(text string, budget int) (kept string, omitted int) {
	runes := []rune(text)
	if budget <= 0 {
		return "", len(runes)
	}
	if len(runes) <= budget {
		return text, 0
	}
	trimmed := strings.TrimRight(string(runes[:budget]), " \t")
	return trimmed, len(runes) - len([]rune(trimmed))
}

// LooksLikeJSONPayload reports that a block carries a tool-call argument payload rather than words the agent chose.
func LooksLikeJSONPayload(text string) bool {
	trimmed := strings.TrimSpace(text)
	if !strings.HasPrefix(trimmed, "{") {
		return false
	}
	return json.Valid([]byte(trimmed))
}

// ThinkingStreamBlock renders an interim thinking block as a collapsible details
// block: the summary carries the "Thinking" heading and the nested blocks hold
// the thinking content as the block body. The block is OPEN in the run stream:
// the Master's ruling of 2026-11-03 keeps the working text visible without a tap,
// while the block stays a block of its own so it is never read as answer prose.
func ThinkingStreamBlock(text string, paragraphLimit int) (map[string]any, bool) {
	t := strings.TrimSpace(text)
	if t == "" {
		return nil, false
	}
	blocks := RichBlocksFromMarkdown(t, true, paragraphLimit)
	if len(blocks) == 0 {
		return nil, false
	}
	return map[string]any{
		"type":    "details",
		"summary": ThinkingHeading,
		"blocks":  blocks,
		"is_open": true,
	}, true
}

// StreamBlock renders an interim block for a stream tag. It returns false for an
// unknown tag or empty text.
//
// Block shapes follow the Telegram Bot API InputRichBlock types:
//   - "heading"     -> SectionHeading (size 2) as a visual anchor.
//   - "preformatted" -> Details: a collapsible tool action whose summary is the
//     "🔧 <tool>: <summary>" one-line header and whose nested block carries the
//     action text.
//   - "thinking"    -> Details: a collapsible thinking block whose summary is the
//     "Thinking" heading and whose nested block carries the thinking content.
//   - "paragraph"  -> Paragraph: streamed answer text.
func StreamBlock(tag, text string, paragraphLimit int) (map[string]any, bool) {
	t := strings.TrimSpace(text)
	if t == "" {
		return nil, false
	}
	switch tag {
	case "heading":
		// A run's section anchor is content, not chrome: it is minted as a
		// body-size paragraph carrying the section marker instead of a Telegram
		// heading block. A heading block is the one rich block type that cannot
		// sit inside a details block, so minting anchors as plain marked
		// paragraphs is what makes every interim block placeable: only the run's
		// opening header and closing footer stay outside a details block.
		return map[string]any{"type": "paragraph", "text": ProseRichText(ToTelegram(MarkSection(t)))}, true
	case "preformatted":
		block, ok := ToolStreamBlock(&contract.Block{Kind: contract.BlockToolCall, Text: t})
		if !ok {
			return nil, false
		}
		return block, true
	case "thinking":
		block, ok := ThinkingStreamBlock(t, paragraphLimit)
		if !ok {
			return nil, false
		}
		return block, true
	case "paragraph":
		return ProseStreamBlock(t), true
	case "report":
		return ReportFooterBlock(ProseRichText(ToTelegram(t))), true
	default:
		return nil, false
	}
}
