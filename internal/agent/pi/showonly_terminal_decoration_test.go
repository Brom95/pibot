package pi

// A status or a notice the asking side hands over is text its own terminal was painted with: pi's
// ctx.ui.theme is the terminal theme even in RPC mode (measured 2026-12-03 over the checkout this bridge
// runs - dist/modes/rpc/rpc-mode.js exposes that theme and writes statusText out unchanged, and
// dist/modes/interactive/theme/theme.js renders theme.fg as an escape sequence: theme.fg("dim",
// "LSP Inactive") answers "\u001b[38;5;102mLSP Inactive\u001b[39m"). A chat is not a terminal, so the
// decoration comes off where the record is read and the words the extension wrote stay as it wrote them.

import (
	"strings"
	"testing"
)

const paintedLSPStatus = "[38;5;72mLSP Active: pyright[39m [38;5;102mLSP Failed: gopls[39m"

// TestAPublishedStatusReachesTheCentreWithoutTerminalDecoration is the reader's symptom: the live line
// under every message of a run carried escape bytes instead of the status an extension published.
func TestAPublishedStatusReachesTheCentreWithoutTerminalDecoration(t *testing.T) {
	var published []string
	reader := NewShowOnlyReaderWithPublisher(publishRecorder{sink: &published})
	if block := reader.Block(map[string]any{
		"type": "extension_ui_request", "method": "setStatus",
		"statusKey": "pi-lens-lsp", "statusText": paintedLSPStatus,
	}); block != nil {
		t.Fatalf("a published status arrived as a block: %+v", block)
	}
	if len(published) != 1 {
		t.Fatalf("the centre was handed %d published status(es) %v, want the one this record published", len(published), published)
	}
	got := published[0]
	if strings.ContainsRune(got, 0x1b) {
		t.Fatalf("the status handed to the centre still carries terminal escape sequences (%q): the reader reads them as bytes in his status line", got)
	}
	if want := "pi-lens-lsp|LSP Active: pyright LSP Failed: gopls"; got != want {
		t.Fatalf("the words the extension wrote were changed on the way: got %q, want %q", got, want)
	}
}

// TestAStatusClearedWithAnEmptyTextStillClears is the half the strip must not break: an empty text is a
// clear, and a status that was only decoration is not turned into a held part by the strip.
func TestAStatusClearedWithAnEmptyTextStillClears(t *testing.T) {
	var published []string
	reader := NewShowOnlyReaderWithPublisher(publishRecorder{sink: &published})
	reader.Block(map[string]any{"type": "extension_ui_request", "method": "setStatus", "statusKey": "pi-lens-lsp", "statusText": ""})
	reader.Block(map[string]any{"type": "extension_ui_request", "method": "setStatus", "statusKey": "pi-lens-lsp", "statusText": "[39m[39m"})
	if len(published) != 2 {
		t.Fatalf("the centre was handed %d published status(es) %v, want one hand per record", len(published), published)
	}
	for i, hand := range published {
		if hand != "pi-lens-lsp|" {
			t.Errorf("record %d reached the centre as %q, want the key with an empty text - a clear is a clear", i, hand)
		}
	}
}

// TestANoticeReachesTheChatWithoutTerminalDecoration covers the other one-way record the same handover
// carries: a notice the asking side painted for its terminal reaches the chat as words.
func TestANoticeReachesTheChatWithoutTerminalDecoration(t *testing.T) {
	reader := NewShowOnlyReader()
	block := reader.Block(map[string]any{
		"type": "extension_ui_request", "method": "notify",
		"message": "[38;5;214mthe draft is stale; it was discarded[39m", "notifyType": "warning",
	})
	if block == nil {
		t.Fatal("a notify the asking side sent was dropped")
	}
	if strings.ContainsRune(block.Report.Detail, 0x1b) {
		t.Fatalf("the notice delivered to the chat still carries terminal escape sequences: %q", block.Report.Detail)
	}
	if want := "the draft is stale; it was discarded"; block.Report.Detail != want {
		t.Fatalf("the words the extension wrote were changed on the way: got %q, want %q", block.Report.Detail, want)
	}
}
