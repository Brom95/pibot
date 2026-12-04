package telegram

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

// TestARichBlockCarriesNoMarkdownV2Escapes holds three sentences a chat is really sent and asks what the rich
// block carries: the news the agent side told about the files it touched, the same sentence as the footer of a
// batch block, and the restart notice the reader named on 2026-12-04 (journal id=988564709) as the message whose
// text looked wrong to him.
//
// Telegram reads no MarkdownV2 inside a rich block: this repository records the rich block as carrying text the
// client shows as written (reference/telegram/core_telegram_org_bots_api_types_richblockparagraph.md, and the
// same fact is written where the bridge ignores it, in internal/ui/telegram/render_blocks.go:415 and
// internal/ui/telegram/rich_inline.go:11). A MarkdownV2 escape is therefore not decoration a client takes back
// out on a rich path - it is a backslash the reader reads. The escaping belongs to the doors that really send
// MarkdownV2 (b.Send and the menu screens), and every rich path that wraps its text in ProseRichText already
// takes the escapes back out through UnescapeRichText (internal/ui/telegram/render_prose.go). Two doors skip
// that unwrapping and put ToTelegram's output straight into a rich block: renderAgentReport
// (internal/ui/telegram/bot.go:5719) and the report footer of a batch block (internal/ui/telegram/render_blocks.go:334).
//
// openspec/changes/the-bridge-says-everything-in-english-and-says-less-on-a-restart, row 6.5.
func TestARichBlockCarriesNoMarkdownV2Escapes(t *testing.T) {
	const fixture = `codemode opened system_sentence_once_test.go and rewrote a_b*c~d.md\e [link](http://example.com)`

	var faults []string

	// The news the agent side told about its own run, delivered as its own rich message.
	b, ft, ctx := newCadenceBot(t)
	b.renderAgentReport(ctx, 51, &contract.Block{
		Kind:   contract.BlockReport,
		Report: contract.ReportInfo{Kind: contract.ReportAgentNotice, Detail: fixture},
	})
	ft.mu.Lock()
	noticeSent := len(ft.finalizes)
	var noticeText string
	if noticeSent > 0 {
		noticeText = messageTextOf(ft.finalizes[0].rm)
	}
	ft.mu.Unlock()
	if noticeSent != 1 {
		faults = append(faults, "the notice door sent "+strconv.Itoa(noticeSent)+" message(s) for one notice, so this test has no single message to read")
	} else if named := escapeFaults(fixture, noticeText); named != "" {
		faults = append(faults, "the agent notice: "+named+"\n  the reader read: "+noticeText)
	}

	// The reader's own case: the restart notice this interface words, sent through the same door. Its sentence
	// is full of the characters MarkdownV2 escaping hides behind a backslash - full stops, a comma, a dash.
	restartLine := ReportLine(contract.ReportInfo{
		Kind:    contract.ReportSelfRestartWakeOwed,
		Elapsed: 5 * time.Minute,
		Control: "systemctl --user restart pibot.service",
	})
	if restartLine == "" {
		t.Fatal("this interface words no restart notice, so the reader has no such message to read")
	}
	b2, ft2, _ := newCadenceBot(t)
	b2.renderAgentReport(ctx, 52, &contract.Block{
		Kind:   contract.BlockReport,
		Report: contract.ReportInfo{Kind: contract.ReportSelfRestartWakeOwed, Elapsed: 5 * time.Minute, Control: "systemctl --user restart pibot.service"},
	})
	ft2.mu.Lock()
	restartSent := len(ft2.finalizes)
	var restartText string
	if restartSent > 0 {
		restartText = messageTextOf(ft2.finalizes[0].rm)
	}
	ft2.mu.Unlock()
	if restartSent != 1 {
		faults = append(faults, "the notice door sent "+strconv.Itoa(restartSent)+" message(s) for one restart notice")
	} else if named := escapeFaults(restartLine, restartText); named != "" {
		faults = append(faults, "the restart notice: "+named+"\n  the sentence the table words: "+restartLine+"\n  the reader read: "+restartText)
	}

	// The same sentence as the footer of a batch block: the door that renders a run's interim content.
	footer, shown := RenderBatchBlock(&contract.Block{
		Kind:   contract.BlockReport,
		Report: contract.ReportInfo{},
		Text:   fixture,
	}, 4096)
	if !shown {
		faults = append(faults, "the batch door declined a report block that carries its own wording, so this test has no footer to read")
	} else {
		footerText := messageTextOf(map[string]any{"blocks": []map[string]any{footer}})
		if named := escapeFaults(fixture, footerText); named != "" {
			faults = append(faults, "the report footer: "+named+"\n  the reader read: "+footerText)
		}
	}

	if len(faults) > 0 {
		t.Fatalf("MarkdownV2 escapes stand inside rich blocks the chat was sent; a rich block carries text as written.\n%s", strings.Join(faults, "\n"))
	}
}

// escapeFaults names every MarkdownV2 escape the rendered text carries where the source text carried the plain
// character, and answers "" when the rich block carries the text as it was written.
func escapeFaults(source, rendered string) string {
	const specials = "_*~[]()." + string(rune(96)) + string(rune(92))
	var found []string
	for _, r := range specials {
		if !strings.Contains(source, string(r)) {
			continue
		}
		if strings.Contains(rendered, "\\"+string(r)) {
			found = append(found, "\\"+string(r))
			continue
		}
		if !strings.Contains(rendered, string(r)) {
			found = append(found, "the character "+string(r)+" is gone from what the reader was sent")
		}
	}
	return strings.Join(found, ", ")
}
