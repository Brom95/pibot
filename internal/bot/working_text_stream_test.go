package bot

import (
	"context"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/contract"
	tui "github.com/brom/pibot/internal/ui/telegram"
)

// This file keeps row 12.1 of layered-module-architecture honest: the agent's
// private working text (its reasoning and its tool actions) reaches the chat as
// blocks of its own and never as the prose of an answer.
//
// The shape was decided by the Master on 2026-11-03, asked with the live journal in
// front of him: keep the blocks as they are - one collapsible per reasoning
// fragment, interleaved with the tool lines - but in the live run stream they are
// OPEN, so a reader reads the working text without tapping each expander.

// planningProse is the sentence the live daemon at 150fee8 carried into the
// reader's chat on 2026-11-03, quoted as the journal recorded it.
const planningProse = "what actually happened? install.sh restarts pibot.service"

// toolCallBlock mints the block shape the manager carries a tool action in.
func toolCallBlock(text string) *contract.Block {
	return &contract.Block{Kind: contract.BlockToolCall, Text: text}
}

// textOfRichBlock reads every piece of text a block carries, including nested
// blocks and the rich runs of a paragraph, so a leak cannot hide in a run list.
func textOfRichBlock(blk map[string]any) string {
	var sb strings.Builder
	var walk func(map[string]any)
	walk = func(b map[string]any) {
		if b == nil {
			return
		}
		if s, ok := b["text"].(string); ok {
			sb.WriteString(s)
			sb.WriteString("\n")
		}
		if runs, ok := b["text"].([]any); ok {
			for _, r := range runs {
				if rb, ok := r.(map[string]any); ok {
					sb.WriteString(textOfRichBlock(rb))
				}
			}
		}
		if nested, ok := b["blocks"].([]map[string]any); ok {
			for _, n := range nested {
				walk(n)
			}
		}
	}
	walk(blk)
	return sb.String()
}

// TestWorkingTextReachesTheChatAsBlocksOfItsOwn drives the streamed-event path
// with a reasoning stream that is not answer text and asserts what the reader is
// shown: the working text always travels inside a collapsible that names what it
// is (the thinking heading), never as a plain paragraph of an answer.
func TestWorkingTextReachesTheChatAsBlocksOfItsOwn(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", planningProse))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("preformatted", "bash: journalctl -u pibot.service"))
	b.StreamFinaliseHandler(ctx, 100, "the answer", "stop")

	var carriers []map[string]any
	var walk func([]map[string]any)
	walk = func(blocks []map[string]any) {
		for _, blk := range blocks {
			if blk == nil {
				continue
			}
			kind, _ := blk["type"].(string)
			sum, _ := blk["summary"].(string)
			if strings.Contains(textOfRichBlock(blk), planningProse) {
				// The outermost block that carries it is the carrier: a paragraph nested inside a
				// collapsible is that block's body, not a message block of its own.
				carriers = append(carriers, map[string]any{"type": kind, "summary": sum})
				continue
			}
			if nested, ok := blk["blocks"].([]map[string]any); ok {
				walk(nested)
			}
		}
	}
	for _, d := range ft.drafts {
		walk(richBlocks(d.rm))
	}
	for _, f := range ft.finalizes {
		walk(richBlocks(f.rm))
	}
	if len(carriers) == 0 {
		t.Fatal("the reasoning stream reached no delivered message at all: the working text was dropped, not folded")
	}
	for _, c := range carriers {
		if c["type"] != "details" {
			t.Fatalf("working text arrived as a %v block (summary %q): the agent's private text must travel as a block of its own, never as answer prose", c["type"], c["summary"])
		}
		if !strings.HasPrefix(c["summary"].(string), tui.ThinkingHeading) {
			t.Fatalf("working text travelled under the summary %q, want the %q heading so the reader knows it is not the answer", c["summary"], tui.ThinkingHeading)
		}
	}

	finalBlocks := richBlocks(ft.finalizes[len(ft.finalizes)-1].rm)
	if len(finalBlocks) == 0 {
		t.Fatal("the run delivered no final message")
	}
	finalText := textOfRichBlock(finalBlocks[0])
	if !strings.Contains(finalText, "the answer") {
		t.Fatalf("final message = %q, want the run's answer", finalText)
	}
	if strings.Contains(finalText, planningProse) {
		t.Fatalf("the final answer message carried the agent's planning prose: %q", finalText)
	}
}

// TestWorkingTextBlocksAreOpenInTheRunStream states the shape the Master chose on
// 2026-11-03: the reasoning and tool blocks of a live run are open, so the reader
// reads them without expanding each one.
func TestWorkingTextBlocksAreOpenInTheRunStream(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", planningProse))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("preformatted", "bash: journalctl -u pibot.service"))
	b.StreamFinaliseHandler(ctx, 100, "the answer", "stop")

	var sawThinking, sawTool bool
	for _, d := range ft.drafts {
		for _, blk := range richBlocks(d.rm) {
			if blk == nil {
				continue
			}
			kind, _ := blk["type"].(string)
			sum, _ := blk["summary"].(string)
			if kind != "details" {
				continue
			}
			open, has := blk["is_open"].(bool)
			switch {
			case strings.HasPrefix(sum, tui.ThinkingHeading):
				sawThinking = true
				if !has || !open {
					t.Errorf("thinking block in the run stream is collapsed (%v): the Master asked for the working text open in the stream", blk["is_open"])
				}
			case strings.HasPrefix(sum, tui.ToolSummaryPrefix):
				sawTool = true
				if !has || !open {
					t.Errorf("tool block in the run stream is collapsed (%v): the Master asked for the working text open in the stream", blk["is_open"])
				}
			}
		}
	}
	if !sawThinking || !sawTool {
		t.Fatalf("run stream carried thinking=%v tool=%v, want both as blocks of their own", sawThinking, sawTool)
	}
}

// TestThinkingAndToolStreamBlocksAreOpen mints the two blocks directly, so the
// rule is pinned at the mint point and not only in one delivery path.
func TestThinkingAndToolStreamBlocksAreOpen(t *testing.T) {
	think, ok := tui.ThinkingStreamBlock(planningProse, richTextLimit)
	if !ok {
		t.Fatal("thinkingStreamBlock returned not ok")
	}
	if open, _ := think["is_open"].(bool); !open {
		t.Errorf("thinkingStreamBlock is_open=%v, want open: %v", think["is_open"], think)
	}
	tool, ok := tui.ToolStreamBlock(toolCallBlock("bash: journalctl -u pibot.service"))
	if !ok {
		t.Fatal("toolStreamBlock returned not ok")
	}
	if open, _ := tool["is_open"].(bool); !open {
		t.Errorf("toolStreamBlock is_open=%v, want open: %v", tool["is_open"], tool)
	}
}

// TestReportsStayCollapsedWhileWorkingTextIsOpen names the exception the Master's
// ruling does not cover: a report is a one-line notice about what happened to the
// run, and the agent-stream-reports spec keeps it collapsed.
func TestReportsStayCollapsedWhileWorkingTextIsOpen(t *testing.T) {
	report := tui.ReportFooterBlock(tui.ProseRichText("compaction done"))
	if open, _ := report["is_open"].(bool); open {
		t.Errorf("report footer is_open=%v, want collapsed: the ruling covers reasoning and tool actions, not reports", report["is_open"])
	}
}
