package pi

import (
	"context"
	"errors"
	"testing"
	"time"
)

// This file holds the red test row 13.5 of layered-module-architecture was waiting on: a restart
// leaves agent children behind.
//
// Measured on the live daemon four times on 2026-11-04 (journalctl --user -u pibot.service, the
// systemd lines of each stop job): 13:11:37, 13:17:28, 17:17:57 and 17:28:54 each carry
// "Killing process ... (ripwire) with signal SIGKILL" and the same for "npm exec duckdu", "sh" and
// "node-MainThread"; the 2026-11-03 stop added "Unit process ... remains running after unit stopped"
// and "Found left-over process ... in control group while starting unit". Those are the agent's own
// tool processes: the pi instance of a chat starts them, and the adapter says plainly that what the
// child started is its own to close (internal/agent/pi/client.go:101-110, Setpgid making the group
// the adapter's subtree).
//
// The shape that keeps them alive is the detached pool. A chat between runs is detached
// (Manager.Detach at internal/pi/manager.go:747-760), which moves its session out of m.sessions and
// into m.detached, while CloseAll (manager.go:1025-1032) walks only m.sessions. The detached chat's
// pi process is therefore never stopped by the daemon: the stop job ends the daemon, systemd reaches
// whatever is still in the control group, and the children are killed by the supervisor instead of
// by the process that created them.

// TestACloseAllStopsTheProcessOfADetachedChat states the ask the shutdown has to answer: every pi
// process the manager still holds is ended, not only the ones currently routed to a chat. It fails
// while CloseAll walks only m.sessions - the detached client keeps accepting a send.
func TestACloseAllStopsTheProcessOfADetachedChat(t *testing.T) {
	m := NewManager("", nil, "/tmp", 4)
	waiting := newSilentClient()
	m.detached[convOf(72)] = &Session{ConvID: convOf(72), Dir: "/tmp", Client: waiting, detached: true}

	m.CloseAll(context.Background())

	if _, ok := m.detached[convOf(72)]; ok {
		t.Fatal("CloseAll left the detached chat in the pool: its pi process outlives the daemon that started it")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if _, err := waiting.Send(ctx, map[string]any{"type": "ping"}); !errors.Is(err, errStopped) {
		t.Fatalf("send to the detached chat after CloseAll = %v, want %v: the chat still holds a live pi process",
			err, errStopped)
	}
}

// TestACloseAllStopsEveryProcessItHolds keeps the two pools from being read as one pool: a routed
// chat and a waiting chat must both end, and closing one must not quietly drop the other.
func TestACloseAllStopsEveryProcessItHolds(t *testing.T) {
	m := NewManager("", nil, "/tmp", 4)
	routed := newSilentClient()
	waiting := newSilentClient()
	m.sessions[convOf(71)] = &Session{ConvID: convOf(71), Dir: "/tmp", Client: routed}
	m.detached[convOf(72)] = &Session{ConvID: convOf(72), Dir: "/tmp", Client: waiting, detached: true}

	m.CloseAll(context.Background())

	if len(m.sessions) != 0 {
		t.Fatalf("CloseAll left %d routed chat(s) behind", len(m.sessions))
	}
	if len(m.detached) != 0 {
		t.Fatalf("CloseAll left %d waiting chat(s) behind", len(m.detached))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	for name, client := range map[string]*Client{"routed": routed, "waiting": waiting} {
		if _, err := client.Send(ctx, map[string]any{"type": "ping"}); !errors.Is(err, errStopped) {
			t.Fatalf("%s chat: send after CloseAll = %v, want %v", name, err, errStopped)
		}
	}
}
