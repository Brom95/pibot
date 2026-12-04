package telegram

import (
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// TestEveryRichDoorCarriesTextAsWritten is the reading row 6.7 asks for: it walks the doors that put text into a
// rich block after the two escaping calls came out, and answers for each of them whether the text the chat was
// sent still carries a MarkdownV2 backslash.
//
// The doors named here are the call sites in internal/ui/telegram that render text into a rich block. Each one
// either hands the text over as it stands - renderAgentReport (internal/ui/telegram/bot.go) and the report footer
// of RenderBatchBlock (internal/ui/telegram/render_blocks.go), the two this change took out of the escaping path -
// or hands it through ToTelegram for the markdown reading and then through ProseRichText or InlineRichWith, whose
// last step on every run is UnescapeRichText (internal/ui/telegram/render_prose.go:46,52,54,59). That is the
// reading the row asks for: the repair step is still needed, and it is needed by these named paths, because
// ToTelegram marks which characters are literals while the markdown is being read, and no rich block is meant to
// carry those marks to the reader (internal/ui/telegram/render_prose.go:44-45).
func TestEveryRichDoorCarriesTextAsWritten(t *testing.T) {
	const fixture = "read internal/ui/telegram/bot_test.go and rewrote a_b*c~d.md (with [brackets] and a\backslash)"
	// The shape the harness really writes when it puts a tool call into streamed text instead of reporting it, and
	// the prose the agent wrote around it - which is the text this door shows the reader.
	const harnessText = "read internal/ui/telegram/bot_test.go first\n<tool_call>\n<function=read>\n<parameter=path>\na_b*c~d.md\n</parameter>\n</function>\n</tool_call>"

	doors := []struct {
		name   string
		render func() (map[string]any, bool)
	}{
		{name: "StreamBlock report footer", render: func() (map[string]any, bool) { return StreamBlock("report", fixture, 4096) }},
		{name: "StreamBlock paragraph", render: func() (map[string]any, bool) { return StreamBlock("paragraph", fixture, 4096) }},
		{name: "StreamBlock thinking", render: func() (map[string]any, bool) { return StreamBlock("thinking", fixture, 4096) }},
		{name: "StreamBlock preformatted tool action", render: func() (map[string]any, bool) { return StreamBlock("preformatted", fixture, 4096) }},
		{name: "StreamBlock heading", render: func() (map[string]any, bool) { return StreamBlock("heading", fixture, 4096) }},
		{name: "ProseStreamBlock", render: func() (map[string]any, bool) { return ProseStreamBlock(fixture), true }},
		{name: "RenderBatchBlock answer", render: func() (map[string]any, bool) {
			return RenderBatchBlock(&contract.Block{Kind: contract.BlockAnswer, Text: fixture}, 4096)
		}},
		{name: "RenderBatchBlock report footer", render: func() (map[string]any, bool) {
			return RenderBatchBlock(&contract.Block{Kind: contract.BlockReport, Text: fixture}, 4096)
		}},
		{name: "RenderBatchBlock tool call", render: func() (map[string]any, bool) {
			return RenderBatchBlock(&contract.Block{Kind: contract.BlockToolCall, Text: fixture}, 4096)
		}},
		{name: "harnessCallActionBlock", render: func() (map[string]any, bool) { return harnessCallActionBlock(harnessText), true }},
		{name: "RichBlocksFromMarkdown answer", render: func() (map[string]any, bool) {
			return map[string]any{"blocks": RichBlocksFromMarkdown(fixture, true, 4096)}, true
		}},
	}

	var faults []string
	probed := 0
	for _, door := range doors {
		blk, shown := door.render()
		if !shown || blk == nil {
			faults = append(faults, door.name+": this door declines text a run really carries, so no reader text exists to read")
			continue
		}
		text := messageTextOf(map[string]any{"blocks": []map[string]any{blk}})
		if text == "" {
			faults = append(faults, door.name+": the rendered block carries no text")
			continue
		}
		probed++
		probe := fixture
		if door.name == "harnessCallActionBlock" {
			probe = "read internal/ui/telegram/bot_test.go first"
		}
		if named := escapeFaults(probe, text); named != "" {
			faults = append(faults, door.name+": "+named+" (reader text: "+text+")")
		}
	}
	if len(faults) > 0 {
		t.Fatalf("rich doors showing the reader a MarkdownV2 escape: %d problem(s) over %d probed door(s)\n%s", len(faults), len(doors), strings.Join(faults, "\n"))
	}
	t.Logf("%d rich doors probed and every one carries the text as written; UnescapeRichText stands at internal/ui/telegram/render_prose.go:46,52,54,59 and is what takes the marks out on the paths that read markdown", probed)
}
