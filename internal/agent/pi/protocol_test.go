package pi

import (
	"strings"
	"testing"
)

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

// TestFormatToolActionNeverNamesRawArguments keeps the agent adapter from handing a
// reader the arguments of a tool call as text. Measured live: a script call arrived in
// the chat as its own raw JSON payload, and the reader could not read the report.
func TestFormatToolActionNeverNamesRawArguments(t *testing.T) {
	got := FormatToolAction(ToolAction{Name: "codemode", Raw: "{\"code\":\"const x = 1\",\"max_output_tokens\":9000}"})
	if strings.Contains(got, "{") || strings.Contains(got, "max_output_tokens") {
		t.Fatalf("tool action = %q, want a named line without the argument payload", got)
	}
	if !strings.HasPrefix(got, "codemode") {
		t.Fatalf("tool action = %q, want it to open with the tool name", got)
	}
	if out := FormatToolAction(ToolAction{Name: "bash", Raw: "{\"command\":\"go test ./...\",\"timeout\":90}"}); out != "bash: go test ./..." {
		t.Fatalf("tool action = %q, want %q", out, "bash: go test ./...")
	}
	if out := FormatToolAction(ToolAction{Name: "write", Raw: "{\"path\":\"openspec/changes/x/proposal.md\",\"content\":\"text\"}"}); out != "write: openspec/changes/x/proposal.md" {
		t.Fatalf("tool action = %q, want the file the call was pointed at", out)
	}
	if out := FormatToolAction(ToolAction{Name: "mystery", Raw: "{"}); out != "mystery" {
		t.Fatalf("tool action = %q, want only the tool name when the payload cannot be named", out)
	}
}
