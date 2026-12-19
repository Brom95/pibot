package manager

import (
	"context"
	"github.com/brom/pibot/internal/agent"
	agentpi "github.com/brom/pibot/internal/agent/pi"
	"github.com/brom/pibot/internal/contract"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// These tests are row 8.6 of carry-agent-questions-to-the-interface: the drive that asks an agent for a report
// its ending owed must come from what is on disk, not from what a process remembered. A test cannot make the
// live daemon die mid-hold on purpose — row 8.4 measured that a planned stop spends 240s of draining while the
// hold lasts 30s, so no restart in the journal of 2026-11-02 through 2026-11-06 ever crossed a hold — but a
// second centre over the same records is the same condition: nothing in it remembers the ending, and the only
// place a sentence about that ending can come from is the record the agent keeps.
//
// The drive is spoken by the one loop the Master settled as its owner in row 12.12 of
// layered-module-architecture: the startup command warm, which already raises every remembered session. Every
// test here travels that door, and every one of them reads the prompt the woken agent was handed, because a
// journal line saying "announced" is not evidence about what an agent was told.

func TestAWokenSessionWhoseRecordEndedWithoutAReportIsAskedForIt(t *testing.T) {
	logs := captureLog(t)
	m, record := aChatRememberedWithARecord(t, 7,
		userTurn("clean up the branch"),
		toolTurn(),
		assistantTurn("stop", ""),
	)
	door := wireTheAgentDoor(m)
	wakeRememberedSession(t, m, 7)

	got := door.only(t, "the wake-up of a session whose record ends wordless")
	if got.Purpose != agent.PurposeTellReboot || got.Ending == nil ||
		got.Ending.Reached != contract.RunEndingWithoutAnswerWords {
		t.Fatalf("a woken session whose last turn closed with no words was handed purpose=%q ending=%v, want the reboot purpose carrying the ending the record says", got.Purpose, got.Ending)
	}
	// The line the live sighting of row 8.7 is read by: it names the chat, the kind, the stopReason the record
	// spells and the record itself, so a journal entry says the same thing this test asserts.
	want := "closing ask re-driven from the record chat=7 kind=" + contract.RunEndingWithoutAnswerWords +
		` stop="stop" session=` + record
	if countLines(logs, want) != 1 {
		t.Fatalf("the drive did not say what it read and from where, want %q, journal was:\n%s", want, logs.String())
	}
}

func TestAWokenSessionWhoseRecordWroteACallAsTextIsAskedForThatEnding(t *testing.T) {
	logs := captureLog(t)
	m, _ := aChatRememberedWithARecord(t, 8,
		userTurn("read the skill file"),
		assistantTurn("stop", `<tool_call>\n<function=read>\n<parameter=path>\n/media/x/SKILL.md\n</parameter>\n</function>\n</tool_call>`),
	)
	door := wireTheAgentDoor(m)
	wakeRememberedSession(t, m, 8)

	got := door.only(t, "the wake-up of a session whose last turn wrote a call as text")
	if got.Purpose != agent.PurposeTellReboot || got.Ending == nil ||
		got.Ending.Reached != contract.RunEndingCallNotExecuted || got.Ending.StoppedOn != "read" {
		t.Fatalf("a wordless turn that wrote a tool call as text was handed purpose=%q ending=%v, want the reboot purpose with that ending and the call the turn stopped on", got.Purpose, got.Ending)
	}
	if countLines(logs, "closing ask re-driven from the record chat=8 kind="+contract.RunEndingCallNotExecuted) != 1 {
		t.Fatalf("the drive did not name the ending the record says, journal was:\n%s", logs.String())
	}
}

func TestAWokenSessionWhoseRecordWasCutMidActionStillHearsTheRebootSentence(t *testing.T) {
	logs := captureLog(t)
	m, _ := aChatRememberedWithARecord(t, 9,
		userTurn("clean up the branch"),
		toolTurn(),
	)
	door := wireTheAgentDoor(m)
	wakeRememberedSession(t, m, 9)

	got := door.only(t, "the wake-up of a session whose record ends mid-action")
	if !ordinaryWakeUp(got) {
		t.Fatalf("a session whose turn a restart cut was handed purpose=%q ending=%v, want the plain wake-up it was told before, unchanged", got.Purpose, got.Ending)
	}
	if countLines(logs, "reboot announced to chat=9") != 1 {
		t.Fatalf("the reboot sentence was driven without saying so, journal was:\n%s", logs.String())
	}
	if countLines(logs, "closing ask re-driven from the record") != 0 {
		t.Fatalf("a turn that never reached its end was asked for a report it never owed, journal was:\n%s", logs.String())
	}
}

func TestAWokenSessionThatAlreadyWroteItsReportIsNotAskedForOne(t *testing.T) {
	m, _ := aChatRememberedWithARecord(t, 10,
		userTurn("clean up the branch"),
		assistantTurn("stop", "Everything is done."),
	)
	door := wireTheAgentDoor(m)
	wakeRememberedSession(t, m, 10)

	if got := door.only(t, "the wake-up of a session that reported itself"); !ordinaryWakeUp(got) {
		t.Fatalf("a session whose last turn wrote its report was handed purpose=%q ending=%v, want the plain wake-up and not a second ask", got.Purpose, got.Ending)
	}
}

// TestAReportThatArrivedIsNotAskedForByTheNextStart is what keeps one ending from being asked about twice
// across restarts, and it is kept by the fact of the answer rather than by a marker: the agent's reply to the
// ask is a turn the record keeps, and a record whose last turn wrote words owes nothing. Same reading the ask
// was driven from, second centre over the same records, no memory of having asked.
func TestAReportThatArrivedIsNotAskedForByTheNextStart(t *testing.T) {
	m, record := aChatRememberedWithARecord(t, 11,
		userTurn("clean up the branch"),
		assistantTurn("stop", ""),
	)
	door := wireTheAgentDoor(m)
	wakeRememberedSession(t, m, 11)
	if got := door.only(t, "the first wake-up, which owes the ask"); got.Ending == nil ||
		got.Ending.Reached != contract.RunEndingWithoutAnswerWords {
		t.Fatalf("the first start did not ask for the owed report: purpose=%q ending=%v", got.Purpose, got.Ending)
	}

	// The ask opened a turn, and the turn the agent wrote landed in the same record: that is the ordinary
	// delivery path, with nothing new booked anywhere by this row.
	appendTurns(t, record,
		userTurn(agentpi.ClosingAsk),
		assistantTurn("stop", "Branch tidied, everything in place."),
	)

	next := aCentreOverTheSameRecords(t, 11, record)
	asked := wireTheAgentDoor(next)
	wakeRememberedSession(t, next, 11)
	if got := asked.only(t, "the second wake-up, over the record the answer changed"); !ordinaryWakeUp(got) {
		t.Fatalf("the next start asked a second time for a report the record says arrived: purpose=%q ending=%v", got.Purpose, got.Ending)
	}
}

// TestASessionWokenByACentreNobodyHandedTheRecordsIsStillWoken keeps the read an improvement rather than a
// requirement: no reading of the agent's records was wired into this centre at all, and the wake-up the Master
// ordered on 2026-11-03 («the session must be notified regardless of whether the run is finished or not») still happens,
// with the refusal said out loud instead of answered with a guess.
func TestASessionWokenByACentreNobodyHandedTheRecordsIsStillWoken(t *testing.T) {
	logs := captureLog(t)
	dir := t.TempDir()
	record := writeRecordFile(t, dir, userTurn("clean up the branch"), assistantTurn("stop", ""))
	m, _ := aWarmedManager(t, map[int64]map[string]string{12: rememberedChat(dir, record)})
	door := wireTheAgentDoor(m)
	wakeRememberedSession(t, m, 12)

	if got := door.only(t, "the wake-up of a session whose records nobody wired"); !ordinaryWakeUp(got) {
		t.Fatalf("an unwired record reading changed what the agent is told at a wake-up: purpose=%q ending=%v", got.Purpose, got.Ending)
	}
	if countLines(logs, "no agent session records were handed to this centre") == 0 {
		t.Fatalf("the missing wiring was not said out loud, journal was:\n%s", logs.String())
	}
}

// TestTheWakeUpReadsOneRecordAndTheStopPathReadsNone is the cost the Master ruled out
// («stops and restarts must not become slower»): the read is one bounded tail of one file, made on the
// path that was going to raise the session anyway, and the way a session is closed reads no record at all.
func TestTheWakeUpReadsOneRecordAndTheStopPathReadsNone(t *testing.T) {
	dir := t.TempDir()
	record := writeRecordFile(t, dir, userTurn("clean up the branch"), assistantTurn("stop", ""))
	m, _ := aWarmedManager(t, map[int64]map[string]string{13: rememberedChat(dir, record)})
	counted := &countRecordReads{inner: agentpi.SessionStore{Dir: dir}}
	m.SetSessionRecords(counted)
	wireTheAgentDoor(m)
	wakeRememberedSession(t, m, 13)

	if got := counted.called("TurnEnding"); got != 1 {
		t.Fatalf("waking one remembered session read %d record tails, want one", got)
	}
	// Row 4.5 of bridge-doors-and-session-handoff added the second question a wake-up asks of the same bounded tail:
	// whether the run that ended ordered its own successor. The bound this case guards - what the Master set on
	// 2026-11-06, that a stop and a restart must not become slower - is about the path a session is closed on, and
	// the number below is the measured cost of the path a session is opened on: two reads of one bounded window per
	// wake-up, and none at all on a stop, which the case still asserts.
	if got := counted.called("HandoffOrder"); got != 1 {
		t.Fatalf("waking a remembered session asked the records for its standing order %d times, want one", got)
	}
	for method, n := range counted.snapshot() {
		if method != "TurnEnding" && method != "HandoffOrder" && n > 0 {
			t.Fatalf("waking a remembered session asked the records for %s as well (%d times): the wake-up owes its two questions about one tail, not a walk through the agent's store", method, n)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	m.CloseAll(ctx)
	if got := counted.called("TurnEnding"); got != 1 {
		t.Fatalf("closing the sessions a chat left behind read %d record tails: a stop or a drain must not become slower by what only a start reads", got)
	}
}

// countRecordReads counts what a centre asks the agent's records, per ask. It stands in front of the real
// store rather than replacing it, so the counts are made of a reading that really answers.
type countRecordReads struct {
	inner agent.SessionRecords
	mu    sync.Mutex
	calls map[string]int
}

func (c *countRecordReads) call(method string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.calls == nil {
		c.calls = map[string]int{}
	}
	c.calls[method]++
}

// snapshot copies the counts, so an assertion never reads the map the counting side writes to.
func (c *countRecordReads) snapshot() map[string]int {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := map[string]int{}
	for k, v := range c.calls {
		out[k] = v
	}
	return out
}

func (c *countRecordReads) called(method string) int { return c.snapshot()[method] }

// The order a run placed for its next session is counted like every other ask, against a reading that really
// answers.
func (c *countRecordReads) HandoffOrder(ctx context.Context, ref agent.SessionRef) (agent.SessionHandoffOrder, bool, error) {
	c.call("HandoffOrder")
	return c.inner.HandoffOrder(ctx, ref)
}

func (c *countRecordReads) ProjectsWithRecords(ctx context.Context) ([]agent.ProjectMeta, error) {
	c.call("ProjectsWithRecords")
	return c.inner.ProjectsWithRecords(ctx)
}

func (c *countRecordReads) RecordsIn(ctx context.Context, dir string) ([]agent.SessionMeta, error) {
	c.call("RecordsIn")
	return c.inner.RecordsIn(ctx, dir)
}

func (c *countRecordReads) RecordByRef(ctx context.Context, ref agent.SessionRef) (agent.SessionMeta, bool, error) {
	c.call("RecordByRef")
	return c.inner.RecordByRef(ctx, ref)
}

func (c *countRecordReads) RecordExchanges(ctx context.Context, ref agent.SessionRef, limit int) ([]agent.QAExchange, error) {
	c.call("RecordExchanges")
	return c.inner.RecordExchanges(ctx, ref, limit)
}

func (c *countRecordReads) ClearUnheld(ctx context.Context, dir string, held []agent.SessionRef) (int, error) {
	c.call("ClearUnheld")
	return c.inner.ClearUnheld(ctx, dir, held)
}

func (c *countRecordReads) EndingStatement(ctx context.Context, ref agent.SessionRef) (agent.RunEndingStatement, bool, error) {
	c.call("EndingStatement")
	return c.inner.EndingStatement(ctx, ref)
}

func (c *countRecordReads) TurnEnding(ctx context.Context, ref agent.SessionRef) (agent.TurnEnding, bool, error) {
	c.call("TurnEnding")
	return c.inner.TurnEnding(ctx, ref)
}

// agentDoor stands in for the door a prompt travels to the agent, and remembers what each woken session was
// handed. A real send would park the session on a client with no pi behind it; what these rows have to be able
// to read is the sentence the agent was given, and the door is where that is visible.
type agentDoor struct {
	mu      sync.Mutex
	prompts []agent.Prompt
}

// wireTheAgentDoor stands in at the agent door and at the process start, since a woken session needs both: a
// client to hold and a place its prompt goes.
func wireTheAgentDoor(m *Manager) *agentDoor {
	d := &agentDoor{}
	m.sendPromptFn = func(_ context.Context, _ *Session, prompt agent.Prompt) (*sendAnswer, error) {
		d.mu.Lock()
		defer d.mu.Unlock()
		d.prompts = append(d.prompts, prompt)
		return &sendAnswer{Success: true}, nil
	}
	// The waking of a session asks the launcher for a live agent, so what a test stands in for the
	// process is the agent side itself: one fake answering the ports this centre holds, raising with no
	// process behind it.
	newFakeAgent(m, contract.ConversationIDFromInt64(0))
	// The remembered session is attached by the switch RPC, and a client with no pi behind it answers nothing:
	// without this seam the warm never reaches the agent and never speaks the wake-up sentence at all.
	m.switchSession = func(_ context.Context, _ int64, _ string) error { return nil }
	return d
}

// only answers with the one sentence a wake-up spoke, and fails the test over both ways it can be wrong: a
// wake-up that said nothing, and a wake-up that spoke twice to one agent.
func (d *agentDoor) only(t *testing.T, when string) agent.Prompt {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		d.mu.Lock()
		n := len(d.prompts)
		d.mu.Unlock()
		if n >= 1 {
			break
		}
		select {
		case <-deadline:
			t.Fatalf("%s said nothing to the agent, want one sentence", when)
		case <-time.After(10 * time.Millisecond):
		}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.prompts) != 1 {
		t.Fatalf("%s spoke %d prompts to one woken agent, want one: %v", when, len(d.prompts), d.prompts)
	}
	return d.prompts[0]
}

// count answers how many sentences this door has been handed, for the tests that must say a wake-up was spent
// once and not twice.
func (d *agentDoor) count() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.prompts)
}

// ordinaryWakeUp is the wake-up this centre speaks when nothing in the record asks for more: it states the
// reboot and no ending. Which sentence the agent reads for that purpose is the agent side's composition, and
// it is measured where it is written - TestEveryReasonForATextChoosesTheFramePiReadsItIn and the two reboot
// notice tests in internal/agent/pi. Row 16.5 moved those assertions there and left here the decision this
// centre makes: which fact the woken agent is told, and what the record says about the turn that ended.
func ordinaryWakeUp(p agent.Prompt) bool {
	return p.Purpose == agent.PurposeTellReboot && p.Ending == nil
}

// wakeRememberedSession travels the startup door: the command warm that raises a remembered session and tells
// its agent the process reading it is a new one. What the warm answers about commands is not what these tests
// read, so its context is cut short rather than sat through.
func wakeRememberedSession(t *testing.T, m *Manager, chatID int64) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	_ = m.WarmAgentCommands(ctx, chatID)
}

// aChatRememberedWithARecord is the state a daemon leaves behind: one chat with the project it was bound to and
// the session it was working in, and that session's own record on disk. It answers with the centre that took
// the state up, and with the record's reference.
func aChatRememberedWithARecord(t *testing.T, chatID int64, entries ...string) (*Manager, string) {
	t.Helper()
	dir := t.TempDir()
	record := writeRecordFile(t, dir, entries...)
	m, _ := aWarmedManager(t, map[int64]map[string]string{chatID: rememberedChat(dir, record)})
	m.SetSessionRecords(agentpi.SessionStore{Dir: dir})
	return m, record
}

// aCentreOverTheSameRecords is the second process: a centre built over the state and the records the first one
// left behind, holding no memory of what the first one did.
func aCentreOverTheSameRecords(t *testing.T, chatID int64, record string) *Manager {
	t.Helper()
	dir := filepath.Dir(record)
	m, _ := aWarmedManager(t, map[int64]map[string]string{chatID: rememberedChat(dir, record)})
	m.SetSessionRecords(agentpi.SessionStore{Dir: dir})
	return m
}

func writeRecordFile(t *testing.T, dir string, entries ...string) string {
	t.Helper()
	record := filepath.Join(dir, "2026-11-06T11-11-50-235Z_01a1b08e-c9da-730f-8793-aa2f1e7ed0a3.jsonl")
	if err := os.WriteFile(record, []byte(strings.Join(entries, "\n")+"\n"), 0o600); err != nil {
		t.Fatalf("the agent record cannot be written: %v", err)
	}
	return record
}

func appendTurns(t *testing.T, record string, entries ...string) {
	t.Helper()
	f, err := os.OpenFile(record, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatalf("the agent record cannot be appended to: %v", err)
	}
	defer f.Close()
	if _, err := f.WriteString(strings.Join(entries, "\n") + "\n"); err != nil {
		t.Fatalf("the agent record cannot be written to: %v", err)
	}
}

// assistantTurn is one entry of the shape pi writes: role, its own stopReason, and the content blocks it writes
// text into. A newline inside the text is spelled the way JSON spells it, "\\n".
func assistantTurn(stopReason, text string) string {
	if text == "" {
		return `{"type":"message","message":{"role":"assistant","stopReason":"` + stopReason + `","content":[]}}`
	}
	return `{"type":"message","message":{"role":"assistant","stopReason":"` + stopReason +
		`","content":[{"type":"text","text":"` + text + `"}]}}`
}

func userTurn(text string) string {
	return `{"type":"message","message":{"role":"user","content":[{"type":"text","text":"` + text + `"}]}}`
}

// toolTurn is a turn that reached stopReason "toolUse": the record says the agent asked for an action and the
// turn never came back from it. That is a turn a restart cut, not an ending the reader was owed nothing for.
func toolTurn() string {
	return `{"type":"message","message":{"role":"assistant","stopReason":"toolUse","content":[{"type":"toolCall","name":"read","arguments":{"path":"/tmp/x"}}]}}`
}
