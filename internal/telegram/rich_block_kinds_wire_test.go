package telegram

// Row 2.3 of openspec/changes/telegram-rich-surfaces: the kinds the bridge now mints - photo, collage
// and pullquote - reach the wire intact. The transport carries rich_message as generic JSON: no encoder
// knows the kinds by name, so there is no list an unknown kind could be dropped from. Measured on this
// checkout: every kind's body arrives at Telegram exactly as the bridge built it.

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRichBlockKindsOnTheWire(t *testing.T) {
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		if err := json.Unmarshal(body, &gotBody); err != nil {
			t.Fatalf("unmarshal body: %v", err)
		}
		w.Write([]byte(`{"ok":true,"result":{"message_id":42}}`))
	}))
	defer srv.Close()

	c := NewWithBase("TESTTOKEN", srv.URL)
	blocks := []map[string]any{
		{"type": "photo", "photo": map[string]any{"type": "photo", "media": "https://example.org/1.png"},
			"caption": map[string]any{"text": "a chart"}},
		{"type": "collage", "blocks": []map[string]any{
			{"type": "photo", "photo": map[string]any{"type": "photo", "media": "https://example.org/2.png"}},
			{"type": "photo", "photo": map[string]any{"type": "photo", "media": "https://example.org/3.png"}},
		}},
		{"type": "pullquote", "text": "the closing words"},
	}
	if _, err := c.SendRichMessage(context.Background(), 123, map[string]any{"blocks": blocks}, false, nil, 0); err != nil {
		t.Fatalf("SendRichMessage: %v", err)
	}

	rm, ok := gotBody["rich_message"].(map[string]any)
	if !ok {
		t.Fatalf("rich_message missing on the wire: %v", gotBody)
	}
	wire, ok := rm["blocks"].([]any)
	if !ok || len(wire) != 3 {
		t.Fatalf("the wire carries %d block(s), want 3: %v", len(wire), rm)
	}
	kinds := []string{"photo", "collage", "pullquote"}
	for i, want := range kinds {
		blk, _ := wire[i].(map[string]any)
		if blk["type"] != want {
			t.Fatalf("wire block %d = %v, want the %s kind intact", i, blk, want)
		}
	}
	photo, _ := wire[0].(map[string]any)
	media, _ := photo["photo"].(map[string]any)
	if addr, _ := media["media"].(string); addr != "https://example.org/1.png" {
		t.Errorf("the photo block's media arrived as %q on the wire", addr)
	}
	collage, _ := wire[1].(map[string]any)
	elements, _ := collage["blocks"].([]any)
	if len(elements) != 2 {
		t.Errorf("the collage block carries %d element(s) on the wire, want 2", len(elements))
	}
	pull, _ := wire[2].(map[string]any)
	if text, _ := pull["text"].(string); text != "the closing words" {
		t.Errorf("the pullquote block's text arrived as %q on the wire", text)
	}
}
