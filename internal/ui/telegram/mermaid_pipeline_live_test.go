package telegram

import (
	"context"
	"os"
	"testing"

	"github.com/brom/pibot/internal/telegram"
)

// TestLiveMermaidFenceDeliversAsAPhoto is the live measurement of the mermaid fence: it
// builds a rich message carrying a fence tagged mermaid, runs it through the render and
// upload path - the bridge turns the mermaid source into box-drawing ASCII art in Go, lays
// that over a monospace font into a PNG and uploads it to a file_id - and delivers the
// message to a real chat, taking the upload message down. It is skipped unless
// PIBOT_LIVE_CHAT names the run, so the ordinary suite never reaches the network.
func TestLiveMermaidFenceDeliversAsAPhoto(t *testing.T) {
	if os.Getenv("PIBOT_LIVE_CHAT") == "" {
		t.Skip("set PIBOT_LIVE_CHAT to run the live mermaid-delivery measurement")
	}
	token := liveTelegramToken(t)
	chatID := int64(62527213)
	client := telegram.New(token)
	ctx := context.Background()

	markdown := "Живой замер mermaid-диаграмм. Мост сам рисует эту flowchart-схему в box-drawing ASCII арт на чистом Go, кладёт его в PNG и аплоадит в file_id, так что в чат приезжает picture, а не текст.\n\n```mermaid\nflowchart TD\n    A[Читатель] --> B{Мост}\n    B -->|да| C[Telegram]\n    B -->|нет| D[Оффлайн]\n```\n"
	blocks := RichBlocksFromMarkdown(markdown, true, 4000)
	if len(blocks) == 0 {
		t.Fatal("no blocks were built from the markdown")
	}

	kept := uploadPhotoBlocks(ctx, client, chatID, blocks)
	var sawPhotoFileID bool
	for _, b := range kept {
		kind, _ := b["type"].(string)
		if kind != "photo" {
			continue
		}
		photo, _ := b["photo"].(map[string]any)
		if media, _ := photo["media"].(string); len(media) > 0 && !hasScheme(media) {
			sawPhotoFileID = true
		}
	}
	if !sawPhotoFileID {
		t.Fatal("no mermaid photo rides a file_id - the render or the upload did not produce one")
	}

	if _, err := client.SendRichMessage(ctx, chatID, RichMessage(kept), true, nil, 0); err != nil {
		t.Fatalf("the rich message was refused by Telegram: %v", err)
	}
	t.Logf("delivered %d blocks to chat %d; the mermaid diagram rides a file_id", len(kept), chatID)
}
