package telegram

import (
	"context"
	"github.com/brom/pibot/internal/contract"
	"strings"
	"testing"
)

// TestAOneWayNoticeFromTheAgentSideIsShownOnceInAQuietChat proves the delivery door row 4.11
// owed where a reader actually reads it. The agent side said something while no run was in
// flight; the centre carried it as a report of its own; the chat must be shown one message -
// worded by this interface's own table, with the asking side words passed through - and nothing
// else: no live draft that has to be explained, no second copy, and above no sentence about a
// run that was interrupted before its answer finished, because there was no run at all.
func TestAOneWayNoticeFromTheAgentSideIsShownOnceInAQuietChat(t *testing.T) {
	h := &restarterHarness{}
	b := restartBot(t, h)
	ft := b.tg.(*fakeTransport)
	ctx := context.Background()

	notice := &contract.Block{Kind: contract.BlockReport, Report: contract.ReportInfo{Kind: contract.ReportAgentNotice, Detail: "No open goals"}}
	b.renderAgentReport(ctx, 42, notice)

	ft.mu.Lock()
	defer ft.mu.Unlock()

	if len(ft.drafts) != 0 {
		t.Fatalf("a notice that is not a run opened %d live draft(s): %v", len(ft.drafts), ft.calls)
	}
	// The words the reader read are recorded once, in the channel the message went out by. A plain send
	// beside the rich one would be the duplicate this test is about.
	if len(ft.plainSends) != 0 {
		t.Fatalf("a notice invented %d plain message(s): %v", len(ft.plainSends), ft.plainSends)
	}
	if len(ft.finalizes) != 1 {
		t.Fatalf("the chat was shown %d message(s) for one notice, want exactly 1: %v", len(ft.finalizes), ft.calls)
	}
	blocks := richBlocks(ft.finalizes[0].rm)
	if len(blocks) != 1 {
		t.Fatalf("the notice message carries %d block(s), want the notice alone: %v", len(blocks), blocks)
	}
	wording := blocks[0]
	if wording["type"] != "paragraph" {
		t.Fatalf("the notice was delivered as %v, want an open paragraph a reader does not have to unfold: %v", wording["type"], blocks)
	}
	text, _ := wording["text"].(string)
	if !strings.Contains(text, "The agent reported") {
		t.Fatalf("the notice reached the chat in words this interface does not own: %q", text)
	}
	if !strings.Contains(text, "No open goals") {
		t.Fatalf("the asking side own words were reworded on the way to the chat: %q", text)
	}
	if strings.Contains(text, "::") {
		t.Fatalf("the wording doubled the separator between the sentence and the agent own words: %q", text)
	}
	if !ft.finalizes[0].disableNotif {
		t.Fatalf("a notice about what the agent did notified the chat as if an answer had arrived")
	}
	if h.requests != 0 {
		t.Fatalf("carrying a notice issued %d restart request(s)", h.requests)
	}
}

// TestARunnableReportIsNotInventedIntoAWord names what this interface does when it has a concept
// it cannot word yet: the daemon says which concept is missing instead of shipping an empty or
// invented line.
func TestARunnableReportIsNotInventedIntoAWord(t *testing.T) {
	h := &restarterHarness{}
	b := restartBot(t, h)
	ft := b.tg.(*fakeTransport)

	b.renderAgentReport(context.Background(), 43, &contract.Block{Kind: contract.BlockReport, Report: contract.ReportInfo{Kind: contract.ReportKind("something-new"), Detail: "unmapped"}})

	ft.mu.Lock()
	defer ft.mu.Unlock()
	if len(ft.drafts) != 0 || len(ft.finalizes) != 0 || len(ft.sentTexts) != 0 {
		t.Fatalf("an unmapped concept was delivered as %d draft(s), %d rich send(s), %d plain message(s)", len(ft.drafts), len(ft.finalizes), len(ft.sentTexts))
	}
}
