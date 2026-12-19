package manager

// emergency_stop_for_runs_row_7_tests — Drain::RequestReboot.
//
// Row 7 of emergency-stop-for-runs: "a reboot against a run in flight must reach the abandoned state
// and the door in one handling pass, where a held restart must still spend its window", and the live
// measurement behind it is the reader of 2026-11-06 07:09:44 whose restart waited behind a run that
// could not be ended, then waited the whole window: 4 min 18.7 s from the request to the door, against
// the 4 min 18.7 s window the unit declares.
//
// The tests are written against `drainWindow` — 2 s total, 150 ms grace — so the difference between a
// path that enters the states and a path that skips them is visible as elapsed time, and no test here
// waits on anything the production window would imply. The one test that measures the whole held window
// narrows its fixture instead of waiting longer (see its own comment).

import (
	"context"
	"github.com/brom/pibot/internal/contract"
	"testing"
	"time"
)

// TestARebootReachesTheAbandonedStateAndTheDoorInOnePass is the row's own claim, measured against a run
// that will not settle: by the time the request returns the record has been given up on and the door has
// been asked — and none of that arrived after a grace phase. Row 6.2 of this change took the polite cut out
// of this path on the reader's rule of 2026-11-16: the emergency spends no grace, no cut bound and no window,
// and the agent process behind the run goes with the unit's control group.
func TestARebootReachesTheAbandonedStateAndTheDoorInOnePass(t *testing.T) {
	f := newDrainFixture(t, drainWindow)
	f.openARun(drainTestChat)

	started := time.Now()
	outcome, err := f.drain.RequestReboot(context.Background(), drainTestChat, contract.StopCause("the reader asked for the daemon back now"))
	spent := time.Since(started)
	if err != nil {
		t.Fatalf("the request reached a door it should have had: %v", err)
	}
	if outcome != RestartIssued {
		t.Fatalf("outcome = %v, want RestartIssued: the door is asked in the same pass that cut the run", outcome)
	}
	// The grace phase is the state row 7 removes. A reboot that entered it would take at least the grace
	// before it could give the record up on, so the elapsed time is the measurement, not a courtesy bound.
	if spent >= drainWindow.Grace {
		t.Fatalf("the reboot spent %v against a grace of %v — it entered the states it is supposed to replace", spent, drainWindow.Grace)
	}
	if got := f.door.calls(); got != 1 {
		t.Fatalf("door calls = %d, want 1 in the same pass", got)
	}
	abandoned := f.chat.abandonments()
	if len(abandoned) != 1 || abandoned[0].conv != drainTestChat {
		t.Fatalf("the abandoned states = %+v, want this conversation abandoned once", abandoned)
	}
	// What the emergency path does to the agent is nothing at all: the polite order belongs to the drain, and
	// entering it is exactly the waiting this control exists to refuse.
	if got := f.driver.cutCount(); got != 0 {
		t.Fatalf("the emergency path asked %d agent turn(s) to end: a reboot spends no grace and no cut bound", got)
	}
	if marked := f.chat.markedChats(); len(marked) != 0 {
		t.Fatalf("the interface half was told about %v before a cut this control no longer makes", marked)
	}

	// And the drain that the restart brings does not sit down again in front of the record this request
	// already gave up on: that is the whole promise the reader was owed.
	f.drain.Begin()
	drained := time.Now()
	if err := f.drain.Finish(context.Background()); err != nil {
		t.Fatalf("Finish returned %v, want a drain that ends cleanly", err)
	}
	if spent := time.Since(drained); spent >= drainWindow.Grace {
		t.Fatalf("the drain after the reboot spent %v on a record the reboot already abandoned", spent)
	}
	if again := len(f.chat.abandonments()); again != 1 {
		t.Fatalf("the chat was given up on %d times, want once", again)
	}
}

// TestARebootLeavesAnotherChatsAnswerToTheOrdinaryDrain holds the half of row 7 the reader's own chat
// cannot show on its own. The emergency is the conversation he named; a run in somebody else's chat that
// is nearly finished is still worth its grace. So the give-up covers the named conversation alone, and
// the drain that follows still waits for the other one and gives it up on its own order.
func TestARebootLeavesAnotherChatsAnswerToTheOrdinaryDrain(t *testing.T) {
	f := newDrainFixture(t, drainWindow)
	f.openARun(drainTestChat)
	f.openARun(drainTestOther)

	if _, err := f.drain.RequestReboot(context.Background(), drainTestChat, contract.StopCause("the reader asked for the daemon back now")); err != nil {
		t.Fatalf("the request reached a door it should have had: %v", err)
	}
	if abandoned := f.chat.abandonments(); len(abandoned) != 1 || abandoned[0].conv != drainTestChat {
		t.Fatalf("the give-up covered %+v, want the named conversation and nothing else", abandoned)
	}

	f.drain.Begin()
	if err := f.drain.Finish(context.Background()); err != nil {
		t.Fatalf("Finish returned %v, want a drain that ends cleanly", err)
	}
	// The other conversation was waited for and then given up on by the drain itself, and it is the only one
	// the agent was asked to end: the emergency path for the named chat spends no cut of its own (row 6.2).
	if got := f.driver.cutCount(); got != 1 {
		t.Fatalf("the drain asked %d agent turns to end, want the other chat's from its own patience and none from the emergency press", got)
	}
	seen := map[contract.ConversationID]int{}
	for _, a := range f.chat.abandonments() {
		seen[a.conv]++
	}
	if seen[drainTestOther] != 1 {
		t.Fatalf("the other conversation was given up on %d times, want once, by the drain that kept its patience", seen[drainTestOther])
	}
	if seen[drainTestChat] != 1 {
		t.Fatalf("the named conversation was given up on %d times, want once", seen[drainTestChat])
	}
}

// TestARebootReachesTheDoorInOnePassWhereAHeldRestartNeverReachesIt is the comparison half of row 7, in
// one test so both paths are measured against the same fixture and the same window.
//
// Held first, and it is worth reading slowly, because this is the deadlock the reader of 2026-11-06
// 07:09 stood in. A request held behind a run that never settles is issued at that run's settle — see
// RequestRestart: "the drain window is never how a restart gets issued". So the drain spends its grace
// asking the agent to end the turn, spends the delivery wait the ended turn was promised, gives up on the
// record and tells the chat its answer was cut short — and the restart the reader asked for is *still
// held* at the end of it. Everything the drain can do for the answer it did; the door it never touched.
//
// The reboot is the same fixture and the same kind of run, and it reaches the door before the held path
// has finished its grace.
func TestARebootReachesTheDoorInOnePassWhereAHeldRestartNeverReachesIt(t *testing.T) {
	// A narrower window than the package default, and deliberately so: the claim here is the order the two
	// paths reach their states in, not the size of a production window, and a test that spends seconds
	// measuring a fixture's own numbers is a test that waits on a clock (AGENTS.md, "No real time in
	// tests"). Grace 60 ms, total 400 ms still separates "reached the door at once" from "spent the whole
	// window and never reached it".
	window := DrainWindow{Total: 400 * time.Millisecond, Grace: 60 * time.Millisecond}
	f := newDrainFixture(t, window)
	f.openARun(drainTestChat)

	heldStarted := time.Now()
	outcome, err := f.drain.RequestRestart(context.Background(), drainTestChat, contract.StopCause("the operator asked for the service to be brought back up"))
	if err != nil {
		t.Fatalf("the request reached a door it should have had: %v", err)
	}
	heldSpent := time.Since(heldStarted)
	if outcome != RestartHeld {
		t.Fatalf("outcome = %v, want RestartHeld: a run is in flight", outcome)
	}
	if heldSpent >= window.Grace {
		t.Fatalf("the held request spent %v where it should have returned the hold at once", heldSpent)
	}
	if got := f.door.calls(); got != 0 {
		t.Fatalf("the held request asked the door %d time(s); a held restart goes out at its run's settle", got)
	}

	f.drain.Begin()
	drained := time.Now()
	if err := f.drain.Finish(context.Background()); err != nil {
		t.Fatalf("Finish returned %v, want a drain that ends cleanly", err)
	}
	spent := time.Since(drained)
	if spent < window.Grace {
		t.Fatalf("the held restart's drain spent %v, less than its grace of %v — a run that never settled was cut short of its own patience", spent, window.Grace)
	}
	// The answer is not lost: the drain told the chat what it had to tell it.
	if abandoned := f.chat.abandonments(); len(abandoned) != 1 || abandoned[0].conv != drainTestChat {
		t.Fatalf("the abandoned states = %+v, want this conversation given up on once by the drain's own order", abandoned)
	}
	// And the door is the part the held path never reaches, which is the whole reason the emergency path
	// exists. Asserting it stays held is not admiring a flaw: it is the fact row 7 measures against.
	if got := f.door.calls(); got != 0 {
		t.Fatalf("the held request asked the door %d time(s) after the drain: issuing a restart from the drain window is what RequestRestart refuses to be", got)
	}
	if _, _, held := f.drain.HeldRestart(); !held {
		t.Fatalf("the request stopped being held without being issued — the reader would have been told nothing and got nothing")
	}

	// The same fixture, the same kind of run, measured the emergency way.
	reboot := newDrainFixture(t, window)
	reboot.openARun(drainTestChat)
	rebootStarted := time.Now()
	rebootOutcome, err := reboot.drain.RequestReboot(context.Background(), drainTestChat, contract.StopCause("the reader asked for the daemon back now"))
	rebootSpent := time.Since(rebootStarted)
	if err != nil {
		t.Fatalf("the reboot reached a door it should have had: %v", err)
	}
	if rebootOutcome != RestartIssued {
		t.Fatalf("reboot outcome = %v, want RestartIssued", rebootOutcome)
	}
	if rebootSpent >= window.Grace {
		t.Fatalf("the reboot spent %v against a grace of %v, while the held path spent %v and never reached the door", rebootSpent, window.Grace, spent)
	}
	if got := reboot.door.calls(); got != 1 {
		t.Fatalf("reboot door calls = %d, want 1", got)
	}
	if abandoned := reboot.chat.abandonments(); len(abandoned) != 1 || abandoned[0].conv != drainTestChat {
		t.Fatalf("the reboot left %+v abandoned, want this conversation's record given up on in the same pass", abandoned)
	}
}

// TestARebootAgainstAChatWithNothingInFlightStillAsksTheDoor keeps the emergency path honest about the
// ordinary case: a reader who reboots an idle daemon gets a restart, not a complaint. No run means no
// cut and no give-up — the two things that need a run to exist.
func TestARebootAgainstAChatWithNothingInFlightStillAsksTheDoor(t *testing.T) {
	f := newDrainFixture(t, drainWindow)

	outcome, err := f.drain.RequestReboot(context.Background(), drainTestChat, contract.StopCause("the reader asked for the daemon back now"))
	if err != nil {
		t.Fatalf("the request reached a door it should have had: %v", err)
	}
	if outcome != RestartIssued {
		t.Fatalf("outcome = %v, want RestartIssued", outcome)
	}
	if got := f.door.calls(); got != 1 {
		t.Fatalf("door calls = %d, want 1", got)
	}
	if got := f.driver.cutCount(); got != 0 {
		t.Fatalf("the agent was asked to end %d turn(s) when nothing was in flight", got)
	}
	if abandoned := f.chat.abandonments(); len(abandoned) != 0 {
		t.Fatalf("a chat with nothing in flight was given up on: %+v", abandoned)
	}
}

// TestARebootSupersedingAShutdownAsksTheDoorOnce holds the two facts that replaced the old refusal. The
// first is row 6.1: a drain already underway is not a reason the emergency control may answer with a refusal -
// measured 2026-11-16, that refusal is what the reader met while systemd's kill timer ran. The second is the
// half that stays true: the ask that supersedes a leaving must not become a second replacement when that
// leaving reaches its own end.
func TestARebootSupersedingAShutdownAsksTheDoorOnce(t *testing.T) {
	f := newDrainFixture(t, drainWindow)
	f.openARun(drainTestChat)
	f.drain.Begin()

	outcome, err := f.drain.RequestReboot(context.Background(), drainTestChat, contract.StopCause("the reader asked for the daemon back now"))
	if err != nil {
		t.Fatalf("RequestReboot returned %v, want the refusal as a value", err)
	}
	if outcome != RestartIssued {
		t.Fatalf("outcome = %v, want RestartIssued: a drain underway is not a reason the emergency control may refuse", outcome)
	}
	if got := f.door.calls(); got != 1 {
		t.Fatalf("the emergency path asked the door %d time(s), want the one ask that supersedes the drain", got)
	}
	if got := f.driver.cutCount(); got != 0 {
		t.Fatalf("the emergency path cut %d turn(s) on top of the shutdown's order", got)
	}
	if _, _, held := f.drain.HeldRestart(); held {
		t.Fatalf("the superseded ask stayed held: its ending would ask a second replacement")
	}
	if err := f.drain.Finish(context.Background()); err != nil {
		t.Fatalf("Finish returned %v", err)
	}
	if got := f.door.calls(); got != 1 {
		t.Fatalf("the door was asked %d time(s) for one emergency press, want one", got)
	}
}

// holdsWithin watches a condition until it holds or the ceiling passes, and answers whether it held. It
// exists for a goroutine to reach a state — a cut asked in a goroutine, a timer that fired — and never to
// outlast a bound the code under test owns. It answers a fact rather than an elapsed count on purpose: a
// count is read as a failure at zero, and zero is exactly what "it held at once" costs on a fast machine.
func holdsWithin(t *testing.T, ceiling time.Duration, cond func() bool) bool {
	t.Helper()
	deadline := time.Now().Add(ceiling)
	for {
		if cond() {
			return true
		}
		if !time.Now().Before(deadline) {
			return false
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// TestAnEmergencyAskEscalatesTheHeldRestartOfItsOwnChat is the reader's sequence of 2026-11-14, read out of
// the journal: /restart at 19:34:00 (held behind the run his message had started), /reboot at 19:34:11, and
// the answer he got was "the restart is already running — I will not start it a second time". The new process came up at
// 19:35:24, 84 s after the first request, with the emergency control adding nothing to that wait: the request
// it refused to honour was itself the only thing that could not reach the door, because a held restart fires
// at a run's ending and that run had none.
//
// So the emergency ask that names a conversation whose restart is held behind its own run escalates that
// request: the give-up, the door asked once for the pair, and no polite cut spent on the way (row 6.2).
func TestAnEmergencyAskEscalatesTheHeldRestartOfItsOwnChat(t *testing.T) {
	f := newDrainFixture(t, drainWindow)
	f.openARun(drainTestChat)

	outcome, err := f.drain.RequestRestart(context.Background(), drainTestChat, contract.StopCause("the operator asked for the service to be brought back up"))
	if err != nil || outcome != RestartHeld {
		t.Fatalf("the first ask: outcome=%v err=%v, want RestartHeld behind the run in flight", outcome, err)
	}
	if got := f.door.calls(); got != 0 {
		t.Fatalf("the held ask asked the door %d time(s), want none: it waits at its run's ending", got)
	}

	outcome, err = f.drain.RequestReboot(context.Background(), drainTestChat, contract.StopCause("the reader asked for the daemon to come back up now, run in flight and all"))
	if err != nil {
		t.Fatalf("the emergency ask could not reach the door it was owed: %v", err)
	}
	if outcome == RestartAlreadyPending {
		t.Fatalf("the emergency ask was collapsed into the request it came to replace — the answer of 2026-11-14, measured at 84 s of standing still")
	}
	if outcome != RestartIssued {
		t.Fatalf("outcome = %v, want RestartIssued", outcome)
	}
	if got := f.door.calls(); got != 1 {
		t.Fatalf("the held ask and the emergency ask together asked the door %d time(s), want exactly one", got)
	}
	if abandoned := f.chat.abandonments(); len(abandoned) != 1 || abandoned[0].conv != drainTestChat {
		t.Fatalf("the give-up covered %+v, want the named conversation given up on in the same pass", abandoned)
	}
	// The escalation does not ask the agent politely to end the turn: what ends the held request's wait is the
	// give-up plus one ask at the door, and the process behind the run leaves with the unit.
	if got := f.driver.cutCount(); got != 0 {
		t.Fatalf("the escalation asked %d agent turn(s) to end: the emergency spends no cut bound", got)
	}
	if _, _, held := f.drain.HeldRestart(); held {
		t.Fatalf("a request stayed held after the escalation asked the door: its ending would ask a second replacement")
	}
	// The ending the held request was waiting behind arrives later, and asks nothing.
	if outcome, err := f.drain.RunSettled(context.Background(), drainTestChat); outcome != RestartNothingPending || err != nil {
		t.Fatalf("the ending after the escalation: outcome=%v err=%v, want RestartNothingPending", outcome, err)
	}
	if got := f.door.calls(); got != 1 {
		t.Fatalf("the door was asked %d time(s) for one reader's complaint, want one", got)
	}
}

// TestAnEmergencyAskSupersedesARequestHeldBehindAnotherChat keeps the other half of the live requirement
// `A held restart and an emergency reboot are different requests`: the conversation whose restart is held is
// not cut by somebody else's emergency, and its run keeps the grace the ordinary drain gives it. What the
// escalation does reach is the door: one replacement was asked, so the held request is superseded rather than
// left to ask a second one at its own ending.
func TestAnEmergencyAskSupersedesARequestHeldBehindAnotherChat(t *testing.T) {
	f := newDrainFixture(t, drainWindow)
	f.openARun(drainTestOther)
	f.openARun(drainTestChat)

	if outcome, err := f.drain.RequestRestart(context.Background(), drainTestOther, contract.StopCause("the operator asked for the service to be brought back up")); err != nil || outcome != RestartHeld {
		t.Fatalf("the other chat's ask: outcome=%v err=%v, want RestartHeld behind its run", outcome, err)
	}
	if outcome, err := f.drain.RequestReboot(context.Background(), drainTestChat, contract.StopCause("the reader asked for the daemon to come back up now, run in flight and all")); err != nil || outcome != RestartIssued {
		t.Fatalf("the emergency ask: outcome=%v err=%v, want RestartIssued and not a refusal that another chat asked first", outcome, err)
	}
	if got := f.door.calls(); got != 1 {
		t.Fatalf("door calls = %d, want one for the pair", got)
	}
	if abandoned := f.chat.abandonments(); len(abandoned) != 1 || abandoned[0].conv != drainTestChat {
		t.Fatalf("the give-up covered %+v, want only the conversation the emergency named — the other chat's answer is still worth its grace", abandoned)
	}
	if _, _, held := f.drain.HeldRestart(); held {
		t.Fatalf("the request held behind the other chat stayed held after a replacement was asked: its ending would ask a second one")
	}
	if outcome, err := f.drain.RunSettled(context.Background(), drainTestOther); outcome != RestartNothingPending || err != nil {
		t.Fatalf("the other chat's ending after the supersession: outcome=%v err=%v, want RestartNothingPending", outcome, err)
	}
	if got := f.door.calls(); got != 1 {
		t.Fatalf("the door was asked %d time(s), want one: the superseded request must not fire", got)
	}
}
