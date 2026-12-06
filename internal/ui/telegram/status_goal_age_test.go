package telegram

import (
	"regexp"
	"strings"
	"testing"
	"time"
)

// TestTheStatusLineSaysTheGoalItsRowAndItsAge is row 6.4 of work-resumes-on-the-readers-word: a reader who asks the
// project how its work stands should get the goal, the row the work is on, and how long that goal has been standing,
// in one answer. Today the answer carries the change, the counts, and the goal state with its reason and its hand -
// and a goal that has stood a week reads exactly like one set a minute ago, because nothing in the wording says how
// long. The age is what tells a reader whether the agent is slow, resting, or forgot the work.
func TestTheStatusLineSaysTheGoalItsRowAndItsAge(t *testing.T) {
	// A goal stamped two hours ago, a checklist two fifths closed, and the work standing on row 3.1.
	answer := StatusWorkAnswer(StatusWork{
		Change: "work-resumes-on-the-readers-word", HasChecklist: true, Closed: 6, Total: 21, Share: 28,
		GoalState: "active", GoalReason: "the reader asked for the loop", GoalSetBy: "agent",
		GoalAge: 2 * time.Hour,
		NextRow: "3.1",
	})
	for _, want := range []string{"active - the reader asked for the loop", "6 of 21", "3.1", "2h"} {
		if !strings.Contains(answer, want) {
			t.Errorf("the status answer does not say %q: %q", want, answer)
		}
	}
	// The age is a sentence of its own, so a reader who wants only the state can still read it, and the row the work
	// stands on is named as a row, not as a bare number buried in another line.
	if !regexpHasAge.MatchString(answer) {
		t.Errorf("the age of the goal is spoken in words beside the figure: %q", answer)
	}

	// A shorter goal is spoken in the unit a reader counts in, and a goal of days says days.
	for _, tc := range []struct {
		age  time.Duration
		want string
	}{
		{45 * time.Minute, "45 min"},
		{2 * time.Hour, "2h"},
		{73 * time.Hour, "3d"},
	} {
		line := StatusWorkAnswer(StatusWork{
			Change: "a-change", HasChecklist: true, Closed: 1, Total: 4, Share: 25,
			GoalState: "active", GoalReason: "working", GoalSetBy: "agent",
			GoalAge: tc.age, NextRow: "1.1",
		})
		if !strings.Contains(line, tc.want) {
			t.Errorf("a goal of %s should read %q in it: %q", tc.age, tc.want, line)
		}
	}

	// A goal set seconds ago is not reported as a bare figure of seconds: this is a goal standing in a project, not
	// a tool call, and "10 s" of it would claim a precision the record does not hold - the record stamps the day and
	// the second, and the reader's question is whether the work has been left alone.
	just := StatusWorkAnswer(StatusWork{
		Change: "a-change", HasChecklist: true, Closed: 1, Total: 4, Share: 25,
		GoalState: "active", GoalReason: "working", GoalSetBy: "agent",
		GoalAge: 10 * time.Second, NextRow: "1.1",
	})
	if !strings.Contains(just, "under a minute") {
		t.Errorf("a goal set seconds ago says so in words: %q", just)
	}
	if strings.Contains(just, "10 s") {
		t.Errorf("a goal of ten seconds is not reported as a bare figure: %q", just)
	}

	// A change with no goal record says no age and no row: the wording does not invent a standing goal or a row that
	// is not in the record.
	goalless := StatusWorkAnswer(StatusWork{
		Change: "a-change", HasChecklist: true, Closed: 1, Total: 4, Share: 25,
	})
	if strings.Contains(goalless, "stood") || strings.Contains(goalless, "stands on row") {
		t.Errorf("a change with no goal record invents neither an age nor a row: %q", goalless)
	}

	// A goal that is not moving is still placed in time: a reader deciding whether to unblock it wants to know how
	// long it has been sitting.
	blocked := StatusWorkAnswer(StatusWork{
		Change: "a-change", HasChecklist: true, Closed: 1, Total: 4, Share: 25,
		GoalState: "blocked", GoalReason: "the transport is not merged", GoalSetBy: "agent",
		GoalAge: 26 * time.Hour,
	})
	if !strings.Contains(blocked, "blocked - the transport is not merged") || !strings.Contains(blocked, "1d") {
		t.Errorf("a resting goal says how long it has rested: %q", blocked)
	}
}

var regexpHasAge = regexp.MustCompile(`(?i)stood|rested`)
