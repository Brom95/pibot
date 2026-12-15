package telegram

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/brom/pibot/internal/telegram"
)

// TestLiveImagePipelineDeliversAPhotoToTheChat is the live measurement of the image
// pipeline (rows 1.3, 1.4 and 2.2): it builds a rich message carrying one photo, runs
// it through uploadPhotoBlocks - the bridge fetches the image over its own client,
// uploads the raster to a file_id and takes the upload message down - and delivers the
// message to a real chat. It is skipped unless PIBOT_LIVE_CHAT names the run, so the
// ordinary suite never reaches the network. The image rides as a file_id, not an
// address, so Telegram's own fetcher is never asked for it.
func TestLiveImagePipelineDeliversAPhotoToTheChat(t *testing.T) {
	if os.Getenv("PIBOT_LIVE_CHAT") == "" {
		t.Skip("set PIBOT_LIVE_CHAT to run the live image-delivery measurement")
	}
	token := liveTelegramToken(t)
	chatID := int64(62527213)
	imageURL := os.Getenv("PIBOT_LIVE_IMAGE")
	if imageURL == "" {
		imageURL = "https://www.google.com/images/branding/googlelogo/2x/googlelogo_color_272x92dp.png"
	}

	client := telegram.New(token)
	ctx := context.Background()

	markdown := "Живой замер пайплайна изображений (строки 1.3, 1.4, 2.2). " +
		"Мост сам качает эту картинку своим HTTP-клиентом, аплоадит её в file_id и гасит сообщение аплоада, " +
		"так что Telegram не качает ссылку сам - картинка едет в сообщении как file_id." +
		"\n\n![Мост сам качает и аплоадит эту картинку в file_id](" + imageURL + ")\n"
	blocks := RichBlocksFromMarkdown(markdown, true, 4000)
	if len(blocks) == 0 {
		t.Fatal("no blocks were built from the markdown")
	}

	kept := uploadPhotoBlocks(ctx, client, chatID, blocks)
	if len(kept) == 0 {
		t.Fatal("the pipeline dropped every block - the image could not be fetched or uploaded")
	}
	var photoRidesFileID bool
	for _, b := range kept {
		kind, _ := b["type"].(string)
		if kind != "photo" {
			continue
		}
		photo, _ := b["photo"].(map[string]any)
		if media, _ := photo["media"].(string); len(media) > 0 && !hasScheme(media) {
			photoRidesFileID = true
		}
	}
	if !photoRidesFileID {
		t.Fatal("no photo block rides a file_id - the upload did not produce one")
	}

	if _, err := client.SendRichMessage(ctx, chatID, RichMessage(kept), true, nil, 0); err != nil {
		t.Fatalf("the rich message was refused by Telegram: %v", err)
	}
	t.Logf("delivered %d blocks to chat %d; the photo rides a file_id", len(kept), chatID)
}

func hasScheme(s string) bool {
	return len(s) > 7 && (s[:7] == "http://" || s[:8] == "https://")
}

func liveTelegramToken(t *testing.T) string {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("no home directory: %v", err)
	}
	for _, name := range []string{"pibot.json", "telegram.json"} {
		data, err := os.ReadFile(filepath.Join(home, ".pi", "agent", name))
		if err != nil {
			continue
		}
		var m map[string]any
		if json.Unmarshal(data, &m) != nil {
			continue
		}
		for _, key := range []string{"telegramBotToken", "botToken"} {
			if s, ok := m[key].(string); ok && s != "" {
				return s
			}
		}
	}
	t.Fatal("no telegram bot token found under ~/.pi/agent")
	return ""
}
