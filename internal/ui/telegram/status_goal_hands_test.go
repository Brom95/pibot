package telegram

import (
	"strings"
	"testing"
)

// TestAGoalBlockSaysWhoseHandsSetIt is row 4.1 of work-resumes-on-the-readers-word: a goal that is not moving means
// different things depending on who stopped it and why, and the reader's own status answer must tell those apart.
// Today the line says the state and the reason, and the hands it names come from the blocked rows: an agent's block
// and the reader's own block read the same, so a reader who paused the work and a reader whose agent gave up see one
// sentence. The state's own setter is what separates them, and it is already in the record.
func TestAGoalBlockSaysWhoseHandsSetIt(t *testing.T) {
	// The agent stopped the work and says it waits on something outside himself.
	agentBlock := StatusWorkAnswer(StatusWork{
		Change: "a-change", HasChecklist: true, Closed: 3, Total: 10, Share: 30,
		GoalState: "blocked", GoalReason: "the transport is not merged", GoalSetBy: "agent",
		GoalHands: []string{"the reader"}, BlockedOnRow: "2.1",
	})
	if !strings.Contains(agentBlock, "blocked - the transport is not merged") {
		t.Fatalf("the state and its reason stand: %q", agentBlock)
	}
	if !strings.Contains(strings.ToLower(agentBlock), "the agent") {
		t.Errorf("an agent's block says the agent set it: %q", agentBlock)
	}

	// The reader stopped the work himself and chose to rest it.
	readerPause := StatusWorkAnswer(StatusWork{
		Change: "a-change", HasChecklist: true, Closed: 3, Total: 10, Share: 30,
		GoalState: "paused", GoalReason: "the reader asked for it", GoalSetBy: "reader",
	})
	if !strings.Contains(strings.ToLower(readerPause), "you") {
		t.Errorf("the reader's own pause is said to him as his own: %q", readerPause)
	}

	// The reader stopped it and named what it waits on: the same state as the agent's block, a different hand.
	readerBlock := StatusWorkAnswer(StatusWork{
		Change: "a-change", HasChecklist: true, Closed: 3, Total: 10, Share: 30,
		GoalState: "blocked", GoalReason: "waiting on a decision only the reader can make", GoalSetBy: "reader",
	})

	// The agent is carrying the work: an active goal is not a resting one, and the reader should not read it as one.
	agentCarries := StatusWorkAnswer(StatusWork{
		Change: "a-change", HasChecklist: true, Closed: 3, Total: 10, Share: 30,
		GoalState: "active", GoalReason: "the reader asked for the loop", GoalSetBy: "agent",
	})

	// The four readings must be four sentences. Two pairs share a state or a setter, so the pair that shares a state
	// differs by the hand, and the pair that shares a hand differs by the state.
	pairs := [][3]string{
		{"agent block and reader block", agentBlock, readerBlock},
		{"agent block and agent carry", agentBlock, agentCarries},
		{"reader pause and reader block", readerPause, readerBlock},
		{"reader pause and agent carry", readerPause, agentCarries},
	}
	for _, p := range pairs {
		if p[2] == p[1] {
			t.Errorf("%s read the same to the reader: %q", p[0], p[2])
		}
	}
	if !strings.Contains(agentCarries, "active - the reader asked for the loop") {
		t.Errorf("an active goal still names its state and reason: %q", agentCarries)
	}

	// A record from before the setter was kept - no hand named - is not a broken record: the answer says the state
	// and reason and says nothing about hands it does not know.
	old := StatusWorkAnswer(StatusWork{
		Change: "a-change", HasChecklist: true, Closed: 3, Total: 10, Share: 30,
		GoalState: "blocked", GoalReason: "an old record", GoalSetBy: "",
	})
	if !strings.Contains(old, "blocked - an old record") {
		t.Errorf("a record with no setter named still says its state: %q", old)
	}
	for _, line := range strings.Split(old, "\n") {
		low := strings.ToLower(line)
		if strings.Contains(low, "agent") || strings.Contains(low, "you") {
			t.Errorf("hands that are not in the record are not invented into the answer: %q", line)
		}
	}
}
