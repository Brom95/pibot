package telegram

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/brom/pibot/internal/telegram"
)

// TestLiveDependenciesFenceDeliversAsAPhoto is the live measurement of the dependencies
// picture through the finished path (row 1.4 of diagrams-render-in-go): the fence the
// agent writes for the dependencies graph is painted by the Go bridge into a PNG and
// delivered to the test chat, so the reader judges the picture at the size the real graph
// needs. It is skipped unless PIBOT_LIVE_CHAT names the run.
func TestLiveDependenciesFenceDeliversAsAPhoto(t *testing.T) {
	if os.Getenv("PIBOT_LIVE_CHAT") == "" {
		t.Skip("set PIBOT_LIVE_CHAT to run the live dependencies-delivery measurement")
	}
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "scratch", "deps", "pibot-deps.mmd"))
	if err != nil {
		t.Fatalf("the dependencies fence is missing: %v", err)
	}
	token := liveTelegramToken(t)
	chatID := int64(62527213)
	client := telegram.New(token)
	ctx := context.Background()

	markdown := "Живой замер зависимостей (строка 1.4 переноса): та самая схема зависимостей pibot, нарисованная целиком Go-мостом в PNG и аплоаденная в file_id.\n\n```mermaid\n" + string(data) + "\n```\n"
	blocks := RichBlocksFromMarkdown(markdown, true, 8000)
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
		t.Fatal("no dependencies photo rides a file_id - the render or the upload did not produce one")
	}

	if _, err := client.SendRichMessage(ctx, chatID, RichMessage(kept), true, nil, 0); err != nil {
		t.Fatalf("the rich message was refused by Telegram: %v", err)
	}
	t.Logf("delivered %d blocks to chat %d; the dependencies picture rides a file_id", len(kept), chatID)
}
