package telegram

// What a status line counts, it says out loud as tasks.
//
// The checklist the reader is shown is `tasks.md`, the workflow he reads every day calls its entries tasks,
// and the status line counted them as «rows» - the shape of the file rather than the thing in it. He asked for
// the word to change on 2026-11-16. What is counted does not move: the same closed, open and total figures, the
// same share, the same place in the footer.
//
// openspec/changes/status-line-names-its-count-as-tasks, rows 1.1, 1.2, 1.3.

import (
	"context"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/manager"
)

func TestTheProgressElementCountsTasks(t *testing.T) {
	// The mint point: the sentence the element is built from.
	line := StatusLineProgress(12, 40)
	if !strings.Contains(line, "12/40 tasks") {
		t.Fatalf("the progress element reads %q, want it to read 12/40 tasks", line)
	}
	if strings.Contains(line, "row") {
		t.Fatalf("the progress element still calls the checklist rows: %q", line)
	}
	// And the element as the reader is shown it, in the footer of a delivered message.
	work := &stubWork{answer: manager.WorkAnswer{Change: manager.WorkChange{
		Name: "status-line-names-its-count-as-tasks", Closed: 12, Total: 40, Share: 30, HasChecklist: true,
	}}}
	b, ft := workStatusLineBot(t, work, nil)
	b.StreamStartHandler(context.Background(), 200)
	footer := footerText(t, ft)
	if !strings.Contains(footer, "12/40 tasks") {
		t.Fatalf("the footer carries no share of tasks: %q", footer)
	}
	if strings.Contains(footer, "row") {
		t.Fatalf("the footer calls what it counts rows: %q", footer)
	}
}

func TestTheStatusAnswerCountsTasks(t *testing.T) {
	answer := StatusWorkAnswer(StatusWork{
		Change: "status-line-names-its-count-as-tasks", HasChecklist: true,
		Closed: 12, Total: 40, Share: 30,
	})
	if !strings.Contains(answer, "12 of 40 tasks closed (30%)") {
		t.Fatalf("the work part of the status answer reads:\n%s\nwant it to say 12 of 40 tasks closed (30%%)", answer)
	}
	if strings.Contains(answer, "row") {
		t.Fatalf("the status answer calls the checklist rows:\n%s", answer)
	}
	// A change whose checklist is not written yet is told about tasks, not about rows.
	empty := StatusWorkAnswer(StatusWork{Change: "a-change-with-a-proposal-only", HasChecklist: false})
	if strings.Contains(empty, "row") {
		t.Fatalf("a change with nothing written yet is described in other words than tasks:\n%s", empty)
	}
	if !strings.Contains(strings.ToLower(empty), "no tasks written yet") {
		t.Fatalf("the line about an unwritten checklist does not say what is missing: %q", empty)
	}
}

func TestABlockedGoalNamesTheTaskItWaitsOn(t *testing.T) {
	answer := StatusWorkAnswer(StatusWork{
		Change: "render-agent-markdown-whole-in-telegram", HasChecklist: true,
		Closed: 14, Total: 28, Share: 50,
		GoalState:    "blocked",
		GoalReason:   "the row above this one is still open",
		BlockedOnRow: "4.1 What does the resolver owe before anything else?",
	})
	if !strings.Contains(answer, "The task it waits on: 4.1 What does the resolver owe before anything else?") {
		t.Fatalf("a goal that waits does not name a task:\n%s", answer)
	}
	// The sentence shown to the reader names no row. The reason the record carries is the record's own prose
	// and travels as it was written, so it is not held to this rule.
	for _, line := range strings.Split(answer, "\n") {
		if strings.HasPrefix(line, "The task it waits on:") || strings.HasPrefix(line, "Goal:") {
			continue
		}
		if strings.Contains(line, "row") {
			t.Fatalf("a line the reader is shown calls the checklist rows: %q", line)
		}
	}
}
