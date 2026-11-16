package telegram

// The collapsed line of a working block is read as words, not as a Go type.
//
// Row 6.4 of render-agent-markdown-whole-in-telegram: the summary of a details block is RichText in the
// transport's own schema (InputRichBlockDetails.summary), so the tool's name travels as a bold run and the words
// around it as plain runs. Every site that recognizes a block by what its summary says - the payload validator,
// the folding of working blocks, the key a draft is updated by, and the tests of this package - asks what the
// summary *says*, and never asserts that the runs are carried as a Go string.
//
// collapsedLineOf is that question, shared by this package's tests.

import (
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

func collapsedLineOf(blk map[string]any) string { return RichTextPlain(blk["summary"]) }

func TestACallSummaryCarriesItsToolNameAsABoldRun(t *testing.T) {
	blk, ok := ToolStreamBlock(&contract.Block{
		Kind:     contract.BlockToolCall,
		ToolName: "bash",
		Text:     "bash\ncommand = ls -la",
	})
	if !ok {
		t.Fatal("an open call was refused")
	}
	runs, _ := blk["summary"].([]any)
	if len(runs) == 0 {
		t.Fatalf("the collapsed line of a call is not rich text: %v", blk["summary"])
	}
	var bold []string
	for _, r := range runs {
		if run, ok := r.(map[string]any); ok && run["type"] == "bold" {
			if text, ok := run["text"].(string); ok {
				bold = append(bold, text)
			}
		}
	}
	if len(bold) != 1 || bold[0] != "bash" {
		t.Fatalf("the runs carry %v as bold, want exactly the tool's name", bold)
	}
	line := collapsedLineOf(blk)
	if !strings.HasPrefix(line, ToolSummaryPrefix+"bash") {
		t.Fatalf("the collapsed line reads %q, want it to open with %q", line, ToolSummaryPrefix+"bash")
	}
	if !strings.Contains(line, "⏳") {
		t.Fatalf("the state of a call that is running left the collapsed line: %q", line)
	}
	// A block this interface labels with its own marker is still recognized by what its summary says.
	if IsReportFooterBlock(blk) {
		t.Fatal("a tool call read as a report footer")
	}
	folded := CollapseWorkingBlocks(blk)
	if open, was := folded["is_open"].(bool); open {
		t.Fatalf("a collapsed working block arrived open: %v", was)
	}
	if BlockContentKey(blk) == BlockContentKey(CollapseWorkingBlocks(blk)) && folded["is_open"] == blk["is_open"] {
		t.Fatal("the content key of a details block carries nothing of its summary")
	}
}
