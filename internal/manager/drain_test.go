package manager

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// This file is 6.3's red: the drain's ownership written down as requirements against a centre
// that does not hold them yet. The four things it insists on are the four the spec names (the
// grace comes first; then the centre asks the agent adapter to end the turn and waits for that
// delivery; a process does not leave before a run the centre ended has its record closed; a
// restart request is serialized behind that record), plus the two a centre has to get right on
// its own: a booked resume wait cannot survive into a process that is leaving, and a window whose
// grace is longer than the window itself is a contradiction.
//
// The durations are deliberately short: this is the part of the suite that really waits, and it
// waits in the hundred-millisecond range.

var (
	drainTestChat  = contract.ConversationIDFromInt64(4242)
	drainTestOther = contract.ConversationIDFromInt64(4343)
)

// drainWindow is the window these tests use: short enough to run, long enough that the difference
// between "waited for the grace" and "waited for the whole window" is visible.
var drainWindow = DrainWindow{Total: 2 * time.Second, Grace: 150 * time.Millisecond}

// drainTestSession is the session an unfinished run names: an opaque value the centre carries
// unchanged into whatever it asks the adapter to reopen.
const drainTestSession = "the-session-that-never-ended"

// --- the collaborators a drain is built over ---

// cutRunDriver is the agent capability a drain asks for when waiting is no longer enough: end the
// turn this conversation's agent is working on. It records what it was asked and never ends
// anything on its own unless a test gives it an onCut, which is how a test plays the real order -
// the turn ends, and the answer that was already written still has to be delivered.
type cutRunDriver struct {
	mu      sync.Mutex
	cut     []contract.ConversationID
	onCut   func(conv contract.ConversationID)
	after   time.Duration
	refusal error
}

// PromptRun and Compact exist because the drain shares the agent's run-driver port with the rest of
// the centre. A drain never asks for either, and the tests say so.
func (d *cutRunDriver) PromptRun(context.Context, contract.ConversationID, agent.Prompt) (agent.RunResult, error) {
	return agent.RunResult{}, errors.New("a drain does not drive a run")
}

func (d *cutRunDriver) Compact(context.Context, contract.ConversationID, string) error {
	return errors.New("a drain does not compact a session")
}

func (d *cutRunDriver) Abort(_ context.Context, conv contract.ConversationID) error {
	d.mu.Lock()
	d.cut = append(d.cut, conv)
	onCut := d.onCut
	after := d.after
	refusal := d.refusal
	d.mu.Unlock()
	if after > 0 {
		time.Sleep(after)
	}
	if onCut != nil {
		onCut(conv)
	}
	return refusal
}

func (d *cutRunDriver) cutChats() []contract.ConversationID {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]contract.ConversationID(nil), d.cut...)
}

func (d *cutRunDriver) cutCount() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.cut)
}

// CutTurn is the reader's stop, and this fake answers it through the same bookkeeping Abort uses: the
// drain drives the turn-ending ask, and it does not care which door a stop came in through, only that
// the turn ended. Row 14.5 of layered-module-architecture grew the method; the fake grows it here so
// the assertion below keeps proving the drain's door is the port and not a seam of its own.
func (d *cutRunDriver) CutTurn(ctx context.Context, conv contract.ConversationID, reason string, patience time.Duration, mayEndProcess bool) (agent.CutVerdict, error) {
	err := d.Abort(ctx, conv)
	return agent.CutVerdict{Acknowledged: err == nil}, err
}

var _ agent.RunDriver = (*cutRunDriver)(nil)

// recordingRestartDoor is the door the composition root hands a centre that wants a fresh process:
// it records the cause it was handed and nothing else, and it never spawns anything.
type recordingRestartDoor struct {
	mu      sync.Mutex
	causes  []contract.StopCause
	onCall  func()
	refusal error
}

func (r *recordingRestartDoor) RequestRestart(_ context.Context, cause contract.StopCause) error {
	r.mu.Lock()
	r.causes = append(r.causes, cause)
	onCall := r.onCall
	refusal := r.refusal
	r.mu.Unlock()
	if onCall != nil {
		onCall()
	}
	return refusal
}

func (r *recordingRestartDoor) calls() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.causes)
}

func (r *recordingRestartDoor) requested() []contract.StopCause {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]contract.StopCause(nil), r.causes...)
}

var _ agent.RestartDoor = (*recordingRestartDoor)(nil)

// fakeDrainChat is the interface half of a drain: it records being told that a run is about to be
// cut, and being told that an answer is being abandoned. It says no sentences itself: the wording a
// chat reads is decided by whoever implements this, which is what the moved drain leaves in the
// interface layer.
type fakeDrainChat struct {
	mu        sync.Mutex
	marked    []contract.ConversationID
	abandoned []drainAbandonment
	order     *eventLog
}

// drainAbandonment is one answer the centre gave up on, and how long it had waited for it.
type drainAbandonment struct {
	conv   contract.ConversationID
	waited time.Duration
}

func (f *fakeDrainChat) RunAboutToBeCut(conv contract.ConversationID) {
	f.mu.Lock()
	f.marked = append(f.marked, conv)
	f.mu.Unlock()
	f.record("chat-told-the-run-will-be-cut")
}

func (f *fakeDrainChat) AbandonDelivery(_ context.Context, conv contract.ConversationID, waited time.Duration) error {
	f.mu.Lock()
	f.abandoned = append(f.abandoned, drainAbandonment{conv: conv, waited: waited})
	f.mu.Unlock()
	f.record("delivery-abandoned")
	return nil
}

func (f *fakeDrainChat) record(event string) {
	if f.order != nil {
		f.order.record(event)
	}
}

func (f *fakeDrainChat) markedChats() []contract.ConversationID {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]contract.ConversationID(nil), f.marked...)
}

func (f *fakeDrainChat) abandonments() []drainAbandonment {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]drainAbandonment(nil), f.abandoned...)
}

var _ DrainChat = (*fakeDrainChat)(nil)

// eventLog is the ordering a drain test needs to assert, because "the record closed before the
// restart was issued" is a fact about a sequence and not about a count.
type eventLog struct {
	mu   sync.Mutex
	seen []string
}

func (e *eventLog) record(event string) {
	if e == nil {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.seen = append(e.seen, event)
}

func (e *eventLog) events() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]string(nil), e.seen...)
}

// positionOf returns the index of the first occurrence of an event, or -1.
func (e *eventLog) positionOf(event string) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	for i, s := range e.seen {
		if s == event {
			return i
		}
	}
	return -1
}

// --- the fixture a drain is built on ---

type drainFixture struct {
	runs    *RunLedger
	windows *DeliveryWindows
	chat    *fakeDrainChat
	log     *eventLog
	driver  *cutRunDriver
	door    *recordingRestartDoor
	drain   *Drain
}

func newDrainFixture(t *testing.T, window DrainWindow) *drainFixture {
	t.Helper()
	log := &eventLog{}
	runs := &RunLedger{}
	windows := &DeliveryWindows{}
	chat := &fakeDrainChat{order: log}
	driver := &cutRunDriver{}
	door := &recordingRestartDoor{}
	d := NewDrain(runs, windows, chat, window, driver, door)
	return &drainFixture{runs: runs, windows: windows, chat: chat, log: log, driver: driver, door: door, drain: d}
}

// openARun puts a run in flight the way the ledger does: an open record, and a delivery window the
// delivering layer has stated is open.
func (f *drainFixture) openARun(conv contract.ConversationID) {
	f.runs.OpenRun(conv, drainTestSession, time.Now())
	f.windows.Set(conv, true)
}

// settleARun closes both halves, recording the moment so a test can order events against it.
func (f *drainFixture) settleARun(conv contract.ConversationID) {
	f.runs.CloseRun(conv)
	f.windows.Set(conv, false)
	f.log.record("run-record-closed")
}

// --- the grace comes first ---

// TestADrainWaitsOutItsGraceBeforeAskingToEndTheRun protects an answer that is nearly finished: a
// run that settles during the grace must reach its own delivery, and the agent must not be asked to
// end a turn that was already ending.
func TestADrainWaitsOutItsGraceBeforeAskingToEndTheRun(t *testing.T) {
	f := newDrainFixture(t, drainWindow)
	f.openARun(drainTestChat)
	go func() {
		time.Sleep(80 * time.Millisecond)
		f.settleARun(drainTestChat)
	}()
	f.drain.Begin()

	start := time.Now()
	if err := f.drain.Finish(context.Background()); err != nil {
		t.Fatalf("Finish returned %v, want a drain that ends cleanly", err)
	}
	elapsed := time.Since(start)
	if got := f.driver.cutCount(); got != 0 {
		t.Fatalf("the agent was asked to end a run that settled during its grace (%d request(s)): an answer that was finishing should have been delivered whole", got)
	}
	if got := len(f.chat.abandonments()); got != 0 {
		t.Fatalf("abandonments = %d, want none for an answer the drain did not have to give up on", got)
	}
	if elapsed > drainWindow.Total {
		t.Fatalf("Finish took %v, want it inside the drain window of %v", elapsed, drainWindow.Total)
	}
	if n := f.drain.Unsettled(); n != 0 {
		t.Fatalf("Unsettled = %d after a drain whose run settled, want 0", n)
	}
}

// TestADrainCutsAGraceThatWouldOutrunItsWindow is the contradiction check: a grace is a slice of the
// window, not an extra wait bolted onto it, or a drain spends the whole window waiting and then asks
// for the turn to be ended with no window left for that answer to arrive.
func TestADrainCutsAGraceThatWouldOutrunItsWindow(t *testing.T) {
	f := newDrainFixture(t, DrainWindow{Total: 300 * time.Millisecond, Grace: 3 * time.Second})
	got := f.drain.Window()
	if got.Total != 300*time.Millisecond {
		t.Fatalf("window = %v, want the window the composition root supplied", got.Total)
	}
	if got.Grace*3 > got.Total {
		t.Fatalf("grace %v of window %v: a grace longer than a third of the window leaves the delivery after the request no window at all", got.Grace, got.Total)
	}
	if f2 := newDrainFixture(t, DrainWindow{}); f2.drain.Window().Total <= 0 || f2.drain.Window().Grace <= 0 {
		t.Fatalf("an unset window resolved to %v", f2.drain.Window())
	}
}

// --- then the centre asks the adapter, and waits for that delivery ---

// TestADrainAsksTheAdapterToEndATurnItCannotWaitForAndWaitsForThatDelivery is the 2026-11-01 case
// live in the log: the run that asked for the restart is itself the run the drain is waiting for, so
// waiting is a deadlock. The centre asks, the run delivers what it had already written, and the
// drain finishes once that happened instead of burning the whole window.
func TestADrainAsksTheAdapterToEndATurnItCannotWaitForAndWaitsForThatDelivery(t *testing.T) {
	f := newDrainFixture(t, DrainWindow{Total: 3 * time.Second, Grace: 100 * time.Millisecond})
	f.openARun(drainTestChat)
	f.driver.onCut = func(conv contract.ConversationID) {
		time.Sleep(60 * time.Millisecond)
		f.settleARun(conv)
	}
	f.drain.Begin()

	start := time.Now()
	if err := f.drain.Finish(context.Background()); err != nil {
		t.Fatalf("Finish returned %v", err)
	}
	elapsed := time.Since(start)
	if got := f.driver.cutCount(); got == 0 {
		t.Fatalf("the run was still in flight past its grace and nothing was asked of the adapter: the drain sat in the deadlock it exists to break")
	}
	if elapsed >= 3*time.Second {
		t.Fatalf("Finish waited %v for a run whose turn was already ended, want it to return once that answer was delivered", elapsed)
	}
	if got := len(f.chat.abandonments()); got != 0 {
		t.Fatalf("abandonments = %d on top of a delivered answer: %v", got, f.chat.abandonments())
	}
	if n := f.drain.Unsettled(); n != 0 {
		t.Fatalf("Unsettled = %d, want 0: the run the drain ended had delivered and been recorded", n)
	}
}

// TestADrainTellsTheInterfaceLayerBeforeItEndsARun keeps the two halves in their places: the centre
// decides that this run is the one being cut, and the interface layer is the one that decides the
// sentence that run's own outcome line carries.
func TestADrainTellsTheInterfaceLayerBeforeItEndsARun(t *testing.T) {
	f := newDrainFixture(t, DrainWindow{Total: 1500 * time.Millisecond, Grace: 80 * time.Millisecond})
	f.openARun(drainTestChat)
	f.driver.onCut = func(conv contract.ConversationID) { f.settleARun(conv) }
	f.drain.Begin()

	if err := f.drain.Finish(context.Background()); err != nil {
		t.Fatalf("Finish returned %v", err)
	}
	marked := f.chat.markedChats()
	if len(marked) != 1 || marked[0] != drainTestChat {
		t.Fatalf("chats told their run would be cut = %v, want exactly this conversation", marked)
	}
	if f.log.positionOf("chat-told-the-run-will-be-cut") > f.log.positionOf("run-record-closed") {
		t.Fatalf("events = %v: the record closed before the interface layer was told the run was being cut, so the outcome line that run ends with cannot name the restart", f.log.events())
	}
}

// TestADrainDoesNotLeaveBeforeARunItEndedHasItsRecordClosed is the exit rule: a run the centre ended
// still owes its delivery and its ledger record, and the process may not walk away before both are
// paid. An adapter that answers the request before the run has finished settling is the realistic
// shape, so the fake settles only after the request returned.
func TestADrainDoesNotLeaveBeforeARunItEndedHasItsRecordClosed(t *testing.T) {
	f := newDrainFixture(t, DrainWindow{Total: 3 * time.Second, Grace: 60 * time.Millisecond})
	f.openARun(drainTestChat)
	f.driver.onCut = func(conv contract.ConversationID) {
		// The request to end the turn has returned. The answer is still being written and the record
		// is still open: a drain that exits here leaves a chat with no outcome line and a ledger with
		// a run nobody closed.
		go func() {
			time.Sleep(250 * time.Millisecond)
			f.settleARun(conv)
		}()
	}
	f.drain.Begin()

	start := time.Now()
	if err := f.drain.Finish(context.Background()); err != nil {
		t.Fatalf("Finish returned %v", err)
	}
	if elapsed := time.Since(start); elapsed < 250*time.Millisecond {
		t.Fatalf("Finish returned after %v while the run it ended had not finished settling (it settles at 250ms): a drain that leaves early is a run whose answer never arrives", elapsed)
	}
	if f.log.positionOf("run-record-closed") < 0 {
		t.Fatal("Finish returned before the run it ended had its record closed")
	}
	if got := len(f.chat.abandonments()); got != 0 {
		t.Fatalf("abandonments = %d for a run that settled inside the window: %v", got, f.chat.abandonments())
	}
}

// --- the window is spent: the answer is given up on, once, with its reason ---

// TestADrainGivesUpOnARunEvenTheAdapterCouldNotEnd announces the cut instead of vanishing: a chat
// that is told nothing about a run that stopped is a chat that believes its answer is still coming.
func TestADrainGivesUpOnARunEvenTheAdapterCouldNotEnd(t *testing.T) {
	f := newDrainFixture(t, DrainWindow{Total: 400 * time.Millisecond, Grace: 80 * time.Millisecond})
	f.openARun(drainTestChat)
	f.drain.Begin()

	start := time.Now()
	if err := f.drain.Finish(context.Background()); err != nil {
		t.Fatalf("Finish returned %v", err)
	}
	if elapsed := time.Since(start); elapsed < 400*time.Millisecond {
		t.Fatalf("Finish returned after %v, want it to use the window it was given before giving up", elapsed)
	}
	if f.driver.cutCount() == 0 {
		t.Fatal("the adapter was never asked to end the run before the centre gave up on it")
	}
	got := f.chat.abandonments()
	if len(got) != 1 {
		t.Fatalf("abandonments = %v, want this conversation named exactly once", got)
	}
	if got[0].conv != drainTestChat {
		t.Fatalf("abandonment named %v, want %v", got[0].conv, drainTestChat)
	}
	if got[0].waited < 400*time.Millisecond {
		t.Fatalf("the abandonment reported waiting %v, want at least the window it was given", got[0].waited)
	}
}

// TestADrainWithNoRunDriverWaitsAndThenAnnounces keeps the drain truthful about what it could not
// do: an agent that offers no way to end a turn is a narrower adapter, not a broken one, and the
// centre must still deliver the run's progress and say the restart cut it.
func TestADrainWithNoRunDriverWaitsAndThenAnnounces(t *testing.T) {
	runs := &RunLedger{}
	windows := &DeliveryWindows{}
	log := &eventLog{}
	chat := &fakeDrainChat{order: log}
	window := DrainWindow{Total: 350 * time.Millisecond, Grace: 60 * time.Millisecond}
	d := NewDrain(runs, windows, chat, window, nil, nil)

	runs.OpenRun(drainTestChat, drainTestSession, time.Now())
	windows.Set(drainTestChat, true)
	d.Begin()

	if err := d.Finish(context.Background()); err != nil {
		t.Fatalf("Finish returned %v", err)
	}
	if got := len(chat.abandonments()); got != 1 {
		t.Fatalf("abandonments = %d, want one: a chat with no driver must still be told what happened", got)
	}
}

// --- a restart request is serialized behind the record it was asked during ---

// TestARestartAskedWhileARunIsInFlightIsIssuedAfterThatRecord is the spec's serialization: the
// answer the reader is waiting for goes out, its record closes, and only then is the fresh process
// asked for.
func TestARestartAskedWhileARunIsInFlightIsIssuedAfterThatRecord(t *testing.T) {
	f := newDrainFixture(t, drainWindow)
	f.openARun(drainTestChat)
	f.door.onCall = func() { f.log.record("restart-issued") }

	outcome, err := f.drain.RequestRestart(context.Background(), drainTestChat, contract.StopCause("operator restart during a run"))
	if err != nil {
		t.Fatalf("RequestRestart returned %v", err)
	}
	if outcome != RestartHeld {
		t.Fatalf("outcome = %v, want it held: a run is in flight and its answer goes out first", outcome)
	}
	if got := f.door.calls(); got != 0 {
		t.Fatalf("the door was called %d time(s) while a run was in flight", got)
	}
	if conv, cause, ok := f.drain.HeldRestart(); !ok || conv != drainTestChat {
		t.Fatalf("HeldRestart = %v %v %v, want this conversation's request held", conv, cause, ok)
	} else if cause != contract.StopCause("operator restart during a run") {
		t.Fatalf("the held request carries cause %q, want the one it was asked with", cause)
	}

	f.settleARun(drainTestChat)
	f.drain.RunSettled(context.Background(), drainTestChat)

	if got := f.door.calls(); got != 1 {
		t.Fatalf("the door was called %d time(s) after the run settled, want exactly one", got)
	}
	if got := f.door.requested()[0]; got != contract.StopCause("operator restart during a run") {
		t.Fatalf("the door was handed cause %q, want the one the request was made with", got)
	}
	closed, issued := f.log.positionOf("run-record-closed"), f.log.positionOf("restart-issued")
	if closed < 0 || issued < 0 || closed > issued {
		t.Fatalf("events = %v: a restart was asked for before the run it was waiting behind had its record closed", f.log.events())
	}
	if _, _, ok := f.drain.HeldRestart(); ok {
		t.Fatal("the request survived being issued: a settled run would issue a second restart")
	}
}

// TestARestartAskedWithNothingInFlightIsIssuedAtOnce: the drain is a last resort, and a request with
// nothing to protect needs none.
func TestARestartAskedWithNothingInFlightIsIssuedAtOnce(t *testing.T) {
	f := newDrainFixture(t, drainWindow)
	outcome, err := f.drain.RequestRestart(context.Background(), drainTestChat, contract.StopCause("operator restart"))
	if err != nil {
		t.Fatalf("RequestRestart returned %v", err)
	}
	if outcome != RestartIssued {
		t.Fatalf("outcome = %v, want it issued: nothing is in flight", outcome)
	}
	if got := f.door.calls(); got != 1 {
		t.Fatalf("the door was called %d time(s), want one", got)
	}
	if _, _, ok := f.drain.HeldRestart(); ok {
		t.Fatal("a restart that was issued is also held: something will issue it a second time")
	}
}

// TestTwoRestartRequestsHoldOneRestart collapses the second request instead of queueing it: two
// restarts in one window is one rebuild, and the chat that asked twice hears it once.
func TestTwoRestartRequestsHoldOneRestart(t *testing.T) {
	f := newDrainFixture(t, drainWindow)
	f.openARun(drainTestChat)
	f.door.onCall = func() { f.log.record("restart-issued") }

	if _, err := f.drain.RequestRestart(context.Background(), drainTestChat, contract.StopCause("first")); err != nil {
		t.Fatalf("first RequestRestart returned %v", err)
	}
	outcome, err := f.drain.RequestRestart(context.Background(), drainTestOther, contract.StopCause("second"))
	if err != nil {
		t.Fatalf("second RequestRestart returned %v", err)
	}
	if outcome != RestartAlreadyPending {
		t.Fatalf("outcome of the second request = %v, want it reported as already underway", outcome)
	}
	f.settleARun(drainTestChat)
	f.drain.RunSettled(context.Background(), drainTestChat)
	if got := f.door.calls(); got != 1 {
		t.Fatalf("the door was called %d time(s), want one rebuild for two requests", got)
	}
	if got := f.door.requested(); len(got) != 1 || got[0] != contract.StopCause("first") {
		t.Fatalf("the door was handed %v, want the cause of the request that was made first", got)
	}
}

// TestARestartAskedDuringADrainIsToldTheShutdownIsAlreadyUnderway: a request that arrives while the
// process is draining must not queue work for a process that is leaving, and the chat has to hear
// why rather than be believed into asking again later.
func TestARestartAskedDuringADrainIsToldTheShutdownIsAlreadyUnderway(t *testing.T) {
	f := newDrainFixture(t, DrainWindow{Total: 400 * time.Millisecond, Grace: 60 * time.Millisecond})
	f.openARun(drainTestChat)
	f.drain.Begin()

	outcome, err := f.drain.RequestRestart(context.Background(), drainTestChat, contract.StopCause("during shutdown"))
	if err != nil {
		t.Fatalf("RequestRestart returned %v", err)
	}
	if outcome != RestartDuringShutdown {
		t.Fatalf("outcome = %v, want the request refused as a shutdown already underway", outcome)
	}
	if got := f.door.calls(); got != 0 {
		t.Fatalf("the door was called %d time(s) during a drain, want none", got)
	}
	if err := f.drain.Finish(context.Background()); err != nil {
		t.Fatalf("Finish returned %v", err)
	}
	if got := f.door.calls(); got != 0 {
		t.Fatalf("the refused request was issued at the end of the drain anyway (%d call(s))", got)
	}
}

// TestACentreWithNoRestartDoorReportsThatItCannotRestart is the truthful refusal 6.4 needs before
// 6.6 wires a door: with nothing to hand the request to, the centre says so instead of stopping its
// own process.
func TestACentreWithNoRestartDoorReportsThatItCannotRestart(t *testing.T) {
	runs := &RunLedger{}
	windows := &DeliveryWindows{}
	log := &eventLog{}
	chat := &fakeDrainChat{order: log}
	d := NewDrain(runs, windows, chat, drainWindow, nil, nil)

	outcome, err := d.RequestRestart(context.Background(), drainTestChat, contract.StopCause("operator restart"))
	if outcome != RestartRefused {
		t.Fatalf("outcome = %v, want a refusal", outcome)
	}
	if err == nil {
		t.Fatal("a centre with no door reported no error: something has to say that nothing was issued")
	}
	if !errors.Is(err, ErrNoRestartDoor) {
		t.Fatalf("err = %v, want the named missing-door error so an interface layer can report it instead of guessing", err)
	}
}

// TestARestartDoorThatRefusesIsReportedNotRetried: a door that answered no is an outcome the chat is
// told, not a reason to try again on the next settle point.
func TestARestartDoorThatRefusesIsReportedNotRetried(t *testing.T) {
	f := newDrainFixture(t, drainWindow)
	f.door.refusal = errors.New("no rebuild directory is recorded")
	outcome, err := f.drain.RequestRestart(context.Background(), drainTestChat, contract.StopCause("operator restart"))
	if outcome != RestartRefused {
		t.Fatalf("outcome = %v, want it refused: the door said no", outcome)
	}
	if err == nil || err.Error() != "no rebuild directory is recorded" {
		t.Fatalf("err = %v, want the door's own refusal carried through untouched", err)
	}
	if _, _, ok := f.drain.HeldRestart(); ok {
		t.Fatal("a refused request is still held: it would be issued again at the next settle point")
	}
}

// --- nothing may drive a new run into a process that is leaving ---

// TestADrainEndsABookedResumeWaitBeforeItLeaves is why the centre holds both: a resume appointment
// booked before a shutdown is a timer that would drive a second agent into a conversation whose
// process is already on its way out.
func TestADrainEndsABookedResumeWaitBeforeItLeaves(t *testing.T) {
	runs := &RunLedger{}
	windows := &DeliveryWindows{}
	log := &eventLog{}
	chat := &fakeDrainChat{order: log}
	clock := &fakeClock{now: time.Now()}
	adapter := &fakeResumeAdapter{}
	resumeChat := &fakeResumeChat{}
	director := NewResumeDirector(runs, &DeliveryRefs{}, windows, adapter, resumeChat, nil, clock)

	d := NewDrain(runs, windows, chat, DrainWindow{Total: 300 * time.Millisecond, Grace: 50 * time.Millisecond}, nil, nil)
	d.SetResumeDirector(director)

	// Book a wait the way an unfinished run books one: an open record and an attempt already spent.
	runs.OpenRun(drainTestChat, drainTestSession, time.Now())
	runs.SetResumeBudget(drainTestChat, ResumeMark{Attempts: 1, Next: clock.Now().Add(time.Minute)})
	director.ReconcileOne(context.Background(), drainTestChat)
	if clock.live() != 1 {
		t.Fatalf("live appointments = %d, want the wait to be booked before the drain begins", clock.live())
	}

	d.Begin()
	if clock.live() != 0 {
		t.Fatalf("live appointments = %d after the drain began: a booked resume wait would drive a new run into a process that is leaving", clock.live())
	}
	if err := d.Finish(context.Background()); err != nil {
		t.Fatalf("Finish returned %v", err)
	}
	if got := adapter.attempts(); got != 0 {
		t.Fatalf("the adapter was driven %d time(s) during a drain, want none", got)
	}
}

// --- the run that is itself the reason for the restart (6.8, measured live 2026-11-02 06:46-06:50) ---

// TestADrainGivesUpOnARunThatOutlivedTheDeliveryItsEndedTurnWasPromised is the measured case written
// as a requirement. A run asked for a restart through the installer; the drain asked the agent to end
// its turn, the agent could not because it was blocked inside the very command that asked, and the
// drain then spent the whole four-minute window standing still, waiting for a run whose own command had
// requested the process be replaced. Giving up is the drain's decision, and the words a chat reads are
// the interface half's.
func TestADrainGivesUpOnARunThatOutlivedTheDeliveryItsEndedTurnWasPromised(t *testing.T) {
	window := DrainWindow{Total: 2 * time.Second, Grace: 100 * time.Millisecond, Cut: 300 * time.Millisecond, Delivery: 200 * time.Millisecond}
	f := newDrainFixture(t, window)
	f.openARun(drainTestChat)
	f.drain.Begin()

	start := time.Now()
	if err := f.drain.Finish(context.Background()); err != nil {
		t.Fatalf("Finish returned %v", err)
	}
	elapsed := time.Since(start)
	// The give-up sits behind the bound the request to end the turn runs inside and the delivery that
	// ended turn was promised. Standing still past that point is what this run was measured doing.
	if want := window.Grace + window.Cut + window.Delivery; elapsed+50*time.Millisecond < want {
		t.Fatalf("Finish gave up after %v, before the %v of grace, cut bound and delivery it sits behind: it raced the cut it had just asked for", elapsed, want)
	}
	if elapsed > time.Second {
		t.Fatalf("Finish spent %v of a %v window on a run the adapter had already been asked to end: a process should not stand still for a restart its own run asked for", elapsed, window.Total)
	}
	if f.driver.cutCount() == 0 {
		t.Fatal("the adapter was never asked to end the run the centre gave up on")
	}
	got := f.chat.abandonments()
	if len(got) != 1 {
		t.Fatalf("abandonments = %v, want the conversation named exactly once", got)
	}
	if got[0].waited > time.Second {
		t.Fatalf("the interface half was told the centre waited %v when it really waited %v", got[0].waited, elapsed)
	}
}

// TestARunThatIgnoresTheCutIsGivenUpOnAtTheCutBoundPlusTheDelivery is row 12.5 of
// `emergency-stop-for-runs` stated as a place on the clock. Before the re-tune the give-up sat behind the
// grace and the delivery only, so its position depended on how long the request to end a turn happened to
// take: a cut that came back in a millisecond meant a give-up that raced a cut still inside its own
// bound, and a cut that used its whole bound meant a give-up that fired before the cut was even over.
// The point now says all three waits by name, and a run whose cut brought nothing back is given up on
// there - not at the end of the window, which is four times that and is what a reader experienced as the
// daemon refusing to come back.
func TestARunThatIgnoresTheCutIsGivenUpOnAtTheCutBoundPlusTheDelivery(t *testing.T) {
	window := DrainWindow{Total: 2 * time.Second, Grace: 50 * time.Millisecond, Cut: 150 * time.Millisecond, Delivery: 100 * time.Millisecond}
	f := newDrainFixture(t, window)
	f.openARun(drainTestChat)
	// The machinery behind the conversation spends the whole cut bound and brings nothing back: a run
	// that ignores the cut is indistinguishable from a run that is still answering until that bound is
	// spent, which is why the bound is part of the give-up point rather than a wait the drain skips.
	f.driver.after = window.Cut
	f.drain.Begin()

	start := time.Now()
	if err := f.drain.Finish(context.Background()); err != nil {
		t.Fatalf("Finish returned %v", err)
	}
	elapsed := time.Since(start)

	want := window.Grace + window.Cut + window.Delivery
	if elapsed+30*time.Millisecond < want {
		t.Fatalf("the run was given up on after %v, want no earlier than the %v of grace, cut bound and delivery", elapsed, want)
	}
	if elapsed >= window.Total {
		t.Fatalf("Finish stood still for %v of a %v window: the give-up is the end of standing still, and it sits %v after the ask", elapsed, window.Total, want)
	}
	got := f.chat.abandonments()
	if len(got) != 1 {
		t.Fatalf("abandonments = %v, want the conversation named exactly once", got)
	}
	if got[0].waited < want-30*time.Millisecond || got[0].waited > elapsed+30*time.Millisecond {
		t.Fatalf("the interface half was told the centre waited %v, outside the %v..%v the drain really stood", got[0].waited, want, elapsed)
	}
}

// TestADrainDoesNotGiveUpWhileTheCutIsStillInsideItsBound is the other half of the same number: a cut
// that takes its whole bound is not a run that ignored the cut. The machinery spends every millisecond of
// the bound and then ends the run, and the drain - whose give-up point sits behind that bound - is left
// with nothing to give up on.
func TestADrainDoesNotGiveUpWhileTheCutIsStillInsideItsBound(t *testing.T) {
	window := DrainWindow{Total: 2 * time.Second, Grace: 50 * time.Millisecond, Cut: 150 * time.Millisecond, Delivery: 100 * time.Millisecond}
	f := newDrainFixture(t, window)
	f.openARun(drainTestChat)
	f.driver.after = window.Cut
	f.driver.onCut = func(conv contract.ConversationID) { f.settleARun(conv) }
	f.drain.Begin()

	start := time.Now()
	if err := f.drain.Finish(context.Background()); err != nil {
		t.Fatalf("Finish returned %v", err)
	}
	if elapsed := time.Since(start); elapsed < window.Grace+window.Cut {
		t.Fatalf("Finish returned after %v, before the cut's own %v bound had a chance to end the run it was asked to end", elapsed, window.Cut)
	}
	if got := f.chat.abandonments(); len(got) != 0 {
		t.Fatalf("abandonments = %v, want none: a run whose cut spent its bound and then settled was given up on", got)
	}
}

// TestTheCutBoundSitsInsideEveryWindowTheBridgeAsksFor is the re-tune's own shape asserted where the
// numbers live: with the centre's own defaults, the give-up point must land inside the window with room
// for the answer the window exists to keep, and the window a half-filled request resolves to must not
// shrink the cut the layer behind it waits by.
func TestTheCutBoundSitsInsideEveryWindowTheBridgeAsksFor(t *testing.T) {
	w := DrainWindow{}.withDefaults()
	giveUp := w.Grace + w.Cut + w.Delivery
	if giveUp >= w.Total {
		t.Fatalf("the give-up point %v is at or past the window %v: the window exists for an answer in the water, and none is left for it", giveUp, w.Total)
	}
	if w.Cut != DefaultDrainCut {
		t.Fatalf("the default window shrank the cut bound to %v, want the %v the centre's cutter waits by", w.Cut, DefaultDrainCut)
	}
	if w.Total/3 < w.Grace {
		t.Fatalf("the default grace %v outruns a third of the window %v", w.Grace, w.Total)
	}
	// A window stated in milliseconds cannot hold a thirty-second cut, and the numbers a caller stated
	// are honoured where they fit: the grace, then the delivery inside what the grace leaves, then the
	// defaulted cut in the room that is left over. Only a stated pair that cannot both fit forces the
	// delivery down - and a stated delivery that has to give way still gets more of the window than the
	// cut it leaves behind.
	small := DrainWindow{Total: 100 * time.Millisecond, Grace: 10 * time.Millisecond, Delivery: 20 * time.Millisecond}.withDefaults()
	if small.Grace != 10*time.Millisecond || small.Delivery != 20*time.Millisecond {
		t.Fatalf("a stated grace and delivery became %v and %v: only a defaulted number may shrink",
			small.Grace, small.Delivery)
	}
	if small.Cut != 70*time.Millisecond {
		t.Fatalf("the defaulted cut did not take the room the stated numbers left: %v of a %v window, want 70ms", small.Cut, small.Total)
	}
	over := DrainWindow{Total: 100 * time.Millisecond, Grace: 10 * time.Millisecond, Delivery: 500 * time.Millisecond}.withDefaults()
	if over.Grace+over.Cut+over.Delivery > over.Total {
		t.Fatalf("the fitted window spends %v of grace, cut and delivery on a %v window",
			over.Grace+over.Cut+over.Delivery, over.Total)
	}
	if over.Cut+over.Delivery > over.Total-over.Grace {
		t.Fatalf("the stated delivery that could not fit left %v of cut and %v of delivery in a %v window with %v of grace",
			over.Cut, over.Delivery, over.Total, over.Grace)
	}
}

// TestADrainKeepsTheWholeWindowForAnAnswerThatIsStillArriving is the half that must not be cut by the
// rule above: a run that reported its end and is still delivering owes the drain its delivery, not a
// give-up. The give-up is for a run whose record is still open, not for an answer in the water.
func TestADrainKeepsTheWholeWindowForAnAnswerThatIsStillArriving(t *testing.T) {
	window := DrainWindow{Total: 1200 * time.Millisecond, Grace: 100 * time.Millisecond, Delivery: 200 * time.Millisecond}
	f := newDrainFixture(t, window)
	f.openARun(drainTestChat)
	f.drain.Begin()

	// The run reports its end inside the delivery wait its ended turn was promised. What it still owes
	// after that is the delivery and the closing of its record, and that is what the rest of the window is
	// for - the give-up is for a run whose record is still open, not for an answer in the water.
	go func() {
		time.Sleep(150 * time.Millisecond)
		f.runs.CloseRun(drainTestChat)
	}()

	start := time.Now()
	if err := f.drain.Finish(context.Background()); err != nil {
		t.Fatalf("Finish returned %v", err)
	}
	if elapsed := time.Since(start); elapsed < window.Total {
		t.Fatalf("Finish left after %v while an answer the delivering layer said was in the water was still unsettled (window %v)", elapsed, window.Total)
	}
	// It was announced, but only once the window was spent: an answer the delivering layer still says is
	// in the water is not what the give-up is for.
	got := f.chat.abandonments()
	if len(got) != 1 {
		t.Fatalf("abandonments = %v, want the conversation named once and only at the end of the window", got)
	}
	if got[0].waited < window.Total-time.Second {
		t.Fatalf("the drain gave up on an answer that was delivering after %v of a %v window", got[0].waited, window.Total)
	}
}
