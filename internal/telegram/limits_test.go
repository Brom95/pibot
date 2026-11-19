package telegram

import (
	"os"
	"strings"
	"testing"
)

// TestTelegramImposedBudgetsAreDeclaredHere is the guard for Decision 15: a size Telegram itself
// imposes is declared once, in the transport, and nowhere else. A budget copied into the bridge or
// into a formatting helper drifts when Telegram changes, and a reader cannot tell which copy is
// authoritative.
func TestTelegramImposedBudgetsAreDeclaredHere(t *testing.T) {
	if MessageTextMaxLen != 4096 {
		t.Fatalf("%d is not Telegram message length", MessageTextMaxLen)
	}
	if CallbackDataMaxBytes != 64 {
		t.Fatalf("%d is not Telegram callback_data bytes", CallbackDataMaxBytes)
	}
	if MenuCommandsMax != 100 {
		t.Fatalf("%d is not Telegram menu commands", MenuCommandsMax)
	}
	if CommandDescriptionMaxLen != 256 {
		t.Fatalf("%d is not Telegram command description length", CommandDescriptionMaxLen)
	}
	// The three numbers a rich message is held to, quoted from the page this checkout keeps at
	// reference/telegram/core_telegram_org_bots_api_rich_messages.md lines 19 to 21 (read 2026-11-16):
	// "Up to **32768 UTF-8 characters** in the rich message text, including custom emoji alternative text and
	// formula source", "Up to **500 blocks**, including nested blocks, list items, ordered list items, table
	// rows, quotation blocks, and details blocks", and "Up to **16 levels** of nested formatting and blocks".
	// Decision 12 of render-agent-markdown-whole-in-telegram puts these in the transport, and Decision 15 of
	// layered-module-architecture refuses a copy of them anywhere else.
	if RichMessageMaxChars != 32768 {
		t.Fatalf("%d is not Telegram's rich message character budget", RichMessageMaxChars)
	}
	if RichMessageMaxBlocks != 500 {
		t.Fatalf("%d is not Telegram's rich message block budget", RichMessageMaxBlocks)
	}
	if RichMessageNestingMaxLevels != 16 {
		t.Fatalf("%d is not Telegram's rich message nesting budget", RichMessageNestingMaxLevels)
	}
	// The three file budgets, quoted from core.telegram.org/bots/api read 2026-11-19: "Bots can currently"
	// "send files of any type of up to 50 MB in size" (#sendDocument), "The maximum file size to download"
	// "is 20 MB" under the File object (#file), and "20 MB max for other types of content" for a file the
	// bot sends by giving an HTTP URL (#sending-files). Telegram writes megabyte without saying whether it
	// counts 1000 or 1024; these constants take the 1024 reading, which is the one the transport's own read
	// cap already used, and the note at each constant says so. Decision 15 of layered-module-architecture
	// puts them here and nowhere else.
	if DocumentSendMaxBytes != 50*1024*1024 {
		t.Fatalf("%d is not Telegram's document send budget", DocumentSendMaxBytes)
	}
	if FileDownloadMaxBytes != 20*1024*1024 {
		t.Fatalf("%d is not Telegram's file download budget", FileDownloadMaxBytes)
	}
	if SendViaURLMaxBytes != 20*1024*1024 {
		t.Fatalf("%d is not Telegram's send-by-URL budget", SendViaURLMaxBytes)
	}
	// The no-copy needles name a number written out again, which is what drifts; a qualified use of the
	// transport's own constant (`telegram.RichMessageMaxBlocks`) is exactly what the rule asks for, so it is not
	// a needle here.
	copies := []struct {
		label string
		path  string
		must  []string
	}{
		{"the formatting helper moved to the interface module (4.4)", "../ui/telegram/markdown_entities.go", []string{"4096"}},
		{"the presentation", "../ui/telegram/wire.go", []string{"MaxCallbackBytes", "func CheckCallbackKey"}},
		{"the interface side since 16.14", "../ui/telegram/bot.go", []string{"const maxTelegramMenuCommands", "maxTelegramCommandDescriptionLen = 256", "format.MaxMessageLength", "tui.CheckCallbackKey", "32768", "= 500", "RichMessageMaxBlocks =", "RichMessageMaxChars =", "RichMessageNestingMaxLevels =", "= 50*1024*1024", "= 20*1024*1024"}},
		{"the block loop since 7.1", "../ui/telegram/render_markdown.go", []string{"32768", "= 500", "= 16", "RichMessageMaxBlocks =", "RichMessageMaxChars =", "RichMessageNestingMaxLevels ="}},
	}
	for _, read := range copies {
		data, err := os.ReadFile(read.path)
		if err != nil {
			t.Fatalf("cannot read %s: %v", read.path, err)
		}
		for _, needle := range read.must {
			if strings.Contains(string(data), needle) {
				t.Fatalf("%s still holds %s", read.label, needle)
			}
		}
	}
}
