package telegram

// An image the transport cannot fetch refuses the whole rich message.
//
// On 2026-12-15 an article was refused whole over one shields.io badge: sendRichMessage answered 400
// "Bad Request: failed to get HTTP URL content" because Telegram could not fetch the image address, and
// the bridge's ladder gave up only its own decoration - the image is content the run produced, so it stayed
// in the payload and the reader received nothing. The answer below: the unfetchable image is given up and
// the rest of the answer lands.

import (
	"context"
	"testing"

	"github.com/brom/pibot/internal/telegram"
)

// photoFetchRefused is the transport's answer measured live on 2026-12-15: an image address Telegram
// could not fetch, which refuses the whole rich message.
func photoFetchRefused() error {
	return &telegram.APIError{
		Method:      "sendRichMessage",
		Code:        400,
		Description: "Bad Request: failed to get HTTP URL content",
	}
}

// photoRefusingTransport refuses a rich message while it carries an image block and takes it once the
// image is gone - the live failure, where one badge refused an entire article.
type photoRefusingTransport struct {
	*fakeTransport
}

func (f *photoRefusingTransport) SendRichMessage(ctx context.Context, chatID int64, richMessage map[string]any, disableNotification bool, replyMarkup map[string]any, replyTo int64) (any, error) {
	f.finalizes = append(f.finalizes, richCapture{rm: richMessage, disableNotif: disableNotification, markup: replyMarkup, replyTo: replyTo})
	if richCarriesPhoto(richMessage) {
		return nil, photoFetchRefused()
	}
	return map[string]any{"message_id": 1}, nil
}

func richCarriesPhoto(rm map[string]any) bool {
	blocks, _ := rm["blocks"].([]map[string]any)
	for _, block := range blocks {
		if kind, _ := block["type"].(string); kind == "photo" {
			return true
		}
	}
	return false
}

func newPhotoRefusalBot(t *testing.T) (*Bot, *photoRefusingTransport) {
	t.Helper()
	ft := &photoRefusingTransport{fakeTransport: &fakeTransport{}}
	b := &Bot{
		cfg:          &Settings{WorkingDir: "/tmp"},
		tg:           ft,
		drafts:       map[int64]*Draft{},
		batches:      map[int64]*BatchRun{},
		bufferStates: map[int64]*BufferWindow{42: {}},
		stoppedChats: map[int64]bool{},
	}
	return b, ft
}

// TestAnUnfetchableImageIsGivenUpSoTheAnswerLands is the fix for the 2026-12-15 article loss: when the
// transport refuses over an image it cannot fetch, the image is given up and the words land.
func TestAnUnfetchableImageIsGivenUpSoTheAnswerLands(t *testing.T) {
	b, _ := newPhotoRefusalBot(t)
	blocks := []map[string]any{
		RichBlockHeading(2, "Заголовок статьи"),
		RichBlockPhoto("https://img.shields.io/npm/v/example.svg", nil),
		RichBlockParagraph("Тело статьи, которое должно дойти до читателя."),
	}
	offered, err := b.offerRich(context.Background(), 42, blocks, true, false, 0)
	if err != nil {
		t.Fatalf("offerRich refused the whole answer over one image: %v", err)
	}
	kinds := payloadKinds(map[string]any{"blocks": offered})
	for _, kind := range kinds {
		if kind == "photo" {
			t.Fatalf("the delivered message still carries the unfetchable image: %v", kinds)
		}
	}
	if !holdsKind(kinds, "paragraph") || !holdsKind(kinds, "heading") {
		t.Fatalf("the delivered answer lost its words: %v", kinds)
	}
}

func holdsKind(kinds []string, want string) bool {
	for _, kind := range kinds {
		if kind == want {
			return true
		}
	}
	return false
}
