package manager

import "github.com/brom/pibot/internal/agent"

// The item a queue holds is agent.Prompt — the shared vocabulary type for one reader
// turn, with its media and its correlation id — not a queue-local copy of it. One
// concept is declared once in the tree, and a parked turn is that same concept in
// transit: the id is not decoration, because the only thing connecting a prompt
// handed over later back to the message the reader sent is the id it was parked
// with.
//
// PromptQueue is the centre's record of reader turns waiting for their turn.
//
// It owns two things the transitional harness was doing inline: the order the
// queue hands prompts back in, and the shape of what it hands back. The harness
// still decides when a prompt is parked — a busy session and a failed send both
// park, and that decision is the adapter's until the rest of 5.1 lands — but the
// ordering is not a detail of how a slice happens to be appended and sliced. A
// queue whose order comes from `s.queue[1:]` is a queue whose order can change in
// a later edit without anyone noticing, and a reader's prompts arriving out of
// order is a reader's conversation reordered.
//
// It is not safe for concurrent use. The transitional harness calls it under the
// session's own mutex, which is where its safety comes from today; making it safe
// on its own would hide a lock rather than remove one.
type PromptQueue struct {
	items []agent.Prompt
}

// Park puts a prompt at the end of the wait.
func (q *PromptQueue) Park(p agent.Prompt) {
	q.items = append(q.items, p)
}

// Next takes the prompt that has waited longest, and reports whether there was
// one. The vacated slot is cleared so a handed-over prompt does not stay
// reachable through the queue's backing array.
func (q *PromptQueue) Next() (agent.Prompt, bool) {
	if len(q.items) == 0 {
		return agent.Prompt{}, false
	}
	p := q.items[0]
	var empty agent.Prompt
	q.items[0] = empty
	q.items = q.items[1:]
	return p, true
}

// Len is how many prompts are waiting.
func (q *PromptQueue) Len() int { return len(q.items) }

// Pending returns the prompts still waiting, in the order they will be handed
// over. It is a copy: a caller that reads the queue while a run is finishing
// must not be able to reorder what the queue is about to hand to the agent.
func (q *PromptQueue) Pending() []agent.Prompt {
	if len(q.items) == 0 {
		return nil
	}
	out := make([]agent.Prompt, len(q.items))
	copy(out, q.items)
	return out
}
