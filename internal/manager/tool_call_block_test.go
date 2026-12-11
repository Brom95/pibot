package manager

// What the centre hands the interface about a tool call: the call itself - the tool, every argument it
// was made with, and the handle the call is reported under - and, when the call reports back, that
// too. The level the call is shown at decides whether anything is handed over at all; the shape of what
// is handed over is the same at every level, and no pi shape crosses with it
// (openspec change show-tool-calls-whole-while-they-run, Decision 7).

import (
	"context"
	"github.com/brom/pibot/internal/contract"
	"strings"
	"testing"
	"time"
)

// startCallEvent is one `tool_execution_start` as pi reports it, with the arguments of the live sample
// beside this change's probes/README.md.
func startCallEvent(callID, tool string, args map[string]any) map[string]any {
	return map[string]any{"type": "tool_execution_start", "toolCallId": callID, "toolName": tool, "args": args}
}

func endCallEvent(callID, tool string, result string, isErr bool, durationMS float64) map[string]any {
	return map[string]any{"type": "tool_execution_end", "toolCallId": callID, "toolName": tool, "result": result, "isError": isErr, "durationMs": durationMS}
}

// collectToolBlocks runs one session at a chosen tool-action level and returns the blocks its run
// stream carried to the interface side, in the order they left.
func collectToolBlocks(t *testing.T, level DetailLevel, feed func(s *Session)) []*contract.Block {
	t.Helper()
	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetDetailStore(detailStoreWith(t, DetailFull, level))

	out := make(chan contract.Event, 64)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	s := &Session{Manager: m, ConvID: convOf(77), ctx: context.Background()}
	// A block travels on a draft, and a draft opens with the run: without the run the centre has
	// nothing to carry a call on, and a test that asserted "no blocks" would pass for the wrong
	// reason. Every level below is asked with a run in flight.
	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
	feed(s)

	var blocks []*contract.Block
	// The output bus delivers through each subscriber's queue now, so a block published a
	// moment ago may not have reached out yet. Wait for events instead of reading a channel
	// that is momentarily empty, stopping once the bus falls silent.
	for {
		select {
		case ev := <-out:
			if ev.Block != nil && ev.Block.Kind == contract.BlockToolCall {
				blocks = append(blocks, ev.Block)
			}
		case <-time.After(150 * time.Millisecond):
			return blocks
		}
	}
}

// TestToolCallBlockCarriesEveryArgumentOfTheCall: the centre does not summarize the call on its way to
// the interface. The arguments the agent side carried arrive on the block, whole, and the block carries
// the handle the call is reported under - which is the only thing that later tells two calls of one tool
// apart.
func TestToolCallBlockCarriesEveryArgumentOfTheCall(t *testing.T) {
	blocks := collectToolBlocks(t, DetailFull, func(s *Session) {
		s.feedHarnessEvent(startCallEvent("call_a", "bash", map[string]any{"command": "go test ./...", "timeout": 90}))
	})
	if len(blocks) != 1 {
		t.Fatalf("one open call produced %d blocks at the full level", len(blocks))
	}
	blk := blocks[0]
	for _, want := range []string{"command = go test ./...", "timeout = 90"} {
		if !strings.Contains(blk.Text, want) {
			t.Errorf("the block the centre emitted does not carry %q; it carries %q", want, blk.Text)
		}
	}
	if blk.CallRef != "call_a" {
		t.Errorf("the block carries no handle for the call it reports: CallRef=%q", blk.CallRef)
	}
	if blk.ResultKnown {
		t.Error("a call that has not reported is presented to the interface as one that has")
	}
}

// TestTwoCallsOfOneToolArriveAsTwoCallsWithTheirOwnArguments: `go build` and `go test` in one run are
// two calls of one tool, and each block speaks of its own call.
func TestTwoCallsOfOneToolArriveAsTwoCallsWithTheirOwnArguments(t *testing.T) {
	blocks := collectToolBlocks(t, DetailFull, func(s *Session) {
		s.feedHarnessEvent(startCallEvent("call_build", "bash", map[string]any{"command": "go build ./..."}))
		s.feedHarnessEvent(startCallEvent("call_test", "bash", map[string]any{"command": "go test ./..."}))
		s.feedHarnessEvent(endCallEvent("call_test", "bash", "ok  github.com/brom/pibot", false, 140))
	})
	if len(blocks) != 3 {
		t.Fatalf("two open calls and one finished one produced %d blocks, want three", len(blocks))
	}
	var open, finished *contract.Block
	for _, b := range blocks {
		switch {
		case b.ResultKnown:
			finished = b
		case strings.Contains(b.Text, "go build"):
			open = b
		}
	}
	if finished == nil {
		t.Fatal("the finished call never reached the interface side")
	}
	if finished.CallRef != "call_test" || !strings.Contains(finished.Text, "go test") {
		t.Errorf("the finished block speaks of another call: CallRef=%q text=%q", finished.CallRef, finished.Text)
	}
	if finished.ResultText != "ok  github.com/brom/pibot" || finished.ResultDurationMS != 140 {
		t.Errorf("the finished block does not carry what the call returned: %+v", finished)
	}
	if open == nil {
		t.Fatal("the call that is still running lost its block")
	}
	if open.ResultKnown || strings.Contains(open.Text, "github.com/brom/pibot") {
		t.Errorf("the still-running call was given another call's report: %+v", open)
	}
}

// TestSummaryLevelStillCollapsesTheCalls: the levels stay where the reader left them. What changed under
// the full level is what one call's block carries, not whether the summary level lists calls at all.
func TestSummaryLevelStillCollapsesTheCalls(t *testing.T) {
	blocks := collectToolBlocks(t, DetailSummary, func(s *Session) {
		s.feedHarnessEvent(startCallEvent("call_a", "bash", map[string]any{"command": "go test ./..."}))
		s.feedHarnessEvent(endCallEvent("call_a", "bash", "ok", false, 7))
	})
	if len(blocks) != 0 {
		t.Fatalf("the summary level began emitting one block per call: %+v", blocks)
	}
}

// TestOffLevelCarriesNoCallAtAll: the same rule from the other side.
func TestOffLevelCarriesNoCallAtAll(t *testing.T) {
	blocks := collectToolBlocks(t, DetailOff, func(s *Session) {
		s.feedHarnessEvent(startCallEvent("call_a", "bash", map[string]any{"command": "go test ./..."}))
	})
	if len(blocks) != 0 {
		t.Fatalf("the off level emitted %d blocks", len(blocks))
	}
}

// TestTheJournalNamesBothHalvesOfACall is the reader's row 6.1 made checkable without him. The live run
// of 2026-11-10 journalled `kind=tool_call len=367 first="bash"` for a call whose block carried 4 552
// bytes of result as well, and there was nothing in that line saying so: the arguments ride on
// Block.Text and what came back rides beside it on Block.ResultText, so a line measuring Text alone
// reports half the block and stays silent about the other half.
func TestTheJournalNamesBothHalvesOfACall(t *testing.T) {
	logged := captureLog(t)
	collectToolBlocks(t, DetailFull, func(s *Session) {
		s.feedHarnessEvent(startCallEvent("call_journal", "bash", map[string]any{"command": "echo one"}))
		s.feedHarnessEvent(endCallEvent("call_journal", "bash", "one\n", false, 7))
	})

	var openLine, closedLine string
	for _, line := range strings.Split(logged.String(), "\n") {
		if !strings.Contains(line, "kind=tool_call") {
			continue
		}
		if strings.Contains(line, "call=open") {
			openLine = line
		}
		if strings.Contains(line, "call=returned") {
			closedLine = line
		}
	}
	if openLine == "" {
		t.Fatalf("the journal never said a call opened; the journal said:\n%s", logged.String())
	}
	if !strings.Contains(openLine, "result_rune=0") || !strings.Contains(openLine, "args_rune=23") {
		t.Errorf("the open call's line does not name its arguments and the absence of a result: %q", openLine)
	}
	if closedLine == "" {
		t.Fatalf("the journal never said a call came back; the journal said:\n%s", logged.String())
	}
	for _, want := range []string{"call=returned", "args_rune=23", "result_rune=4", "ms=7"} {
		if !strings.Contains(closedLine, want) {
			t.Errorf("the finished call's journal line does not carry %q: %q", want, closedLine)
		}
	}
}
