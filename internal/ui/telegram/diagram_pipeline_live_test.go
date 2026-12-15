package telegram

import (
	"context"
	"os"
	"testing"

	"github.com/brom/pibot/internal/telegram"
)

// TestLiveDiagramFenceDeliversAsAPhoto is the live measurement of the diagram fence
// (rows 1.3 and 2.1): it builds a rich message carrying a fence tagged diagram, runs
// it through the render and upload path - the bridge renders the ASCII picture itself
// and uploads it to a file_id - and delivers the message to a real chat, taking the
// upload message down. It is skipped unless PIBOT_LIVE_CHAT names the run, so the
// ordinary suite never reaches the network.
func TestLiveDiagramFenceDeliversAsAPhoto(t *testing.T) {
	if os.Getenv("PIBOT_LIVE_CHAT") == "" {
		t.Skip("set PIBOT_LIVE_CHAT to run the live diagram-delivery measurement")
	}
	token := liveTelegramToken(t)
	chatID := int64(62527213)
	client := telegram.New(token)
	ctx := context.Background()

	markdown := "Живой замер диаграмм (строки 1.3 и 2.1). Мост сам рисует эту ASCII-схему в картинку и аплоадит её в file_id, так что в чат приезжает picture, а не текст.\n\n```diagram\n+---------+       +---------+\n| reader  | ----> |  bridge |\n+---------+       +----+----+\n                       |\n                       v\n                 +-----------+\n                 |  Telegram |\n                 +-----------+\n```\n"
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
		t.Fatal("no diagram photo rides a file_id - the render or the upload did not produce one")
	}

	if _, err := client.SendRichMessage(ctx, chatID, RichMessage(kept), true, nil, 0); err != nil {
		t.Fatalf("the rich message was refused by Telegram: %v", err)
	}
	t.Logf("delivered %d blocks to chat %d; the diagram rides a file_id", len(kept), chatID)
}
