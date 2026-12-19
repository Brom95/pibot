package telegram

// The code of a tool call carries the language the call says.
//
// Measured in this checkout on 2026-11-16: the block of a bash call carried "language": "" and its first line
// was the tool's own name, so the reader's client had nothing to highlight and read the word "bash" as part of
// the command.
//
// openspec/changes/render-agent-markdown-whole-in-telegram, rows 6.1, 6.2, 6.3.

import (
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

func toolBlockOf(t *testing.T, b *contract.Block) map[string]any {
	t.Helper()
	blk, ok := ToolStreamBlock(b)
	if !ok {
		t.Fatalf("the call was not rendered at all: %+v", b)
	}
	return blk
}

func codeBlocksOf(t *testing.T, blk map[string]any) []map[string]any {
	t.Helper()
	nested, _ := blk["blocks"].([]map[string]any)
	var out []map[string]any
	for _, n := range nested {
		if n["type"] == "pre" {
			out = append(out, n)
		}
	}
	return out
}

// collapsedLineOf, the question this package's tests ask a details block, lives in rich_summary_test.go.

func TestAFenceTagIsReadAsALanguage(t *testing.T) {
	for _, tc := range []struct {
		tag  string
		want string
	}{
		{"sh", "bash"},
		{"shell", "bash"},
		{"js", "javascript"},
		{"py", "python"},
		{"golang", "go"},
		{"text", ""},
		{"plaintext", ""},
		{"a title, not a language", ""},
		// A word the renderer does not recognise as a language still passes through as the agent wrote it: the
		// renderer knows no list of every language that exists ("mermaid", "hcl"), and inventing one would drop
		// a real language the agent named. What carries no language is a tag that cannot name one.
		{"mermaid", "mermaid"},
		{"go", "go"},
	} {
		blocks := RichBlocksFromMarkdown("```"+tc.tag+"\nsample\n```", true, 4096)
		if len(blocks) != 1 {
			t.Fatalf("the fence arrived as %d blocks: %v", len(blocks), blocks)
		}
		got, has := blocks[0]["language"]
		if tc.want == "" {
			if has {
				if s, _ := got.(string); s != "" {
					t.Fatalf("a fence tagged %q carries language %q, want none", tc.tag, s)
				}
			}
			continue
		}
		if s, _ := got.(string); s != tc.want {
			t.Fatalf("a fence tagged %q carries language %q, want %q", tc.tag, s, tc.want)
		}
	}
}

func TestACallCarriesTheLanguageOfItsCode(t *testing.T) {
	for _, tc := range []struct {
		tool string
		text string
		want string
	}{
		{"bash", "bash\ncommand =\ngit log --oneline -3\nif [ -f go.mod ]; then go test ./...; fi", "bash"},
		{"shell", "shell\ncommand = ls -la", "bash"},
		{"codemode", "codemode\ncode =\nconst x = 1;\ntools.read({path: '/a/b'});", "javascript"},
		// A codemode call whose runtime names no language falls back to the JavaScript the tool alone would
		// name - the standard mechanism and the fallback must not break.
		{"codemode", "codemode\nruntime = compute()\ncode =\nconst x = 1;", "javascript"},
		{"navigate", "navigate", ""},
		{"menu", "menu", ""},
	} {
		if tc.tool == tc.text {
			// A call with no arguments carries no code block at all.
			codes := codeBlocksOf(t, toolBlockOf(t, &contract.Block{Kind: contract.BlockToolCall, ToolName: tc.tool, Text: tc.text}))
			if len(codes) != 0 {
				t.Fatalf("%q carries a code block where it has no code: %v", tc.tool, codes)
			}
			continue
		}
		blk := toolBlockOf(t, &contract.Block{Kind: contract.BlockToolCall, ToolName: tc.tool, Text: tc.text})
		codes := codeBlocksOf(t, blk)
		if tc.want == "" {
			t.Fatalf("fixture wrong: expected a language for %q", tc.tool)
		}
		if len(codes) == 0 {
			t.Fatalf("%q carries no code block at all", tc.tool)
		}
		got, _ := codes[0]["language"].(string)
		if got != tc.want {
			t.Fatalf("a %q call carries language %q, want %q", tc.tool, got, tc.want)
		}
	}
}

func TestACodemodeRuntimeNamesTheLanguageOfItsCode(t *testing.T) {
	for _, tc := range []struct {
		runtime string
		want    string
	}{
		{"python", "python"},
		{"bash", "bash"},
		{"js", "javascript"},
	} {
		text := "codemode\nruntime = " + tc.runtime + "\ncode =\nprint('hello')"
		blk := toolBlockOf(t, &contract.Block{Kind: contract.BlockToolCall, ToolName: "codemode", Text: text})
		codes := codeBlocksOf(t, blk)
		if len(codes) == 0 {
			t.Fatalf("a codemode call with runtime %q carries no code block: %v", tc.runtime, text)
		}
		got, _ := codes[0]["language"].(string)
		if got != tc.want {
			t.Fatalf("a codemode call whose runtime is %q carries language %q, want %q", tc.runtime, got, tc.want)
		}
	}
}

func TestTheLanguageComesFromTheFileName(t *testing.T) {
	for _, tc := range []struct {
		tool string
		text string
		want string
	}{
		{"read", "read\npath = /media/brom/x/render_blocks.go", "go"},
		{"write", "write\ncontent =\nconst a = 1\npath = /a/b/c.ts", "typescript"},
		{"edit", "edit\nedits[1].newText =\nsomething\npath = notes/README.md", "markdown"},
		{"read", "read\npath = /a/b/c.sh", "bash"},
		{"read", "read\npath = /a/b/c.unknownext", ""},
	} {
		blk := toolBlockOf(t, &contract.Block{Kind: contract.BlockToolCall, ToolName: tc.tool, Text: tc.text})
		codes := codeBlocksOf(t, blk)
		if len(codes) == 0 {
			t.Fatalf("%q carries no code block: %v", tc.tool, tc.text)
		}
		got, _ := codes[0]["language"].(string)
		if got != tc.want {
			t.Fatalf("a %q call on %q carries language %q, want %q", tc.tool, tc.text, got, tc.want)
		}
	}
	// The text a read returned is the file's own text: it carries the same language.
	blk := toolBlockOf(t, &contract.Block{
		Kind:        contract.BlockToolCall,
		ToolName:    "read",
		Text:        "read\npath = /a/b/main.go",
		ResultKnown: true,
		ResultText:  "package main\n\nfunc main() {}",
	})
	codes := codeBlocksOf(t, blk)
	if len(codes) < 2 {
		t.Fatalf("the result of the read is not a code block of its own: %v", codes)
	}
	_, hasLang := codes[len(codes)-1]["language"]
	got, _ := codes[len(codes)-1]["language"].(string)
	if !hasLang || got != "go" {
		t.Fatalf("the result of a read of a .go file carries language %q, want go", got)
	}
}

func TestTheCodeOfACallDoesNotRepeatItsName(t *testing.T) {
	blk := toolBlockOf(t, &contract.Block{
		Kind:     contract.BlockToolCall,
		ToolName: "bash",
		Text:     "bash\ncommand =\nls -la /tmp",
	})
	codes := codeBlocksOf(t, blk)
	if len(codes) != 1 {
		t.Fatalf("the call carries %d code blocks, want one", len(codes))
	}
	text, _ := codes[0]["text"].(string)
	first := text
	if i := strings.Index(first, "\n"); i >= 0 {
		first = first[:i]
	}
	if strings.TrimSpace(first) == "bash" {
		t.Fatalf("the code repeats the name the summary already carries: %q", text)
	}
	if !strings.Contains(text, "ls -la /tmp") {
		t.Fatalf("the argument the call was made with is missing: %q", text)
	}
	if !strings.Contains(text, "command") {
		t.Fatalf("the argument is no longer named: %q", text)
	}
	// A call whose whole text is its name still names the tool, once, in the summary.
	blk = toolBlockOf(t, &contract.Block{Kind: contract.BlockToolCall, ToolName: "menu", Text: "menu"})
	if sum := collapsedLineOf(blk); !strings.Contains(sum, "menu") {
		t.Fatalf("the summary of an argument-free call lost the tool's name: %q", sum)
	}
	// The finished rendering replaces the open one in the draft: the text that pairs them still travels whole.
	open := &contract.Block{Kind: contract.BlockToolCall, ToolName: "bash", Text: "bash\ncommand = ls", CallRef: "c1"}
	codes = codeBlocksOf(t, toolBlockOf(t, open))
	if len(codes) != 1 {
		t.Fatalf("the open call carries %d code blocks", len(codes))
	}
}
