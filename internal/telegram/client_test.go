package telegram

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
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
	if _, err := c.SendRichMessage(context.Background(), 123, richMessage, false, nil, 0); err != nil {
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
	if _, err := c.SendRichMessage(context.Background(), 77, richMessage, true, nil, 0); err != nil {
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

func TestSetMyCommandsDelivery(t *testing.T) {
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
		w.Write([]byte(`{"ok":true,"result":true}`))
	}))
	defer srv.Close()

	c := NewWithBase("TESTTOKEN", srv.URL)
	commands := []Command{
		{Command: "start", Description: "Open the main menu"},
		{Command: "new", Description: "Start a new session"},
	}
	if err := c.SetMyCommands(context.Background(), ScopeDefault, commands); err != nil {
		t.Fatalf("SetMyCommands: %v", err)
	}

	if gotMethod != "/botTESTTOKEN/setMyCommands" {
		t.Fatalf("unexpected method path: %q", gotMethod)
	}
	if _, ok := gotBody["commands"]; !ok {
		t.Fatalf("commands missing from body: %v", gotBody)
	}
	// Assert the object shape Telegram parses. Checking the caller's own slice
	// cannot fail, which is how a payload that names the command something else
	// than Telegram's BotCommand shipped: the API answer was
	// "can't parse BotCommand: Can't find field \"command\"".
	list, ok := gotBody["commands"].([]any)
	if !ok {
		t.Fatalf("commands is not a JSON array: %#v", gotBody["commands"])
	}
	if len(list) != len(commands) {
		t.Fatalf("expected %d commands on the wire, got %#v", len(commands), list)
	}
	for i, entry := range list {
		obj, ok := entry.(map[string]any)
		if !ok {
			t.Fatalf("command %d is not an object: %#v", i, entry)
		}
		if _, present := obj["name"]; present {
			t.Fatalf("command %d carries a \"name\" key; BotCommand carries \"command\": %#v", i, obj)
		}
		if got := obj["command"]; got != commands[i].Command {
			t.Fatalf("command %d: expected %q under \"command\", got %#v in %#v", i, commands[i].Command, got, obj)
		}
		if got := obj["description"]; got != commands[i].Description {
			t.Fatalf("command %d: expected %q under \"description\", got %#v", i, commands[i].Description, got)
		}
	}
}

// TestSetMyCommandsEmptyMenuIsExplicit keeps an empty menu an explicit empty
// list: omitting the command list is a different request from registering none.
func TestSetMyCommandsEmptyMenuIsExplicit(t *testing.T) {
	var gotBody map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		if err := json.Unmarshal(body, &gotBody); err != nil {
			t.Fatalf("unmarshal body: %v", err)
		}
		w.Write([]byte(`{"ok":true,"result":true}`))
	}))
	defer srv.Close()

	c := NewWithBase("TESTTOKEN", srv.URL)
	if err := c.SetMyCommands(context.Background(), ScopeDefault, nil); err != nil {
		t.Fatalf("SetMyCommands: %v", err)
	}

	list, ok := gotBody["commands"].([]any)
	if !ok {
		t.Fatalf("an empty menu must still send a command array, got %#v", gotBody)
	}
	if len(list) != 0 {
		t.Fatalf("expected an empty command array, got %#v", list)
	}
}

func TestRetryAfterParsing(t *testing.T) {
	cases := map[string]time.Duration{
		"Too Many Requests: retry after 3":      3 * time.Second,
		"retry after 1":                         1 * time.Second,
		"429 Too Many Requests: retry after 60": 60 * time.Second,
		"Too Many Requests":                     0,
		"":                                      0,
	}
	for in, want := range cases {
		if got := retryAfter(in); got != want {
			t.Errorf("retryAfter(%q) = %v, want %v", in, got, want)
		}
	}
}

// TestCallRetriesOn429 verifies that a 429 with a Retry-After is retried and
// eventually succeeds once the server stops rate-limiting.
func TestCallRetriesOn429(t *testing.T) {
	var mu sync.Mutex
	calls := 0

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		calls++
		n := calls
		mu.Unlock()

		if n == 1 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"ok":false,"error_code":429,"description":"Too Many Requests: retry after 1"}`))
			return
		}
		w.Write([]byte(`{"ok":true,"result":{"ok":true}}`))
	}))
	defer srv.Close()

	c := NewWithBase("TESTTOKEN", srv.URL)
	start := time.Now()
	if _, err := c.Call(context.Background(), "getMe", nil, nil); err != nil {
		t.Fatalf("Call: %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if calls != 2 {
		t.Fatalf("expected 2 calls (one 429 + one ok), got %d", calls)
	}
	// The first retry must honor the 1-second Retry-After.
	if elapsed := time.Since(start); elapsed < time.Second {
		t.Fatalf("expected at least 1s wait for Retry-After, got %v", elapsed)
	}
}

// TestCall429ExhaustsRetries verifies that repeated 429s eventually fail: the
// call retries and, once the context is cancelled during a retry wait, returns
// an error rather than looping forever.
func TestCall429ExhaustsRetries(t *testing.T) {
	var mu sync.Mutex
	calls := 0

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		calls++
		mu.Unlock()
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"ok":false,"error_code":429,"description":"Too Many Requests: retry after 1"}`))
	}))
	defer srv.Close()

	c := NewWithBase("TESTTOKEN", srv.URL)
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	_, err := c.Call(ctx, "getMe", nil, nil)
	if err == nil {
		t.Fatalf("expected failure after 429 retries")
	}
	mu.Lock()
	defer mu.Unlock()
	if calls < 2 {
		t.Fatalf("expected at least the initial 429 and one retry, got %d calls", calls)
	}
}

func TestSendChatActionDelivery(t *testing.T) {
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
		w.Write([]byte(`{"ok":true,"result":true}`))
	}))
	defer srv.Close()

	c := NewWithBase("TESTTOKEN", srv.URL)
	if err := c.SendChatAction(context.Background(), 99, "typing"); err != nil {
		t.Fatalf("SendChatAction: %v", err)
	}

	if gotMethod != "/botTESTTOKEN/sendChatAction" {
		t.Fatalf("unexpected method path: %q", gotMethod)
	}
	if chatID, ok := gotBody["chat_id"].(float64); !ok || int64(chatID) != 99 {
		t.Fatalf("unexpected chat_id: %v", gotBody["chat_id"])
	}
	if action, ok := gotBody["action"].(string); !ok || action != "typing" {
		t.Fatalf("unexpected action: %v", gotBody["action"])
	}
}

// TestUpdateDecodesStoppedMessageGeneration covers the wire shape of the update
// about a user stopping message generation. The Bot API reference
// implementations differ on draft_id typing (one serializes it as a string), so
// both forms must decode to the same identifier.
func TestUpdateDecodesStoppedMessageGeneration(t *testing.T) {
	cases := map[string]string{
		"numeric draft_id": `{"update_id":1,"stopped_message_generation":{"chat":{"id":42,"type":"private"},"draft_id":77,"message_thread_id":5}}`,
		"string draft_id":  `{"update_id":2,"stopped_message_generation":{"chat":{"id":42,"type":"private"},"draft_id":"77"}}`,
	}
	for name, payload := range cases {
		var u TelegramUpdate
		if err := json.Unmarshal([]byte(payload), &u); err != nil {
			t.Fatalf("%s: unmarshal: %v", name, err)
		}
		if u.StoppedGeneration == nil {
			t.Fatalf("%s: expected stopped_message_generation to be decoded", name)
		}
		if got := u.StoppedGeneration.DraftID; got != 77 {
			t.Errorf("%s: draft_id = %d, want 77", name, got)
		}
		if got := u.StoppedGeneration.Chat.ID; got != 42 {
			t.Errorf("%s: chat.id = %d, want 42", name, got)
		}
	}
}
