package manager

import (
	"context"
	"testing"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// TestPromptQueueHandsBackInTheOrderItWasGiven is the reason the order lives in a
// type. Two prompts parked in a row are two reader turns, and the reader expects
// the answer to the first one before the answer to the second.
func TestPromptQueueHandsBackInTheOrderItWasGiven(t *testing.T) {
	var q PromptQueue
	q.Park(agent.Prompt{Text: "first", Trace: "1"})
	q.Park(agent.Prompt{Text: "second", Trace: "2"})
	q.Park(agent.Prompt{Text: "third", Trace: "3"})
	if q.Len() != 3 {
		t.Fatalf("three parked prompts read as %d", q.Len())
	}
	for _, want := range []agent.Prompt{{Text: "first", Trace: "1"}, {Text: "second", Trace: "2"}, {Text: "third", Trace: "3"}} {
		got, ok := q.Next()
		if !ok {
			t.Fatalf("the queue ran out before %q", want.Text)
		}
		if got.Text != want.Text || got.Trace != want.Trace {
			t.Fatalf("the queue handed back %+v, want %+v", got, want)
		}
	}
	if _, ok := q.Next(); ok {
		t.Fatal("an emptied queue still handed back a prompt")
	}
	if q.Len() != 0 {
		t.Fatalf("an emptied queue reports %d waiting", q.Len())
	}
}

// TestPromptQueueKeepsOrderAcrossAHandoff is the case a run actually produces: one
// prompt is handed to the agent, another is parked during the run, and the one
// parked during the run must not overtake the one already waiting.
func TestPromptQueueKeepsOrderAcrossAHandoff(t *testing.T) {
	var q PromptQueue
	q.Park(agent.Prompt{Text: "waiting", Trace: "a"})
	handed, ok := q.Next()
	if !ok || handed.Text != "waiting" {
		t.Fatalf("the queue did not hand back the prompt that was already waiting: %+v ok=%v", handed, ok)
	}
	q.Park(agent.Prompt{Text: "parked mid-run", Trace: "b"})
	q.Park(agent.Prompt{Text: "parked later", Trace: "c"})
	next := q.Pending()
	if len(next) != 2 || next[0].Text != "parked mid-run" || next[1].Text != "parked later" {
		t.Fatalf("a prompt parked during a run changed the order: %+v", next)
	}
}

// TestPromptQueueKeepsTheTraceIDItWasParkedWith is the traceable half: a prompt
// parked during a Telegram update has to stay tied to the update that produced it,
// through the handoff.
func TestPromptQueueKeepsTheTraceIDItWasParkedWith(t *testing.T) {
	ctx := contract.WithTraceID(context.Background(), contract.TraceID("777"))
	var q PromptQueue
	q.Park(agent.Prompt{Text: "queued?", Trace: contract.TraceIDFrom(ctx)})
	got, ok := q.Next()
	if !ok {
		t.Fatal("nothing was parked")
	}
	if got.Trace != "777" {
		t.Fatalf("the parked prompt carries %q, want the id it was parked with", got.Trace)
	}
}

// TestPromptQueuePendingCannotReorderTheQueue keeps the copy honest: writing into
// what Pending returned must not change what the queue is about to hand over.
func TestPromptQueuePendingCannotReorderTheQueue(t *testing.T) {
	var q PromptQueue
	q.Park(agent.Prompt{Text: "one", Trace: "1"})
	q.Park(agent.Prompt{Text: "two", Trace: "2"})
	view := q.Pending()
	view[0].Text = "rewritten"
	if got, _ := q.Next(); got.Text != "one" {
		t.Fatalf("a caller reordered the queue by writing into a snapshot: got %q", got.Text)
	}
	rest := q.Pending()
	if len(rest) != 1 || rest[0].Text != "two" || rest[0].Trace != "2" {
		t.Fatalf("the prompt that was never touched came back altered: %+v", rest)
	}
}

// TestPromptQueueReleasesWhatItHandedOver is about the backing array: a prompt
// handed to the agent stays reachable through the queue's slice unless the vacated
// slot is cleared, and a stale prompt reachable from a live queue is a prompt a
// later bug can hand over twice.
func TestPromptQueueReleasesWhatItHandedOver(t *testing.T) {
	var q PromptQueue
	q.Park(agent.Prompt{Text: "secret", Trace: "1"})
	q.Park(agent.Prompt{Text: "next", Trace: "2"})
	// The backing array the queue was using before the handoff, held on purpose:
	// the popped slot is no longer reachable through q.items, so this is the only
	// way to see whether the queue let go of what it handed over.
	backing := q.items
	if got, ok := q.Next(); !ok {
		t.Fatal("nothing was handed over")
	} else if got.Text != "secret" {
		t.Fatalf("the wrong prompt was handed over: %q", got.Text)
	}
	if backing[0].Text != "" || backing[0].Trace != "" {
		t.Fatalf("the handed-over prompt is still reachable in the queue's backing array: %+v", backing[0])
	}
	if len(q.items) != 1 || q.items[0].Text != "next" {
		t.Fatalf("what is still queued is not what should still be queued: %+v", q.items)
	}
}
