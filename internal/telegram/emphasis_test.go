package telegram

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestRichMessageCarriesUnderscoresAndNoInventedEmphasis is where the underscore question is
// actually settled: the bridge sends rich content as blocks, never as markdown, so Telegram
// cannot re-detect emphasis from the characters it receives. An answer that mentions
// mcp__ripwire__uses or getUpdates therefore reaches the chat with its underscores intact and
// with no italic or underline that nobody asked for.
func TestRichMessageCarriesUnderscoresAndNoInventedEmphasis(t *testing.T) {
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		if err := json.Unmarshal(body, &gotBody); err != nil {
			t.Fatalf("unmarshal body: %v", err)
		}
		w.Write([]byte(`{"ok":true,"result":{"message_id":77}}`))
	}))
	defer srv.Close()

	c := NewWithBase("TESTTOKEN", srv.URL)
	// The shape the bridge builds: paragraph blocks whose text is either a plain run or a list
	// of runs, with styles carried as explicit nodes.
	blocks := map[string]any{"blocks": []map[string]any{
		{"type": "paragraph", "text": "the seam is mcp__ripwire__uses and the poll is getUpdates"},
		{"type": "paragraph", "text": []any{
			map[string]any{"type": "bold", "text": "pollFailureReason"},
			"stays inside one word like stop-sigterm or drainTimeout",
		}},
	}}
	if _, err := c.SendRichMessage(context.Background(), 123, blocks, true, nil, 0); err != nil {
		t.Fatalf("SendRichMessage: %v", err)
	}

	raw, err := json.Marshal(gotBody)
	if err != nil {
		t.Fatalf("marshal captured body: %v", err)
	}
	body := string(raw)
	for _, name := range []string{"mcp__ripwire__uses", "getUpdates", "pollFailureReason", "drainTimeout"} {
		if !strings.Contains(body, name) {
			t.Fatalf("the wire body lost the underscores of %q: %s", name, body)
		}
	}
	rich, _ := gotBody["rich_message"].(map[string]any)
	if rich == nil {
		t.Fatalf("no rich_message in the wire body: %s", body)
	}
	// The markdown and html fields are what would let Telegram detect entities from characters.
	for _, key := range []string{"markdown", "html"} {
		if _, ok := rich[key]; ok {
			t.Fatalf("rich_message carried %q: a character-based field lets Telegram invent italic or underline from an identifier: %s", key, body)
		}
	}
	if n := countNodesOfType(rich, "italic"); n > 0 {
		t.Fatalf("%d italic node(s) in a payload nobody asked to italicise: %s", n, body)
	}
	if n := countNodesOfType(rich, "underline"); n > 0 {
		t.Fatalf("%d underline node(s) in a payload nobody asked to underline: %s", n, body)
	}
	if n := countNodesOfType(rich, "bold"); n != 1 {
		t.Fatalf("bold nodes = %d, want the one the answer asked for: %s", n, body)
	}
}

// TestRichMessageDraftCarriesTheSameText keeps the streaming path honest: the draft the Master
// watches while the answer is being written is built the same way, so an identifier is not
// rewritten into emphasis while it is still partial.
func TestRichMessageDraftCarriesTheSameText(t *testing.T) {
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		if err := json.Unmarshal(body, &gotBody); err != nil {
			t.Fatalf("unmarshal body: %v", err)
		}
		w.Write([]byte(`{"ok":true,"result":{"draft_id":"d1"}}`))
	}))
	defer srv.Close()

	c := NewWithBase("TESTTOKEN", srv.URL)
	blocks := map[string]any{"blocks": []map[string]any{
		{"type": "paragraph", "text": "waiting on sendRichMessageDraft and its can_stop flag"},
	}}
	if _, err := c.SendRichMessageDraft(context.Background(), 123, 5, blocks, true); err != nil {
		t.Fatalf("SendRichMessageDraft: %v", err)
	}
	raw, err := json.Marshal(gotBody)
	if err != nil {
		t.Fatalf("marshal captured body: %v", err)
	}
	body := string(raw)
	for _, name := range []string{"sendRichMessageDraft", "can_stop"} {
		if !strings.Contains(body, name) {
			t.Fatalf("the draft body lost the underscores of %q: %s", name, body)
		}
	}
	if n := countNodesOfType(gotBody, "italic") + countNodesOfType(gotBody, "underline"); n > 0 {
		t.Fatalf("%d emphasis node(s) invented in a draft body: %s", n, body)
	}
}

// countNodesOfType counts the JSON objects in a decoded payload that carry "type": kind.
func countNodesOfType(v any, kind string) int {
	switch t := v.(type) {
	case map[string]any:
		n := 0
		if s, ok := t["type"].(string); ok && s == kind {
			n++
		}
		for _, child := range t {
			n += countNodesOfType(child, kind)
		}
		return n
	case []any:
		n := 0
		for _, child := range t {
			n += countNodesOfType(child, kind)
		}
		return n
	case []map[string]any:
		n := 0
		for _, child := range t {
			n += countNodesOfType(child, kind)
		}
		return n
	}
	return 0
}
