package telegram

// Cadence accumulators: what one chat holds between two deliveries - the 30-second window of interim
// blocks, the safety-net batch of agent blocks, and the running draft of a rich message. They carry
// no clock of their own: the bridge passes now, and the window rule is stated here.

import (
	"github.com/brom/pibot/internal/contract"
	"time"
)

// BufferWindow holds the rendering cadence of a chat's interim Blocks: when the current 30-second
// accumulation window started and what it has accumulated. Whether this chat has a run in flight, and
// whether its answer is still in the water after that run reported its end, is the centre's record
// (manager.DeliveryWindows) and not a flag here: the drain and the resume director both need those
// facts, and a bridge holding its own copy of them is a second answer to one question.
type BufferWindow struct {
	WindowStart time.Time
	Blocks      []map[string]any
}

// BatchRun holds a 30-second batch accumulator for the safety-net grouping:
// the accumulated Blocks and the time the batch's first block arrived.
type BatchRun struct {
	Blocks []*contract.Block
	Start  time.Time
}

// Draft holds the running rich-message draft for a chat: the Telegram
// draft id and the Blocks accumulated so far. It is recreated per run.
type Draft struct {
	DraftID string
	Blocks  []map[string]any
	// LiveAnswer holds the trimmed text of an earlier mid-run answer that was
	// already delivered live as its own message. The manager carries the last
	// streamed answer text onto the run-end outcome, so finalise compares
	// against it and skips re-sending text the user already has.
	LiveAnswer string
	// HeldAnswer holds the newest answer text that has NOT been delivered yet.
	// Only a LATER answer block proves the held text was mid-run; otherwise the
	// held text is the run's final answer, delivered as the run's one notifying
	// final message instead of as a silent mid-run message.
	HeldAnswer string
	// LastDraftHash tracks the last-sent draft content hash to avoid sending
	// identical draft content twice.
	LastDraftHash string
	// LastUpdated tracks when the draft was last pushed so we can relaunch it
	// every 30 seconds to re-notify the user if they left the chat.
	LastUpdated time.Time
}

// ExpiredWindow reports whether the interim window has elapsed since the window started. The
// bridge passes its own clock and its own interval; the rule of when a window is due is stated here.
func (w *BufferWindow) ExpiredWindow(now time.Time, window time.Duration) bool {
	if w == nil || w.WindowStart.IsZero() {
		return false
	}
	return now.Sub(w.WindowStart) >= window
}

// ExpiredBatch reports whether the safety-net batch window has elapsed since the batch first
// block arrived.
func (r *BatchRun) ExpiredBatch(now time.Time, window time.Duration) bool {
	if r == nil || r.Start.IsZero() {
		return false
	}
	return now.Sub(r.Start) >= window
}
