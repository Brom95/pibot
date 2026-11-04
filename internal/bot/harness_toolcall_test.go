package bot

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/contract"
)

// harnessCallText is a tool call the harness wrote as assistant text rather than as a
// tool-call event: the shape the Master has reported over and over ("Это toll_call а не
// завершение рана"), and the shape the live daemon delivered on 2026-11-03 at 13:59:22 -
// message 16986 carried the markup as a 💬 paragraph and a footer reading "✅ idle ·
// 28% ctx", so an action in the middle of a run arrived as a finalisation.
const harnessCallText = `<tool_call>
<function=tools__read>
<parameter=path>
/media/brom/storage/Projects/personal/pibot/.pi/skills/ask-the-master/SKILL.md
</parameter>
</function>
`

// TestTextShapedToolCallReachesTheReaderAsAToolAction: agent text that is nothing but a
// harness tool call is working text, and the reader has to see it as an action - never as
// a prose paragraph, and never as the run's closing words.
func TestTextShapedToolCallReachesTheReaderAsAToolAction(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 121)
	b.StreamUpdateHandler(ctx, 121, &contract.Block{Kind: contract.BlockAnswer, Text: harnessCallText})

	var sawAction bool
	for _, d := range ft.drafts {
		for _, blk := range richBlocks(d.rm) {
			sum, _ := blk["summary"].(string)
			if strings.Contains(sum, "tools__read") {
				sawAction = true
			}
			if txt, _ := blk["text"].(string); strings.Contains(txt, "<tool_call>") || strings.Contains(txt, "<function=tools__read>") {
				t.Fatalf("harness tool-call markup reached the reader as prose: %q", txt)
			}
		}
	}
	if !sawAction {
		t.Fatal("the text-shaped tool call was not shown as an action at all: the reader got a paragraph of markup or nothing")
	}

	b.StreamFinaliseHandler(ctx, 121, "", "end_turn")
	for _, f := range ft.finalizes {
		body := dumpText(f.rm)
		if strings.Contains(body, "<tool_call>") {
			t.Fatalf("a delivered message carried raw harness tool-call markup as its content: %q", body)
		}
	}
}

// TestInterimWorkingMessageCarriesNoRunStateFooter: a window copy is history, not a state
// announcement. Carrying the statusline footer made it claim "✅ idle" in the middle of a
// run, which is how a working block got read as the run's ending.
func TestInterimWorkingMessageCarriesNoRunStateFooter(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 122)
	b.StreamUpdateHandler(ctx, 122, streamBlockForTag("thinking", "measuring the wire body"))
	b.StreamUpdateHandler(ctx, 122, streamBlockForTag("preformatted", "bash: journalctl -u pibot.service"))

	b.bufferMu.Lock()
	if bs := b.bufferStates[122]; bs != nil {
		bs.WindowStart = time.Now().Add(-31 * time.Second)
	}
	b.bufferMu.Unlock()
	b.emitBufferMessages(ctx)

	if len(ft.finalizes) == 0 {
		t.Fatal("no window message was delivered")
	}
	dump := ft.finalizes[len(ft.finalizes)-1]
	for _, blk := range richBlocks(dump.rm) {
		kind, _ := blk["type"].(string)
		if kind == "footer" || kind == "header" {
			t.Fatalf("a window copy of working text carried a run-state %s: %v - a mid-run history message must not announce that the bot is idle or that the run ended", kind, blk)
		}
	}
}
