package telegram

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSendRichMessageDelivery(t *testing.T) {
	var gotMethod string
	var gotBody map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.URL.Path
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
	richMessage := map[string]any{
		"blocks": []map[string]any{
			{"type": "paragraph", "text": "hello"},
		},
	}
	if _, err := c.SendRichMessage(context.Background(), 123, richMessage, false); err != nil {
		t.Fatalf("SendRichMessage: %v", err)
	}

	if gotMethod != "/botTESTTOKEN/sendRichMessage" {
		t.Fatalf("unexpected method path: %q", gotMethod)
	}
	if chatID, ok := gotBody["chat_id"].(float64); !ok || int64(chatID) != 123 {
		t.Fatalf("unexpected chat_id: %v", gotBody["chat_id"])
	}
	if rm, ok := gotBody["rich_message"].(map[string]any); !ok {
		t.Fatalf("rich_message missing or wrong type: %v", gotBody["rich_message"])
	} else if blocks, ok := rm["blocks"].([]any); !ok || len(blocks) != 1 {
		t.Fatalf("unexpected rich_message blocks: %v", rm)
	}
	if _, ok := gotBody["disable_notification"]; ok {
		t.Fatalf("disable_notification should be absent when false: %v", gotBody)
	}
}

func TestSendRichMessageSilentDelivery(t *testing.T) {
	var gotBody map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		if err := json.Unmarshal(body, &gotBody); err != nil {
			t.Fatalf("unmarshal body: %v", err)
		}
		w.Write([]byte(`{"ok":true,"result":{"message_id":43}}`))
	}))
	defer srv.Close()

	c := NewWithBase("TESTTOKEN", srv.URL)
	richMessage := map[string]any{"markdown": "**hello**"}
	if _, err := c.SendRichMessage(context.Background(), 77, richMessage, true); err != nil {
		t.Fatalf("SendRichMessage: %v", err)
	}

	if dn, ok := gotBody["disable_notification"].(bool); !ok || !dn {
		t.Fatalf("disable_notification should be true: %v", gotBody)
	}
}

func TestSendRichMessageDraftDelivery(t *testing.T) {
	var gotMethod string
	var gotBody map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.URL.Path
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		if err := json.Unmarshal(body, &gotBody); err != nil {
			t.Fatalf("unmarshal body: %v", err)
		}
		w.Write([]byte(`{"ok":true,"result":{"message_id":44}}`))
	}))
	defer srv.Close()

	c := NewWithBase("TESTTOKEN", srv.URL)
	richMessage := map[string]any{"markdown": "thinking..."}
	if _, err := c.SendRichMessageDraft(context.Background(), 88, 5, richMessage, true); err != nil {
		t.Fatalf("SendRichMessageDraft: %v", err)
	}

	if gotMethod != "/botTESTTOKEN/sendRichMessageDraft" {
		t.Fatalf("unexpected method path: %q", gotMethod)
	}
	if draftID, ok := gotBody["draft_id"].(float64); !ok || int64(draftID) != 5 {
		t.Fatalf("unexpected draft_id: %v", gotBody["draft_id"])
	}
	if canStop, ok := gotBody["can_stop"].(bool); !ok || !canStop {
		t.Fatalf("can_stop should be true: %v", gotBody)
	}
}

func TestGetUpdatesParsesCallbackQueryUpdate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"ok":true,"result":[{"update_id":102,"callback_query":{"id":"cbq1","from":{"id":1,"is_bot":false,"first_name":"User"},"chat":{"id":1,"type":"private"},"message":{"message_id":7,"chat":{"id":1,"type":"private"},"date":1700000000},"data":"projects:/media/brom/storage/Projects"}}]}`))
	}))
	defer srv.Close()

	c := NewWithBase("TESTTOKEN", srv.URL)
	updates, err := c.GetUpdates(context.Background(), 0, 10, 0, nil)
	if err != nil {
		t.Fatalf("GetUpdates: %v", err)
	}
	if len(updates) != 1 {
		t.Fatalf("expected 1 update, got %v", len(updates))
	}
	if updates[0].Callback == nil {
		t.Fatalf("expected callback query to be parsed, got %+v", updates[0])
	}
	if updates[0].Callback.ID != "cbq1" {
		t.Fatalf("unexpected callback id: %v", updates[0].Callback.ID)
	}
	if updates[0].Callback.Data != "projects:/media/brom/storage/Projects" {
		t.Fatalf("unexpected callback data: %v", updates[0].Callback.Data)
	}
	if updates[0].Callback.Message == nil || updates[0].Callback.Message.ID != 7 {
		t.Fatalf("unexpected callback message: %v", updates[0].Callback.Message)
	}
}

func TestGetUpdatesParsesUpdatesResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"ok":true,"result":[{"update_id":101,"message":{"message_id":7,"from":{"id":1,"is_bot":false,"first_name":"User"},"chat":{"id":1,"type":"private"},"date":1700000000,"text":"/start"}}]}`))
	}))
	defer srv.Close()

	c := NewWithBase("TESTTOKEN", srv.URL)
	updates, err := c.GetUpdates(context.Background(), 0, 10, 0, nil)
	if err != nil {
		t.Fatalf("GetUpdates: %v", err)
	}
	if len(updates) != 1 {
		t.Fatalf("expected 1 update, got %v", len(updates))
	}
	if updates[0].UpdateID != 101 {
		t.Fatalf("unexpected update_id: %v", updates[0].UpdateID)
	}
	if updates[0].Message == nil || updates[0].Message.Text != "/start" {
		t.Fatalf("unexpected message: %v", updates[0].Message)
	}
}
