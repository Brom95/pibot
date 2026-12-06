package manager

import (
	"context"
	"errors"
	"testing"

	"github.com/brom/pibot/internal/agent"
)

// TestARunEndedByProcessDeathLetsTheDeadSessionGo is the defect measured in the live journal of
// pibot.service on 2026-11-16 at 16:29:31: `onProcessExit chat=123456789 detached=false
// status="running" draft="3"`. The process that the self-restart wake-up had raised died in the same
// second it began, and the branch that treats such an exit as the run's end cleared the running mark and
// published the ending, but left the dead session bound to the chat. The reader's next message, at
// 16:30:59, therefore went to a session whose process was gone: the journal holds no line after that
// update, and the drain at 16:32:36 counted "1 run(s) in flight" 185 s after the death - the run record
// the bridge had opened for that very message, since bot.go opens it before the prompt leaves. His
// `/reboot` at 16:31:16 left no trace either. The other two shapes of exit already let the dead session
// go; this one has to as well, so that the next message reaches a host that exists.
func TestARunEndedByProcessDeathLetsTheDeadSessionGo(t *testing.T) {
	m := NewManager("", nil, t.TempDir(), 2)
	s := &Session{Manager: m, ConvID: convOf(42), Dir: t.TempDir(), ctx: context.Background()}
	m.mu.Lock()
	m.sessions[convOf(42)] = s
	m.mu.Unlock()
	s.mu.Lock()
	s.Status = "running"
	s.draftID = "3"
	s.mu.Unlock()

	m.onProcessExit(s)

	m.mu.Lock()
	held := m.sessions[convOf(42)]
	m.mu.Unlock()
	if held == s {
		t.Fatalf("the session of a process that died mid-run stayed bound to the chat: the next reader message is sent to a process that is gone, and the run record the bridge opened for it is never closed")
	}
	s.mu.Lock()
	status := s.Status
	s.mu.Unlock()
	if status == "running" {
		t.Fatalf("a dead process left the chat marked running: SendPrompt parks whatever it gets behind a run that no longer exists")
	}
}

// TestTheMessageAfterADeadMidRunProcessReachesTheRaisingDoor reads the same exit as the reader's next
// message. With the dead session gone from the chat's map, the centre is asked to raise a host for that
// chat; on a test centre no live-agent ports are wired, so the raising door answers the one fact it can
// state - agent.ErrHarnessGone (internal/manager/no_live_agent.go) - which is the answer that lets the
// bridge tell its reader the conversation is not being worked on. The measured event states what must not
// come back instead: the reader's message at 16:30:59 reached a session whose process had been gone for
// 88 s and answered neither with a run nor with a refusal, and the run record the bridge had opened for it
// stood until the drain was asked at 16:32:36. One message is one ask of that door: no waiting, and no
// control the reader has to pull.
func TestTheMessageAfterADeadMidRunProcessReachesTheRaisingDoor(t *testing.T) {
	m := NewManager("", nil, t.TempDir(), 2)
	dir := t.TempDir()
	s := &Session{Manager: m, ConvID: convOf(44), Dir: dir, ctx: context.Background()}
	m.mu.Lock()
	m.sessions[convOf(44)] = s
	m.mu.Unlock()
	s.mu.Lock()
	s.Status = "running"
	s.draftID = "3"
	s.mu.Unlock()

	m.onProcessExit(s)

	_, err := m.Reattach(context.Background(), 44, dir)
	if err == nil {
		t.Fatalf("the chat was handed a live session after its process died mid-run, and no host was raised for the next message")
	}
	if !errors.Is(err, agent.ErrHarnessGone) {
		t.Fatalf("the reader's next message did not reach the raising door: Reattach failed with %v, want the answer the live-agent-less centre gives (%v)", err, agent.ErrHarnessGone)
	}
}

// TestTheMessageAfterADeadMidRunProcessIsNotHandedTheDeadSession reads the same exit through the
// door the next reader message actually uses. Reattach answers a chat with the session it holds for it,
// so a dead session left in the map is a live agent that never was: the prompt of that message travels
// to a process that is gone, and the record opened for it is closed by no ending. The failing shape is
// Reattach handing back the very session whose process the bridge had just recorded as exited.
func TestTheNextMessageAfterADeadMidRunProcessIsNotHandedTheDeadSession(t *testing.T) {
	m := NewManager("/bin/false", nil, t.TempDir(), 2)
	dir := t.TempDir()
	s := &Session{Manager: m, ConvID: convOf(43), Dir: dir, ctx: context.Background()}
	m.mu.Lock()
	m.sessions[convOf(43)] = s
	m.mu.Unlock()
	s.mu.Lock()
	s.Status = "running"
	s.draftID = "3"
	s.mu.Unlock()

	m.onProcessExit(s)

	got, err := m.Reattach(context.Background(), 43, dir)
	if err == nil && got == s {
		t.Fatalf("Reattach handed the chat back the session of a process that died mid-run: the next prompt reaches a process that is gone instead of a host raised for it")
	}
}
