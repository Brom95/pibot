package telegram

// The footer's word for what became of the reader's last message (row 3.2 of
// reader-text-steers-the-run, and D5 there: the reader is told once, in the run's own line - no separate
// message is sent about it, because his own message is already on the screen and a reply to every message is
// the noise the Master complained about).
//
// These tests drive the real delivery path, so the assertion is about the blocks that reach the transport:
// the word belongs to the footer the reader already has, and a footer is never created for its sake.

import (
	"context"
	"strings"
	"testing"
)

import "github.com/brom/pibot/internal/manager"

// TestStatusLineFooterSaysTheReadersTextJoinedTheRun: the agent said it queued the reader's text into the run
// that was going, and the footer says that much - and only that much. The kernel's own answer about a steer
// says the text was taken into a queue, not that a model read it (docs/rpc-commands.md:66, measured in row
// 1.1), so a footer claiming the agent has the words would say more than the bridge knows.
func TestStatusLineFooterSaysTheReadersTextJoinedTheRun(t *testing.T) {
	b, ft, agentStub := newStatusLineBot(t, "running", map[string]string{"state": "footer"})
	agentStub.arrival = manager.ArrivalJoined

	b.StreamStartHandler(context.Background(), 42)

	blocks := richBlocks(ft.drafts[len(ft.drafts)-1].rm)
	footer := blockText(blocks[len(blocks)-1])
	if !strings.Contains(footer, "carried into the run") {
		t.Fatalf("the footer does not say the reader's text joined the run in flight: %q", footer)
	}
	if strings.Contains(footer, "waiting for its turn") {
		t.Fatalf("the footer says the reader's message waits while the centre answered that it joined the run: %q", footer)
	}
	if !strings.Contains(footer, "⏳") {
		t.Fatalf("the word for the reader's message displaced the elements the chat configured for its footer: %q", footer)
	}
}

// TestStatusLineFooterSaysTheReadersTextWaitsForItsRun is the other answer, and the one the reader must not
// have to guess at: a text the agent did not take into the run stands in the per-chat park until the run
// ends, which is the behaviour that held before steering existed and which stays true for a command - pi does
// not allow extension commands under steering at all (docs/rpc-commands.md:48).
func TestStatusLineFooterSaysTheReadersTextWaitsForItsRun(t *testing.T) {
	b, ft, agentStub := newStatusLineBot(t, "running", map[string]string{"state": "footer"})
	agentStub.arrival = manager.ArrivalWaiting

	b.StreamStartHandler(context.Background(), 42)

	blocks := richBlocks(ft.drafts[len(ft.drafts)-1].rm)
	footer := blockText(blocks[len(blocks)-1])
	if !strings.Contains(footer, "waiting for its turn") {
		t.Fatalf("the footer does not say the reader's text waits for the run: %q", footer)
	}
	if strings.Contains(footer, "carried into the run") {
		t.Fatalf("the footer claims the reader's text joined a run that did not take it: %q", footer)
	}
}

// TestStatusLineFooterUnchangedWhenTheChatHasNothingInFlight is the third case, and the row asks for it by
// name. The reader's message that started its own run, and any chat whose run has closed, has nothing to
// report here - and a footer that kept showing a wait after the wait ended is the same lie pointing the other
// way. The footer is asserted to be exactly what the configured elements alone write.
func TestStatusLineFooterUnchangedWhenTheChatHasNothingInFlight(t *testing.T) {
	b, ft, agentStub := newStatusLineBot(t, "running", map[string]string{"state": "footer"})
	agentStub.arrival = manager.ArrivalNone

	b.StreamStartHandler(context.Background(), 42)

	blocks := richBlocks(ft.drafts[len(ft.drafts)-1].rm)
	footer := blockText(blocks[len(blocks)-1])
	if strings.Contains(footer, "carried into the run") || strings.Contains(footer, "waiting for its turn") {
		t.Fatalf("the footer speaks about a reader message that is not in flight: %q", footer)
	}
	if !strings.Contains(footer, "⏳") {
		t.Fatalf("a chat with nothing in flight lost its configured footer elements: %q", footer)
	}
}

// TestArrivalWordNeverCreatesAFooter honours the placement rule the chat owns for itself: the footer block is
// rendered when the chat positioned elements in it, and not otherwise
// (openspec/specs/statusline-element-placement: "Footer absent when no elements positioned in footer"). The
// reader's word grows a footer that exists; it does not invent a region the reader turned off - so every
// element here is positioned in the header, which is the chat saying it wants no footer at all.
func TestArrivalWordNeverCreatesAFooter(t *testing.T) {
	b, ft, agentStub := newStatusLineBot(t, "running", map[string]string{
		"state": "header", "project": "header", "context": "header", "tokens": "header", "session": "header",
	})
	agentStub.arrival = manager.ArrivalJoined

	b.StreamStartHandler(context.Background(), 42)

	blocks := richBlocks(ft.drafts[len(ft.drafts)-1].rm)
	if n := countBlocksOfType(blocks, "footer"); n != 0 {
		t.Fatalf("the reader's arrival word created a footer the chat never positioned (%d footer block(s)): %v", n, blocks)
	}
	if header := blockText(blocks[0]); strings.Contains(header, "carried into the run") {
		t.Fatalf("the arrival word was carried into the header, which is the reader's placement of the configured elements: %q", header)
	}
}

// TestArrivalWordTravelsOnEveryMessageOfTheRunWithoutANewOne: the reader is told in the run's line and not
// told again. A run's interim update re-lays-out the same draft, so the word rides the messages the run was
// sending anyway, and the bridge sends nothing of its own about the steering.
func TestArrivalWordTravelsOnEveryMessageOfTheRunWithoutANewOne(t *testing.T) {
	b, ft, agentStub := newStatusLineBot(t, "running", map[string]string{"state": "footer"})
	agentStub.arrival = manager.ArrivalJoined
	ctx := context.Background()
	b.StreamStartHandler(ctx, 42)

	draftsBefore := len(ft.drafts)
	messagesBefore := len(ft.sentTexts) + len(ft.plainSends) + len(ft.finalizes)
	b.StreamUpdateHandler(ctx, 42, streamBlockForTag("thinking", "working on the next step"))

	if len(ft.drafts) <= draftsBefore {
		t.Fatalf("the run's second update produced no draft push (%d before, %d after), so the footer's word is not re-laid out", draftsBefore, len(ft.drafts))
	}
	if grew := len(ft.sentTexts) + len(ft.plainSends) + len(ft.finalizes) - messagesBefore; grew != 0 {
		t.Fatalf("the interim update sent %d extra message(s) about the reader's text joining the run; D5 says the run's own line carries it and no separate message is added", grew)
	}
	last := richBlocks(ft.drafts[len(ft.drafts)-1].rm)
	footers := 0
	for _, blk := range last {
		if blk["type"] == "footer" && strings.Contains(blockText(blk), "carried into the run") {
			footers++
		}
	}
	if footers != 1 {
		t.Fatalf("the interim message carries %d statusline footers with the reader's word, want exactly one: %v", footers, last)
	}
}
