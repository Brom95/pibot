package telegram

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestCallDoesNotRetryAnUnretryableAPIError is the regression test for a defect that
// costs the bridge real seconds: Call retried every failure, including one whose code
// says nothing to retry. An edit that Telegram answers with 400 (message is not
// modified) was retried three times with 1s, 2s and 4s waits, so the bridge paid
// seven seconds to learn something it could have learned at once.
func TestCallDoesNotRetryAnUnretryableAPIError(t *testing.T) {
	var got int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got++
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok":          false,
			"error_code":  400,
			"description": "Bad Request: message is not modified, try to edit a message with a new content",
		})
	}))
	defer srv.Close()

	c := NewWithBase("token", srv.URL)
	start := time.Now()
	_, err := c.Call(context.Background(), "sendMessage", map[string]any{"chat_id": int64(1), "text": "x"}, nil)
	waited := time.Since(start)
	if err == nil {
		t.Fatal("expected an error from a 400 response")
	}
	if got != 1 {
		t.Fatalf("requests = %d, want exactly 1: no Telegram code says to retry a 400", got)
	}
	if waited > 200*time.Millisecond {
		t.Errorf("waited %v on a code that is not retryable, want no retry wait", waited)
	}
}

// TestRetryableCodesAreTheTelegramOnes pins the retry policy to the codes Telegram
// itself names. core.telegram.org/api/errors lists 420 FLOOD (maximum allowed number
// of attempts, try again later) and 500 INTERNAL (an internal server error the client
// should report), and adds that any other error code may be considered the same as a
// 500 and treated as an internal server error. 429 is the Bot API flood answer that
// carries Retry-After; 502 and 503 are HTTP gateway answers a client may retry. A 400,
// 403 or 404 says the request itself is wrong, so repeating it cannot help.
func TestRetryableCodesAreTheTelegramOnes(t *testing.T) {
	for _, code := range []int{429, 420, 500, 502, 503} {
		if !retryableCode(code) {
			t.Errorf("retryableCode(%d) = false, want true", code)
		}
	}
	for _, code := range []int{400, 403, 404, 401} {
		if retryableCode(code) {
			t.Errorf("retryableCode(%d) = true, want false", code)
		}
	}
}
