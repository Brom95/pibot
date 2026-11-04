package bot

import (
	"bytes"
	"context"
	"log"
	"os"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/contract"

	tui "github.com/brom/pibot/internal/ui/telegram"
)

// The agent side can hand its own status line to a host to show (internal/agent/pi/showonly.go
// mints it as a report block carrying contract.ReportAgentStatus). The Master ruled on 2026-11-03
// that he is not served that line as a report message: the text arrives through the adapter
// already mangled, so it reaches him crooked, and row 12.2 is where agent status is meant to reach
// a reader at all - as one live line rather than as messages landing in the middle of a stream.
//
// These tests are written before the decline exists, so they fail for that reason first. What
// they pin besides the decline: a report block whose concept this interface declines is never
// rendered out of its raw text (the interim path shows already-worded text when it carries no
// concept, and an agent status block does carry one), and a block that genuinely carries no
// concept still travels, so this change does not quietly break the tag round trip.

func agentStatusBlock() *contract.Block {
	return &contract.Block{
		Kind:   contract.BlockReport,
		Text:   "🤖 model=opus ctx=14% ⏱ 3m",
		Report: contract.ReportInfo{Kind: contract.ReportAgentStatus, Detail: "🤖 model=opus ctx=14% ⏱ 3m"},
	}
}

func TestTheBridgedoesNotDeliverTheAgentsOwnStatusLineAsAReportMessage(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	ft := &fakeTransport{}
	agentStub := &stubAgent{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub)
	b.renderAgentReport(context.Background(), 42, agentStatusBlock())

	ft.mu.Lock()
	defer ft.mu.Unlock()
	if len(ft.finalizes) != 0 {
		t.Fatalf("the bridge delivered %d rich message(s) carrying the agent's own status line, which the Master asked not to relay: %v", len(ft.finalizes), ft.calls)
	}
	recorded := buf.String()
	if !strings.Contains(recorded, "agent_status") {
		t.Fatalf("the decline was silent: the journal says nothing about the report it chose not to show, so a reader of the log cannot tell a decline from a missing word, got %q", recorded)
	}
}

func TestAReportBlockWhoseConceptThisInterfaceDeclinesIsNotRenderedOutOfItsRawText(t *testing.T) {
	tag, text := tui.StreamTagForBlock(agentStatusBlock())
	if tag != "" || text != "" {
		t.Fatalf("a declined report concept produced tag %q and text %q: the interim path fell back to the raw status text the adapter handed over mangled", tag, text)
	}

	ft := &fakeTransport{}
	agentStub2 := &stubAgent{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub2)
	if stream, ok := tui.RenderBatchBlock(agentStatusBlock(), richTextLimit); ok {
		t.Fatalf("the batch path rendered a declined report concept as %v", stream)
	}

	// The interim path's fallback stays: a report block rehydrated from a stream tag carries
	// already-worded content and no concept, because the tag round trip cannot carry one, and that
	// text is shown as it stands.
	rehydrated := &contract.Block{Kind: contract.BlockReport, Text: "📌 Compacted the context"}
	tag, text = tui.StreamTagForBlock(rehydrated)
	if tag != "report" || text != "📌 Compacted the context" {
		t.Fatalf("a report block carrying no concept stopped travelling (tag %q, text %q), which is the interim path this fallback exists for", tag, text)
	}
	if _, ok := tui.RenderBatchBlock(rehydrated, richTextLimit); !ok {
		t.Fatal("the batch path stopped showing a report block that carries no concept")
	}
}

// Declining the delivery is not deleting the fact: the block the agent side handed over still
// arrives at the bridge carrying its concept, so row 12.2 can use it as the one live status line it
// plans to build instead of a message landing in the middle of a stream.
func TestAnAgentStatusReportIsStillKnownToTheBridgeEvenThoughNothingIsDelivered(t *testing.T) {
	ft := &fakeTransport{}
	block := agentStatusBlock()
	agentStub3 := &stubAgent{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub3)

	b.handleStreamEvent(context.Background(), contract.Event{
		Kind:         contract.AgentReport,
		Block:        block,
		Conversation: contract.ConversationIDFromInt64(42),
	})

	ft.mu.Lock()
	defer ft.mu.Unlock()
	if len(ft.finalizes) != 0 {
		t.Fatalf("an agent report event delivered %d rich message(s) carrying the agent's own status line: %v", len(ft.finalizes), ft.calls)
	}
	if block.Report.Kind != contract.ReportAgentStatus {
		t.Fatalf("the decline changed the fact the agent reported: the block now carries concept %q", block.Report.Kind)
	}
}
