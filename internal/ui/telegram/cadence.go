package telegram

// Cadence accumulators: what one chat holds between two deliveries - the 30-second window of interim
// blocks, the safety-net batch of agent blocks, and the running draft of a rich message. They carry
// no clock of their own: the bridge passes now, and the window rule is stated here.

import (
	"reflect"
	"time"

	"github.com/brom/pibot/internal/contract"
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
	// Calls remembers every tool call this draft shows, by the handle the call was reported
	// under, together with what the draft knows about that call: the block the reader sees, the call
	// that made it, the calls it made in the order they started, and whether it has reported. The
	// draft's Blocks slice holds that very block map, so a finished call is shown by writing its
	// rendering into the map already in place: one call is one block in the reader's message, in the
	// position its start gave it, and the order of the draft never moves under him. The handle is also
	// the only thing that tells two calls of one tool apart, or two calls of one tool's maker apart -
	// matching by tool name or by text would hand one call's result to another, which is the pairing
	// rule of this system.
	Calls map[string]*callSlot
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

// callSlot is one tool call as this draft shows it.
type callSlot struct {
	// handle is the handle this slot is remembered under, kept beside the slot so a rule can name the call
	// it belongs to without reaching back through the map that holds it.
	handle string
	// block is the rendered map the draft holds - the very map sitting in Draft.Blocks, or nested
	// inside another call's block, which is why updating it in place reaches the reader's message.
	block map[string]any
	// parent is the handle of the call that made this one, empty for a call the agent asked for.
	// folded says this call was placed inside the block of a caller the draft shows, which is the state
	// that keeps its expander closed in the live draft (inner, in the reader's words of 2026-11-28).
	folded bool
	parent string
	// children are the handles of the calls this call made, in the order they started: the order the
	// reader reads them in is the order the run made them, and the list is what lets the parent keep
	// them when its own rendering is rewritten by its result.
	children []string
	// reported says the call has told the bridge what it returned.
	reported bool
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

// FillsACallTheDraftShows answers whether this block is a call the draft already shows - a call that was
// reported under a handle this draft holds a place for. Such a block is never a message of its own: one
// call is one thing for the reader to read, and the line the draft already holds is where what the call
// said belongs, whether the arrival is the call reporting its result or the same open call seen again.
func (d *Draft) FillsACallTheDraftShows(b *contract.Block) bool {
	if d == nil || b == nil {
		return false
	}
	if b.Kind != contract.BlockToolCall || b.CallRef == "" {
		return false
	}
	held, ok := d.Calls[b.CallRef]
	return ok && held != nil
}

// JoinsACallTheDraftShows answers whether this block is a call made by a call the draft already shows.
// Such a block goes inside that call's block, so it is not a block of the message beside it and it opens
// no boundary: the reader asked on 2026-11-18 that the calls a script makes be inserted into the script's
// block rather than arrive as separate messages. The question is the one the placement itself answers - is
// the caller named by the block's parent handle one of this draft's calls - so the two rules cannot part
// company about which blocks are nested.
func (d *Draft) JoinsACallTheDraftShows(b *contract.Block) bool {
	if d == nil || b == nil || b.Kind != contract.BlockToolCall || b.ParentCallRef == "" {
		return false
	}
	if _, seen := d.Calls[b.CallRef]; seen {
		// The same call arriving again is that call's own line being filled in, and FillsACallTheDraftShows
		// already answers that one.
		return false
	}
	caller, ok := d.Calls[b.ParentCallRef]
	return ok && caller != nil && caller.block != nil
}

// CarriesOnlyWaitingCalls answers whether every block of the run this draft carries is a call that has not
// reported. It is the question a boundary asks before it sends: a message made of nothing but lines saying
// that a call is still running is not something the reader can read to the end of, and the draft holding
// them keeps being the reader's live message. The count of blocks the run put in the draft is the one that
// belongs in this comparison: the statusline the bridge composes around the run's blocks is not a block of
// the run, and a boundary that counted it would think it had something finished to send.
func (d *Draft) CarriesOnlyWaitingCalls() bool {
	if d == nil {
		return false
	}
	waiting := len(d.WaitingCallLines())
	return waiting > 0 && d.Carried == waiting
}

// richBlockIsSame answers whether two blocks are the very same block the draft holds. A rendered block is
// a Go map, and a map cannot be compared with ==, so identity is read as the address of the map value: the
// draft's Blocks slice, the buffer's copy of it and the draft's record of one call all hold the same map,
// and no rule here rebuilds a block on the way.
func richBlockIsSame(a, b map[string]any) bool {
	return a != nil && b != nil && reflect.ValueOf(a).Pointer() == reflect.ValueOf(b).Pointer()
}

// waitingCallLine is one call line the draft carries that has not reported, together with the record of
// the call it belongs to.
type waitingCallLine struct {
	block map[string]any
	slot  *callSlot
}

// WaitingCallLines answers, in the order the reader would read them, the blocks of this draft that are
// calls which have not reported yet. The draft knows which calls reported because it keeps a record per
// handle, and it knows which block belongs to which call because the block is the map the record holds.
// Asking changes nothing.
func (d *Draft) WaitingCallLines() []waitingCallLine {
	if d == nil {
		return nil
	}
	var waiting []waitingCallLine
	for _, blk := range d.Blocks {
		if blk == nil {
			continue
		}
		for _, slot := range d.Calls {
			if slot != nil && !slot.reported && richBlockIsSame(slot.block, blk) {
				waiting = append(waiting, waitingCallLine{block: blk, slot: slot})
				break
			}
		}
	}
	return waiting
}

// TakeWaitingCallLines takes the lines of calls that have not reported out of what this draft carries and
// answers them with their records. A message the bridge has sent cannot be edited again, and a call that
// has not reported has not said what it did: those lines go with the draft that follows a boundary rather
// than into a message the reader would scroll back through holding a line that says the call is still
// running, and into another message when the call finally reports.
func (d *Draft) TakeWaitingCallLines() []waitingCallLine {
	lines := d.WaitingCallLines()
	if len(lines) == 0 {
		return nil
	}
	waiting := make(map[int]bool, len(lines))
	for i, blk := range d.Blocks {
		for _, line := range lines {
			if richBlockIsSame(blk, line.block) {
				waiting[i] = true
				break
			}
		}
	}
	kept := make([]map[string]any, 0, len(d.Blocks)-len(lines))
	for i, blk := range d.Blocks {
		if waiting[i] {
			continue
		}
		kept = append(kept, blk)
	}
	d.Blocks = kept
	return lines
}

// CarryWaitingCallLines moves the records of calls that have not reported from the draft that closed into
// this draft, and counts their blocks as part of what this draft carries. The line the reader already
// watched goes on being watched in the message that follows, and when the call reports,
// FillsACallTheDraftShows answers that this is the same call, so the result is written over that line.
func (d *Draft) CarryWaitingCallLines(lines []waitingCallLine, from *Draft, now time.Time) {
	if d == nil || from == nil || len(lines) == 0 {
		return
	}
	if d.Calls == nil {
		d.Calls = map[string]*callSlot{}
	}
	for _, line := range lines {
		if line.block == nil || line.slot == nil {
			continue
		}
		d.Blocks = append(d.Blocks, line.block)
		line.slot.block = line.block
		d.Calls[line.slot.handle] = line.slot
		delete(from.Calls, line.slot.handle)
		d.NoteBlock(now)
	}
}

// callPlace answers where a rendered call block went in the draft.
//
// The three answers are not decoration: the boundary rule and the buffer's copy of a block both depend
// on whether a block stands at the top of the message, takes the place of one line the draft already
// shows, or sits inside the block of the call that made it. Only the first is a block of the message.
type callPlace int

const (
	// callOpensBlock is a block of the message in its own right: the draft counts it, and the 30-second
	// buffer copies it.
	callOpensBlock callPlace = iota
	// callFillsLine replaced the open line of the same call, so the reader has one line for that call.
	callFillsLine
	// callSitsInsideCaller sits inside the block of the call that made it: it is not a message, and the
	// buffer does not copy it, because it already stands inside the block the buffer holds.
	callSitsInsideCaller
)

// PlaceCall puts one rendered tool-call block into the draft and answers where it went.
//
// A call another call made goes inside that call's block, in the order the calls started, whenever this
// draft shows the call that made it: the reader reads the script's calls inside the script, which is what
// he asked for on 2026-11-18. A call whose caller this draft does not show - the caller's start event was
// never seen, or the caller's block was declined - stands as a block of its own, because a fact shown late
// still has to be shown. The same call arriving a second time is written over the block the draft already
// holds, so one call is one place in the reader's message.
func (d *Draft) PlaceCall(b *contract.Block, rendered map[string]any) callPlace {
	if d == nil || b == nil || rendered == nil || b.Kind != contract.BlockToolCall {
		return callOpensBlock
	}
	if b.CallRef == "" {
		// A call with no handle cannot be paired with anything, and a draft that indexed it would be
		// guessing which later call it was.
		return callOpensBlock
	}
	if d.Calls == nil {
		d.Calls = map[string]*callSlot{}
	}
	if held, ok := d.Calls[b.CallRef]; ok && held != nil && held.block != nil {
		d.writeCallSlot(held, rendered)
		held.reported = held.reported || b.ResultKnown
		return callFillsLine
	}
	slot := &callSlot{handle: b.CallRef, block: rendered, reported: b.ResultKnown, parent: b.ParentCallRef}
	d.Calls[b.CallRef] = slot

	if d.sitsInsideCaller(b, slot, rendered) {
		return callSitsInsideCaller
	}
	return callOpensBlock
}

// sitsInsideCaller places a call made by another call inside the block of that caller, and answers whether
// this draft shows the caller at all. A call is remembered under its own handle first, whichever way this
// answer goes: a nested call whose caller left the draft is still a call the reader may see again.
func (d *Draft) sitsInsideCaller(b *contract.Block, slot *callSlot, rendered map[string]any) bool {
	if b.ParentCallRef == "" {
		return false
	}
	caller, ok := d.Calls[b.ParentCallRef]
	if !ok || caller == nil || caller.block == nil {
		return false
	}
	appendNestedBlock(caller.block, rendered)
	caller.children = append(caller.children, b.CallRef)
	slot.parent = b.ParentCallRef
	slot.folded = true
	foldNestedCall(rendered)
	return true
}

// writeCallSlot renders a finished call over the block the draft already shows for it. The map being
// written is the map the draft (and any buffer copy of it) holds, so writing its keys is what updates the
// reader's view without moving the block. Whatever the reader could already see inside that block is put
// back afterwards: a finished call is a rewritten block, not an emptied one.
func (d *Draft) writeCallSlot(slot *callSlot, rendered map[string]any) {
	for k := range slot.block {
		delete(slot.block, k)
	}
	for k, v := range rendered {
		slot.block[k] = v
	}
	// A finished call is rendered open, the way every call block is minted; a call the draft put inside
	// another call's block is folded again over that fresh rendering, so the reader's view of a running
	// script does not sprout open blocks as its calls report.
	if slot.folded {
		foldNestedCall(slot.block)
	}
	d.reattachChildren(slot)
}

// reattachChildren puts the blocks of the calls one call made back inside that call's block, in the order
// those calls started. The blocks are the same maps the draft remembers, so a nested call that reports
// later is still read where it stands.
func (d *Draft) reattachChildren(slot *callSlot) {
	if len(slot.children) == 0 {
		return
	}
	inner, _ := slot.block["blocks"].([]map[string]any)
	reattached := make([]map[string]any, 0, len(inner)+len(slot.children))
	reattached = append(reattached, inner...)
	kept := slot.children[:0]
	for _, handle := range slot.children {
		child, ok := d.Calls[handle]
		if !ok || child == nil || child.block == nil || handle == slot.handle {
			continue
		}
		reattached = append(reattached, child.block)
		kept = append(kept, handle)
	}
	slot.children = kept
	slot.block["blocks"] = reattached
}

// foldNestedCall closes the expander of a call made from inside another call, in the draft the reader is
// watching: the call keeps its own summary line where it stands and everything it carried stays inside it,
// and a tap opens it. The reader's word of 2026-11-28 is that the blocks of the calls a script makes are
// collapsed while it runs; the block of the call that made them stays open, because what that call prints is
// the point of it.
func foldNestedCall(block map[string]any) {
	if block == nil {
		return
	}
	block["is_open"] = false
}

// appendNestedBlock places one rendered block inside a details block, in the order the reader is to read
// it: after whatever that block already carries.
func appendNestedBlock(parent, child map[string]any) {
	inner, _ := parent["blocks"].([]map[string]any)
	parent["blocks"] = append(inner, child)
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
// dropping the blocks this interface declines to show, and it shows the same tree the live draft
// showed: a call another call made stands inside the block of the call that made it. The batch keeps
// its blocks as they arrived, so the tree is built here from the handles the calls were reported
// under - the same fact the draft places with, and no reading of a rendered string.
func (r *BatchRun) Render(paragraphLimit int) []map[string]any {
	if r == nil {
		return nil
	}
	blocks := make([]map[string]any, 0, len(r.Blocks))
	shown := map[string]map[string]any{}
	for _, block := range r.Blocks {
		stream, ok := RenderBatchBlock(block, paragraphLimit)
		if !ok || stream == nil {
			continue
		}
		if block != nil && block.Kind == contract.BlockToolCall && block.CallRef != "" {
			// A call arriving twice keeps one entry, because BatchRun.Add put the finished block in
			// the open line's place: the handle names the entry the call's own calls belong under.
			shown[block.CallRef] = stream
		}
		if block != nil && block.Kind == contract.BlockToolCall && block.ParentCallRef != "" && block.ParentCallRef != block.CallRef {
			if caller, seen := shown[block.ParentCallRef]; seen {
				appendNestedBlock(caller, stream)
				foldNestedCall(stream)
				continue
			}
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
