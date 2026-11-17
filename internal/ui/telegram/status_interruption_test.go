package telegram

import (
	"strings"
	"testing"
	"time"
)

// TestAnInterruptionReadsDifferentlyFromAPause is row 7.4 of work-resumes-on-the-readers-word: the reader is the one
// who decides what happens to a resting goal next, so his own status answer has to say which kind of rest he is
// looking at. An agent who stopped working in order to answer him, a reader who chose to rest the work, and an agent
// who says the work waits on something outside himself are three different situations, and a pause the reader chose
// is not a row pointer: nothing waits on a row when he asked for a stop.
func TestAnInterruptionReadsDifferentlyFromAPause(t *testing.T) {
	// The agent stopped the work to answer the reader, and named the row he stopped on.
	interrupted := StatusWorkAnswer(StatusWork{
		Change: "work-resumes-on-the-readers-word", HasChecklist: true, Closed: 11, Total: 21, Share: 52,
		GoalState: "interrupted", GoalReason: "the answer I owe the reader needs his choice", GoalSetBy: "agent",
		GoalAge: 5 * time.Minute, GoalLeftRow: "3.1", NextRow: "3.1",
	})
	if !strings.Contains(interrupted, "interrupted - the answer I owe the reader needs his choice") {
		t.Errorf("the interruption quotes the agent's own reason: %q", interrupted)
	}
	if !strings.Contains(interrupted, "3.1") {
		t.Errorf("the interruption names the row it resumes on: %q", interrupted)
	}
	if !strings.Contains(strings.ToLower(interrupted), "answer") || !strings.Contains(strings.ToLower(interrupted), "stopped") {
		t.Errorf("the interruption says the work was stopped in order to answer, not that it rests: %q", interrupted)
	}

	// The reader rested the work himself. The row the checklist holds open is a fact about the checklist, not
	// something his pause is waiting on, and a line pointing at it would read as if the stop had a reason in the
	// work rather than in his own words.
	paused := StatusWorkAnswer(StatusWork{
		Change: "work-resumes-on-the-readers-word", HasChecklist: true, Closed: 11, Total: 21, Share: 52,
		GoalState: "paused", GoalReason: "the reader asked to stop until the report lands", GoalSetBy: "reader",
		GoalAge: 5 * time.Minute, NextRow: "3.1",
	})
	if !strings.Contains(paused, "paused - the reader asked to stop until the report lands") {
		t.Errorf("the pause quotes the reason the reader gave: %q", paused)
	}
	if strings.Contains(paused, "3.1") {
		t.Errorf("a pause the reader chose names no row as if it waited on one: %q", paused)
	}

	// The two read apart, in more than the state word: the reader must not have to parse a state name to know
	// whether he is being answered or is holding the work himself.
	if interrupted == paused {
		t.Fatalf("an interruption and a pause came out as one sentence: %q", interrupted)
	}
	if handsDiffers := sentenceDiff(interrupted, paused); handsDiffers < 2 {
		t.Errorf("the two answers differ in %d line(s) only, which is too thin a difference to read: \n%s\n----\n%s", handsDiffers, interrupted, paused)
	}

	// An agent's block reads apart from his interruption too: one says the work waits on something outside the
	// agent, the other says the agent stopped in order to speak.
	blocked := StatusWorkAnswer(StatusWork{
		Change: "work-resumes-on-the-readers-word", HasChecklist: true, Closed: 11, Total: 21, Share: 52,
		GoalState: "blocked", GoalReason: "the transport is not merged", GoalSetBy: "agent",
		GoalAge: 5 * time.Minute, BlockedOnRow: "3.1",
	})
	if blocked == interrupted {
		t.Fatalf("an agent's block and his interruption came out as one sentence: %q", blocked)
	}
	if !strings.Contains(blocked, "3.1") {
		t.Errorf("a block still names the row the record says it waits on: %q", blocked)
	}

	// A record written with the new state but no row named - an interruption of a change whose checklist had no open
	// row - says the work was stopped for an answer and invents no row.
	orphan := StatusWorkAnswer(StatusWork{
		Change: "a-change", HasChecklist: true, Closed: 4, Total: 4, Share: 100,
		GoalState: "interrupted", GoalReason: "the answer I owe the reader needs his choice", GoalSetBy: "agent",
		GoalAge: time.Minute,
	})
	if strings.Contains(orphan, "left row") || strings.Contains(orphan, "stands on row") {
		t.Errorf("an interruption with no row in the record invents none: %q", orphan)
	}
}

// sentenceDiff counts the lines the two answers part on, so the test can insist the difference is more than the
// state word itself.
func sentenceDiff(a, b string) int {
	lineA := strings.Split(a, "\n")
	lineB := strings.Split(b, "\n")
	seen := map[string]bool{}
	for _, l := range lineB {
		seen[l] = true
	}
	diff := 0
	for _, l := range lineA {
		if !seen[l] {
			diff++
		}
	}
	return diff
}
