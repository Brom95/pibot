// Row 2.2 of a-long-answer-is-translated-in-chunks-or-says-so (design decisions 1, 4 and 6). An answer
// has no natural length: measured on this machine one of the reader's own answers was 11869 bytes,
// and the service refused or truncated sources of 12060 and 24120 characters. So the answer direction
// translates piece by piece while the reader's named time budget lasts, stitches the pieces back in
// source order, and leaves the rest exactly as the agent wrote it. The prompt direction keeps one
// call (644 ms measured for 91 characters).
//
// Run: go test ./internal/translate/ -run Budgeted

// answeringRecorder answers every prompt with a numbered translation, so a stitched answer can be
// read piece by piece, and sleeps to make the time budget mean something.
package translate

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newBudgetedRecorder(t *testing.T, sleep time.Duration) *recorder {
	t.Helper()
	rec := &recorder{}
	call := 0
	rec.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		body, err := io.ReadAll(req.Body)
		if err != nil {
			t.Errorf("reading the request: %v", err)
		}
		var payload struct {
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Errorf("the call is not the JSON the service speaks: %v", err)
		}
		asked := ""
		for _, message := range payload.Messages {
			asked = message.Content
		}
		rec.prompts = append(rec.prompts, asked)
		call++
		if sleep > 0 {
			time.Sleep(sleep)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{
				"finish_reason": "stop",
				"message":       map[string]any{"role": "assistant", "content": fmt.Sprintf("translated piece %d. ", call)},
			}},
		})
	}))
	t.Cleanup(rec.server.Close)
	return rec
}

func budgetedClientAt(endpoint string, maxBytes int, budget time.Duration) *Client {
	return New(Config{
		AnswerBudget:    budget,
		Endpoint:        endpoint,
		MaxBytesPerCall: maxBytes,
		ModelName:       "hy-mt3",
		ReaderLanguage:  "Russian",
	})
}

func TestALongAnswerIsTranslatedInPiecesUntilTheBudgetIsSpent(t *testing.T) {
	// Four paragraphs of ~600 bytes with a 1000-byte piece budget gives four pieces; the recorder
	// sleeps 80 ms per call and the answer budget is 200 ms, so three pieces are asked for and the
	// fourth is not.
	source := paragraphs(4, 120)
	service := newBudgetedRecorder(t, 80*time.Millisecond)
	res := budgetedClientAt(service.server.URL+"/v1/chat/completions", 1000, 200*time.Millisecond).
		ToReaderLanguageBudgeted(context.Background(), source)
	if !res.Applied {
		t.Fatalf("a budgeted answer was reported as not applied: %s", res.Reason)
	}
	if len(service.prompts) != 3 {
		t.Fatalf("the service was asked %d times for an answer whose budget covers 3 pieces", len(service.prompts))
	}
	for index := 1; index <= 3; index++ {
		want := fmt.Sprintf("translated piece %d.", index)
		if !strings.Contains(res.Text, want) {
			t.Errorf("the stitched answer is missing %q: %q", want, res.Text)
		}
	}
	if strings.Contains(res.Text, "translated piece 4") {
		t.Errorf("a piece beyond the budget was translated anyway: %q", res.Text)
	}
	last := "Paragraph 3: "
	if !strings.Contains(res.Text, last) {
		t.Errorf("the untranslated remainder did not travel as it was written: %q", res.Text[len(res.Text)-120:])
	}
	if res.LeftBytes == 0 {
		t.Errorf("the result names no untranslated bytes: %+v", res)
	}
}

// A fenced block is never a piece and is never sent, however the answer is cut.
func TestABudgetedAnswerNeverSendsAFencedBlock(t *testing.T) {
	block := "```go\nfmt.Println(\"a long block of code that is longer than the piece budget\")\n```"
	source := paragraphs(2, 120) + "\n\n" + block + "\n\n" + paragraphs(2, 120)
	service := newBudgetedRecorder(t, 0)
	res := budgetedClientAt(service.server.URL+"/v1/chat/completions", 700, 5*time.Second).
		ToReaderLanguageBudgeted(context.Background(), source)
	for index, prompt := range service.prompts {
		if strings.Contains(prompt, "fmt.Println") {
			t.Errorf("piece %d carried fenced code to the service: %q", index, prompt)
		}
	}
	if !strings.Contains(res.Text, block) {
		t.Errorf("the fenced block did not reach the reader unchanged: %q", res.Text)
	}
}
