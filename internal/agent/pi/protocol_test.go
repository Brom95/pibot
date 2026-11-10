package pi

import "testing"

// protocol_test.go covers the adapter's decoding of pi's own output into values
// the rest of the tree can use: the answer text, stop reason and error a run
// recorded, the report a CLI status event becomes, and what a tool call renders
// as. These tests moved here with the code they cover (task 3.3) and kept their
// names and assertions.

func TestExtractAssistantText(t *testing.T) {
	messages := []any{
		map[string]any{"role": "user", "content": []any{}},
		map[string]any{
			"role":       "assistant",
			"stopReason": "stop",
			"content": []any{
				map[string]any{"type": "text", "text": "Step 1."},
				map[string]any{"type": "text", "text": "Step 2."},
			},
		},
	}
	text, stopReason, errMsg := ExtractAssistantText(messages)
	if text != "Step 1.Step 2." {
		t.Fatalf("text = %q, want %q", text, "Step 1.Step 2.")
	}
	if stopReason != "stop" {
		t.Fatalf("stopReason = %q, want %q", stopReason, "stop")
	}
	if errMsg != "" {
		t.Fatalf("errMsg = %q, want empty", errMsg)
	}
}
