package manager

import (
	"context"
	"github.com/brom/pibot/internal/contract"
	"testing"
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
	a := newFakeAgent(m, convOf(72))
	m.detached[convOf(72)] = &Session{ConvID: convOf(72), Dir: "/tmp", live: true, detached: true}

	m.CloseAll(context.Background())

	if _, ok := m.detached[convOf(72)]; ok {
		t.Fatal("CloseAll left the detached chat in the pool: its agent outlives the daemon that started it")
	}
	// The centre holds no process, so what is read is the ask it made: the launcher was told to give
	// back the agent of this conversation. An agent nobody asked to release is an agent still running
	// in the unit's control group when the daemon exits.
	if a.releases != 1 || len(a.released) != 1 || a.released[0] != convOf(72) {
		t.Fatalf("CloseAll released %v (%d releases): the waiting chat still stands on a live agent",
			a.released, a.releases)
	}
}

// TestACloseAllStopsEveryProcessItHolds keeps the two pools from being read as one pool: a routed
// chat and a waiting chat must both end, and closing one must not quietly drop the other.
func TestACloseAllStopsEveryProcessItHolds(t *testing.T) {
	m := NewManager("", nil, "/tmp", 4)
	a := newFakeAgent(m, convOf(71))
	m.sessions[convOf(71)] = &Session{ConvID: convOf(71), Dir: "/tmp", live: true}
	m.detached[convOf(72)] = &Session{ConvID: convOf(72), Dir: "/tmp", live: true, detached: true}

	m.CloseAll(context.Background())

	if len(m.sessions) != 0 {
		t.Fatalf("CloseAll left %d routed chat(s) behind", len(m.sessions))
	}
	if len(m.detached) != 0 {
		t.Fatalf("CloseAll left %d waiting chat(s) behind", len(m.detached))
	}
	wanted := map[contract.ConversationID]bool{convOf(71): false, convOf(72): false}
	for _, conv := range a.released {
		if _, held := wanted[conv]; held {
			wanted[conv] = true
		}
	}
	for conv, released := range wanted {
		if !released {
			t.Fatalf("CloseAll released %v: a chat the pool holds is a live agent the launcher was never asked to give back (conv %s)", a.released, conv)
		}
	}
	if a.releases != 2 {
		t.Fatalf("CloseAll made %d release asks for two held chats: %v", a.releases, a.released)
	}
}
