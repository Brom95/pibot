package telegram

// An answer whose blocks will not fit one rich message goes out as more than one message, with no block dropped.
//
// Row 7.2 of openspec/changes/render-agent-markdown-whole-in-telegram. Telegram holds one rich message to "Up to
// **500 blocks**, including nested blocks, list items, ordered list items, table rows, quotation blocks, and
// details blocks" and to "Up to **32768 UTF-8 characters** in the rich message text, including custom emoji
// alternative text and formula source" (reference/telegram/core_telegram_org_bots_api_rich_messages.md lines 19
// and 21, read 2026-11-16), and both numbers are declared in the transport package since row 7.1 of the same
// change. Before this row the bridge offered the whole payload to `sendRichMessage` and took the refusal.

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/telegram"
)

// sixHundredParagraphs is an answer of 600 minted blocks: past Telegram's 500-block budget on its own, and far
// inside its character budget, so the block budget is what forces the split.
func sixHundredParagraphs(t *testing.T) []map[string]any {
	t.Helper()
	var written strings.Builder
	for i := 0; i < 600; i++ {
		fmt.Fprintf(&written, "line %03d of the answer that will not fit one message\n\n", i)
	}
	blocks := RichBlocksFromMarkdown(written.String(), true, richTextLimit)
	if len(blocks) != 600 {
		t.Fatalf("the answer minted %d blocks, wanted 600: %#v", len(blocks), blocks[:min(3, len(blocks))])
	}
	return blocks
}

func TestAMessageThatWillNotFitIsSplitAndNotRefused(t *testing.T) {
	blocks := sixHundredParagraphs(t)
	if n := countRichPayloadBlocks(blocks); n <= telegram.RichMessageMaxBlocks {
		t.Fatalf("the payload counts %d blocks, wanted more than Telegram's budget of %d", n, telegram.RichMessageMaxBlocks)
	}

	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	if _, err := b.sendRichContent(context.Background(), 42, blocks, false, false, 0); err != nil {
		t.Fatalf("the split delivery reported an error: %v", err)
	}

	sent := sentRichBlocks(t, ft)
	if len(sent) < 2 {
		t.Fatalf("%d rich message(s) went out for %d minted blocks, wanted two or more", len(sent), len(blocks))
	}
	for i, part := range sent {
		if n := countRichPayloadBlocks(part); n > telegram.RichMessageMaxBlocks {
			t.Errorf("send %d carries %d blocks, over Telegram's budget of %d", i, n, telegram.RichMessageMaxBlocks)
		}
		if n := countRichPayloadChars(part); n > telegram.RichMessageMaxChars {
			t.Errorf("send %d carries %d characters, over Telegram's budget of %d", i, n, telegram.RichMessageMaxChars)
		}
	}

	// Every block the answer minted reaches exactly one send: nothing is dropped on the floor and nothing is
	// repeated because a part was offered twice after a refusal.
	reached := map[string]int{}
	for _, part := range sent {
		for _, blk := range part {
			reached[fmt.Sprintf("%v", blk)]++
		}
	}
	for i, blk := range blocks {
		if n := reached[fmt.Sprintf("%v", blk)]; n != 1 {
			t.Errorf("block %d (%q) reached %d sends, wanted exactly 1", i, RichTextPlain(blk), n)
		}
	}
}

// TestASplitKeepsTheStatuslineBoundaryInsideOneSend: the header the bridge lays is a paragraph with its divider
// directly under it, and StripStatusLineWhen reads that pair by position. A split that fell between the two would
// leave a send beginning with a divider the reader never saw a header for, and would strand the pair the second
// offer is meant to take off. The footer belongs to the message as a whole, so exactly one send carries it.
func TestASplitKeepsTheStatuslineBoundaryInsideOneSend(t *testing.T) {
	composed := StatusLineParts{
		Header: []map[string]any{RichBlockParagraph("idle · ~/pibot"), RichBlockDivider()},
		Footer: []map[string]any{RichBlockFooter("12k tokens")},
	}.Compose(sixHundredParagraphs(t))

	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	if _, err := b.sendRichContent(context.Background(), 42, composed, false, false, 0); err != nil {
		t.Fatalf("the split delivery reported an error: %v", err)
	}
	sent := sentRichBlocks(t, ft)
	if len(sent) < 2 {
		t.Fatalf("%d rich message(s) went out, wanted two or more", len(sent))
	}
	if got := RichTextPlain(sent[0][0]); got != "idle · ~/pibot" {
		t.Errorf("the first send does not open with the statusline paragraph, it opens with %q", got)
	}
	if kind, _ := sent[0][1]["type"].(string); kind != "divider" {
		t.Errorf("the statusline paragraph's own divider was cut off the first send: block 1 is %q", kind)
	}
	footers := 0
	for i, part := range sent {
		if n := countBlocksOfType(part, "divider"); n > 1 {
			t.Errorf("send %d carries %d dividers, wanted at most the header's own one", i, n)
		}
		footers += countBlocksOfType(part, "footer")
		if i > 0 && len(part) > 0 {
			if kind, _ := part[0]["type"].(string); kind == "divider" {
				t.Errorf("send %d begins with a divider: the boundary pair was cut", i)
			}
		}
	}
	if footers != 1 {
		t.Errorf("the split left %d footer blocks across the sends, wanted exactly 1", footers)
	}
}

// TestTheBlockCountIsWhatTelegramCounts: the budget counts nested blocks, list items, table rows, quotation
// blocks and details blocks, not the blocks at the top of the payload. A payload of one list block holding 300
// items, each with a paragraph of its own, is 601 blocks to Telegram and must not go out as one message.
func TestTheBlockCountIsWhatTelegramCounts(t *testing.T) {
	items := make([]any, 0, 300)
	for i := 0; i < 300; i++ {
		items = append(items, map[string]any{"blocks": []map[string]any{
			RichBlockParagraph(fmt.Sprintf("item %03d", i)),
		}})
	}
	payload := []map[string]any{RichBlockList(items)}
	if len(payload) != 1 {
		t.Fatalf("the fixture is not one top-level block: %d", len(payload))
	}
	if n := countRichPayloadBlocks(payload); n <= telegram.RichMessageMaxBlocks {
		t.Fatalf("the payload counts %d blocks, wanted more than Telegram's budget of %d", n, telegram.RichMessageMaxBlocks)
	}
	if parts := richPayloadParts(payload); len(parts) < 2 {
		t.Errorf("a payload Telegram counts as %d blocks went out as %d part(s)", countRichPayloadBlocks(payload), len(parts))
	}
}

// sentRichBlocks reads the block list of every sendRichMessage the bridge made, in the order it made them.
func sentRichBlocks(t *testing.T, ft *fakeTransport) [][]map[string]any {
	t.Helper()
	ft.mu.Lock()
	defer ft.mu.Unlock()
	out := make([][]map[string]any, 0, len(ft.finalizes))
	for _, f := range ft.finalizes {
		blocks, ok := f.rm["blocks"].([]map[string]any)
		if !ok {
			t.Fatalf("a sendRichMessage carried no block list: %#v", f.rm)
		}
		out = append(out, blocks)
	}
	return out
}
