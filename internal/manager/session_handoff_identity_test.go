package manager

// Row 2.4 of the-self-restart-wake-up-opens-its-session. Measured live on 2026-11-20
// (openspec/changes/the-self-restart-wake-up-opens-its-session/research-session-identity-2026-11-20.md): the
// answered hand-off of 14:34:50Z left the conversation bound to the record that carried the order
// (2026-11-20T08-05-26-028Z_01a1f7fd-...jsonl) while the reader was told «the run ordered to continue this
// work in a new session». Which record a successor reads is a fact the centre measures; saying it wrongly is
// not a wording choice, so the fact is now named and the two answers get two sentences.

import (
	"testing"

	"github.com/brom/pibot/internal/agent"
	agentpi "github.com/brom/pibot/internal/agent/pi"
	"github.com/brom/pibot/internal/contract"
)

// The live shape, written as a fixture: the host raised for the successor answers with the record that
// carried the order.
func TestAnAnsweredHandOffNamesTheRecordItsSuccessorWorksIn(t *testing.T) {
	dir := t.TempDir()
	ordering := writeHandoffRecord(t, dir,
		`{"type":"session","id":"a1","timestamp":"2026-11-20T08:00:00.000Z"}`,
		handoffAssistantLine,
		handoffOrderLine,
	)
	m, _ := aWarmedManager(t, map[int64]map[string]string{7: rememberedChat(dir, ordering)})
	m.SetSessionRecords(agentpi.SessionStore{Dir: dir})
	fake := newFakeAgent(m, contract.ConversationIDFromInt64(7))
	fake.session = agent.SessionMeta{Ref: agent.SessionRef(ordering)}
	fake.answer = startedRun()

	out := make(chan contract.Event, 16)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	m.driveSessionHandoff(7)

	if fake.revives != 1 {
		t.Fatalf("the act on one order raised %d fresh processes, want one", fake.revives)
	}
	block := waitReportKind(t, out, contract.ReportSessionHandoffContinued,
		"an answered hand-off whose successor reads the ordering record")
	if block.Report.Detail != ordering {
		t.Fatalf("the report names %q as the record the successor works in, want %q", block.Report.Detail, ordering)
	}
	if m.LastSession(7) != ordering {
		t.Fatalf("the conversation is bound to %q, want the ordering record %q", m.LastSession(7), ordering)
	}
}

// The decision the reader is told about, named apart from the plumbing that carries it.
func TestHandoffSuccessorKindSeparatesTheTwoAnswers(t *testing.T) {
	ordering := "/store/ordering-record.jsonl"
	if kind := handoffSuccessorKind("/store/fresh-record.jsonl", ordering); kind != contract.ReportSessionHandoffOpened {
		t.Fatalf("a successor working in another record was reported as %v, want %v", kind, contract.ReportSessionHandoffOpened)
	}
	if kind := handoffSuccessorKind(ordering, ordering); kind != contract.ReportSessionHandoffContinued {
		t.Fatalf("a successor reading the record that ordered it was reported as %v, want %v", kind, contract.ReportSessionHandoffContinued)
	}
}
