package telegram

// Statusline region shape and the statusline/content boundary.
//
// A delivered message is laid out as "statusline header run, content, statusline
// footer": the header is one small plain paragraph with its own divider rule
// under it, never a heading block, and the boundary between the statusline and
// agent-authored content is delimited by blocks, not by counting positions.
// These tests drive the real delivery paths (draft start, draft update) and
// assert on the blocks that actually reach the transport.

import (
	"context"
	"github.com/brom/pibot/internal/contract"
	"reflect"
	"strings"
	"testing"
	"time"
)

// countBlocksOfType counts the blocks of a given type in a delivered message.
func countBlocksOfType(blocks []map[string]any, typ string) int {
	n := 0
	for _, blk := range blocks {
		if blk["type"] == typ {
			n++
		}
	}
	return n
}

// firstIndexOfType returns the index of the first block of a type, or -1.
func firstIndexOfType(blocks []map[string]any, typ string) int {
	for i, blk := range blocks {
		if blk["type"] == typ {
			return i
		}
	}
	return -1
}

// blockText returns a block's text when it is a plain string, else "".
func blockText(blk map[string]any) string {
	if s, ok := blk["text"].(string); ok {
		return s
	}
	return ""
}

// stripStatuslineRegions removes the statusline structure from a delivered block
// list so a test can compare the content region. It skips the leading statusline
// header run (paragraph plus its divider) and any trailing footer block. It is
// written here, independently of the production implementation, so an
// implementation cannot make its own boundary assumption look correct.
func stripStatuslineRegions(blocks []map[string]any) []map[string]any {
	content := blocks
	for i, blk := range blocks {
		if blk["type"] == "divider" {
			content = blocks[i+1:]
			break
		}
		if i == 0 && blk["type"] == "paragraph" {
			continue
		}
		break
	}
	out := make([]map[string]any, len(content))
	copy(out, content)
	for len(out) > 0 && out[len(out)-1]["type"] == "footer" {
		out = out[:len(out)-1]
	}
	return out
}

// newStatusLineBot returns a bot whose chat has an enabled statusline with the
// given element positions, plus a project so the state and project elements have
// something to render.
func newStatusLineBot(t *testing.T, state string, positions map[string]string) (*Bot, *fakeTransport, *stubAgent) {
	t.Helper()
	ft := &fakeTransport{}
	h := newStatusLineHarness(state, positions)
	h.lastDir = "/tmp/alpha"
	agentStub := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub)
	return b, ft, h
}

// --- 1. Header shape ---------------------------------------------------------

// TestStatusLineHeaderIsParagraphPlusDivider: the header region is one small
// plain paragraph followed by a divider, and the statusline produces no heading
// block anywhere. Red today: the header is emitted as a heading block.
func TestStatusLineHeaderIsParagraphPlusDivider(t *testing.T) {
	b, ft, _ := newStatusLineBot(t, "running", map[string]string{"state": "header", "project": "header"})

	b.StreamStartHandler(context.Background(), 42)

	if len(ft.drafts) != 1 {
		t.Fatalf("expected 1 draft push, got %d", len(ft.drafts))
	}
	blocks := richBlocks(ft.drafts[0].rm)
	if len(blocks) < 2 {
		t.Fatalf("statusline header needs a paragraph plus a divider, got %v", blocks)
	}
	if blocks[0]["type"] != "paragraph" {
		t.Fatalf("header block 0 = %v, want a plain paragraph (never a heading)", blocks[0])
	}
	if blocks[1]["type"] != "divider" {
		t.Fatalf("header block 1 = %v, want the statusline divider directly under the paragraph", blocks[1])
	}
	if n := countBlocksOfType(blocks, "heading"); n != 0 {
		t.Fatalf("statusline output carries %d heading block(s): %v", n, blocks)
	}
	if got := blockText(blocks[0]); got != "\u23f3 \u00b7 alpha" {
		t.Fatalf("header statusline text = %q, want the elements in the fixed order (state, project) joined with %q", got, "\u00b7")
	}
}

// TestStatusLineHeaderAbsentWhenAllElementsInFooter: with every enabled element
// in the footer the message carries no header paragraph and no divider, and the
// content region starts the message.
func TestStatusLineHeaderAbsentWhenAllElementsInFooter(t *testing.T) {
	b, ft, _ := newStatusLineBot(t, "running", map[string]string{"state": "footer", "project": "footer"})

	b.StreamStartHandler(context.Background(), 42)

	blocks := richBlocks(ft.drafts[len(ft.drafts)-1].rm)
	if n := countBlocksOfType(blocks, "paragraph"); n != 0 {
		t.Fatalf("footer-only statusline produced %d header paragraph(s): %v", n, blocks)
	}
	if n := countBlocksOfType(blocks, "divider"); n != 0 {
		t.Fatalf("footer-only statusline produced %d divider(s): %v", n, blocks)
	}
	if blocks[0]["type"] != "thinking" {
		t.Fatalf("first block = %v, want the content region to open the message", blocks[0])
	}
	if n := countBlocksOfType(blocks, "footer"); n != 1 {
		t.Fatalf("footer-only statusline = %d footer block(s), want 1: %v", n, blocks)
	}
}

// TestStatusLineStateIsTheIconAlone: the state element is its icon and nothing else, in whichever
// region carries it. The test asked for the opposite when it was written - a bare emoji read as a
// mystery then - and the reader overturned it on 2026-11-10: the icons and the time are enough, he
// said, and the word should leave the status line as it left the tool line. The settings menu still
// names each element in words, which is where a reader who has not learned the icons can look.
func TestStatusLineStateIsTheIconAlone(t *testing.T) {
	cases := []struct {
		state    string
		want     string
		unwanted string
	}{
		{"running", "⏳", "running"},
		{"idle", "✅", "idle"},
		{"stopped", "🛑", "stopped"},
	}

	for _, position := range []string{"header", "footer"} {
		for _, tc := range cases {
			b, ft, _ := newStatusLineBot(t, tc.state, map[string]string{"state": position})
			b.StreamStartHandler(context.Background(), 42)
			blocks := richBlocks(ft.drafts[len(ft.drafts)-1].rm)

			var region string
			switch position {
			case "header":
				region = blockText(blocks[0])
			case "footer":
				region = blockText(blocks[len(blocks)-1])
			}
			if !strings.Contains(region, tc.want) {
				t.Fatalf("state element in %s renders %q, want the icon of the state %q: %v",
					position, region, tc.want, blocks)
			}
			if strings.Contains(region, tc.unwanted) {
				t.Fatalf("state element in %s still spells the state out (%q in %q): %v",
					position, tc.unwanted, region, blocks)
			}
		}
	}
}

// TestStatusLinePlacementStillUserConfigured: the user's per-element choice
// decides which region carries which label; this change must not move elements.
func TestStatusLinePlacementStillUserConfigured(t *testing.T) {
	b, ft, _ := newStatusLineBot(t, "running", map[string]string{"state": "footer", "project": "header"})

	b.StreamStartHandler(context.Background(), 42)

	blocks := richBlocks(ft.drafts[len(ft.drafts)-1].rm)
	header := blockText(blocks[0])
	footer := blockText(blocks[len(blocks)-1])
	if !strings.Contains(header, "alpha") {
		t.Fatalf("project element left the header it was positioned in: %v", blocks)
	}
	if strings.Contains(header, "⏳") {
		t.Fatalf("state element moved into the header it was not positioned in: %v", blocks)
	}
	if !strings.Contains(footer, "⏳") {
		t.Fatalf("state element missing from the footer it was positioned in: %v", blocks)
	}
	if strings.Contains(footer, "alpha") {
		t.Fatalf("project element moved into the footer it was not positioned in: %v", blocks)
	}
}

// --- 2. The boundary: content is never consumed as a statusline marker -------

// TestDraftKeepsExactlyOneStatusLineHeader: repeated statusline refreshes keep
// one header run per draft instead of stacking one pair per update.
func TestDraftKeepsExactlyOneStatusLineHeader(t *testing.T) {
	b, ft, _ := newStatusLineBot(t, "running", map[string]string{"state": "header", "project": "header"})
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "let me think"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "still thinking"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("preformatted", "read /a: read /a"))

	if len(ft.drafts) < 2 {
		t.Fatalf("expected several draft pushes, got %d", len(ft.drafts))
	}
	last := richBlocks(ft.drafts[len(ft.drafts)-1].rm)
	if n := countBlocksOfType(last, "divider"); n != 1 {
		t.Fatalf("draft carries %d divider(s), want exactly one statusline divider: %v", n, last)
	}
	if n := countBlocksOfType(last, "heading"); n != 0 {
		t.Fatalf("draft carries %d heading(s) from the statusline: %v", n, last)
	}
	if last[0]["type"] != "paragraph" {
		t.Fatalf("first draft block = %v, want the statusline paragraph", last[0])
	}
	if n := countBlocksOfType(last, "paragraph"); n != 1 {
		t.Fatalf("draft carries %d paragraph(s), want only the statusline line: %v", n, last)
	}
}

// TestDraftPreservesAgentHeadingContentBlock: an agent-authored section anchor
// in the content survives a statusline refresh at the same place relative to the
// other content blocks. The anchor is a body-size paragraph marked with the
// section marker, never a heading block.
func TestDraftPreservesAgentHeadingContentBlock(t *testing.T) {
	b, ft, _ := newStatusLineBot(t, "running", map[string]string{"state": "header", "project": "header"})
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("heading", "## Инструменты"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "still working"))

	last := richBlocks(ft.drafts[len(ft.drafts)-1].rm)
	if n := countBlocksOfType(last, "heading"); n != 0 {
		t.Fatalf("draft carries %d heading block(s), want the agent's anchor as a body-size marked paragraph: %v", n, last)
	}
	if n := countMarkedParagraphs(last, "\U0001F516 "); n != 1 {
		t.Fatalf("draft carries %d section anchor paragraph(s), want the agent's anchor kept as one marked paragraph: %v", n, last)
	}
	anchorIdx := firstIndexOfMarkedParagraph(last, "\U0001F516 ")
	dividerIdx := firstIndexOfType(last, "divider")
	if dividerIdx < 0 {
		t.Fatalf("statusline divider missing from the draft: %v", last)
	}
	if anchorIdx < dividerIdx {
		t.Fatalf("agent content sits above the statusline boundary (anchor %d, divider %d): %v", anchorIdx, dividerIdx, last)
	}
	thinkingIdx := firstIndexOfType(last, "details")
	if thinkingIdx >= 0 && anchorIdx > thinkingIdx {
		t.Fatalf("section anchor lost its place relative to the content that followed it: %v", last)
	}
	if n := countMarkedParagraphs(last, "\U0001F4AC "); n != 0 {
		t.Errorf("a section anchor must not be re-marked as prose: %v", last)
	}
}

// TestStatusLineRefreshIsIdempotentOnContent: the content region of a draft is
// the same set of blocks in the same order across a statusline refresh; only the
// newly delivered block is appended.
func TestStatusLineRefreshIsIdempotentOnContent(t *testing.T) {
	b, ft, _ := newStatusLineBot(t, "running", map[string]string{"state": "header", "project": "header"})
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "let me think"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "still thinking"))

	if len(ft.drafts) < 3 {
		t.Fatalf("expected at least 3 draft pushes, got %d", len(ft.drafts))
	}
	before := stripStatuslineRegions(richBlocks(ft.drafts[len(ft.drafts)-2].rm))
	after := stripStatuslineRegions(richBlocks(ft.drafts[len(ft.drafts)-1].rm))

	if len(after) != len(before)+1 {
		t.Fatalf("content region grew by %d block(s), want exactly the one new block: before=%v after=%v",
			len(after)-len(before), before, after)
	}
	if !reflect.DeepEqual(after[:len(before)], before) {
		t.Fatalf("statusline refresh reordered or replaced content: before=%v after=%v", before, after)
	}
}

// --- 4. The no-statusline case and draft re-send behaviour -------------------

// TestStatusLineOffKeepsContentWhole: when the statusline is off, a draft update
// must not remove any block as statusline structure - the agent's section anchor
// survives as a marked paragraph, and no unmarked header run is inserted.
func TestStatusLineOffKeepsContentWhole(t *testing.T) {
	ft := &fakeTransport{}
	agentStub2 := &stubAgent{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub2)
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("heading", "## \u0418\u043d\u0441\u0442\u0440\u0443\u043c\u0435\u043d\u0442\u044b"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "still working"))

	last := richBlocks(ft.drafts[len(ft.drafts)-1].rm)
	if n := countBlocksOfType(last, "divider"); n != 0 {
		t.Fatalf("statusline off but the draft carries %d divider(s): %v", n, last)
	}
	if n := unmarkedParagraphCount(last); n != 0 {
		t.Fatalf("statusline off but the draft carries %d unmarked statusline paragraph(s): %v", n, last)
	}
	if n := countBlocksOfType(last, "footer"); n != 0 {
		t.Fatalf("statusline off but the draft carries %d footer block(s): %v", n, last)
	}
	if n := countMarkedParagraphs(last, "\U0001F516 "); n != 1 {
		t.Fatalf("a content block was consumed as statusline structure: %d section anchor(s) in %v", n, last)
	}
	if last[0]["type"] != "thinking" {
		t.Fatalf("first block = %v, want the run's own thinking placeholder to stay first", last[0])
	}
}

// TestDraftNotResentForIdenticalContent: saveDraft keeps skipping a draft whose
// block content is identical to the one already sent, in the new region shape as
// well as without a statusline, so no draft is sent twice for identical content.
func TestDraftNotResentForIdenticalContent(t *testing.T) {
	for _, statuslineOn := range []bool{false, true} {
		name := "statusline off"
		if statuslineOn {
			name = "statusline on"
		}
		var b *Bot
		var ft *fakeTransport
		if statuslineOn {
			b, ft, _ = newStatusLineBot(t, "running", map[string]string{"state": "header", "project": "header"})
		} else {
			ft = &fakeTransport{}
			b = &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
			wireAllPorts(b, &stubAgent{})
		}
		ctx := context.Background()

		content := []map[string]any{ThinkingBlock(), streamBlockMust(t, "thinking", "same text")}
		blocks := statusLineFor(ctx, b, 200).Refresh(content)
		ds := &Draft{DraftID: b.newDraftID(), Blocks: blocks, LastUpdated: time.Now()}

		if err := b.saveDraft(ctx, 200, ds, true); err != nil {
			t.Fatalf("%s: first saveDraft: %v", name, err)
		}
		if len(ft.drafts) != 1 {
			t.Fatalf("%s: first saveDraft sent %d drafts, want 1", name, len(ft.drafts))
		}

		// Re-applying the statusline to the same content yields the same blocks and
		// must not send the draft again.
		ds.Blocks = statusLineFor(ctx, b, 200).Refresh(StripStatusLine(ds.Blocks))
		if err := b.saveDraft(ctx, 200, ds, true); err != nil {
			t.Fatalf("%s: second saveDraft: %v", name, err)
		}
		if len(ft.drafts) != 1 {
			t.Fatalf("%s: identical draft content was sent %d times, want 1: %v", name, len(ft.drafts), ft.drafts)
		}

		// New content must still be delivered.
		ds.Blocks = statusLineFor(ctx, b, 200).Refresh(append(StripStatusLine(ds.Blocks), streamBlockMust(t, "thinking", "new text")))
		if err := b.saveDraft(ctx, 200, ds, true); err != nil {
			t.Fatalf("%s: third saveDraft: %v", name, err)
		}
		if len(ft.drafts) != 2 {
			t.Fatalf("%s: new content produced %d draft pushes, want 2: %v", name, len(ft.drafts), ft.drafts)
		}
	}
}

// streamBlockMust renders a stream block or fails the test.
func streamBlockMust(t *testing.T, tag, text string) map[string]any {
	t.Helper()
	blk, ok := StreamBlock(tag, text, richTextLimit)
	if !ok {
		t.Fatalf("StreamBlock(%q, %q, richTextLimit) returned not ok", tag, text)
	}
	return blk
}

// TestFinalAnswerCarriesStatuslineRegions: the run's final answer is delivered
// with the statusline header run and the footer block around it, at most one of
// each however many content blocks the answer carries.
func TestFinalAnswerCarriesStatuslineRegions(t *testing.T) {
	b, ft, _ := newStatusLineBot(t, "running", map[string]string{"state": "header", "project": "footer"})
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "working"))
	b.StreamFinaliseHandler(ctx, 100, "the answer", "stop")

	if len(ft.finalizes) == 0 {
		t.Fatalf("no final message was sent")
	}
	last := richBlocks(ft.finalizes[len(ft.finalizes)-1].rm)
	if n := countBlocksOfType(last, "divider"); n != 1 {
		t.Fatalf("final answer carries %d divider(s), want exactly one: %v", n, last)
	}
	if n := countBlocksOfType(last, "footer"); n != 1 {
		t.Fatalf("final answer carries %d footer block(s), want exactly one: %v", n, last)
	}
	if n := countBlocksOfType(last, "heading"); n != 0 {
		t.Fatalf("final answer carries %d heading(s) from the statusline: %v", n, last)
	}
	if got := blockText(last[0]); got != "\u23f3" {
		t.Fatalf("final answer opens with %q, want the statusline header run: %v", got, last)
	}
	if last[1]["type"] != "divider" {
		t.Fatalf("block after the statusline line = %v, want its divider", last[1])
	}
	if got := blockText(last[len(last)-1]); got != "alpha" {
		t.Fatalf("final answer ends with %q, want the footer statusline carrying the project element: %v", got, last)
	}
}

// TestTheBoundaryStaysReadableWhenTheAnswerCarriesItsOwnRule: the divider block is the statusline's boundary AND,
// since row 5.2 of openspec/changes/render-agent-markdown-whole-in-telegram, something an agent may draw. The
// older guard here said no content block could carry a divider, which was true of the renderer and not of the
// reader's markdown; the boundary is read by position instead - the leading paragraph the bridge laid and the
// divider directly under it (StripStatusLineWhen). Guards the statusline-element-placement boundary invariant in
// its new shape: an answer that carries a rule of its own is not cut, and no stream tag mints a divider.
func TestTheBoundaryStaysReadableWhenTheAnswerCarriesItsOwnRule(t *testing.T) {
	for _, md := range []string{
		"a\n\n---\n\nb",
		"---",
		"a\n---\nb",
		"## Heading\n\nprose\n\n---\n\nmore prose",
		"```go\nfmt.Println(\"---\")\n```",
		"- item one\n- item two\n\n---\n\nafter",
	} {
		blocks := RichBlocksFromMarkdown(md, true, richTextLimit)
		if n := countBlocksOfType(blocks, "divider"); n > 1 {
			t.Fatalf("markdown %q produced %d divider blocks, wanted at most the one rule the agent drew: %v", md, n, blocks)
		}
		// No header was laid for this chat, so nothing may be taken off the front: a rule the agent wrote stays.
		if bare := StripStatusLineWhen(blocks, false); len(bare) != len(blocks) {
			t.Fatalf("markdown %q lost %d block(s) to a strip with no header laid: %v", md, len(blocks)-len(bare), bare)
		}
	}
	if n := countBlocksOfType(RichBlocksFromMarkdown("a\n\n---\n\nb", true, richTextLimit), "divider"); n != 1 {
		t.Errorf("a rule on a line of its own between two paragraphs minted %d dividers, wanted 1", n)
	}

	for _, tag := range []string{"heading", "paragraph", "thinking", "preformatted", "report"} {
		blk, ok := StreamBlock(tag, "some content", richTextLimit)
		if !ok {
			t.Fatalf("StreamBlock(%q, richTextLimit) returned not ok", tag)
		}
		if blk["type"] == "divider" {
			t.Fatalf("stream block for tag %q is a divider: %v", tag, blk)
		}
		if nested, ok := blk["blocks"].([]map[string]any); ok {
			if n := countBlocksOfType(nested, "divider"); n != 0 {
				t.Fatalf("nested blocks of stream tag %q carry %d divider(s): %v", tag, n, blk)
			}
		}
	}

	// A streamed tool action renders as a collapsible details block; its nested
	// content must not carry a divider either.
	if blk, ok := ToolStreamBlock(&contract.Block{Kind: contract.BlockToolCall, ToolName: "bash", Text: "ls -la"}); ok {
		if nested, ok := blk["blocks"].([]map[string]any); ok {
			if n := countBlocksOfType(nested, "divider"); n != 0 {
				t.Fatalf("tool details nested blocks carry %d divider(s): %v", n, blk)
			}
		}
	}
}

// --- footer multiplicity -----------------------------------------------------

// countReportFooters counts the report footers a delivered message carries:
// top-level blocks whose summary or text names the report marker.
func countReportFooters(blocks []map[string]any) int {
	n := 0
	for _, blk := range blocks {
		if blk == nil {
			continue
		}
		sum, _ := blk["summary"].(string)
		if strings.Contains(blockRichText(blk), ReportSummary) || strings.Contains(sum, ReportSummary) {
			n++
		}
	}
	return n
}

// collapsibleTexts returns the plain text of a collapsible block's nested blocks.
func collapsibleTexts(blk map[string]any) []string {
	inner, _ := blk["blocks"].([]map[string]any)
	out := make([]string, 0, len(inner))
	for _, b := range inner {
		out = append(out, blockRichText(b))
	}
	return out
}

// firstReportFooter returns the first report footer block of a message, or nil.
func firstReportFooter(blocks []map[string]any) map[string]any {
	for _, blk := range blocks {
		if IsReportFooterBlock(blk) {
			return blk
		}
	}
	return nil
}

// TestOneFooterPerMessageNotPerBlock: a message carries one footer, not one
// footer per block. The statusline footer sits once at the end of every
// delivered message, and a message that accumulated several report blocks
// carries one report footer, not one per report block.
func TestOneFooterPerMessageNotPerBlock(t *testing.T) {
	b, ft, _ := newStatusLineBot(t, "running", map[string]string{"state": "footer", "tokens": "footer"})
	ctx := context.Background()

	b.StreamStartHandler(ctx, 70)
	b.StreamUpdateHandler(ctx, 70, streamBlockForTag("thinking", "first thought"))
	b.StreamUpdateHandler(ctx, 70, streamBlockForTag("preformatted", "read /a: read /a"))
	b.StreamUpdateHandler(ctx, 70, streamBlockForTag("report", "compaction ran"))
	b.StreamUpdateHandler(ctx, 70, streamBlockForTag("report", "retry of the summarizer"))
	b.StreamFinaliseHandler(ctx, 70, "the answer", "stop")

	for i, d := range ft.drafts {
		blocks := richBlocks(d.rm)
		if n := countBlocksOfType(blocks, "footer"); n != 1 {
			t.Fatalf("draft push %d carries %d footer block(s), want one footer per message: %v", i, n, blocks)
		}
		if n := countReportFooters(blocks); n > 1 {
			t.Errorf("draft push %d carries %d report footers, want one report footer per message: %v", i, n, blocks)
		}
	}
	for i, s := range ft.finalizes {
		blocks := richBlocks(s.rm)
		if n := countBlocksOfType(blocks, "footer"); n != 1 {
			t.Fatalf("delivered message %d carries %d footer block(s), want one footer per message: %v", i, n, blocks)
		}
		if n := countReportFooters(blocks); n > 1 {
			t.Errorf("delivered message %d carries %d report footers, want one report footer per message: %v", i, n, blocks)
		}
	}

	// Folding must not lose a report: the single footer of the draft holds every
	// report the run emitted, in delivery order.
	lastDraft := richBlocks(ft.drafts[len(ft.drafts)-1].rm)
	footer := firstReportFooter(lastDraft)
	if footer == nil {
		t.Fatalf("the draft carries no report footer at all: %v", lastDraft)
	}
	got := collapsibleTexts(footer)
	want := []string{"compaction ran", "retry of the summarizer"}
	if len(got) != len(want) {
		t.Fatalf("the single report footer nests %d report(s) %v, want %d %v", len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("report footer nests %q at %d, want %q: %v", got[i], i, want[i], got)
		}
	}

	// The same rule holds for the message that carries the accumulated interim
	// blocks (the ~30s buffer, flushed at finalise): one report footer holding
	// both reports, and one statusline footer.
	if len(ft.finalizes) < 2 {
		t.Fatalf("the run delivered %d message(s), want the interim message plus the final answer", len(ft.finalizes))
	}
	interim := richBlocks(ft.finalizes[0].rm)
	if n := countReportFooters(interim); n != 1 {
		t.Fatalf("the interim message carries %d report footers, want one report footer per message: %v", n, interim)
	}
	if n := countBlocksOfType(interim, "footer"); n != 1 {
		t.Fatalf("the interim message carries %d statusline footer block(s), want one: %v", n, interim)
	}
	if got := collapsibleTexts(firstReportFooter(interim)); len(got) != 2 {
		t.Fatalf("the interim message lost a report inside its single Footer: %v", interim)
	}

	// The notifying final answer is its own message: one footer, and no report
	// footer of its own since the run's reports belong to the interim message.
	final := richBlocks(ft.finalizes[1].rm)
	if n := countBlocksOfType(final, "footer"); n != 1 {
		t.Fatalf("the final answer carries %d statusline footer block(s), want one: %v", n, final)
	}
	if n := countReportFooters(final); n != 0 {
		t.Fatalf("the final answer carries %d report footers, want none: %v", n, final)
	}
}
