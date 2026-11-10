package bot

// Content marker vocabulary.
//
// Every content kind carries exactly one marker, minted in exactly one place:
// prose 💬, thinking 🧠, tool action 🔧, report 📋, section anchor 🔖. A run's
// section anchor is a body-size paragraph with the bookmark marker, never a
// loud heading block, so a draft contains no heading block at all and the only
// real headings are the ones the agent wrote in its final answer. A marker is
// never added twice to the same block, and the ~30s buffer decides what it
// re-sends from the content kind, not from the rendered text of a block.

import (
	"context"
	"github.com/brom/pibot/internal/telegram"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/contract"
	tui "github.com/brom/pibot/internal/ui/telegram"
)

// richTextOf renders a block's rich text as plain text for assertions: a plain
// string is returned as-is, and rich text runs (plain plus bold spans) are
// joined, so a bold paragraph is checked the same way as a plain one.
func richTextOf(blk map[string]any) string {
	switch v := blk["text"].(type) {
	case string:
		return v
	case []any:
		var sb strings.Builder
		for _, r := range v {
			switch run := r.(type) {
			case string:
				sb.WriteString(run)
			case map[string]any:
				if s, ok := run["text"].(string); ok {
					sb.WriteString(s)
				}
			}
		}
		return sb.String()
	}
	return ""
}

// richTextByteLen is the byte length of a block's rich text as delivered: the
// bytes Telegram receives for that block, summed over rich text runs.
func richTextByteLen(blk map[string]any) int {
	switch v := blk["text"].(type) {
	case string:
		return len(v)
	case []any:
		n := 0
		for _, r := range v {
			switch run := r.(type) {
			case string:
				n += len(run)
			case map[string]any:
				if s, ok := run["text"].(string); ok {
					n += len(s)
				}
			}
		}
		return n
	}
	return 0
}

// paragraphCarriesMarker reports whether a paragraph block's rich text starts
// with a given vocabulary marker.
func paragraphCarriesMarker(blk map[string]any, marker string) bool {
	return blk != nil && blk["type"] == "paragraph" && strings.HasPrefix(richTextOf(blk), marker)
}

// countMarkedParagraphs counts paragraph blocks carrying a given marker.
func countMarkedParagraphs(blocks []map[string]any, marker string) int {
	n := 0
	for _, blk := range blocks {
		if paragraphCarriesMarker(blk, marker) {
			n++
		}
	}
	return n
}

// firstIndexOfMarkedParagraph returns the index of the first paragraph block
// carrying a given marker, or -1 when there is none.
func firstIndexOfMarkedParagraph(blocks []map[string]any, marker string) int {
	for i, blk := range blocks {
		if paragraphCarriesMarker(blk, marker) {
			return i
		}
	}
	return -1
}

// unmarkedParagraphCount counts the paragraph blocks that carry no vocabulary
// marker at all. A paragraph without a marker is chrome - a statusline header
// line, for example - while every agent content paragraph is marked.
func unmarkedParagraphCount(blocks []map[string]any) int {
	n := 0
	for _, blk := range blocks {
		if blk != nil && blk["type"] == "paragraph" && !tui.HasContentMarker(richTextOf(blk)) {
			n++
		}
	}
	return n
}

// allDeliveredBlocks flattens every message the bot delivered, drafts included,
// so an assertion can catch the same block being re-sent or re-marked on a
// second delivery stage.
func allDeliveredBlocks(ft *fakeTransport) []map[string]any {
	var out []map[string]any
	for _, s := range ft.drafts {
		out = append(out, richBlocks(s.rm)...)
	}
	for _, s := range ft.finalizes {
		out = append(out, richBlocks(s.rm)...)
	}
	for _, s := range ft.editedRich {
		out = append(out, richBlocks(s)...)
	}
	return out
}

// backdateBufferWindow makes the buffer window look older than the ~30s interval
// so emitBufferMessages flushes it in a test.
func backdateBufferWindow(b *Bot, chatID int64) {
	b.bufferMu.Lock()
	if bs := b.bufferStates[chatID]; bs != nil {
		bs.WindowStart = time.Now().Add(-31 * time.Second)
	}
	b.bufferMu.Unlock()
}

// --- 2.1 / 5.2 Section anchor -------------------------------------------------

// TestSectionAnchorIsMarkedParagraph: a streamed section anchor is a body-size
// paragraph marked with the bookmark, not a heading block. Red today:
// tui.StreamBlock("heading", …, richTextLimit) returns {"type":"heading","size":2}.
func TestSectionAnchorIsMarkedParagraph(t *testing.T) {
	blk, ok := tui.StreamBlock("heading", "Инструменты", richTextLimit)
	if !ok {
		t.Fatal("streamBlock heading returned not ok")
	}
	if blk["type"] != "paragraph" {
		t.Fatalf("anchor block = %v, want a paragraph marked with the section marker at body size", blk)
	}
	if _, has := blk["size"]; has {
		t.Errorf("anchor paragraph must not carry a size field: %v", blk)
	}
	text := richTextOf(blk)
	if !strings.HasPrefix(text, "🔖 Инструменты") {
		t.Errorf("anchor text = %q, want it to start with %q", text, "🔖 Инструменты")
	}
	if strings.HasPrefix(text, "💬") {
		t.Errorf("section anchor %q must not carry the prose marker", text)
	}
}

// TestDraftStreamContainsNoHeadingBlock: the draft of a run carries no heading
// block at all; its section anchor sits in content order as a marked paragraph.
// Red today: the anchor is delivered as a heading block.
func TestDraftStreamContainsNoHeadingBlock(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 55)
	b.StreamUpdateHandler(ctx, 55, streamBlockForTag("heading", "Инструменты"))
	b.StreamUpdateHandler(ctx, 55, streamBlockForTag("thinking", "let me think"))
	b.StreamUpdateHandler(ctx, 55, streamBlockForTag("preformatted", "read /a: read /a"))
	b.StreamUpdateHandler(ctx, 55, &contract.Block{Kind: contract.BlockKind("paragraph"), Text: "a **bold** note"})
	b.StreamFinaliseHandler(ctx, 55, "the answer", "stop")

	if len(ft.drafts) == 0 {
		t.Fatal("expected draft pushes")
	}
	draft := richBlocks(ft.drafts[len(ft.drafts)-1].rm)
	if n := countBlocksOfType(draft, "heading"); n != 0 {
		t.Fatalf("draft carries %d heading block(s): %v — a run's section anchor must be a marked paragraph", n, draft)
	}
	content := stripStatuslineRegions(draft)
	anchorAt, detailsAt := -1, -1
	for i, blk := range content {
		if anchorAt < 0 && blk["type"] == "paragraph" && strings.HasPrefix(richTextOf(blk), "🔖 ") {
			anchorAt = i
		}
		if detailsAt < 0 && blk["type"] == "details" {
			detailsAt = i
		}
	}
	if anchorAt < 0 {
		t.Fatalf("draft content has no section anchor paragraph: %v", content)
	}
	if detailsAt >= 0 && anchorAt > detailsAt {
		t.Errorf("anchor paragraph must keep its place in content order: anchor at %d, first details at %d (%v)", anchorAt, detailsAt, content)
	}
	for i, blk := range content {
		if blk["type"] == "paragraph" && strings.HasPrefix(richTextOf(blk), "💬 ") && i < detailsAt {
			t.Errorf("content paragraph before the first details block is marked as prose where the anchor belongs: %v", blk)
		}
	}
	for _, s := range ft.finalizes {
		if n := countBlocksOfType(richBlocks(s.rm), "heading"); n != 0 {
			t.Errorf("delivered message carries %d heading block(s): %v", n, richBlocks(s.rm))
		}
	}
	// The prose paragraph that followed the interim blocks is marked once in the
	// draft, and the anchor keeps its own marker: two kinds, two markers.
	if n := countMarkedParagraphs(draft, tui.ProseMarker); n != 1 {
		t.Fatalf("draft carries %d prose paragraph(s), want the one marked prose paragraph: %v", n, draft)
	}
	if n := countMarkedParagraphs(draft, tui.SectionMarker); n != 1 {
		t.Fatalf("draft carries %d section anchor paragraph(s), want 1: %v", n, draft)
	}
	for _, blk := range draft {
		if blk["type"] != "paragraph" {
			continue
		}
		text := richTextOf(blk)
		if strings.Contains(text, "bold note") && !strings.HasPrefix(text, tui.ProseMarker) {
			t.Errorf("prose paragraph reached the draft unmarked: %v", blk)
		}
		if strings.HasPrefix(text, tui.ProseMarker) && strings.Contains(richTextOf(blk), "\U0001F516") {
			t.Errorf("one block carries two markers: %v", blk)
		}
	}
}

// TestStreamBlockForTagKeepsHeadingKind: the block KIND of an anchor stays
// contract.BlockHeading even though it now renders as a marked paragraph.
func TestStreamBlockForTagKeepsHeadingKind(t *testing.T) {
	block := streamBlockForTag("heading", "Инструменты")
	if block == nil || block.Kind != contract.BlockHeading || block.Text != "Инструменты" {
		t.Fatalf("streamBlockForTag heading = %v, want contract.BlockHeading", block)
	}
	tag, text := tui.StreamTagForBlock(block)
	if tag != "heading" || text != "Инструменты" {
		t.Fatalf("streamTagForBlock heading = %q, %q, want the heading tag and the unmarked text", tag, text)
	}
}

// --- 2.3 Final answer headings ------------------------------------------------

// TestFinalAnswerKeepsMarkdownHeadingSizes: the final answer's markdown headings
// stay real heading blocks sized from their level. This guard must pass before
// and after the anchor change.
func TestFinalAnswerKeepsMarkdownHeadingSizes(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 60)
	b.StreamFinaliseHandler(ctx, 60, "## Done\n\nUse `go build ./...` now", "stop")

	if len(ft.finalizes) == 0 {
		t.Fatal("expected a final answer message")
	}
	blocks := richBlocks(ft.finalizes[len(ft.finalizes)-1].rm)
	found := false
	for _, blk := range blocks {
		if blk["type"] != "heading" {
			continue
		}
		size, _ := blk["size"].(int)
		if size == 2 && richTextOf(blk) == "Done" {
			found = true
		}
	}
	if !found {
		t.Fatalf("final answer must keep its size-2 heading block 'Done': %v", blocks)
	}
}

// --- 2.4 / 2.5 One marker, one delivery --------------------------------------

// TestProseParagraphIsMarkedExactlyOnce: a prose paragraph that passes through
// the draft stream and then the buffer stage is marked exactly once. Red today:
// the buffer stage mints 💬 again on the very block map the draft already
// delivered, so the delivered text reads "💬 💬 …".
func TestProseParagraphIsMarkedExactlyOnce(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 61)
	b.StreamUpdateHandler(ctx, 61, &contract.Block{Kind: contract.BlockKind("paragraph"), Text: "a plain note"})
	backdateBufferWindow(b, 61)
	b.emitBufferMessages(ctx)

	seen := 0
	for _, blk := range allDeliveredBlocks(ft) {
		if blk["type"] != "paragraph" {
			continue
		}
		text := richTextOf(blk)
		if !strings.Contains(text, "a plain note") {
			continue
		}
		seen++
		if strings.HasPrefix(text, "💬 💬") {
			t.Errorf("delivered paragraph carries a doubled prose marker: %q", text)
		}
		if !strings.HasPrefix(text, "💬 ") {
			t.Errorf("delivered prose paragraph must start with the prose marker: %q", text)
		}
	}
	if seen == 0 {
		t.Fatal("the prose paragraph was not delivered at all")
	}
}

// TestBufferDoesNotReSendBoldProseParagraph: a prose paragraph with a bold span
// is streamed to the draft immediately and must not be accumulated and re-sent
// by the ~30s buffer. Red today: the exclusion recognises prose only when the
// rendered text is a plain string, so a bold paragraph slips into the buffer and
// is delivered twice.
func TestBufferDoesNotReSendBoldProseParagraph(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 62)
	b.StreamUpdateHandler(ctx, 62, &contract.Block{Kind: contract.BlockKind("paragraph"), Text: "notes about **bold** things"})
	backdateBufferWindow(b, 62)
	b.emitBufferMessages(ctx)

	inDraft := false
	for _, s := range ft.drafts {
		for _, blk := range richBlocks(s.rm) {
			if strings.Contains(richTextOf(blk), "notes about") {
				inDraft = true
			}
		}
	}
	if !inDraft {
		t.Fatal("the draft must carry the streamed prose paragraph")
	}
	for i, s := range ft.finalizes {
		for _, blk := range richBlocks(s.rm) {
			if strings.Contains(richTextOf(blk), "notes about") {
				t.Fatalf("buffer send %d re-sent the prose paragraph the draft already delivered: %v", i, blk)
			}
		}
	}
}

// --- 2.6 Report summary is one text in both render paths --------------------

// TestReportSummaryIsIdenticalInBothPaths: the batch renderer and the stream
// renderer produce the identical report summary from one vocabulary entry.
func TestReportSummaryIsIdenticalInBothPaths(t *testing.T) {
	ft := &fakeTransport{}
	_ = &Bot{cfg: &config.Config{}, tg: ft}

	batch, ok := tui.RenderBatchBlock(&contract.Block{Kind: contract.BlockReport, Text: "run report"}, richTextLimit)
	if !ok {
		t.Fatal("tui.RenderBatchBlock on a report returned not ok")
	}
	streamed, ok := tui.StreamBlock("report", "run report", richTextLimit)
	if !ok {
		t.Fatal("streamBlock report returned not ok")
	}
	bs, _ := batch["summary"].(string)
	ss, _ := streamed["summary"].(string)
	if bs != "📋 Report" || ss != "📋 Report" {
		t.Fatalf("report summaries = %q, %q, want both %q", bs, ss, "📋 Report")
	}
	if bs != ss {
		t.Errorf("report summaries differ between render paths: %q vs %q", bs, ss)
	}
	for _, blk := range []map[string]any{batch, streamed} {
		if blk["type"] != "details" {
			t.Errorf("report block = %v, want a details block", blk)
		}
		nested, ok := blk["blocks"].([]map[string]any)
		if !ok || len(nested) != 1 {
			t.Fatalf("report details must wrap its content in one paragraph block: %v", blk)
		}
		if strings.HasPrefix(richTextOf(nested[0]), "📋") {
			t.Errorf("report content must not repeat the report marker: %v", nested[0])
		}
	}
}

// --- 3.1 Over-long prose keeps its marker ------------------------------------

// TestSplitRichTextKeepsMarkerOnFirstChunk: an over-long prose answer is split
// into several blocks and the delivered first block still carries the prose
// marker, with no delivered block over the Telegram rich-text limit. Red today:
// the split happens before any marker is minted, and a multi-block answer is
// never marked at all.
func TestSplitRichTextKeepsMarkerOnFirstChunk(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	long := strings.Repeat("word ", 1200) // ~6000 bytes, over one rich-text block
	b.sendAnswerBlocks(ctx, 70, long, false)

	if len(ft.finalizes) != 1 {
		t.Fatalf("expected 1 delivered answer message, got %d", len(ft.finalizes))
	}
	blocks := stripStatuslineRegions(richBlocks(ft.finalizes[0].rm))
	if len(blocks) < 2 {
		t.Fatalf("over-long prose must split into several blocks, got %d: %v", len(blocks), blocks)
	}
	if blocks[0]["type"] != "paragraph" || !strings.HasPrefix(richTextOf(blocks[0]), "💬 ") {
		t.Fatalf("first chunk must carry the prose marker: %v", blocks[0])
	}
	for i, blk := range blocks {
		if blk["type"] != "paragraph" {
			t.Fatalf("chunk %d = %v, want paragraph blocks", i, blk)
		}
		if n := richTextByteLen(blk); n > telegram.MessageTextMaxLen {
			t.Errorf("chunk %d carries %d bytes, over Telegram's %d-byte block limit: the split budget richTextLimit=%d holds room for the 5-byte prose marker",
				i, n, telegram.MessageTextMaxLen, richTextLimit)
		}
		if i == 0 && richTextByteLen(blk)-len(tui.ProseMarker) > richTextLimit {
			t.Errorf("chunk 0 carries %d bytes of prose on top of the marker, over the %d-byte budget", richTextByteLen(blk)-len(tui.ProseMarker), richTextLimit)
		}
		if i > 0 && strings.HasPrefix(richTextOf(blk), "💬 ") {
			t.Errorf("chunk %d re-marks the continuation of one paragraph: %v", i, blk)
		}
	}
}

// --- 3.1 The marker budget ---------------------------------------------------

// TestRichTextLimitDerivedFromProseMarker: the paragraph length budget is
// derived from the prose marker itself, so the marker a common message carries
// can never push a delivered block over Telegram's limit. Red today: the budget
// is a magic "- 5" that is not tied to the marker.
func TestRichTextLimitDerivedFromProseMarker(t *testing.T) {
	if tui.ProseMarker != "💬 " {
		t.Fatalf("tui.ProseMarker = %q, want the speech balloon followed by one space", tui.ProseMarker)
	}
	if len(tui.ProseMarker) != 5 {
		t.Fatalf("tui.ProseMarker is %d bytes, want 5: a single code point plus a space, with no variation selector", len(tui.ProseMarker))
	}
	if strings.ContainsRune(tui.ProseMarker, '️') {
		t.Fatalf("tui.ProseMarker %q carries a variation selector, which would make the budget wrong", tui.ProseMarker)
	}
	if richTextLimit != telegram.MessageTextMaxLen-len(tui.ProseMarker) {
		t.Fatalf("richTextLimit = %d, want Telegram's %d minus the %d-byte marker it must leave room for",
			richTextLimit, telegram.MessageTextMaxLen, len(tui.ProseMarker))
	}
}

// TestBufferCarriesInterimKindsAndNoProse: the buffer message carries the
// interim kinds the draft does not deliver on its own - the marked section
// anchor, thinking and the tool action - and never re-sends the prose paragraph
// the draft already delivered.
func TestBufferCarriesInterimKindsAndNoProse(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	// The cadence this test pins is the 30-second window, so the test names it: a chat that chose
	// nothing gets each block as a message of its own, and in that cadence nothing accumulates in a
	// window to be flushed.
	inWindowsCadence(b)
	ctx := context.Background()

	b.StreamStartHandler(ctx, 62)
	b.StreamUpdateHandler(ctx, 62, streamBlockForTag("heading", "Инструменты"))
	b.StreamUpdateHandler(ctx, 62, &contract.Block{Kind: contract.BlockKind("paragraph"), Text: "prose the draft already delivered"})
	b.StreamUpdateHandler(ctx, 62, streamBlockForTag("thinking", "quiet reasoning"))
	b.StreamUpdateHandler(ctx, 62, streamBlockForTag("preformatted", "read /a: read /a"))
	// The draft is closed before the window expires: while a draft is live the buffer
	// is settled instead of emitted (2026-11-03, row 12.3), and what this test pins
	// is which kinds the buffer carries when it does flush.
	b.draftMu.Lock()
	delete(b.drafts, 62)
	b.draftMu.Unlock()
	backdateBufferWindow(b, 62)
	b.emitBufferMessages(ctx)

	if len(ft.finalizes) == 0 {
		t.Fatal("expected a buffer message")
	}
	blocks := stripStatuslineRegions(richBlocks(ft.finalizes[len(ft.finalizes)-1].rm))
	if n := countMarkedParagraphs(blocks, tui.SectionMarker); n != 1 {
		t.Fatalf("buffer carries %d section anchor paragraph(s), want the one marked anchor: %v", n, blocks)
	}
	if n := countBlocksOfType(blocks, "details"); n < 2 {
		t.Fatalf("buffer carries %d details block(s), want thinking and the tool action: %v", n, blocks)
	}
	if n := countMarkedParagraphs(blocks, tui.ProseMarker); n != 0 {
		t.Errorf("buffer re-sent prose the draft already delivered: %d prose paragraph(s) in %v", n, blocks)
	}
}
