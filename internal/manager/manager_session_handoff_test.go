package manager

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/agent"
	agentpi "github.com/brom/pibot/internal/agent/pi"
	"github.com/brom/pibot/internal/contract"
)

// Row 4.2 of bridge-doors-and-session-handoff: a run that placed an order for its own next session is answered
// by the centre ending that conversation's host and raising a fresh process, with the conversation left bound to
// the session that is new. Red first this file does not build - the act is not on the centre, so neither the
// revive nor the prompt happens.

// handoffOrderLine is the record entry the bridge unit of the agent's extension surface appends at agent_end
// (row 3.2), spelled the way docs/session-format.md spells a custom entry.
const handoffSessionLine = `{"type":"session","id":"a1","timestamp":"2026-11-20T08:00:00.000Z"}`

const handoffOrderLine = `{"type":"custom","id":"m2n3o4p5","parentId":"f7g8h9i0","timestamp":"2026-11-20T12:04:00.000Z","customType":"pibot:session-handoff","data":{"command":"Check what the previous session committed and report what is still unverified.","reason":"the change is worked in more than one session","at":1763639040000}}`

const handoffAssistantLine = `{"type":"message","id":"f7g8h9i0","parentId":"a1","timestamp":"2026-11-20T08:59:00.000Z","message":{"role":"assistant","stopReason":"end_turn","content":[{"type":"text","text":"done"}]}}`

func writeHandoffRecord(t *testing.T, dir string, lines ...string) string {
	t.Helper()
	path := filepath.Join(dir, "ordering-record.jsonl")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatalf("write the record under test: %v", err)
	}
	return path
}

func TestTheCentreEndsTheHostAndRaisesAFreshProcessForAnOrderTheRunPlaced(t *testing.T) {
	ctx := context.Background()
	_ = ctx
	dir := t.TempDir()
	ordering := writeHandoffRecord(t, dir, `{"type":"session","id":"a1","timestamp":"2026-11-20T08:00:00.000Z"}`, handoffAssistantLine, handoffOrderLine)
	m, _ := aWarmedManager(t, map[int64]map[string]string{7: rememberedChat(dir, ordering)})
	m.SetSessionRecords(agentpi.SessionStore{Dir: dir})
	fake := newFakeAgent(m, contract.ConversationIDFromInt64(7))
	// The fresh host reports a session of its own, which is what the conversation must end up bound to.
	fake.session = agent.SessionMeta{Ref: agent.SessionRef(filepath.Join(dir, "fresh-record.jsonl"))}
	fake.answer = startedRun()
	m.driveSessionHandoff(7)

	if fake.revives != 1 {
		t.Fatalf("the act on one order raised %d fresh processes, want one: %+v", fake.revives, fake.revived)
	}
	if len(fake.prompts) != 1 || fake.prompts[0].Text != "Check what the previous session committed and report what is still unverified." {
		t.Fatalf("the ordered command did not reach the fresh process as a prompt: %+v", fake.prompts)
	}
	if got := m.LastSession(7); got != string(fake.session.Ref) {
		t.Fatalf("after the act the conversation is bound to %q, want the session the fresh process raised (%q); the ordering record was %q", got, fake.session.Ref, ordering)
	}
}

// Row 4.4 of bridge-doors-and-session-handoff: one order ends one host, and a chain of orders stands under a
// window the refusal names. The window and the clock are arguments of the act, so these cases move a clock rather
// than sleep, and the window is the one PIBOT_HANDOFF_WINDOW_MS names for the running centre.

func TestTheSuccessorOfAnOrderIsAskedForASessionOfItsOwnBeforeTheOrderedPromptArrives(t *testing.T) {
	logs := captureLog(t)
	dir := t.TempDir()
	ordering := writeHandoffRecord(t, dir, handoffSessionLine, handoffAssistantLine, handoffOrderLine)
	m, _ := aWarmedManager(t, map[int64]map[string]string{11: rememberedChat(dir, ordering)})
	m.SetSessionRecords(agentpi.SessionStore{Dir: dir})
	fake := newFakeAgent(m, contract.ConversationIDFromInt64(11))
	fake.session = agent.SessionMeta{Ref: agent.SessionRef(filepath.Join(dir, "fresh-record.jsonl"))}
	fake.answer = startedRun()

	m.driveSessionHandoff(11)

	if fake.revives != 1 {
		t.Fatalf("the act raised %d fresh processes, want one: %+v", fake.revives, fake.revived)
	}
	if len(fake.freshSessions) != 1 {
		t.Fatalf("the fresh host was asked for a session of its own %d times, want one: revives=%d prompts=%d. Today the successor works in the record that ordered it.\nlogs:\n%s", len(fake.freshSessions), fake.revives, len(fake.prompts), logs.String())
	}
	if fake.freshSessions[0].parent != ordering {
		t.Fatalf("the ask named %q as the parent session, want the record that ordered the hand-off (%q)", fake.freshSessions[0].parent, ordering)
	}
	if fake.freshSessions[0].promptsBefore != 0 {
		t.Fatalf("the ask for a new session came after %d prompt(s) had been sent, want it before the ordered prompt reaches the fresh process", fake.freshSessions[0].promptsBefore)
	}
}

func TestASuccessorThatOpenedItsOwnRecordIsBoundToItAndReportedByName(t *testing.T) {
	logs := captureLog(t)
	dir := t.TempDir()
	ordering := writeHandoffRecord(t, dir, handoffSessionLine, handoffAssistantLine, handoffOrderLine)
	fresh := filepath.Join(dir, "successor-record.jsonl")
	m, _ := aWarmedManager(t, map[int64]map[string]string{12: rememberedChat(dir, ordering)})
	m.SetSessionRecords(agentpi.SessionStore{Dir: dir})
	fake := newFakeAgent(m, contract.ConversationIDFromInt64(12))
	// The host comes up reading the record that ordered the hand-off - the fact measured live on 2026-11-20 -
	// and moves to a record of its own only once it is asked for one.
	fake.session = agent.SessionMeta{Ref: agent.SessionRef(ordering)}
	fake.freshRecord = fresh
	fake.answer = startedRun()

	m.driveSessionHandoff(12)

	if got := m.LastSession(12); got != fresh {
		t.Fatalf("after the act the conversation is bound to %q, want the record the fresh process opened (%q); the ordering record was %q\nlogs:\n%s", got, fresh, ordering, logs.String())
	}
	if countLines(logs, "the successor works in "+fresh+" rather than in the record that ordered it") == 0 {
		t.Fatalf("the journal does not name the two records apart: %s -> %s\nlogs:\n%s", fresh, ordering, logs.String())
	}
	if countLines(logs, "session_handoff_continued") != 0 {
		t.Fatalf("a successor working in a record of its own was reported as a continuation:\n%s", logs.String())
	}
}

// noFreshAskHarness is a harness that raises, lets go of and revives a conversation and answers nothing
// about opening a session of its own - the shape of an older harness, or of a fresh process that cannot
// be asked. It delegates on purpose rather than embedding: embedding would promote the method it must not
// have.
type noFreshAskHarness struct{ inner agent.HarnessLauncher }

func (h noFreshAskHarness) Raise(ctx context.Context, conv contract.ConversationID, dir string, notices agent.RunNotices, asks agent.DialogHost) error {
	return h.inner.Raise(ctx, conv, dir, notices, asks)
}

func (h noFreshAskHarness) Release(ctx context.Context, conv contract.ConversationID) error {
	return h.inner.Release(ctx, conv)
}

func (h noFreshAskHarness) Revive(ctx context.Context, conv contract.ConversationID) error {
	return h.inner.Revive(ctx, conv)
}

func TestTheAskForAFreshSessionIsMadeToAProcessTheCentreRaisedAfterTheOneItReplaced(t *testing.T) {
	logs := captureLog(t)
	dir := t.TempDir()
	ordering := writeHandoffRecord(t, dir, handoffSessionLine, handoffAssistantLine, handoffOrderLine)
	fresh := filepath.Join(dir, "successor-record.jsonl")
	m, _ := aWarmedManager(t, map[int64]map[string]string{15: rememberedChat(dir, ordering)})
	m.SetSessionRecords(agentpi.SessionStore{Dir: dir})
	fake := newFakeAgent(m, contract.ConversationIDFromInt64(15))
	fake.session = agent.SessionMeta{Ref: agent.SessionRef(ordering)}
	fake.freshRecord = fresh
	// The live shape of the act measured in chat 123456789: the replacement left the conversation with no
	// standing process, and the fresh one was raised only at the ordered prompt.
	fake.goneAtAsk = true
	fake.answer = startedRun()

	m.driveSessionHandoff(15)

	if countLines(logs, "the fresh process refused to open a session of its own") != 0 {
		t.Fatalf("the ask was made to a process that did not stand, and the centre raised none first:\n%s", logs.String())
	}
	if countLines(logs, "the fresh process was asked for a session of its own, with "+ordering+" named as its parent") == 0 {
		t.Fatalf("no ask reached a standing process:\n%s", logs.String())
	}
	if len(fake.freshSessions) != 1 || fake.freshSessions[0].promptsBefore != 0 {
		t.Fatalf("the standing process was asked %d times: %+v", len(fake.freshSessions), fake.freshSessions)
	}
	if got := m.LastSession(15); got != fresh {
		t.Fatalf("the conversation is bound to %q, want the record the process opened (%q)\nlogs:\n%s", got, fresh, logs.String())
	}
}

func TestAHostThatRefusesTheNewSessionAskStillGetsTheOrderAndSaysItContinued(t *testing.T) {
	logs := captureLog(t)
	dir := t.TempDir()
	ordering := writeHandoffRecord(t, dir, handoffSessionLine, handoffAssistantLine, handoffOrderLine)
	m, _ := aWarmedManager(t, map[int64]map[string]string{13: rememberedChat(dir, ordering)})
	m.SetSessionRecords(agentpi.SessionStore{Dir: dir})
	fake := newFakeAgent(m, contract.ConversationIDFromInt64(13))
	fake.session = agent.SessionMeta{Ref: agent.SessionRef(ordering)}
	fake.openFreshErr = errors.New("unknown command new_session")
	fake.answer = startedRun()

	m.handOffOrder(13, time.Hour, time.UnixMilli(1763639040000))
	m.handOffOrder(13, time.Hour, time.UnixMilli(1763639040000).Add(3*time.Second))

	if countLines(logs, "refused to open a session of its own") == 0 {
		t.Fatalf("the refusal of the new-session ask was not said out loud:\n%s", logs.String())
	}
	if len(fake.prompts) != 1 {
		t.Fatalf("the ordered command reached the fresh process %d times after a refusal, want once: %+v", len(fake.prompts), fake.prompts)
	}
	if countLines(logs, "the successor works in the same record that ordered it: "+ordering) == 0 {
		t.Fatalf("a refused ask left the successor unnamed, so the reader cannot tell which record it reads:\n%s", logs.String())
	}
	if fake.revives != 1 {
		t.Fatalf("one order ended %d hosts after the refusal, want one\n%s", fake.revives, logs.String())
	}
}

func TestAHarnessThatAnswersNoNewSessionAskSaysSoBeforeItHandsTheOrder(t *testing.T) {
	logs := captureLog(t)
	dir := t.TempDir()
	ordering := writeHandoffRecord(t, dir, handoffSessionLine, handoffAssistantLine, handoffOrderLine)
	m, _ := aWarmedManager(t, map[int64]map[string]string{14: rememberedChat(dir, ordering)})
	m.SetSessionRecords(agentpi.SessionStore{Dir: dir})
	fake := newFakeAgent(m, contract.ConversationIDFromInt64(14))
	fake.session = agent.SessionMeta{Ref: agent.SessionRef(ordering)}
	fake.answer = startedRun()
	m.harness = noFreshAskHarness{inner: m.harness}

	m.driveSessionHandoff(14)

	if countLines(logs, "this harness answers no ask for a session of its own") == 0 {
		t.Fatalf("a harness with no new-session ask was not named: the centre would guess which record the successor reads\n%s", logs.String())
	}
	if len(fake.prompts) != 1 || fake.prompts[0].Text != "Check what the previous session committed and report what is still unverified." {
		t.Fatalf("the ordered command did not reach the fresh process: %+v", fake.prompts)
	}
	if countLines(logs, "the successor works in the same record that ordered it: "+ordering) == 0 {
		t.Fatalf("the continuation was not said as the fact it is:\n%s", logs.String())
	}
	if len(fake.freshSessions) != 0 {
		t.Fatalf("a harness without the capability was asked anyway: %+v", fake.freshSessions)
	}
}

func TestOneOrderEndsOneHostEvenWhenTheSameEntryIsReadTwice(t *testing.T) {
	logs := captureLog(t)
	dir := t.TempDir()
	ordering := writeHandoffRecord(t, dir, handoffSessionLine, handoffAssistantLine, handoffOrderLine)
	m, _ := aWarmedManager(t, map[int64]map[string]string{9: rememberedChat(dir, ordering)})
	m.SetSessionRecords(agentpi.SessionStore{Dir: dir})
	fake := newFakeAgent(m, contract.ConversationIDFromInt64(9))
	// The fresh host reports no session of its own, so the binding stays on the record that ordered the hand-off -
	// the case row 4.2 left named. Without the spend riding the overlay, a later drive reads the same entry and
	// ends a second host for one order.
	fake.session = agent.SessionMeta{}
	fake.answer = startedRun()

	m.handOffOrder(9, time.Hour, time.UnixMilli(1763639040000))
	m.handOffOrder(9, time.Hour, time.UnixMilli(1763639040000).Add(5*time.Second))

	if fake.revives != 1 {
		t.Fatalf("one order ended %d hosts, want one: revives=%v prompts=%d", fake.revives, fake.revived, len(fake.prompts))
	}
	if countLines(logs, "the order of this entry was answered already") == 0 {
		t.Fatalf("the second reading of one order was accepted without saying it was already answered:\n%s", logs.String())
	}
}

func TestAnOrderInsideAStandingHandOffWindowIsRefusedNamingTheWindowItsAgeAndTheControl(t *testing.T) {
	logs := captureLog(t)
	dir := t.TempDir()
	first := writeHandoffRecord(t, dir, handoffSessionLine, handoffAssistantLine, handoffOrderLine)
	m, _ := aWarmedManager(t, map[int64]map[string]string{10: rememberedChat(dir, first)})
	m.SetSessionRecords(agentpi.SessionStore{Dir: dir})
	conv := contract.ConversationIDFromInt64(10)
	fake := newFakeAgent(m, conv)
	fake.answer = startedRun()

	window := 15 * time.Minute
	start := time.UnixMilli(1763639040000)
	// The first order is answered, and the conversation moves to the session the fresh host reports.
	fake.session = agent.SessionMeta{Ref: agent.SessionRef(filepath.Join(dir, "second-record.jsonl"))}
	m.handOffOrder(10, window, start)
	if fake.revives != 1 {
		t.Fatalf("the first order did not end one host: revives=%d", fake.revives)
	}

	// A second order stands in the record of that fresh session: a chain. It arrives well inside the window the
	// first act opened, and a chain of sessions each ordering the next is what the window is for.
	chain := filepath.Join(dir, "chain-record.jsonl")
	if err := os.WriteFile(chain, []byte(strings.Join([]string{
		handoffSessionLine,
		handoffAssistantLine,
		`{"type":"custom","id":"chain-order-2","parentId":"f7g8h9i0","timestamp":"2026-11-20T12:05:00.000Z","customType":"pibot:session-handoff","data":{"command":"Carry the unfinished review into the next session.","at":1763639100000}}`,
	}, "\n")+"\n"), 0o600); err != nil {
		t.Fatalf("write the chained order: %v", err)
	}
	fake.session = agent.SessionMeta{Ref: agent.SessionRef(chain)}
	m.captureSession(context.Background(), 10)

	m.handOffOrder(10, window, start.Add(30*time.Second))
	if fake.revives != 1 || len(fake.prompts) != 1 {
		t.Fatalf("an order inside the standing window opened another session: revives=%d prompts=%d", fake.revives, len(fake.prompts))
	}
	journal := logs.String()
	if countLines(logs, "the chain is stopped") == 0 {
		t.Fatalf("the refusal did not say the chain is stopped:\n%s", journal)
	}
	for _, want := range []string{"15m0s", "30s", "pibot.service"} {
		if !strings.Contains(journal, want) {
			t.Fatalf("the refusal does not name %q - the window, its age and the control are what the reader can act on:\n%s", want, journal)
		}
	}

	// Out of the window the next order is answered on its own terms.
	m.handOffOrder(10, window, start.Add(16*time.Minute))
	if fake.revives != 2 {
		t.Fatalf("an order past the window was still refused: revives=%d journal:\n%s", fake.revives, journal)
	}
}

// Row 4.5 of bridge-doors-and-session-handoff: a bridge that died between the order and the act does not take the
// order with it. The order stands in the record the agent keeps, and the centre that comes after reads the record
// before any memory of its own - the way the self-restart wake-up debt is read from its file (oweFromTheWakeFile).
// The entry id already spent is what keeps that reading from opening a second session for an order some bridge
// already carried out.

// Row 5.1 of bridge-doors-and-session-handoff: the centre says what became of an order, in two kinds of its own -
// the session it opened, and the order it refused. The centre spells no sentence: it names the fact and the numbers
// (the age a refusal stands inside), and the interface words it. Red first this file does not build, because neither
// kind exists in the contract vocabulary yet.
func waitReportKind(t *testing.T, out <-chan contract.Event, kind contract.ReportKind, what string) *contract.Block {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		select {
		case ev := <-out:
			if ev.Kind == contract.AgentReport && ev.Block != nil && ev.Block.Report.Kind == kind {
				return ev.Block
			}
		case <-deadline:
			t.Fatalf("the conversation was never told %s (report kind %s)", what, kind)
			return nil
		}
	}
}

func TestTheCentreReportsTheSessionItOpenedAndTheOrderItRefused(t *testing.T) {
	dir := t.TempDir()
	ordering := writeHandoffRecord(t, dir, handoffSessionLine, handoffAssistantLine, handoffOrderLine)
	m, _ := aWarmedManager(t, map[int64]map[string]string{12: rememberedChat(dir, ordering)})
	m.SetSessionRecords(agentpi.SessionStore{Dir: dir})
	out := make(chan contract.Event, 32)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)
	fake := newFakeAgent(m, contract.ConversationIDFromInt64(12))
	fake.session = agent.SessionMeta{Ref: agent.SessionRef(filepath.Join(dir, "fresh-record.jsonl"))}
	fake.answer = startedRun()

	start := time.UnixMilli(1763639040000)
	window := 15 * time.Minute
	m.handOffOrder(12, window, start)
	opened := waitReportKind(t, out, contract.ReportSessionHandoffOpened, "the session its own run ordered")
	if opened == nil || opened.Report.Kind != contract.ReportSessionHandoffOpened {
		t.Fatalf("the report that reached the door carries no report: %+v", opened)
	}

	// A chained order read inside the window the first act opened is refused, and the refusal is a fact of its own
	// at the door: the centre names the window it stands inside, and the interface words the age.
	chain := filepath.Join(dir, "chained-record.jsonl")
	if err := os.WriteFile(chain, []byte(strings.Join([]string{
		handoffSessionLine,
		handoffAssistantLine,
		`{"type":"custom","id":"chain-order-3","parentId":"f7g8h9i0","timestamp":"2026-11-20T12:06:00.000Z","customType":"pibot:session-handoff","data":{"command":"Carry the unfinished review into the next session.","at":1763639160000}}`,
	}, "\n")+"\n"), 0o600); err != nil {
		t.Fatalf("write the chained order: %v", err)
	}
	fake.session = agent.SessionMeta{Ref: agent.SessionRef(chain)}
	m.captureSession(context.Background(), 12)
	m.handOffOrder(12, window, start.Add(40*time.Second))
	refused := waitReportKind(t, out, contract.ReportSessionHandoffRefused, "the order it refused as standing inside the window")
	if refused == nil || refused.Report.Kind != contract.ReportSessionHandoffRefused {
		t.Fatalf("the refusal reached the door without a report: %+v", refused)
	}
	if refused.Report.Elapsed <= 0 || refused.Report.Elapsed > 40*time.Second {
		t.Fatalf("the refusal does not carry the age of the act it stands inside: %+v", refused.Report)
	}
}

func TestAFreshCentreOverTheSameStoreCarriesOutAnOrderLeftStanding(t *testing.T) {
	logs := captureLog(t)
	dir := t.TempDir()
	store := filepath.Join(t.TempDir(), "state.json")
	ordering := writeHandoffRecord(t, dir, handoffSessionLine, handoffAssistantLine, handoffOrderLine)

	// The bridge that saw the order: the chat is bound to the record that carries it, the document is written, and
	// this process ends without acting.
	first, _ := aWarmedManager(t, map[int64]map[string]string{11: rememberedChat(dir, ordering)})
	first.SetStateFile(store)
	first.stateMu.Lock()
	first.persistLocked()
	first.stateMu.Unlock()

	// A fresh centre over the same store, asked at the wake-up of that conversation.
	second := NewManager("", nil, dir, 8)
	second.SetStateFile(store)
	second.Init(context.Background())
	second.SetSessionRecords(agentpi.SessionStore{Dir: dir})
	fake := newFakeAgent(second, contract.ConversationIDFromInt64(11))
	fake.session = agent.SessionMeta{Ref: agent.SessionRef(ordering)}
	fake.answer = startedRun()

	second.announceReboot(11, dir)

	if fake.revives != 1 || len(fake.prompts) != 1 {
		t.Fatalf("the fresh centre answered that nothing was owed: revives=%d prompts=%d journal:\n%s", fake.revives, len(fake.prompts), logs.String())
	}
	if !strings.Contains(fake.prompts[0].Text, "Check what the previous session committed") {
		t.Fatalf("the standing order was not carried out as written: %+v", fake.prompts)
	}

	// The same wake-up asked again must not open another session for one order: the entry id is spent, and it
	// travelled with the store rather than with the process that spent it.
	second.announceReboot(11, dir)
	if fake.revives != 1 || len(fake.prompts) != 1 {
		t.Fatalf("one standing order opened %d sessions: prompts=%d journal:\n%s", fake.revives, len(fake.prompts), logs.String())
	}
}

func TestAConversationWhoseRecordPlacedNoOrderIsLeftAlone(t *testing.T) {
	dir := t.TempDir()
	record := writeHandoffRecord(t, dir, `{"type":"session","id":"a1","timestamp":"2026-11-20T08:00:00.000Z"}`, handoffAssistantLine)
	m, _ := aWarmedManager(t, map[int64]map[string]string{8: rememberedChat(dir, record)})
	m.SetSessionRecords(agentpi.SessionStore{Dir: dir})
	fake := newFakeAgent(m, contract.ConversationIDFromInt64(8))
	fake.session = agent.SessionMeta{Ref: agent.SessionRef(record)}

	m.driveSessionHandoff(8)

	if fake.revives != 0 || len(fake.prompts) != 0 {
		t.Fatalf("a record holding no order moved the conversation: revives=%d prompts=%d", fake.revives, len(fake.prompts))
	}
	if got := m.LastSession(8); got != record {
		t.Fatalf("the binding moved without an order: %q, want %q", got, record)
	}
}
