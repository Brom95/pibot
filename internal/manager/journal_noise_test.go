package manager

// The journal had become the stream.
//
// Measured over 12:00-13:00 on 2026-11-06: 38 448 lines, 3.1 MB, one hour of ordinary work. Two of them belong to
// every signal the agent sent, because the bus fan-out and the handler each wrote a record - the fan-out one with an
// empty kind=, which is how it reads as a field the adapter never fills. And 18 614 of the 18 912 signals in that hour
// were streamed deltas: a record for every fragment of a block, twice, naming nothing a reader could act on.
//
// What changed has to be findable in the journal without grepping 38 448 lines of progress first.
//
// Since row 16.1 of layered-module-architecture the centre is handed notices rather than the harness's own event
// names, so the record names a notice in this project's words and, for a report, which report it was. The pair of
// records an operator reads to show a compaction was waited out is `report=context_compacting` and
// `report=context_compacted` - the same two moments the raw event names pointed at, named in the vocabulary that
// survives a second harness wired in beside pi.

import (
	"context"
	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
	"strings"
	"testing"
)

// countJournalLines counts the records naming this session's agent notices, the ones the hour was full of.
func countJournalLines(logged *lockedBuffer, want string) int {
	n := 0
	for _, line := range strings.Split(logged.String(), "\n") {
		if strings.Contains(line, want) {
			n++
		}
	}
	return n
}

func quietSession(conv contract.ConversationID) *Session {
	m := NewManager("", nil, "", 2)
	return &Session{ConvID: conv, Dir: "/tmp", Status: "running", Manager: m, ctx: context.Background()}
}

// TestAStreamedDeltaIsNotAJournalRecord keeps the stream out of the journal: a block still being written changes
// nothing, and the reader is watching it arrive in the chat anyway. A closed piece of working text is a notice, and
// even that is progress inside a run rather than a change of it.
func TestAStreamedDeltaIsNotAJournalRecord(t *testing.T) {
	logged := captureLog(t)
	s := quietSession(convOf(71))

	s.feedHarnessEvent(map[string]any{"type": "message_update"})
	s.feedHarnessEvent(map[string]any{"type": "tool_execution_update"})
	s.feedNotice(agent.Notice{Kind: agent.NoticeWords, Block: &contract.Block{Kind: contract.BlockAnswer, Text: "a closed piece"}})

	if n := countJournalLines(logged, "agent notice chat=71"); n != 0 {
		t.Fatalf("a streamed piece of the agent's text wrote %d journal record(s); progress is not a signal and the reader sees it in the chat.\nlogged: %s", n, logged.String())
	}
}

// TestACompactionBoundaryIsAJournalRecord is the other side of the same rule, and the side this change
// added: both ends of one compaction change what a run is — the reader is told the context is being
// narrowed, and told how it ended — so both are records, not stream. The closing field observation of
// `the-bridge-waits-out-a-compaction` reads exactly these two lines out of the journal, so a future
// quieting pass that dropped them would silently take away the evidence that a compaction was waited out
// rather than recycled over.
func TestACompactionBoundaryIsAJournalRecord(t *testing.T) {
	logged := captureLog(t)
	s := quietSession(convOf(70))

	s.feedHarnessEvent(map[string]any{"type": "compaction_start", "reason": "threshold"})
	s.feedHarnessEvent(map[string]any{"type": "compaction_end", "reason": "threshold", "aborted": false, "result": map[string]any{"summary": "s"}})

	if n := countJournalLines(logged, "agent notice chat=70"); n != 2 {
		t.Fatalf("the two ends of one compaction wrote %d journal record(s), want two: an operator tracing a wait needs both boundaries.\nlogged: %s", n, logged.String())
	}
	out := logged.String()
	for _, want := range []string{"report=context_compacting", "report=context_compacted"} {
		if !strings.Contains(out, want) {
			t.Fatalf("the journal does not name %s, so the record cannot say where the wait began and ended.\nlogged: %s", want, out)
		}
	}
}

// TestABusNoticeEntersTheJournalOnce is the duplicate: the same signal reached the journal from the bus fan-out and from
// the handler, which is half of the 38 448 lines. One record per signal, whichever door it came through.
func TestABusNoticeEntersTheJournalOnce(t *testing.T) {
	logged := captureLog(t)
	s := quietSession(convOf(72))

	events := make(chan AgentEvent, 4)
	events <- AgentEvent{Notice: agent.Notice{Kind: agent.NoticeSettled}}
	events <- AgentEvent{Notice: agent.Notice{Kind: agent.NoticeWords, Block: &contract.Block{Kind: contract.BlockAnswer, Text: "a closed piece"}}}
	close(events)
	s.drainAgentBus(events)

	if n := countJournalLines(logged, "agent notice chat=72"); n != 1 {
		t.Fatalf("one signal entering through the bus wrote %d journal records; a signal gets one.\nlogged: %s", n, logged.String())
	}
}

// TestARunBlockIsNamedAndNotPrinted keeps the journal out of the reader's own words: the block the chat renders is
// dumped here in full today, thinking text and all, which is how a 67-line hour cost 30 KB and buried the kind.
func TestARunBlockIsNamedAndNotPrinted(t *testing.T) {
	logged := captureLog(t)
	m := NewManager("", nil, "", 2)
	text := "first line of the thinking\n" + strings.Repeat("w", 200) + "\nsecond line of the thinking"

	m.EmitRunBlock(convOf(74), "1", &contract.Block{Kind: contract.BlockThinking, Text: text}, contract.TraceID("upd1"))

	out := logged.String()
	if strings.Contains(out, "second line of the thinking") {
		t.Fatalf("the run_block record carried the block across more than one journal line.\nlogged: %s", out)
	}
	if strings.Contains(out, strings.Repeat("w", 200)) {
		t.Fatalf("the run_block record printed the block body the chat already renders.\nlogged: %s", out)
	}
	for _, want := range []string{"thinking", "len=", "first line of the thinking"} {
		if !strings.Contains(out, want) {
			t.Fatalf("the run_block record did not name %q, so the journal cannot say what the block was.\nlogged: %s", want, out)
		}
	}
}
