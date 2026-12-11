package telegram

// Row 2.2 of openspec/changes/telegram-rich-surfaces: status cues travel as custom emoji when the
// settings map names them for the state, carrying the plain emoji as the run's alternative text; an
// empty map leaves cues as the plain emoji they are today. The Bot API gives a bot no way to list a
// chat's custom emoji, so the named map is the only way a cue can become a sticker.

import (
	"context"
	"strings"
	"testing"
)

// findCustomEmojiRun walks a block's rich text looking for the custom emoji run, nil when the block
// carries none.
func findCustomEmojiRun(blocks []map[string]any) map[string]any {
	var found map[string]any
	var walk func(v any)
	walk = func(v any) {
		switch tv := v.(type) {
		case []any:
			for _, item := range tv {
				walk(item)
			}
		case map[string]any:
			if found != nil || tv["type"] != "custom_emoji" {
				return
			}
			found = tv
			for _, item := range tv {
				walk(item)
			}
		}
	}
	for _, blk := range blocks {
		walk(blk["text"])
	}
	return found
}

func TestCustomEmojiCuesTravelWhenTheMapNamesThem(t *testing.T) {
	b, ft, _ := newStatusLineBot(t, "running", map[string]string{"state": "header"})
	b.cfg.StatusCueEmoji = map[string]string{"running": "cue-emoji-id"}
	b.StreamStartHandler(context.Background(), 42)
	if len(ft.drafts) != 1 {
		t.Fatalf("expected 1 draft push, got %d", len(ft.drafts))
	}
	run := findCustomEmojiRun(richBlocks(ft.drafts[0].rm))
	if run == nil {
		t.Fatalf("the state cue did not travel as a custom emoji run: %#v", richBlocks(ft.drafts[0].rm))
	}
	if id, _ := run["custom_emoji_id"].(string); id != "cue-emoji-id" {
		t.Errorf("the cue carries %q, want the identifier the settings name", id)
	}
	if alt, _ := run["alternative_text"].(string); alt != StatusEmoji("running") {
		t.Errorf("the cue's alternative text is %q, want the plain emoji %q", alt, StatusEmoji("running"))
	}
}

func TestCustomEmojiCuesStayPlainWithoutTheMap(t *testing.T) {
	b, ft, _ := newStatusLineBot(t, "running", map[string]string{"state": "header"})
	b.StreamStartHandler(context.Background(), 42)
	if len(ft.drafts) != 1 {
		t.Fatalf("expected 1 draft push, got %d", len(ft.drafts))
	}
	blocks := richBlocks(ft.drafts[0].rm)
	if run := findCustomEmojiRun(blocks); run != nil {
		t.Errorf("an empty map drew a custom emoji run: %#v", run)
	}
	if text, _ := blocks[0]["text"].(string); !strings.Contains(text, StatusEmoji("running")) {
		t.Errorf("the cue did not stay the plain emoji: %q", text)
	}
}
