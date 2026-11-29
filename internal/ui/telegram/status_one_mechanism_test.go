// Row 1.6 of the-status-an-extension-publishes-reaches-the-one-live-line: the paths the inventory of row 1.5
// named reach one mechanism or are refused with a reason named. What the reader sees of each path is what a
// case below measures - one status line, made in one place, and the reports that stay messages of their own.
package telegram

import (
	"context"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
)

// TestAPublishedStatusIsDrawnByTheOneCompositionTheLineAlreadyHas: the published text lands in the same footer
// the run state and the project are drawn into, and it opens no draft and sends no message of its own - one
// mechanism, not a second one standing beside it.
func TestAPublishedStatusIsDrawnByTheOneCompositionTheLineAlreadyHas(t *testing.T) {
	b, ft, _ := publishedStatusLineBot(t, []manager.PublishedStatus{{Key: "goal", Text: "working toward the objective"}})
	b.StreamStartHandler(context.Background(), 200)
	if len(ft.drafts) == 0 {
		t.Fatal("a run opening produced no live draft, so there is no line to compare the parts in")
	}
	blocks := richBlocks(ft.drafts[len(ft.drafts)-1].rm)
	var footers int
	for _, block := range blocks {
		if block["type"] != "footer" {
			continue
		}
		footers++
		text := blockText(block)
		for _, part := range []string{"alpha", "⏳", "working toward the objective"} {
			if !strings.Contains(text, part) {
				t.Errorf("the line drawn for this chat carries no %q: %q", part, text)
			}
		}
	}
	if footers != 1 {
		t.Fatalf("the bridge drew %d footers for one chat draft, which is a second status mechanism beside the first", footers)
	}
	// The published part sent nothing beside the line: no extra message, no plain send.
	if len(ft.finalizes) != 0 || len(ft.plainSends) != 0 {
		t.Fatalf("a published status reached the chat as %d finalized message(s) and %d plain send(s); it is a part of the line", len(ft.finalizes), len(ft.plainSends))
	}
}

// TestAPublishedTextNeverRewritesTheRunStateIcon is the refusal the design states: the centre's own run state
// keeps its element and its icon, and a published text cannot dress itself as one.
func TestAPublishedTextNeverRewritesTheRunStateIcon(t *testing.T) {
	b, ft, _ := publishedStatusLineBot(t, []manager.PublishedStatus{{Key: "state", Text: "idle"}})
	b.StreamStartHandler(context.Background(), 200)
	line := footerText(t, ft)
	if !strings.Contains(line, "⏳") {
		t.Errorf("a published text displaced the run-state icon the centre owns: %q", line)
	}
	if !strings.Contains(line, "idle") {
		t.Errorf("the published text was refused out of the line because it shares a key with an element: %q", line)
	}
}

// TestAReportThatStaysAMessageDoesNotJoinTheLine covers the paths the row refuses: a news the agent side
// carried (notify) and the report of a session that ended are worded, they reach the chat as messages, and
// none of them becomes a part of the live line.
func TestAReportThatStaysAMessageDoesNotJoinTheLine(t *testing.T) {
	b, ft, _ := publishedStatusLineBot(t, []manager.PublishedStatus{{Key: "goal", Text: "working toward the objective"}})
	b.StreamStartHandler(context.Background(), 200)
	lineBefore := footerText(t, ft)
	for _, kind := range []contract.ReportKind{contract.ReportAgentNotice, contract.ReportSessionHandoffContinued} {
		blk := &contract.Block{Kind: contract.BlockReport, Report: contract.ReportInfo{Kind: kind, Detail: "a report that stays a message"}}
		b.renderAgentReport(context.Background(), 200, blk)
		if Sentence(Code("report-"+strings.ReplaceAll(string(kind), "_", "-"))) == "" && Sentence(Code(string(kind))) == "" {
			t.Errorf("a report of kind %q reaches the chat with no wording this interface owns", kind)
		}
	}
	lineAfter := footerText(t, ft)
	if lineAfter != lineBefore {
		t.Errorf("the live line changed when reports were delivered: before %q, after %q", lineBefore, lineAfter)
	}
	if strings.Contains(lineAfter, "a report that stays a message") {
		t.Errorf("a report that is news became a standing part of the line: %q", lineAfter)
	}
	if len(ft.finalizes) == 0 {
		t.Fatal("neither report reached the chat, so the refusal left the reader with nothing")
	}
}
