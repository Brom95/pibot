package bot

// One tool call, one place in what the reader is shown.
//
// A call reaches the bridge twice: once when the agent side opened it, once when it reported what came
// back. Both arrivals are the same fact about the run, and the reader asked on 2026-11-10 to see work
// in progress rather than a list of things that had already finished - which only works if the finished
// call takes the place the open line had. The handle pi gave the call is the only thing that tells two
// calls of one tool apart, so it is what the place is kept by (openspec change
// show-tool-calls-whole-while-they-run, Decision 3).

import (
	"context"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/contract"
)

// openToolCall is the block the centre emits when a call opens.
func openToolCall(callRef, tool, argsText string) *contract.Block {
	return &contract.Block{Kind: contract.BlockToolCall, ToolName: tool, Text: argsText, CallRef: callRef}
}

// closedToolCall is the block the centre emits when the same call reports what it returned.
func closedToolCall(callRef, tool, argsText, result string) *contract.Block {
	return &contract.Block{
		Kind: contract.BlockToolCall, ToolName: tool, Text: argsText, CallRef: callRef,
		ResultKnown: true, ResultText: result, ResultDurationMS: 42,
	}
}

// draftToolBlocks returns what the last draft push shows of each tool call: the collapsed line the
// reader reads without opening anything, then the body, with Telegram's entity escaping undone - the
// assertions below are about what the reader recognizes, not about the escaper.
func draftToolBlocks(t *testing.T, ft *fakeTransport) []string {
	t.Helper()
	if len(ft.drafts) == 0 {
		t.Fatal("the run pushed no draft at all")
	}
	var lines []string
	for _, blk := range richBlocks(ft.drafts[len(ft.drafts)-1].rm) {
		sum := summaryOfBlock(blk)
		if !strings.HasPrefix(sum, toolSummaryMark) {
			continue
		}
		lines = append(lines, strings.ReplaceAll(sum+"\n"+textOfRichBlock(blk), "\\", ""))
	}
	return lines
}

const toolSummaryMark = "🔧 "

func summaryOfBlock(blk map[string]any) string {
	if s, ok := blk["summary"].(string); ok {
		return s
	}
	return ""
}

// TestOpenCallReachesTheDraftBeforeItCloses is the reader's request in its plainest form: the block of
// a call is in his message while the call is still going, naming what is being run.
func TestOpenCallReachesTheDraftBeforeItCloses(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, openToolCall("call_open", "bash", "bash\ncommand = journalctl -u pibot.service --since 10 min"))

	lines := draftToolBlocks(t, ft)
	if len(lines) != 1 {
		t.Fatalf("the draft carries %d tool blocks, want the one open call: %q", len(lines), lines)
	}
	if !strings.Contains(lines[0], "journalctl -u pibot.service") {
		t.Errorf("the open block does not carry the command being run: %q", lines[0])
	}
	if !strings.Contains(lines[0], "выполняется") {
		t.Errorf("the open block does not say the call is running: %q", lines[0])
	}
}

// TestFinishedCallTakesTheOpenLinePlace is the other half of the same ask: the report of a call does
// not arrive beside the line the reader already has, it arrives there.
func TestFinishedCallTakesTheOpenLinePlace(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, openToolCall("call_pair", "bash", "bash\ncommand = go test ./internal/pi"))
	b.StreamUpdateHandler(ctx, 100, closedToolCall("call_pair", "bash", "bash\ncommand = go test ./internal/pi", "ok  github.com/brom/pibot/internal/pi  8.831s"))

	lines := draftToolBlocks(t, ft)
	if len(lines) != 1 {
		t.Fatalf("one tool call became %d blocks in the reader's message: %q", len(lines), lines)
	}
	one := lines[0]
	if !strings.Contains(one, "go test ./internal/pi") {
		t.Errorf("the finished block lost the call it reports: %q", one)
	}
	if !strings.Contains(one, "8.831s") {
		t.Errorf("the finished block does not carry what the tool returned: %q", one)
	}
	if strings.Contains(one, "выполняется") {
		t.Errorf("the finished block still reads as a running call: %q", one)
	}
}

// TestTwoCallsOfOneToolKeepTwoBlocks is the pairing rule seen from the chat: a run that ran `bash`
// twice shows two calls, and the report of one does not answer the other.
func TestTwoCallsOfOneToolKeepTwoBlocks(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, openToolCall("call_a", "bash", "bash\ncommand = go build ./..."))
	b.StreamUpdateHandler(ctx, 100, openToolCall("call_b", "bash", "bash\ncommand = go test ./..."))
	b.StreamUpdateHandler(ctx, 100, closedToolCall("call_b", "bash", "bash\ncommand = go test ./...", "ok  github.com/brom/pibot  0.140s"))

	lines := draftToolBlocks(t, ft)
	if len(lines) != 2 {
		t.Fatalf("two calls of one tool became %d blocks: %q", len(lines), lines)
	}
	var openLine, closedLine string
	for _, line := range lines {
		switch {
		case strings.Contains(line, "go build"):
			openLine = line
		case strings.Contains(line, "go test"):
			closedLine = line
		}
	}
	if openLine == "" || closedLine == "" {
		t.Fatalf("the two calls did not keep their own blocks: %q", lines)
	}
	if !strings.Contains(openLine, "выполняется") {
		t.Errorf("the call that never reported is not shown as running: %q", openLine)
	}
	if strings.Contains(openLine, "0.140s") {
		t.Errorf("one call's result was handed to the other call's block: %q", openLine)
	}
	if !strings.Contains(closedLine, "0.140s") {
		t.Errorf("the finished call's own result is not in its block: %q", closedLine)
	}
}

// TestBatchKeepsOneEntryPerCall is the same rule in the safety-net grouping, which renders its blocks
// when it flushes rather than as they arrive: a batch that kept both arrivals of one call would send
// the reader the same call twice.
func TestBatchKeepsOneEntryPerCall(t *testing.T) {
	b := &Bot{cfg: &config.Config{}, tg: &fakeTransport{}}

	b.addBatchBlock(42, openToolCall("call_one", "bash", "bash\ncommand = ls"))
	b.addBatchBlock(42, openToolCall("call_two", "bash", "bash\ncommand = pwd"))
	b.addBatchBlock(42, closedToolCall("call_two", "bash", "bash\ncommand = pwd", "/media/brom/storage/Projects/personal/pibot"))

	held := b.batches[42]
	if len(held.Blocks) != 2 {
		t.Fatalf("the batch holds %d blocks for two calls: %+v", len(held.Blocks), held.Blocks)
	}
	if held.Blocks[0].CallRef != "call_one" || held.Blocks[0].ResultKnown {
		t.Errorf("the first call was disturbed by the second: %+v", held.Blocks[0])
	}
	if held.Blocks[1].CallRef != "call_two" || !held.Blocks[1].ResultKnown {
		t.Errorf("the finished call did not take the open line's place in the batch: %+v", held.Blocks[1])
	}
}

// TestCallTheBridgeNeverSawOpensABlockOfItsOwn: a report whose handle was never opened is a fact about
// the run, and it is shown - rather than being matched to whichever call happens to speak the same
// tool's name.
func TestCallTheBridgeNeverSawOpensABlockOfItsOwn(t *testing.T) {
	b := &Bot{cfg: &config.Config{}, tg: &fakeTransport{}}

	b.addBatchBlock(42, openToolCall("call_seen", "bash", "bash\ncommand = ls"))
	b.addBatchBlock(42, closedToolCall("call_unseen", "bash", "bash\ncommand = uptime", "load average: 0.42"))

	held := b.batches[42]
	if len(held.Blocks) != 2 {
		t.Fatalf("a call the bridge never saw displaced another call's block: %+v", held.Blocks)
	}
	if held.Blocks[0].CallRef != "call_seen" || held.Blocks[0].ResultKnown {
		t.Errorf("the open call lost its place to a call that arrived later: %+v", held.Blocks[0])
	}
}
