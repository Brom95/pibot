package telegram

// Section 7 of the-agent-restarts-its-own-host, at the interface: the exit of a host the reader asked for with a
// tap has to reach the conversation as a line the reader reads, and so does the wake-up that follows it. The act
// of 2026-11-14 20:42:05 proved the other half of that: every step of the ending was written to the daemon
// journal, and the conversation held nothing at all for 2 min 45 s.
//
// What these tests hold apart is the distinction the interface already owns: a report concept this interface
// declines (the agent's own status line, ruled out on 2026-11-03) is not a line about the reader's own act, and
// the two new concepts are relayed while that one stays declined.

import (
	"bytes"
	"context"
	"github.com/brom/pibot/internal/contract"
	"log"
	"os"
	"strings"
	"testing"
	"time"
)

func selfRestartReportBlock(kind contract.ReportKind, elapsed time.Duration) *contract.Block {
	return &contract.Block{Kind: contract.BlockReport, Report: contract.ReportInfo{Kind: kind, Elapsed: elapsed}}
}

func TestTheChatIsToldItsHostEndedByItsOwnAskAndThatTheAgentWasWokenByIt(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, &stubAgent{})
	ctx := context.Background()

	b.renderAgentReport(ctx, 42, selfRestartReportBlock(contract.ReportSelfRestartHostEnded, 0))
	b.renderAgentReport(ctx, 42, selfRestartReportBlock(contract.ReportSelfRestartWakeUp, 2*time.Minute+45*time.Second))

	ft.mu.Lock()
	defer ft.mu.Unlock()
	if len(ft.sentTexts) != 2 {
		t.Fatalf("the conversation was told %d lines about its own restart (%v), want the line at the host's ending and the line at the wake-up", len(ft.sentTexts), ft.calls)
	}
	said := strings.Join(ft.sentTexts, " | ")
	if !strings.Contains(said, "The host of this session ended at your ask") {
		t.Fatalf("the chat was not told its host ended by the ask it made: %q", said)
	}
	// Row 6.10 reworded the ending line - it names the control the reader has when the fresh process
	// does not come - and this assertion holds the fact the line states, not the phrase it was worded in.
	if !strings.Contains(strings.ToLower(said), "read by the fresh process") {
		t.Fatalf("the ending line did not say what reads the next message: %q", said)
	}
	if !strings.Contains(said, "I came back up by myself") {
		t.Fatalf("the chat was not told its agent woke itself: %q", said)
	}
	if strings.Contains(said, "{interval}") {
		t.Fatalf("the wake-up line reached the chat with its interval slot unfilled: %q", said)
	}
}

func TestTheAgentsOwnStatusLineIsStillNotTheLineAboutTheReadersOwnRestart(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, &stubAgent{})

	b.renderAgentReport(context.Background(), 42, selfRestartReportBlock(contract.ReportSelfRestartWakeUp, time.Minute))
	b.renderAgentReport(context.Background(), 42, agentStatusBlock())

	ft.mu.Lock()
	defer ft.mu.Unlock()
	if len(ft.sentTexts) != 1 {
		t.Fatalf("the conversation was told %d lines, want only the wake-up line: the agent's own status line is still declined (%v)", len(ft.sentTexts), ft.calls)
	}
	if !strings.Contains(ft.sentTexts[0], "I came back up by myself") {
		t.Fatalf("the one line the conversation got is %q, want the wake-up line", ft.sentTexts[0])
	}
	if !strings.Contains(buf.String(), "declines to relay the agent's report \"agent_status\"") {
		t.Fatalf("the decline of the status line was not said out loud beside the new lines, so the journal cannot be read: %q", buf.String())
	}
}
