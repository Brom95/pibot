package manager

// Row 5.1 of restart-ends-the-host-and-stop-ends-the-bridge, the half the second live measurement found. The
// machine's own journal at 2026-11-16 20:39:08: the reader accepted a new self-restart at 20:38:43, the host
// ended at the run's settle, and in the same second the bridge said
//
//	the self-restart wake-up of chat=123456789 is given up on: 2 wake-up(s) of the ask of
//	2026-11-16T20:38:43+03:00 reached the conversation with nothing
//
// for an ask that had never been offered once. The count of two belongs to the PREVIOUS ask (accepted at
// 20:18:47 and exhausted by two claims that reached nothing), and the record that carries it lies beside the
// marker in the project directory - the one place two asks of one conversation share. Nothing in that record
// tied the count to the ask it was counting, so the second tap was given up on before it was ever tried, and
// the conversation was left with a line saying its wake-up had failed twice and no wake-up at all.

import (
	"testing"
	"time"

	"github.com/brom/pibot/internal/agent"
)

// TestAnAskAcceptedAfterAnExhaustedOneIsStillOwedItsWakeUp is that act: one accepted ask is worked to its
// bound, a second ask is accepted afterwards in the same directory, and the second is owed its wake-up and
// driven to the agent. Today it is given up on before it is offered, and no prompt reaches the agent.
func TestAnAskAcceptedAfterAnExhaustedOneIsStillOwedItsWakeUp(t *testing.T) {
	logs := captureLog(t)
	chatID := int64(31)
	m, _ := aChatRememberedWithARecord(t, chatID, userTurn("the work that was left"), assistantTurn("stop", "the report that closed it"))
	door := wireTheAgentDoor(m)
	dir := m.LastDir(chatID)
	if dir == "" {
		t.Fatal("the remembered chat carries no directory, so the record beside the marker has no place to lie")
	}

	// The first ask: accepted, handed twice, and both times the run it raised reached the conversation with
	// nothing. That is the bound of maxSelfWakeClaims, and the journal says so once.
	first := time.Now().Add(-20 * time.Minute)
	firstAsk := "the reader chose 'restart the host now' for the first time"
	writeSelfRestartMarker(t, dir, first, 10*time.Minute, firstAsk)
	m.noteSelfWake(convOf(chatID), owedSelfWake{Ask: firstAsk, At: first, Dir: dir})
	for i := 0; i < maxSelfWakeClaims; i++ {
		if _, held := m.takeSelfWake(convOf(chatID)); !held {
			t.Fatalf("the first ask stopped being offered at claim %d of %d", i+1, maxSelfWakeClaims)
		}
		m.settleSelfWake(convOf(chatID), false)
	}
	if m.selfWakeOwedFor(convOf(chatID)) {
		t.Fatal("the first ask is still owed after its claims were spent")
	}
	if countLines(logs, "is given up on") != 1 {
		t.Fatalf("the exhausted ask was not given up on exactly once: %q", logs.String())
	}

	// The second ask, accepted later in the same conversation and the same directory. It has never been
	// offered, so it owes its wake-up and must be driven.
	second := time.Now().Add(-25 * time.Second)
	secondAsk := "the reader chose 'restart the host now' a second time"
	writeSelfRestartMarker(t, dir, second, 10*time.Minute, secondAsk)
	m.noteSelfWake(convOf(chatID), owedSelfWake{Ask: secondAsk, At: second, Dir: dir})

	if rec := readSelfWakeRecordForTest(t, dir); rec.AtMs != second.UnixMilli() || rec.Attempt != 0 {
		t.Fatalf("the record beside the marker carries another ask's count for this one: at=%d (want %d), attempt=%d (want 0)",
			rec.AtMs, second.UnixMilli(), rec.Attempt)
	}
	if !m.selfWakeOwedFor(convOf(chatID)) {
		t.Fatalf("a fresh accepted ask was given up on before it was ever offered: the exhausted bound of the earlier ask was carried onto it: %q", logs.String())
	}
	if n := countLines(logs, second.Format(time.RFC3339)); n > 0 {
		t.Fatalf("the second ask was already given up on, %d time(s), without one wake-up: %q", n, logs.String())
	}

	m.driveSelfWake(chatID)
	spoken := door.only(t, "the drive of the second accepted ask")
	if spoken.Purpose != agent.PurposeSelfWake || spoken.Reason != secondAsk {
		t.Fatalf("the second ask handed the agent purpose=%q reason=%q, want the self-wake purpose carrying this ask", spoken.Purpose, spoken.Reason)
	}
}
