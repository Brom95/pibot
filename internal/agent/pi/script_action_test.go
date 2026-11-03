package pi

import "testing"

// TestFormatToolActionNamesWhatAScriptCallRuns keeps a script call readable: a
// codemode call carries its program under "code", an argument the hint reader
// does not quote, so today the reader is handed nothing but the tool name and a
// "🔧 codemode" line reads to them as a bare tool call, not as an action.
//
// The call is named by what it runs: the tools the script reaches for, in the
// order it reaches for them.
func TestFormatToolActionNamesWhatAScriptCallRuns(t *testing.T) {
	code := "{\"code\":\"const a = await tools.bash({command: \\\"go test ./...\\\"})\\nconst b = await tools.mcp__ripwire__batch({queries: []})\\nawait tools.read({path: \\\"AGENTS.md\\\"})\"}"
	got := FormatToolAction(ToolAction{Name: "codemode", Raw: code})
	if got == "codemode" {
		t.Fatalf("a script call reached the reader named only as %q: the reader sees a tool call, not an action", got)
	}
	want := "codemode: bash, mcp__ripwire__batch, read"
	if got != want {
		t.Fatalf("FormatToolAction = %q, want %q", got, want)
	}
}

// TestFormatToolActionStillRefusesToQuoteAScriptBody keeps the rule from 11.1:
// naming what a script calls is not the same as quoting the script.
func TestFormatToolActionStillRefusesToQuoteAScriptBody(t *testing.T) {
	code := "{\"code\":\"const secret = 1\\nawait tools.bash({command: \\\"ls\\\"})\"}"
	got := FormatToolAction(ToolAction{Name: "codemode", Raw: code})
	if contains(got, "secret") || contains(got, "{") {
		t.Fatalf("FormatToolAction = %q, want the tools it names and none of the script body", got)
	}
}

func contains(haystack, needle string) bool {
	return len(haystack) >= len(needle) && indexOf(haystack, needle) >= 0
}

func indexOf(haystack, needle string) int {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return i
		}
	}
	return -1
}
