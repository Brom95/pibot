package manager

// Row 5.7 of work-resumes-on-the-readers-word: a host that ends after the ask's window closed still owes its
// conversation the wake-up.
//
// Measured live 2026-11-17: the reader's standing word armed a self-restart ask at 11:48:24 with the machine's
// ten-minute window; pi did not reach the moment its own guard asks for until 12:05:15, seventeen minutes later,
// and the host pid 2196729 ended at 12:05:16 ("self-restart: the run settled with the ask armed: pi is asked to
// shut down now", then "pi stderr pid=2196729 ended; its error stream tail follows"). By then the marker's window
// had closed, so selfRestartAsk answered "nothing is owed": no "self-restart exit chat=" line in the journal
// (service_journal find over 12:04 onward: six matched lines, none of them an exit line), no wake-up driven, and
// the conversation heard nothing for nineteen minutes until its reader wrote "Но работа не продолжилась" at
// 12:24. The window is a bound on how often a host may ask to end itself; it was never a test of whether the host
// that asked is the host that just died. That question has a direct answer: an ask armed after this host began
// belongs to this host.

import (
	"context"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

// The measured shape: a host raised fifty minutes ago, an ask armed twenty minutes ago whose marker carries a
// ten-minute window, and an exit seen now. The ask is older than its window and younger than its host, so the
// conversation is owed the line and the wake-up.
func TestAHostThatOutlivedItsAskWindowStillWakesItsConversation(t *testing.T) {
	logs := captureLog(t)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	dir := t.TempDir()

	m := NewManager("", nil, "", 2)
	out := make(chan contract.Event, 8)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	s := &Session{ConvID: convOf(4321), Dir: dir, Status: "idle", Manager: m, ctx: context.Background(), draftID: "9"}
	s.hostStartedAt = time.Now().Add(-50 * time.Minute)
	writeSelfRestartMarker(t, dir, time.Now().Add(-20*time.Minute), 10*time.Minute, "the reader tapped, and pi took twenty minutes to reach its quiet moment")

	m.onProcessExit(s)

	if !waitsWithin(t, 2*time.Second, func() bool { return countLines(logs, "self-restart exit chat=4321:") == 1 }) {
		t.Fatalf("the exit of a host that had an accepted ask of its own said nothing about it: %q", logs.String())
	}
	// The drive runs beside the exit and this centre has no directory bound to chat 4321, so the debt must be
	// left owed rather than spent on a session that cannot be raised - the same reading selfwake_test.go holds.
	if !waitsWithin(t, 2*time.Second, func() bool {
		m.stateMu.Lock()
		_, held := m.selfWake[convOf(4321)]
		m.stateMu.Unlock()
		return held
	}) {
		t.Fatalf("the wake-up of an out-of-window ask was not left owed: %q", logs.String())
	}
	sawLine := false
	for report := range out {
		if report.Kind == contract.AgentReport && report.Block != nil &&
			report.Block.Report.Kind == contract.ReportSelfRestartHostEnded {
			sawLine = true
			break
		}
	}
	if !sawLine {
		t.Fatalf("the chat was never told its host ended by the ask it confirmed: %q", logs.String())
	}
}

// The marker is durable and the host that wrote it is not. An ask armed before this host began is an act of an
// earlier process, and waking a conversation for it is the lie the window used to stand in for: the exit line
// stays unsaid and nothing is owed.
func TestAnAskArmedBeforeThisHostBeganOwesNoWakeUp(t *testing.T) {
	logs := captureLog(t)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	dir := t.TempDir()

	m := NewManager("", nil, "", 2)
	s := &Session{ConvID: convOf(4322), Dir: dir, Status: "idle", Manager: m, ctx: context.Background(), draftID: "1"}
	s.hostStartedAt = time.Now().Add(-5 * time.Minute)
	writeSelfRestartMarker(t, dir, time.Now().Add(-40*time.Minute), 10*time.Minute, "an ask of an earlier host, kept on disk")

	m.onProcessExit(s)

	if m.selfWakeOwedFor(convOf(4322)) {
		t.Fatal("a marker older than this host was read as this host's own accepted ask")
	}
	if got := countLines(logs, "self-restart exit chat=4322"); got != 0 {
		t.Fatalf("an ask that predates this host spoke %d exit lines, want none: %q", got, logs.String())
	}
}

// Where the host's own beginning is not known - a session the bridge rebuilt around a process it did not raise,
// and every test that never raised one - the window stays the whole of the bound, exactly as it was before this
// row. The identity reading adds an answer where the fact is held; it does not remove the bound where it is not.
func TestAnUnknownHostStartKeepsTheWindowAsTheBound(t *testing.T) {
	logs := captureLog(t)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	dir := t.TempDir()

	m := NewManager("", nil, "", 2)
	s := &Session{ConvID: convOf(4323), Dir: dir, Status: "idle", Manager: m, ctx: context.Background(), draftID: "1"}
	writeSelfRestartMarker(t, dir, time.Now().Add(-20*time.Minute), 10*time.Minute, "an ask whose host start this centre never stamped")

	m.onProcessExit(s)

	if m.selfWakeOwedFor(convOf(4323)) {
		t.Fatal("with no host start recorded, the exit of an out-of-window ask was read as owed: the window is the fallback")
	}
	if got := countLines(logs, "self-restart exit chat=4323"); got != 0 {
		t.Fatalf("an unstamped host's out-of-window marker spoke %d lines, want none: %q", got, logs.String())
	}
}

// The last clause of the row's Verify line: an ask the same window has already woken once still owes nothing. A
// death is noticed more than once - the retirement path and a request released with ErrProcessGone both end in
// onProcessExit - and a wake-up driven twice for one tap is a run the reader asked for once.
func TestAnAskAlreadyAnsweredOnceIsNotAnsweredAgain(t *testing.T) {
	logs := captureLog(t)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	dir := t.TempDir()

	m := NewManager("", nil, "", 2)
	s := &Session{ConvID: convOf(4324), Dir: dir, Status: "idle", Manager: m, ctx: context.Background(), draftID: "1"}
	s.hostStartedAt = time.Now().Add(-50 * time.Minute)
	at := time.Now().Add(-20 * time.Minute)
	writeSelfRestartMarker(t, dir, at, 10*time.Minute, "one tap, answered once")

	m.noteSelfRestartExit(s)
	if !waitsWithin(t, 2*time.Second, func() bool { return countLines(logs, "self-restart exit chat=4324:") == 1 }) {
		t.Fatalf("the first notice of the death said nothing: %q", logs.String())
	}

	// The same death, noticed again: same conversation, same marker, same ask.
	m.noteSelfRestartExit(s)

	if got := countLines(logs, "self-restart exit chat=4324:"); got != 1 {
		t.Fatalf("one accepted ask was answered %d times: the second notice spoke again about an ask already woken: %q", got, logs.String())
	}
	if got := countLines(logs, "self-restart wake-up for chat=4324"); got > 1 {
		t.Fatalf("the same wake-up was driven %d times for one tap, want at most one: %q", got, logs.String())
	}
}
