package bot

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/config"
	tui "github.com/brom/pibot/internal/ui/telegram"
)

// The Master ruled on 2026-11-03, after measuring what my own row-12.3 fix had taken
// away from him: "Стриминг оставь как есть, но в истории должны оставаться все мысли и
// инструменты. Их можно присылать 30 секундными сообщениями со свернутыми блоками.
// Стрим можно оставить как есть и просто не финализировать его."
//
// So the live draft stream stays exactly as row 12.1 left it - one message that grows,
// working text open inside it - and the ~30-second window carries the durable copy the
// reader asked for: the same thinking and tool blocks, collapsed, as their own message.
// Measured before the ruling, on the daemon that ran the suppression (12:21:55 onward):
// the window dumps were gone, and the run's history lost the reasoning entirely - every
// whole message delivered in that window carried tools and no thinking at all
// (13:36:56 tools=7 thinking=0, 13:39 tools=1 thinking=0), while the same run had
// streamed 20 thinking blocks into the draft. A draft that is edited in place is not a
// history the reader can scroll back through.
func TestWorkingTextDumpArrivesWhileTheDraftStreamIsLiveAndStaysCollapsed(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	// The cadence this test pins is the 30-second window, so the test names it: a chat that chose
	// nothing gets each block as a message of its own, and in that cadence nothing accumulates in a
	// window to be flushed.
	inWindowsCadence(b)
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "planning the next step"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("preformatted", "bash: journalctl -u pibot.service"))

	sendsBefore := len(ft.finalizes)
	b.bufferMu.Lock()
	if bs := b.bufferStates[100]; bs != nil {
		bs.WindowStart = time.Now().Add(-31 * time.Second)
	}
	b.bufferMu.Unlock()

	b.emitBufferMessages(ctx)

	if len(ft.finalizes) == sendsBefore {
		t.Fatal("the window expired with working blocks in it and nothing was delivered: the run's history lost its thinking and its tools")
	}
	dump := ft.finalizes[len(ft.finalizes)-1]
	if dump.disableNotif != true {
		t.Errorf("the window dump must arrive silently, never as a notification")
	}
	thinking, tools := 0, 0
	for _, blk := range richBlocks(dump.rm) {
		sum, _ := blk["summary"].(string)
		if !strings.Contains(sum, "🧠") && !strings.Contains(sum, "🔧") {
			continue
		}
		if strings.Contains(sum, "🧠") {
			thinking++
		}
		if strings.Contains(sum, "🔧") {
			tools++
		}
		if open, ok := blk["is_open"].(bool); !ok || open {
			t.Fatalf("window dump block %q arrived open=%v, want a collapsed copy: the open blocks belong to the live stream, the history copy is collapsed", sum, blk["is_open"])
		}
	}
	if thinking == 0 || tools == 0 {
		t.Fatalf("window dump carried %d thinking and %d tool blocks, want both kinds present: thinking and tools belong in the history", thinking, tools)
	}

	// And the stream itself is untouched: the draft the reader is watching still carries
	// the same working text open, exactly as row 12.1 left it.
	var openThinking bool
	for _, d := range ft.drafts {
		for _, blk := range richBlocks(d.rm) {
			sum, _ := blk["summary"].(string)
			if strings.Contains(sum, "🧠") {
				if open, ok := blk["is_open"].(bool); ok && open {
					openThinking = true
				}
			}
		}
	}
	if !openThinking {
		t.Fatal("the live draft no longer carries the thinking block open: the ruling was to leave the stream as it is")
	}
}

// TestRunThatCarriedNoAnswerDoesNotCloseWithWorkingBlocks is the bug the Master reported
// on 2026-11-03: "Чтение этого скила почему-то уходит у тебя как финал рана, это баг."
// A run that ends with stop reason end_turn and no answer text is classified as a normal
// ending, so no closing content is delivered - and the leftover window dump of working
// blocks, a read of a skill file in that case, is the last thing the reader sees. He read
// a tool action as the run's finale, which is the same defect he reported three times in
// the morning in a different shape.
func TestRunThatCarriedNoAnswerDoesNotCloseWithWorkingBlocks(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 111)
	b.StreamUpdateHandler(ctx, 111, streamBlockForTag("preformatted", "read .pi/skills/ask-the-master/SKILL.md"))
	b.StreamFinaliseHandler(ctx, 111, "", "end_turn")

	if len(ft.finalizes) == 0 {
		t.Fatal("the run closed with nothing delivered at all: the reader was left waiting")
	}
	// The run must close with the outcome line the ui/telegram vocabulary names for this
	// ending, and that line must be the notifying delivery: the reader has to learn the run
	// is over without reading a tool expander as its finale.
	wantClosing := tui.ToTelegram(tui.Sentence(tui.RunClosedWithoutAnswer))
	var closing bool
	for _, p := range ft.plainSends {
		if strings.Contains(p.text, wantClosing) && p.disableNotif != true {
			closing = true
		}
	}
	if !closing {
		t.Fatalf("a run that carried no answer closed without its outcome line: the reader was left with a working-block dump as the last word (%q)", dumpText(ft.finalizes[len(ft.finalizes)-1].rm))
	}
	// And working text is interim by nature: no notifying message may be a tool or a
	// thinking dump.
	for _, f := range ft.finalizes {
		if f.disableNotif == true {
			continue
		}
		body := dumpText(f.rm)
		if strings.Contains(body, tui.ToolSummaryPrefix) || strings.Contains(body, tui.ThinkingHeading) {
			t.Fatalf("a notifying message carried working text as its content: %q", body)
		}
	}
}

// dumpText reads every text a delivered rich message carries, collapsed blocks included.
func dumpText(rm map[string]any) string {
	var out strings.Builder
	var walk func(blocks []map[string]any)
	walk = func(blocks []map[string]any) {
		for _, blk := range blocks {
			if blk == nil {
				continue
			}
			if t, ok := blk["text"].(string); ok {
				out.WriteString(t)
				out.WriteString(" ")
			}
			if s, ok := blk["summary"].(string); ok {
				out.WriteString(s)
				out.WriteString(" ")
			}
			if nested, ok := blk["blocks"].([]map[string]any); ok {
				walk(nested)
			}
		}
	}
	walk(richBlocks(rm))
	return out.String()
}
