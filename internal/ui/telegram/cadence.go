package telegram

// Cadence accumulators: what one chat holds between two deliveries - the 30-second window of interim
// blocks, the safety-net batch of agent blocks, and the running draft of a rich message. They carry
// no clock of their own: the bridge passes now, and the window rule is stated here.

import (
	"github.com/brom/pibot/internal/contract"
	"time"
)

// BoundaryFloor is the shortest distance two message boundaries of one chat may be put at: a block
// arriving inside it joins the message being streamed instead of opening one of its own. The figure is
// the transport's own pace - Telegram lets a bot about one message per second in a chat, with bursts
// near twenty a minute - and a boundary made faster than that is answered by the transport with a
// refusal that delays everything the chat is owed. Keeping the pace with a rule of one's own is cheaper
// than discovering it from a refused send.
const BoundaryFloor = time.Second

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
	// toolSlots remembers, by the handle a tool call is reported under, where in Blocks the call
	// was put. A call arrives twice - once while it is open, once when it reports what came back -
	// and the batch renders its blocks at flush, so the two arrivals have to become one entry here
	// or the reader's batch shows the same call twice and the open line stays next to the finished
	// one forever. The handle is the only thing that tells two calls of one tool apart.
	toolSlots map[string]int
}

// Place puts one block into the batch, taking the place of the open line of the same tool call when
// this block is that call reporting its result, and answering whether it earned a place of its own.
// A block with no handle, or a result for a call this batch never saw, joins the batch on its own: a
// fact shown late still has to be shown.
func (r *BatchRun) Place(b *contract.Block, now time.Time) bool {
	if r.Start.IsZero() {
		r.Start = now
	}
	if b == nil || b.Kind != contract.BlockToolCall || b.CallRef == "" {
		r.Blocks = append(r.Blocks, b)
		return true
	}
	if !b.ResultKnown {
		r.Blocks = append(r.Blocks, b)
		if r.toolSlots == nil {
			r.toolSlots = map[string]int{}
		}
		r.toolSlots[b.CallRef] = len(r.Blocks) - 1
		return true
	}
	at, ok := r.toolSlots[b.CallRef]
	if !ok || at < 0 || at >= len(r.Blocks) {
		r.Blocks = append(r.Blocks, b)
		return true
	}
	r.Blocks[at] = b
	delete(r.toolSlots, b.CallRef)
	return false
}

// Draft holds the running rich-message draft for a chat: the Telegram
// draft id and the Blocks accumulated so far. It is recreated per run.
type Draft struct {
	DraftID string
	Blocks  []map[string]any
	// ToolBlocks remembers, by the handle a tool call is reported under, the rendered block that
	// shows the call while it is still open. The draft's Blocks slice holds that very map, so a
	// finished call is placed by writing its rendering into the map already in place: one call is
	// one block in the reader's message, in the position its start gave it, and the order of the
	// draft never moves under him. This is also the only handle that tells two calls of one tool
	// apart - matching a finished call to its line by tool name or by text would hand one call's
	// result to another, which is the pairing rule of this system.
	ToolBlocks map[string]map[string]any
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
	// LastTyping tracks when the bridge last put the typing indicator up for this chat. The draft is
	// what tells the bridge that a run of this chat is working - it is opened when the run starts and
	// closed when the run ends - so the moment the indicator was last renewed belongs to the draft, and
	// a chat whose draft is gone renews nothing.
	LastTyping time.Time
	// Carried counts the blocks of the run this draft has held. It does not count the placeholder a
	// stream opens with: that is a working marker, and a message holding nothing else is a message sent
	// to the reader for no fact at all. A boundary closes a draft only when this count says there is
	// something in it to deliver.
	Carried int
	// LastBoundary is the moment this draft's message opened - the first block of the run it carries, or
	// the boundary that opened it, whichever came later. It rides on the draft because the draft is what
	// a chat's stream is made of, and the floor of a closed message is what the next block is measured
	// against.
	LastBoundary time.Time
}

// PastFloor answers whether this chat may close a message now: false while a boundary made
// BoundaryFloor ago is still too close for the transport's pace.
func (d *Draft) PastFloor(now time.Time) bool {
	if d == nil {
		return false
	}
	if d.LastBoundary.IsZero() {
		return true
	}
	return !now.Before(d.LastBoundary.Add(BoundaryFloor))
}

// CarriesSomething answers whether a boundary over this draft owes the chat a message. A draft that only
// ever held the opening placeholder owes nothing, because the placeholder is not a fact of the run.
func (d *Draft) CarriesSomething() bool {
	return d != nil && d.Carried > 0
}

// NoteBlock records that one block of the run joined this draft, and remembers the moment the draft's
// message opened: a message opened less than the floor ago is not closed again by the next block, and the
// first block of a draft is what opens its message. A block that replaces the open line of the same call
// is not recorded here: it is that call's one message, not a second one.
func (d *Draft) NoteBlock(now time.Time) {
	if d == nil {
		return
	}
	d.Carried++
	if d.LastBoundary.IsZero() {
		d.LastBoundary = now
	}
}

// MergesIntoOpenCall answers whether this block is a call the draft already shows reporting what it
// returned. It is the one block that never makes a boundary: a call is one message for the reader, and
// the open line it already holds is where the result belongs.
func (d *Draft) MergesIntoOpenCall(b *contract.Block) bool {
	if d == nil || b == nil {
		return false
	}
	if b.Kind != contract.BlockToolCall || b.CallRef == "" || !b.ResultKnown {
		return false
	}
	open, ok := d.ToolBlocks[b.CallRef]
	return ok && open != nil
}

// PlaceToolBlock puts one rendered tool-call block into the draft, and answers whether it took the
// place of the open line of the same call instead of joining the draft as a block of its own.
//
// A call that is still open is remembered under its handle and added by the caller. A call that has
// finished and is remembered is rendered over the block the draft already shows: the remembered map
// is the map the draft holds, so overwriting its keys updates the reader's view in place. Anything
// this cannot remember - a block with no handle, a result for a call never seen - is added as its own
// block, because a fact shown late still has to be shown.
func (d *Draft) PlaceToolBlock(b *contract.Block, rendered map[string]any) bool {
	if d == nil || b == nil || rendered == nil {
		return false
	}
	if b.Kind != contract.BlockToolCall || b.CallRef == "" {
		return false
	}
	if !b.ResultKnown {
		if d.ToolBlocks == nil {
			d.ToolBlocks = map[string]map[string]any{}
		}
		d.ToolBlocks[b.CallRef] = rendered
		return false
	}
	open, ok := d.ToolBlocks[b.CallRef]
	if !ok || open == nil {
		return false
	}
	for k := range open {
		delete(open, k)
	}
	for k, v := range rendered {
		open[k] = v
	}
	delete(d.ToolBlocks, b.CallRef)
	return true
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

// Add appends a block to the batch, starting the batch at the moment its first block
// arrives. The bridge holds the per-chat map; the rule of what a batch is made of lives
// here.
func (r *BatchRun) Add(block *contract.Block, now time.Time) {
	if r.Start.IsZero() {
		r.Start = now
	}
	// A finished call takes the place of its own open line rather than joining the batch beside it:
	// the handle the call was reported under is the only thing that says which line is which, and a
	// batch that showed one call twice would read as two calls.
	if block != nil && block.Kind == contract.BlockToolCall && block.CallRef != "" && block.ResultKnown {
		for i, held := range r.Blocks {
			if held != nil && held.Kind == contract.BlockToolCall && held.CallRef == block.CallRef && !held.ResultKnown {
				r.Blocks[i] = block
				return
			}
		}
	}
	r.Blocks = append(r.Blocks, block)
}

// Render turns the blocks a batch accumulated into message content in arrival order,
// dropping the blocks this interface declines to show.
func (r *BatchRun) Render(paragraphLimit int) []map[string]any {
	if r == nil {
		return nil
	}
	blocks := make([]map[string]any, 0, len(r.Blocks))
	for _, block := range r.Blocks {
		stream, ok := RenderBatchBlock(block, paragraphLimit)
		if !ok || stream == nil {
			continue
		}
		blocks = append(blocks, stream)
	}
	return blocks
}

// StreamedRecently reports whether a live draft of this chat was pushed inside the
// window. It is the rule the batch delivery defers to: while the stream delivers, a
// batch message would only duplicate what the reader already has.
func (d *Draft) StreamedRecently(now time.Time, window time.Duration) bool {
	if d == nil || d.LastUpdated.IsZero() {
		return false
	}
	return now.Sub(d.LastUpdated) < window
}
