package telegram

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestARenderingDecisionReadsNoAgentProtocolShape is the scenario "A rendering decision never reads an
// agent event shape" made executable at the package that owns the rendering: this one. The dependency
// guard (TestTheCoreSpeaksOnlyGeneralizedEntities in internal/app, and this package's own import rule)
// already refuses this package reaching an agent package at all. What that guard cannot see is a rendering
// decision made from a field name copied over from an agent protocol: no import, no type, just a string
// the adapter repeats - "tool_call", "message_update", "agent_end" - which is how a rendering rule ends up
// tied to one agent program without anything in the import list saying so.
//
// So the scan is over this package's own non-test sources and looks for the protocol words themselves, on
// top of the import edge it re-pins from here.
func TestARenderingDecisionReadsNoAgentProtocolShape(t *testing.T) {
	// Row 7.3 of openspec/changes/carry-agent-questions-to-the-interface widened this list. The guard used
	// to stop at protocol record types and missed the dialogs half of the kernel: the four dialogs of the
	// extension-UI sub-protocol (`select`, `confirm`, `input`, `editor` on the request type
	// `extension_ui_request`), which `internal/agent/pi/dialog.go` maps into `agent.Dialog`, and the name of
	// the question package a reader installs today. Measured on 2026-11-06: none of them appeared in this
	// package before, so adding them costs nothing and stops a decision that reads a facade name from
	// landing here silently. `internal/bot` keeps the same guard over its own sources
	// (TestTheBridgeReadsNoAgentDialogFacadeName), because the rendering package cannot see that half.
	bannedFields := []string{
		"tool_call", "toolcall", "message_update", "agent_end", "agent_start", "agent_settled",
		"item_updated", "tool_execution", "compaction",
		"extension_ui_request", "select", "confirm", "input", "editor",
		"ask_user_question", "AskUserQuestion", "rpiv-ask-user-question",
	}
	// Row 16.14 (Decision 18) made this package the one concrete interface side, and its own arrow row
	// signs the edges to the centre, the transport client and the generalized agent: reading those is what
	// this side is for. What stays refused is the other side's concrete implementation and any agent
	// program's wire field, because a rendering decision made from one agent's protocol is a decision that
	// cannot survive a second agent.
	bannedImports := []string{
		"github.com/brom/pibot/internal/agent/pi",
		"github.com/brom/pibot/internal/pi",
	}

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("the package's own sources cannot be read: %v", err)
	}
	checked := 0
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		checked++
		data, err := os.ReadFile(filepath.Join(".", name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "//") {
				continue
			}
			for _, imp := range bannedImports {
				if strings.Contains(trimmed, "\""+imp+"\"") {
					t.Fatalf("%s:%d imports %s: this interface adapter reaches a layer it may not reach, which is the edge 14.x refuses (scenario: One adapter reaches for the other)", name, i+1, imp)
				}
			}
			for _, word := range bannedFields {
				if strings.Contains(trimmed, "\""+word+"\"") {
					t.Fatalf("%s:%d names an agent protocol field (%s): a rendering decision here is then made from one agent program's event shape, not from the block's own content kind (scenario: A rendering decision never reads an agent event shape)\n  %s", name, i+1, word, trimmed)
				}
			}
		}
	}
	if checked == 0 {
		t.Fatalf("no source file of this package was scanned, so nothing was measured")
	}
	fmt.Fprintf(os.Stderr, "scan covered %d source file(s) of internal/ui/telegram\n", checked)
}
