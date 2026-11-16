package manager

// Section 8 of the-agent-restarts-its-own-host: a host that ended by the reader's own accepted ask owes its
// conversation two things - one line in the chat at the moment it ends, and a wake-up that starts a run of its
// own from the ask the marker carries. The live act this is written against is 2026-11-14 20:42:05: the run had
// settled, the ask had been accepted sixteen minutes earlier, the host ended, and the conversation held nothing
// at all until its reader wrote «с моей точки зрения ты просто завис» at 20:44:50 - 2 min 45 s of a chat that
// looked like a hung agent (openspec/changes/the-agent-restarts-its-own-host/research-self-wake-silence-2026-11-14.md).
//
// The marker is the only thing both sides can read, so these tests write exactly the file the extension writes -
// the same path the bridge derives, the same fields the asking side writes - rather than a stand-in for it.

import (
	"context"
	"encoding/json"
	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// writeSelfRestartMarker lays the marker in the cache home the test set, for the directory the session runs in,
// with the fields the asking process writes: the accepted moment in milliseconds, the window it honoured, and
// the reader's ask in its own words.
func writeSelfRestartMarker(t *testing.T, dir string, at time.Time, window time.Duration, note string) {
	t.Helper()
	path := selfRestartMarkerFile(dir)
	if path == "" {
		t.Fatal("the marker path could not be derived for this directory")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("the marker directory cannot be made: %v", err)
	}
	body, err := json.Marshal(map[string]any{"at": at.UnixMilli(), "windowMs": window.Milliseconds(), "note": note})
	if err != nil {
		t.Fatalf("the marker cannot be written: %v", err)
	}
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatalf("the marker cannot be written: %v", err)
	}
}

// TestTheMarkerFileTheBridgeReadsIsTheOneTheAskingProcessWrites is row 8.3's other half. The extension derives
// the name itself - sha256 over the directory pi was started in, sixteen hex digits - and the bridge derives it
// again on its side. Two derivations of one name agree or the wake-up never happens, and the pair the machine
// holds is the proof: the directory /media/brom/storage/Projects/personal/pibot and the file
// 74f158241a1ea1ac.json that its 19:26:32 ask left behind.
func TestTheMarkerFileTheBridgeReadsIsTheOneTheAskingProcessWrites(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)

	got := selfRestartMarkerFile("/media/brom/storage/Projects/personal/pibot")
	if want := filepath.Join(cache, "pibot", "self-restart"); filepath.Dir(got) != want {
		t.Fatalf("the marker lives in %q, want it under %q", filepath.Dir(got), want)
	}
	if name := filepath.Base(got); name != "74f158241a1ea1ac.json" {
		t.Fatalf("the marker of that directory is named %q, want 74f158241a1ea1ac.json - the name the live ask of 2026-11-14 19:26:32 wrote, read back from ~/.cache/pibot/self-restart/", name)
	}
	if empty := selfRestartMarkerFile(""); empty != "" {
		t.Fatalf("a session with no directory resolved derived %q: with no directory there is no name to ask about", empty)
	}
}

// TestTheExitOfASelfRestartedHostSaysOneLineAndOwesItsWakeUp is the exit half of the act. The host died with its
// run already settled (status="idle" draft="1", the journal of 20:42:05), which is the state the row 5.2 branch
// reaches - and that branch, before this change, published nothing the reader could see.
func TestTheExitOfASelfRestartedHostSaysOneLineAndOwesItsWakeUp(t *testing.T) {
	logs := captureLog(t)
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)

	m := NewManager("", nil, "", 2)
	out := make(chan contract.Event, 8)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	s := &Session{ConvID: convOf(21), Dir: "/media/brom/storage/Projects/personal/pibot", Status: "idle", Manager: m,
		ctx: context.Background(), draftID: "1"}
	// The ask was accepted, and the host lived another minute and a half before its run settled and it ended:
	// 19:26:32 accepted, 19:27:54 ended in the live act. A marker inside its window is what makes an exit a
	// restart, and a marker outside it is tested by TestAnAskWhoseWindowClosedIsNotAMissingWakeUp.
	writeSelfRestartMarker(t, s.Dir, time.Now().Add(-90*time.Second), 10*time.Minute, "Тап читателя: «сделай возможность перезапуска с wake up message»")

	m.onProcessExit(s)

	deadline := time.After(2 * time.Second)
	var report *contract.Block
	for report == nil {
		select {
		case ev := <-out:
			if ev.Kind == contract.AgentReport && ev.Block != nil && ev.Block.Report.Kind == contract.ReportSelfRestartHostEnded {
				report = ev.Block
			}
		case <-deadline:
			t.Fatalf("the chat was never told its host ended: the journal was:\n%s", logs.String())
		}
	}
	if got := countLines(logs, "self-restart exit chat=21:"); got != 1 {
		t.Fatalf("the exit said %d journal lines about the ask it read, want one: %q", got, logs.String())
	}
	// The drive runs beside the exit, and this centre has no working directory bound to chat 21: the debt must
	// come back owed rather than be spent on a session that could not be raised.
	if !waitsWithin(t, 2*time.Second, func() bool {
		m.stateMu.Lock()
		_, held := m.selfWake[convOf(21)]
		m.stateMu.Unlock()
		return held
	}) {
		t.Fatalf("the wake-up was not left owed after its drive failed: %q", logs.String())
	}
	if !waitsWithin(t, 2*time.Second, func() bool {
		return countLines(logs, "self-restart wake-up for chat=21 is kept owed") == 1
	}) {
		t.Fatalf("a wake-up that could not be driven did not say so: %q", logs.String())
	}
	wake, held := m.takeSelfWake(convOf(21))
	if !held {
		t.Fatal("the conversation ended by an accepted ask and owes nothing to its next process")
	}
	if !strings.Contains(wake.Ask, "wake up message") {
		t.Fatalf("the ask that travels to the next process is %q, want the reader's own words as the marker held them", wake.Ask)
	}
}

// TestAnOrdinaryProcessDeathOwesNoWakeUpAndSaysNothing keeps the marker as the only thing that makes an exit a
// restart: a process that died of any other cause must not leave a line in the chat or a prompt owed, because a
// wake-up spoken for a restart nobody asked for is a lie about the bridge.
func TestAnOrdinaryProcessDeathOwesNoWakeUpAndSaysNothing(t *testing.T) {
	logs := captureLog(t)
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)

	m := NewManager("", nil, "", 2)
	out := make(chan contract.Event, 8)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	s := &Session{ConvID: convOf(22), Dir: "/tmp/a-project-with-no-marker", Status: "idle", Manager: m,
		ctx: context.Background(), draftID: "3"}
	m.onProcessExit(s)

	if held := m.selfWakeOwedFor(convOf(22)); held {
		t.Fatal("an ordinary death was read as a self-restart: the conversation owes a wake-up nobody asked for")
	}
	if got := countLines(logs, "self-restart exit chat=22"); got != 0 {
		t.Fatalf("an ordinary death said %d lines about a self-restart, want none: %q", got, logs.String())
	}
	for {
		select {
		case ev := <-out:
			if ev.Kind == contract.AgentReport && ev.Block != nil &&
				(ev.Block.Report.Kind == contract.ReportSelfRestartHostEnded || ev.Block.Report.Kind == contract.ReportSelfRestartWakeUp) {
				t.Fatalf("an ordinary death spoke a self-restart line to the chat: %+v", ev.Block.Report)
			}
		default:
			return
		}
	}
}

// TestAnAskWhoseWindowClosedIsNotAMissingWakeUp tests the other side of the bound: the marker is durable and the
// window is not, so an ask accepted long ago is an act that already happened rather than a wake-up still owed.
// An agent woken an hour after its own restart would be a run the reader never asked for.
func TestAnAskWhoseWindowClosedIsNotAMissingWakeUp(t *testing.T) {
	logs := captureLog(t)
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)

	m := NewManager("", nil, "", 2)
	s := &Session{ConvID: convOf(23), Dir: "/tmp/a-project-with-an-old-marker", Status: "idle", Manager: m,
		ctx: context.Background(), draftID: "1"}
	writeSelfRestartMarker(t, s.Dir, time.Now().Add(-40*time.Minute), 10*time.Minute, "an accepted ask of an earlier act")

	m.onProcessExit(s)

	if held := m.selfWakeOwedFor(convOf(23)); held {
		t.Fatal("an ask whose window closed sixteen minutes ago still owed a wake-up: the window is the whole of the bound")
	}
	if got := countLines(logs, "self-restart exit chat=23"); got != 0 {
		t.Fatalf("an out-of-window marker spoke %d lines, want none: %q", got, logs.String())
	}
}

// TestAWokenSessionThatOwesItsOwnWakeUpIsWokenWithTheAsk is the session-start door: when the session comes up by
// some other path (the next reader message, or a warm of a remembered session), the debt is spent there and the
// agent is handed the reader's ask, not the generic reboot sentence.
func TestAWokenSessionThatOwesItsOwnWakeUpIsWokenWithTheAsk(t *testing.T) {
	logs := captureLog(t)
	m, _ := aChatRememberedWithARecord(t, 24, userTurn("the work that was left"), assistantTurn("stop", "the report that closed it"))
	door := wireTheAgentDoor(m)

	m.noteSelfWake(convOf(24), owedSelfWake{Ask: "Тап читателя: «чтобы ты мог сам себя разбудить после перезагрузки»", At: time.Now().Add(-90 * time.Second)})
	wakeRememberedSession(t, m, 24)

	spoken := door.only(t, "the wake-up of a session that owes its own restart")
	if spoken.Purpose != agent.PurposeSelfWake {
		t.Fatalf("the agent was woken with purpose=%q, want the self-wake purpose that says who ended the host and why", spoken.Purpose)
	}
	if !strings.Contains(spoken.Reason, "сам себя разбудить после перезагрузки") {
		t.Fatalf("the reader's ask did not travel into the wake-up prompt: %q", spoken.Reason)
	}
	if countLines(logs, "self-restart wake-up of chat=24 spent at its session wake-up") != 1 {
		t.Fatalf("the spend at the session wake-up was not said out loud: %q", logs.String())
	}

	// The debt is one per accepted ask: a session that comes up again - by a reader message, or by another warm -
	// is handed nothing of the kind.
	if held := m.selfWakeOwedFor(convOf(24)); held {
		t.Fatal("the wake-up survived being spent: the next start of this session would wake the agent again")
	}
	// The same door announceReboot asks, asked a second time: it answers that nothing is owed, so the next start
	// of this session speaks the ordinary wake-up sentence and no other. No second warm here - the session is
	// already raised in this centre, and a test that warms it again spends thirty seconds sitting in an rpc that
	// has no pi behind it, which is a test waiting on a clock.
	if again, owed := m.selfWakePromptFor(24, m.LastDir(24)); owed {
		t.Fatalf("the same ask was owed a second time, and it would hand the agent purpose=%q reason=%q", again.Purpose, again.Reason)
	}
}

// TestTheSelfWakeDriveWakesTheAgentOnceWithTheAskAndSaysOneLine is the drive the exit starts: the prompt opens a
// run the reader never typed, and the chat is told that is what happened, with the age of the window beside it.
func TestTheSelfWakeDriveWakesTheAgentOnceWithTheAskAndSaysOneLine(t *testing.T) {
	logs := captureLog(t)
	m, _ := aChatRememberedWithARecord(t, 25, userTurn("the work that was left"), assistantTurn("stop", "the report that closed it"))
	door := wireTheAgentDoor(m)
	out := make(chan contract.Event, 8)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	m.noteSelfWake(convOf(25), owedSelfWake{Ask: "Тап читателя: «продолжай»", At: time.Now().Add(-2 * time.Minute)})
	m.driveSelfWake(25)

	spoken := door.only(t, "the drive the exit starts")
	if spoken.Purpose != agent.PurposeSelfWake || !strings.Contains(spoken.Reason, "«продолжай»") {
		t.Fatalf("the woken agent was handed purpose=%q reason=%q, want the self-wake purpose carrying the ask it was owed", spoken.Purpose, spoken.Reason)
	}

	var elapsed time.Duration
	deadline := time.After(2 * time.Second)
	for elapsed == 0 {
		select {
		case ev := <-out:
			if ev.Kind == contract.AgentReport && ev.Block != nil && ev.Block.Report.Kind == contract.ReportSelfRestartWakeUp {
				elapsed = ev.Block.Report.Elapsed
			}
		case <-deadline:
			t.Fatalf("the chat was never told its agent woke itself: the journal was:\n%s", logs.String())
		}
	}
	if elapsed < 100*time.Second || elapsed > 3*time.Minute {
		t.Fatalf("the wake-up line carries the age %v, want the minutes between the accepted ask and this wake-up", elapsed)
	}
	if got := countLines(logs, "self-restart wake-up driven to chat=25"); got != 1 {
		t.Fatalf("the drive said %d journal lines about the wake-up, want one: %q", got, logs.String())
	}

	// And the drive does not wake the same conversation twice for one ask.
	m.driveSelfWake(25)
	if n := door.count(); n != 1 {
		t.Fatalf("one accepted ask woke this conversation %d times, want one", n)
	}
}

func waitsWithin(t *testing.T, limit time.Duration, ok func() bool) bool {
	t.Helper()
	deadline := time.Now().Add(limit)
	for time.Now().Before(deadline) {
		if ok() {
			return true
		}
		time.Sleep(5 * time.Millisecond)
	}
	return false
}

// TestTheWakeUpDebtSurvivesABridgeThatDiedBeforeDrivingIt is row 8.5. The marker outlives the process that wrote
// it, and a debt kept only in a bridge's memory dies with that bridge: a reader who restarts the service between
// his agent host ending and the wake-up would get the ordinary reboot sentence and no ask. The record written
// beside the marker is what makes the debt as durable as the act that created it.
func TestTheWakeUpDebtSurvivesABridgeThatDiedBeforeDrivingIt(t *testing.T) {
	logs := captureLog(t)
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)

	// The first bridge process: the exit is seen, the debt is written, and that process is never heard from again
	// - which is exactly the window in which a service restart would land.
	first, record := aChatRememberedWithARecord(t, 26, userTurn("the work that was left"), assistantTurn("stop", "the report that closed it"))
	dir := filepath.Dir(record)
	first.noteSelfWake(convOf(26), owedSelfWake{Ask: "Тап читателя: «сам себя разбудить после перезагрузки»", At: time.Now().Add(-3 * time.Minute), Dir: dir})
	if _, ok := readSelfWakeRecord(dir); !ok {
		t.Fatalf("the debt of that exit was never written next to the marker at %s: %q", selfRestartWakeFile(dir), logs.String())
	}

	// The second bridge process, over the same state and the same cache: it remembers nothing, and the record is
	// all it has.
	second := aCentreOverTheSameRecords(t, 26, record)
	door := wireTheAgentDoor(second)
	wakeRememberedSession(t, second, 26)

	spoken := door.only(t, "the first wake-up of a session whose debt was written by a bridge that died")
	if spoken.Purpose != agent.PurposeSelfWake || !strings.Contains(spoken.Reason, "сам себя разбудить после перезагрузки") {
		t.Fatalf("the bridge that inherited the debt woke the agent with purpose=%q reason=%q, want the self-wake purpose carrying the ask the record holds", spoken.Purpose, spoken.Reason)
	}
	if countLines(logs, "is owed from the record of a bridge that did not live to drive it") != 1 {
		t.Fatalf("the inherited debt was spent without saying where it came from: %q", logs.String())
	}
}

// TestASpentWakeUpIsNotOwedAgainToAFreshProcessInTheSameWindow keeps the durable half from becoming a loop: the
// record says spent, and a third process reading the same directory inside the same window owes nothing - which
// is the bound the in-memory mark used to be the only keeper of.
func TestASpentWakeUpIsNotOwedAgainToAFreshProcessInTheSameWindow(t *testing.T) {
	logs := captureLog(t)
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)

	first, record := aChatRememberedWithARecord(t, 27, userTurn("the work that was left"), assistantTurn("stop", "the report that closed it"))
	dir := filepath.Dir(record)
	wireTheAgentDoor(first)
	first.noteSelfWake(convOf(27), owedSelfWake{Ask: "Тап читателя: «продолжай»", At: time.Now().Add(-time.Minute), Dir: dir})
	first.driveSelfWake(27)

	rec, ok := readSelfWakeRecord(dir)
	if !ok {
		t.Fatalf("the debt record of that conversation is gone: %q", logs.String())
	}
	// The hand-over claims the wake-up; it does not spend it. What spends it is the ending of the run it opened
	// reaching the conversation with something delivered (row 3.1 of restart-ends-the-host-and-stop-ends-the-bridge,
	// whose measured act spent the debt in the second the woken process died with nothing to show for it).
	if rec.SpentMs != 0 || rec.ClaimedMs == 0 {
		t.Fatalf("the hand-over of a wake-up did not leave a claim without a spent stamp: %+v (ok=%v) %q", rec, ok, logs.String())
	}
	first.settleSelfWake(convOf(27), true)
	if rec, ok = readSelfWakeRecord(dir); !ok || rec.SpentMs == 0 {
		t.Fatalf("the delivered ending of the woken run did not spend the wake-up: %+v (ok=%v) %q", rec, ok, logs.String())
	}

	second := aCentreOverTheSameRecords(t, 27, record)
	door := wireTheAgentDoor(second)
	wakeRememberedSession(t, second, 27)
	// The second process still says what a new process always says to a session it raises - that is not the debt.
	// What must not be said again is the wake-up with the ask in it.
	spoken := door.only(t, "the wake-up of a session whose self-wake was already spent")
	if spoken.Purpose == agent.PurposeSelfWake {
		t.Fatalf("a wake-up already spent was handed to a fresh process again: reason=%q", spoken.Reason)
	}
	if rec2, ok := readSelfWakeRecord(dir); !ok || rec2.SpentMs == 0 {
		t.Fatalf("the record stopped saying spent: %+v (ok=%v)", rec2, ok)
	}
}
