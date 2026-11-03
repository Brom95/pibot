package bot

import (
	"context"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/config"
)

// The order the Master named on 2026-11-03: the stream stops, the buffer goes to the chat
// holding everything that arrived before the final, and only then does the final arrive -
// answer text alone. Read off the tree, StreamFinaliseHandler walks that order and loses the
// last step when the run-end text equals an answer the same run already released as interim
// (answerAlreadyDelivered), so the reader is left holding interim content with working blocks
// as the run's last word. The first test below is red against the current tree.

const streamedAnswerText = "готово: слои разобраны и записаны"

func streamARunWithWorkingBlocksAndOneAnswerOpenedTwice(b *Bot, ctx context.Context) {
	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "сравниваю opencode, qwen-code, dsh и pi"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("preformatted", "bash: ls openspec/changes"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("paragraph", streamedAnswerText))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("paragraph", streamedAnswerText))
	b.StreamFinaliseHandler(ctx, 100, streamedAnswerText, "end_turn")
}

func blockTypesOf(rm map[string]any) []string {
	kinds := []string{}
	for _, blk := range richBlocks(rm) {
		if t, ok := blk["type"].(string); ok {
			kinds = append(kinds, t)
		}
	}
	return kinds
}

// messageTextOf flattens the readable text a captured rich send carried, descending into
// the nested block lists a collapsed details block holds - without that descent a thinking
// block reads as absent, which is a defect of the reading side, not of the delivery.
func messageTextOf(rm map[string]any) string {
	var sb strings.Builder
	var walk func(blocks []map[string]any)
	walk = func(blocks []map[string]any) {
		for _, blk := range blocks {
			collectText(blk, &sb)
			for _, key := range []string{"blocks", "items", "cells"} {
				if nested, ok := blk[key].([]map[string]any); ok {
					walk(nested)
					continue
				}
				if raw, ok := blk[key].([]any); ok {
					for _, n := range raw {
						if m, ok := n.(map[string]any); ok {
							walk([]map[string]any{m})
						}
					}
				}
			}
		}
	}
	walk(richBlocks(rm))
	return sb.String()
}

func collectText(blk map[string]any, sb *strings.Builder) {
	for _, key := range []string{"text", "summary", "label"} {
		switch v := blk[key].(type) {
		case string:
			sb.WriteString(v)
		case []any:
			for _, n := range v {
				if s, ok := n.(string); ok {
					sb.WriteString(s)
					continue
				}
				if m, ok := n.(map[string]any); ok {
					collectText(m, sb)
				}
			}
		}
	}
}

func unusedMessageTextOf(rm map[string]any) string {
	var sb strings.Builder
	for _, blk := range richBlocks(rm) {
		switch v := blk["text"].(type) {
		case string:
			sb.WriteString(v)
		case []any:
			for _, n := range v {
				if s, ok := n.(string); ok {
					sb.WriteString(s)
					continue
				}
				if m, ok := n.(map[string]any); ok {
					if s, ok := m["text"].(string); ok {
						sb.WriteString(s)
					}
				}
			}
		}
		if s, ok := blk["summary"].(string); ok {
			sb.WriteString("[" + s + "]")
		}
	}
	return sb.String()
}

func TestARunWhoseAnswerStreamedTwiceStillEndsWithItsOwnAnswerMessage(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	streamARunWithWorkingBlocksAndOneAnswerOpenedTwice(b, context.Background())

	finalIdx := -1
	for i := range ft.finalizes {
		if !strings.Contains(messageTextOf(ft.finalizes[i].rm), streamedAnswerText) {
			continue
		}
		if ft.finalizes[i].disableNotif {
			continue
		}
		finalIdx = i
		break
	}
	if finalIdx < 0 {
		kinds := [][]string{}
		for i := range ft.finalizes {
			kinds = append(kinds, blockTypesOf(ft.finalizes[i].rm))
		}
		t.Fatalf("the run streamed its answer twice and ended without ever sending it as the run's own notifying closing message: %d final sends, block kinds %v", len(ft.finalizes), kinds)
	}
	kinds := blockTypesOf(ft.finalizes[finalIdx].rm)
	for _, k := range kinds {
		if k == "details" {
			t.Fatalf("the message carrying the run's answer also carried a collapsed working block: kinds %v, text %q", kinds, messageTextOf(ft.finalizes[finalIdx].rm))
		}
	}
}

func TestWorkingBlocksAreStillDeliveredWhenTheAnswerStopsBeingMixedWithThem(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	streamARunWithWorkingBlocksAndOneAnswerOpenedTwice(b, context.Background())
	const wantThinking = "сравниваю opencode, qwen-code, dsh и pi"
	const wantTool = "bash: ls openspec/changes"
	sawThinking, sawTool := false, false
	for i := range ft.drafts {
		text := messageTextOf(ft.drafts[i].rm)
		sawThinking = sawThinking || strings.Contains(text, wantThinking)
		sawTool = sawTool || strings.Contains(text, wantTool)
	}
	for i := range ft.finalizes {
		text := messageTextOf(ft.finalizes[i].rm)
		sawThinking = sawThinking || strings.Contains(text, wantThinking)
		sawTool = sawTool || strings.Contains(text, wantTool)
	}
	if !sawThinking || !sawTool {
		t.Fatalf("the run's thinking and tool action never reached the chat: thinking=%v tool=%v across %d drafts and %d final sends", sawThinking, sawTool, len(ft.drafts), len(ft.finalizes))
	}
}

func TestASecondAnswerThatIsReallyDifferentStillClosesTheEarlierOneAsInterim(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()
	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("paragraph", "первая половина ответа"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("paragraph", "вторая половина ответа"))
	b.StreamFinaliseHandler(ctx, 100, "вторая половина ответа", "end_turn")
	released := false
	for i := range ft.finalizes {
		if !strings.Contains(messageTextOf(ft.finalizes[i].rm), "первая половина ответа") {
			continue
		}
		if !ft.finalizes[i].disableNotif {
			t.Fatalf("an interim answer half was delivered as a notifying message: only the run closing message may notify")
		}
		released = true
	}
	if !released {
		t.Fatalf("the earlier answer half never reached the chat as interim content: %d final sends", len(ft.finalizes))
	}
}
