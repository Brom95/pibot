package pi

// The journal had become the stream.
//
// Measured over 12:00-13:00 on 2026-11-06: 38 448 lines, 3.1 MB, one hour of ordinary work. Two of them belong to
// every event the agent sends, because the bus fan-out and the handler each wrote a record - the fan-out one with an
// empty kind=, which is how it reads as a field the adapter never fills. And 18 614 of the 18 912 events in that hour
// are message_update: a record for every streamed delta, twice, naming nothing a reader could act on.
//
// What changed has to be findable in the journal without grepping 38 448 lines of progress first.

import (
	"bytes"
	"context"
	"log"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// captureJournal sends the log elsewhere for the length of a test, since the journal this change is about is the
// process' own log output.
func captureJournal(t *testing.T) *bytes.Buffer {
	t.Helper()
	var logged bytes.Buffer
	out := log.Writer()
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(out) })
	return &logged
}

// countJournalLines counts the records naming this session's agent events, the ones the hour was full of.
func countJournalLines(logged *bytes.Buffer, want string) int {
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

// TestAStreamedDeltaIsNotAJournalRecord keeps the stream out of the journal: partial output of a message or of a tool
// argument changes nothing, and the reader is watching it arrive in the chat anyway.
func TestAStreamedDeltaIsNotAJournalRecord(t *testing.T) {
	logged := captureJournal(t)
	s := quietSession(convOf(71))

	s.handleEvent(map[string]any{"type": "message_update"})
	s.handleEvent(map[string]any{"type": "tool_execution_update"})

	if n := countJournalLines(logged, "agent event chat=71"); n != 0 {
		t.Fatalf("a streamed delta wrote %d journal record(s); progress is not a signal and the reader sees it in the chat.\nlogged: %s", n, logged.String())
	}
}

// TestACompactionBoundaryIsAJournalRecord is the other side of the same rule, and the side this change
// added: both ends of one compaction change what a run is — the reader is told the context is being
// narrowed, and told how it ended — so both are records, not stream. The closing field observation of
// `the-bridge-waits-out-a-compaction` reads exactly these two lines out of the journal, so a future
// quieting pass that dropped them would silently take away the evidence that a compaction was waited out
// rather than recycled over.
func TestACompactionBoundaryIsAJournalRecord(t *testing.T) {
	logged := captureJournal(t)
	s := quietSession(convOf(70))

	s.handleEvent(map[string]any{"type": "compaction_start", "reason": "threshold"})
	s.handleEvent(map[string]any{"type": "compaction_end", "reason": "threshold", "aborted": false, "result": map[string]any{"summary": "s"}})

	if n := countJournalLines(logged, "agent event chat=70"); n != 2 {
		t.Fatalf("the two ends of one compaction wrote %d journal record(s), want two: an operator tracing a wait needs both boundaries.\nlogged: %s", n, logged.String())
	}
	out := logged.String()
	for _, want := range []string{`type="compaction_start"`, `type="compaction_end"`} {
		if !strings.Contains(out, want) {
			t.Fatalf("the journal does not name %s, so the record cannot say where the wait began and ended.\nlogged: %s", want, out)
		}
	}
}

// TestABusEventEntersTheJournalOnce is the duplicate: the same event reached the journal from the bus fan-out and from
// the handler, which is half of the 38 448 lines. One record per signal, whichever door it came through.
func TestABusEventEntersTheJournalOnce(t *testing.T) {
	logged := captureJournal(t)
	s := quietSession(convOf(72))

	events := make(chan AgentEvent, 4)
	events <- AgentEvent{Raw: map[string]any{"type": "agent_settled"}}
	events <- AgentEvent{Raw: map[string]any{"type": "message_update"}}
	close(events)
	s.drainAgentBus(events)

	if n := countJournalLines(logged, "agent event chat=72"); n != 1 {
		t.Fatalf("one signal entering through the bus wrote %d journal records; a signal gets one.\nlogged: %s", n, logged.String())
	}
}

// TestTheAgentEventSwitchRestoresTheStream keeps the switch honest: an operator who asks for the events gets every one
// of them, including the deltas this change silences.
func TestTheAgentEventSwitchRestoresTheStream(t *testing.T) {
	logged := captureJournal(t)
	restored := agentEventsLogged
	agentEventsLogged = true
	t.Cleanup(func() { agentEventsLogged = restored })

	s := quietSession(convOf(73))
	s.handleEvent(map[string]any{"type": "message_update"})

	if n := countJournalLines(logged, "agent event chat=73"); n != 1 {
		t.Fatalf("with the agent-event switch on, a streamed delta wrote %d records; the switch is the operator's way back to the stream.\nlogged: %s", n, logged.String())
	}
}

// TestARunBlockIsNamedAndNotPrinted keeps the journal out of the reader's own words: the block the chat renders is
// dumped here in full today, thinking text and all, which is how a 67-line hour cost 30 KB and buried the kind.
func TestARunBlockIsNamedAndNotPrinted(t *testing.T) {
	logged := captureJournal(t)
	m := NewManager("", nil, "", 2)
	text := "первая строка размышлений\n" + strings.Repeat("в", 200) + "\nвторая строка размышлений"

	m.EmitRunBlock(convOf(74), "1", &contract.Block{Kind: contract.BlockThinking, Text: text}, contract.TraceID("upd1"))

	out := logged.String()
	if strings.Contains(out, "вторая строка размышлений") {
		t.Fatalf("the run_block record carried the block across more than one journal line.\nlogged: %s", out)
	}
	if strings.Contains(out, strings.Repeat("в", 200)) {
		t.Fatalf("the run_block record printed the block body the chat already renders.\nlogged: %s", out)
	}
	for _, want := range []string{"thinking", "len=", "первая строка размышлений"} {
		if !strings.Contains(out, want) {
			t.Fatalf("the run_block record did not name %q, so the journal cannot say what the block was.\nlogged: %s", want, out)
		}
	}
}

// TestTheJournalNoiseSwitchIsReadFromTheEnvironment keeps the switch a real switch: one environment name, read once.
func TestTheJournalNoiseSwitchIsReadFromTheEnvironment(t *testing.T) {
	t.Setenv("PIBOT_LOG_AGENT_EVENTS", "1")
	if !agentEventsLoggedFromEnv() {
		t.Fatalf("PIBOT_LOG_AGENT_EVENTS=1 did not ask for the stream, so the operator has no way back to it")
	}
	t.Setenv("PIBOT_LOG_AGENT_EVENTS", "")
	if agentEventsLoggedFromEnv() {
		t.Fatalf("an empty switch asked for the stream, so the stream is back by default")
	}
}
