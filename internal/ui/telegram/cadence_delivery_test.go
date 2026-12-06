package telegram

// Each block as a message of its own.
//
// The reader asked on 2026-11-10 for the block, not the window, to be the delivery unit, and he named
// the mechanism himself: the draft streams a message, that message is then sent, and the stream restarts
// onto the next block. The tests below are that rule and its edges: the boundary and what does not make
// one, the floor that keeps a burst one message, the two 30-second accumulators standing down in this
// cadence, the chat's choice of cadence and the menu that carries it, and the typing indicator keeping
// quiet while the reader is the one being asked.
//
// openspec/changes/send-each-block-as-its-own-message, rows 1.1-1.4, 2.1, 3.1, 3.3, 4.2, 4.3, 5.1-5.2.

import (
	"bytes"
	"context"
	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
	"github.com/brom/pibot/internal/telegram"
	"log"
	"os"
	"strings"
	"testing"
	"time"
)

// --- the parts these tests read the transport for ---------------------------------------------

// cadenceDraftIDsSeen lists the draft ids in the order the bridge pushed them, repeats included: a test
// that wants to know whether an id came back after a newer one reads this and nothing else.
func cadenceDraftIDsSeen(ft *fakeTransport) []int64 {
	ft.mu.Lock()
	defer ft.mu.Unlock()
	ids := make([]int64, 0, len(ft.drafts))
	for _, d := range ft.drafts {
		ids = append(ids, d.DraftID)
	}
	return ids
}

// cadenceDeliveries returns every rich message the bridge sent, with its text and whether it notified.
func cadenceDeliveries(ft *fakeTransport) []struct {
	text     string
	notifies bool
} {
	ft.mu.Lock()
	defer ft.mu.Unlock()
	type delivery struct {
		text     string
		notifies bool
	}
	out := make([]struct {
		text     string
		notifies bool
	}, 0, len(ft.finalizes))
	for _, f := range ft.finalizes {
		out = append(out, struct {
			text     string
			notifies bool
		}{cadenceRichText(f.rm), !f.disableNotif})
	}
	return out
}

// cadenceRichText reads every text a rich message carries, the collapsed line of a block and its body
// alike, so an assertion about "what the reader was shown" does not depend on which region of the block
// the bridge happened to put the words in.
func cadenceRichText(rm map[string]any) string {
	var parts []string
	for _, blk := range richBlocks(rm) {
		parts = append(parts, textOfRichBlock(blk))
	}
	return strings.Join(parts, "\n")
}

// uniqueIDs collapses a sequence keeping the order of first appearance.
func uniqueIDs(ids []int64) []int64 {
	seen := map[int64]bool{}
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

// boundaryIsOld puts the live draft's message back in time so the next block finds the floor behind it:
// a message opened a full floor ago is the one case in which an arriving block closes it.
func boundaryIsOld(b *Bot, chatID int64) {
	b.draftMu.Lock()
	if ds := b.drafts[chatID]; ds != nil {
		ds.LastBoundary = time.Now().Add(-(BoundaryFloor + 50*time.Millisecond))
	}
	b.draftMu.Unlock()
}

// boundaryIsJustInside moves the boundary to inside the floor by a margin wide enough that a slow test
// machine cannot cross the floor between this assignment and the bridge's own reading of the clock.
func boundaryIsJustInside(b *Bot, chatID int64) {
	b.draftMu.Lock()
	if ds := b.drafts[chatID]; ds != nil {
		ds.LastBoundary = time.Now().Add(-(BoundaryFloor - 20*time.Millisecond))
	}
	b.draftMu.Unlock()
}

// boundaryIsJustOutside moves it past the floor by a margin of the same kind.
func boundaryIsJustOutside(b *Bot, chatID int64) {
	b.draftMu.Lock()
	if ds := b.drafts[chatID]; ds != nil {
		ds.LastBoundary = time.Now().Add(-(BoundaryFloor + 20*time.Millisecond))
	}
	b.draftMu.Unlock()
}

// newCadenceBot is a bridge with no centre behind it beyond what a delivery test needs. It has no cadence
// door, which is the state in which the bridge answers the cadence a chat that chose nothing gets - the
// cadence the reader asked for, and therefore the cadence a delivery test must be testing by default.
func newCadenceBot(t *testing.T) (*Bot, *fakeTransport, context.Context) {
	t.Helper()
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	return b, ft, context.Background()
}

// --- 1.1, 1.2: the boundary, and what does not make one ---------------------------------------

// TestABlockClosesTheDraftOfTheBlockBeforeIt is the reader's rule as he wrote it: the draft streams a
// message, that message is then sent, and the stream restarts onto the next block. What is asserted is
// the whole order: the delivery comes before the new draft ever appears, and the closed id is never
// pushed again once the newer one exists.
func TestABlockClosesTheDraftOfTheBlockBeforeIt(t *testing.T) {
	b, ft, ctx := newCadenceBot(t)

	b.StreamStartHandler(ctx, 7)
	b.StreamUpdateHandler(ctx, 7, streamBlockForTag("thinking", "first of the run"))
	boundaryIsOld(b, 7)
	b.StreamUpdateHandler(ctx, 7, streamBlockForTag("thinking", "second of the run"))

	ids := cadenceDraftIDsSeen(ft)
	if len(ids) < 3 {
		t.Fatalf("the stream made %d draft push(es) %v, want the placeholder, the first block, and the second in a new draft", len(ids), ids)
	}
	first := ids[0]
	var newer int64
	for _, id := range ids {
		if id > first {
			newer = id
			break
		}
	}
	if newer == 0 {
		t.Fatalf("no new draft was opened for the second block: %v", ids)
	}
	sawNewer := false
	for _, id := range ids {
		if id == newer {
			sawNewer = true
		}
		if sawNewer && id == first {
			t.Fatalf("a closed draft id was pushed again after the new one opened: %v", ids)
		}
	}

	sent := cadenceDeliveries(ft)
	if len(sent) != 1 {
		t.Fatalf("the boundary delivered %d message(s), want exactly the first block's message: %v", len(sent), sent)
	}
	if sent[0].notifies {
		t.Errorf("the interim message notifies; only the run's final message may")
	}
	if !strings.Contains(sent[0].text, "first of the run") {
		t.Errorf("the closed message does not carry the block it streamed: %q", sent[0].text)
	}
	if strings.Contains(sent[0].text, "second of the run") {
		t.Errorf("the block that made the boundary travelled in the message it closed: %q", sent[0].text)
	}

	// The second block is where the reader still watches: it lives in the new draft, not in a message.
	ft.mu.Lock()
	last := ft.drafts[len(ft.drafts)-1]
	ft.mu.Unlock()
	if last.DraftID != newer {
		t.Fatalf("the last draft push carried id %d, want the new draft %d", last.DraftID, newer)
	}
	if !strings.Contains(cadenceRichText(last.rm), "second of the run") {
		t.Errorf("the new draft does not carry the block that opened it: %v", last.rm)
	}
}

// TestAPlaceholderDraftBecomesTheFirstBlocksMessage is the placeholder case: the draft a run opens with
// streams a working marker and no fact of the run, so it earns no message of its own - and it is not
// walked away from either, because that marker is already a message in the chat, and a reader who came
// back later would find a line saying "thinking" standing there long after the run moved past it. The
// block that made this boundary streams into the message the chat already shows, and becomes it.
func TestAPlaceholderDraftBecomesTheFirstBlocksMessage(t *testing.T) {
	b, ft, ctx := newCadenceBot(t)

	b.StreamStartHandler(ctx, 8)
	b.draftMu.Lock()
	placeholder := b.drafts[8].DraftID
	b.draftMu.Unlock()
	boundaryIsOld(b, 8)
	b.StreamUpdateHandler(ctx, 8, streamBlockForTag("thinking", "the first real block"))

	if sent := cadenceDeliveries(ft); len(sent) != 0 {
		t.Fatalf("a draft that never carried a block of the run delivered %d message(s): %v", len(sent), sent)
	}
	b.draftMu.Lock()
	live := b.drafts[8]
	b.draftMu.Unlock()
	if live.DraftID != placeholder {
		t.Fatalf("the placeholder draft was walked away from: %q became %q, leaving its working marker as a message nobody closes", placeholder, live.DraftID)
	}
	if !live.CarriesSomething() {
		t.Fatal("the block that made the boundary did not stream into the draft the reader is watching")
	}
	ids := uniqueIDs(cadenceDraftIDsSeen(ft))
	for _, id := range ids[1:] {
		if id != ids[0] {
			t.Fatalf("the stream left the placeholder message behind and moved on to %v; the first block belongs in the message the chat already shows: %v", id, ids)
		}
	}
	ft.mu.Lock()
	last := ft.drafts[len(ft.drafts)-1]
	ft.mu.Unlock()
	if !strings.Contains(cadenceRichText(last.rm), "the first real block") {
		t.Errorf("the message the chat already shows does not carry the first block: %v", last.rm)
	}
}

// TestAFinishedBlockClosesNothingUntilItsSuccessorArrives pins the lazy half of the rule: a block that
// finished does not close its own message. Closing eagerly would leave an empty draft standing after the
// last block of a run, and would freeze a tool call as an open line beside its own finished one.
func TestAFinishedBlockClosesNothingUntilItsSuccessorArrives(t *testing.T) {
	b, ft, ctx := newCadenceBot(t)

	b.StreamStartHandler(ctx, 9)
	b.StreamUpdateHandler(ctx, 9, streamBlockForTag("thinking", "one finished block"))
	b.StreamUpdateHandler(ctx, 9, streamBlockForTag("thinking", "a second block inside the floor"))

	if sent := cadenceDeliveries(ft); len(sent) != 0 {
		t.Fatalf("a finished block closed a message on its own: %v", sent)
	}
	if ids := uniqueIDs(cadenceDraftIDsSeen(ft)); len(ids) != 1 {
		t.Fatalf("the stream opened more than one draft without a boundary: %v", ids)
	}
}

// TestFinaliseDeliversTheOpenDraft is the run's closing: what is still streaming leaves the chat as a
// silent message of its own, the answer follows as the run's one notifying message, and no draft is left
// standing to be pushed after the run ended.
func TestFinaliseDeliversTheOpenDraft(t *testing.T) {
	b, ft, ctx := newCadenceBot(t)

	b.StreamStartHandler(ctx, 10)
	b.StreamUpdateHandler(ctx, 10, streamBlockForTag("thinking", "worked first"))
	boundaryIsOld(b, 10)
	b.StreamUpdateHandler(ctx, 10, streamBlockForTag("thinking", "worked second"))
	b.StreamFinaliseHandler(ctx, 10, "the answer of the run", "stop")

	sent := cadenceDeliveries(ft)
	if len(sent) != 3 {
		t.Fatalf("the run delivered %d message(s), want two interim ones and the answer: %v", len(sent), sent)
	}
	for i := 0; i < 2; i++ {
		if sent[i].notifies {
			t.Errorf("interim message %d notifies; the run's one notifying message is its answer", i)
		}
	}
	if !sent[2].notifies {
		t.Errorf("the run's answer does not notify: %v", sent[2])
	}
	if !strings.Contains(sent[0].text, "worked first") || !strings.Contains(sent[1].text, "worked second") {
		t.Errorf("the interim messages do not carry the blocks each draft streamed: %q / %q", sent[0].text, sent[1].text)
	}
	if !strings.Contains(sent[2].text, "the answer of the run") {
		t.Errorf("the notifying message is not the run's answer: %q", sent[2].text)
	}
	for i, m := range sent[:2] {
		if strings.Contains(m.text, "the answer of the run") {
			t.Errorf("the run's answer arrived a second time, in interim message %d: %q", i, m.text)
		}
	}

	b.draftMu.Lock()
	left := len(b.drafts)
	b.draftMu.Unlock()
	if left != 0 {
		t.Fatalf("the run left %d draft(s) standing after it closed", left)
	}
}

// --- 1.4: a tool call is one message, not two --------------------------------------------------

// TestToolCallAndItsResultStayOneMessage is the pairing rule carried into the new cadence: a call reporting
// what it returned takes the place of its own open line in the same message, and it is the block that
// follows the call - never the result - that closes it.
func TestToolCallAndItsResultStayOneMessage(t *testing.T) {
	b, ft, ctx := newCadenceBot(t)

	b.StreamStartHandler(ctx, 11)
	b.StreamUpdateHandler(ctx, 11, openToolCall("call_one", "bash", "echo probe"))
	boundaryIsOld(b, 11)
	b.StreamUpdateHandler(ctx, 11, closedToolCall("call_one", "bash", "echo probe", "probe output"))
	boundaryIsOld(b, 11)
	b.StreamUpdateHandler(ctx, 11, streamBlockForTag("thinking", "what the call taught"))

	// The result made no boundary of its own: only the thinking block closed anything, so exactly one
	// message has been delivered, and it is the one that holds the call.
	sent := cadenceDeliveries(ft)
	if len(sent) != 1 {
		t.Fatalf("the call and its result produced %d message(s), want the one message of the call: %v", len(sent), sent)
	}
	if strings.Count(sent[0].text, "call_one") != 0 && strings.Contains(sent[0].text, "echo probe") == false {
		t.Errorf("the closed message does not read as the call it carried: %q", sent[0].text)
	}
	if !strings.Contains(sent[0].text, "echo probe") || !strings.Contains(sent[0].text, "probe output") {
		t.Errorf("the call's message does not carry both halves of the call: %q", sent[0].text)
	}
	if strings.Contains(sent[0].text, "what the call taught") {
		t.Errorf("the block that made the boundary travelled in the message it closed: %q", sent[0].text)
	}
	if ids := uniqueIDs(cadenceDraftIDsSeen(ft)); len(ids) != 2 {
		t.Fatalf("the stream ran through %d drafts %v, want the run's draft and the one the thinking block opened", len(ids), ids)
	}
}

// --- 2.1: the floor ----------------------------------------------------------------------------

// TestBoundaryFloor is the pace rule at its edge: a block that arrives while the previous message is
// still inside BoundaryFloor joins that message, and one that arrives past it closes it and opens a new
// one. The margins are 20 ms on each side of the floor, which is wide enough that a loaded test machine
// cannot cross the floor between the assignment and the bridge's own reading of the clock, and narrow
// enough that the two cases are the same block at the same distance from the same boundary.
func TestBoundaryFloor(t *testing.T) {
	cases := []struct {
		name       string
		move       func(*Bot, int64)
		wantClosed bool
	}{
		{"inside the floor", boundaryIsJustInside, false},
		{"past the floor", boundaryIsJustOutside, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b, ft, ctx := newCadenceBot(t)

			b.StreamStartHandler(ctx, 12)
			b.StreamUpdateHandler(ctx, 12, streamBlockForTag("thinking", "the block that opened the message"))
			tc.move(b, 12)
			b.StreamUpdateHandler(ctx, 12, streamBlockForTag("thinking", "the block that follows it"))

			sent := cadenceDeliveries(ft)
			if tc.wantClosed && len(sent) != 1 {
				t.Fatalf("a block past the floor closed %d message(s), want the one it closed", len(sent))
			}
			if !tc.wantClosed && len(sent) != 0 {
				t.Fatalf("a block inside the floor closed a message: %v", sent)
			}
			ids := uniqueIDs(cadenceDraftIDsSeen(ft))
			if tc.wantClosed && len(ids) != 2 {
				t.Fatalf("a block past the floor ran the stream through %d drafts %v, want two", len(ids), ids)
			}
			if !tc.wantClosed && len(ids) != 1 {
				t.Fatalf("a block inside the floor opened a second draft: %v", ids)
			}
			if !tc.wantClosed {
				// The burst is one message: both blocks are in the draft the reader still watches.
				ft.mu.Lock()
				last := ft.drafts[len(ft.drafts)-1]
				ft.mu.Unlock()
				text := cadenceRichText(last.rm)
				if !strings.Contains(text, "the block that opened the message") || !strings.Contains(text, "the block that follows it") {
					t.Errorf("the burst did not join one message: %q", text)
				}
			}
		})
	}
}

// --- 3.1: the two 30-second accumulators stand down in per-block cadence ----------------------

// TestPerBlockCadenceAccumulatesNothing is the reason the reader never sees the same block twice: with
// every block delivered as a message of its own, nothing collects in the buffer window or in the batch
// safety net, and the ticker that flushes both finds an empty accumulator for that chat.
func TestPerBlockCadenceAccumulatesNothing(t *testing.T) {
	b, ft, ctx := newCadenceBot(t)
	b.bufferStates = map[int64]*BufferWindow{13: {}}
	b.batches = map[int64]*BatchRun{}

	b.StreamStartHandler(ctx, 13)
	for i := 0; i < 6; i++ {
		b.StreamUpdateHandler(ctx, 13, streamBlockForTag("thinking", "an interim block of the run"))
		boundaryIsOld(b, 13)
	}

	b.bufferMu.Lock()
	var buffered int
	if bs := b.bufferStates[13]; bs != nil {
		buffered = len(bs.Blocks)
	}
	b.bufferMu.Unlock()
	if buffered != 0 {
		t.Fatalf("the buffer window accumulated %d block(s) in per-block cadence", buffered)
	}
	b.batchMu.Lock()
	var batched int
	if bt := b.batches[13]; bt != nil {
		batched = len(bt.Blocks)
	}
	b.batchMu.Unlock()
	if batched != 0 {
		t.Fatalf("the batch safety net accumulated %d block(s) in per-block cadence", batched)
	}

	// Both flushers are then run over the chat with their windows backdated, and neither has anything
	// to say: no message arrives that the reader was not shown by the boundary already.
	before := len(cadenceDeliveries(ft))
	backdateBufferWindow(b, 13)
	b.emitBufferMessages(ctx)
	b.flushExpiredBatches(ctx)
	if sent := len(cadenceDeliveries(ft)); sent != before {
		t.Fatalf("the window flushers delivered %d message(s) on top of the boundaries' %d; the same content would reach the reader twice", sent-before, before)
	}
}

// mutableCadence is the door a test flips mid-run: it answers one cadence until the test says otherwise,
// and counts what the reader's tap asked to store.
type mutableCadence struct {
	mode manager.Cadence
	taps []string
}

// DeliveryCadence and SetDeliveryCadence are the seam's shape of the same two answers (row 1.6 of
// the-bridge-asks-the-centre-where-it-asks-the-orchestration): the bridge asks the centre which cadence this
// conversation holds and writes the one its reader tapped.
func (c *mutableCadence) DeliveryCadence(contract.ConversationID) (manager.Cadence, error) {
	if c.mode == "" {
		return manager.CadenceDefault, nil
	}
	return c.mode, nil
}

func (c *mutableCadence) SetDeliveryCadence(_ context.Context, conv contract.ConversationID, mode string) error {
	chatID, _ := conv.Int64()
	return c.SetCadenceMode(chatID, mode)
}

func (c *mutableCadence) CadenceMode(int64) manager.Cadence {
	if c.mode == "" {
		return manager.CadenceDefault
	}
	return c.mode
}

func (c *mutableCadence) SetCadenceMode(_ int64, mode string) error {
	parsed, ok := manager.ParseCadence(mode)
	if !ok {
		return nil
	}
	c.mode = parsed
	c.taps = append(c.taps, mode)
	return nil
}

// --- 3.3: a tap takes effect with the next block, and the run goes on -------------------------

// TestCadenceChangeAppliesFromNextBlock is what the reader's tap does to a run in flight: nothing is
// renegotiated, nothing is restarted, and the very next block is delivered the new way.
func TestCadenceChangeAppliesFromNextBlock(t *testing.T) {
	b, ft, ctx := newCadenceBot(t)
	door := &mutableCadence{mode: manager.CadenceEachBlock}
	b.cadence = door

	b.StreamStartHandler(ctx, 14)
	b.StreamUpdateHandler(ctx, 14, streamBlockForTag("thinking", "delivered per block"))
	boundaryIsOld(b, 14)
	b.StreamUpdateHandler(ctx, 14, streamBlockForTag("thinking", "also per block"))

	if sent := cadenceDeliveries(ft); len(sent) != 1 {
		t.Fatalf("the first half of the run delivered %d message(s), want the boundary's one", len(sent))
	}
	idsBefore := uniqueIDs(cadenceDraftIDsSeen(ft))

	// The reader taps the other cadence while the run is streaming. The run is not asked, stopped or
	// restarted: the next block is simply delivered the new way.
	if err := door.SetCadenceMode(14, string(manager.CadenceWindows)); err != nil {
		t.Fatalf("the tap could not store the cadence: %v", err)
	}
	b.bufferStates = map[int64]*BufferWindow{14: {}}
	b.StreamUpdateHandler(ctx, 14, streamBlockForTag("thinking", "delivered in windows"))
	boundaryIsOld(b, 14)
	b.StreamUpdateHandler(ctx, 14, streamBlockForTag("thinking", "gathered into the window"))

	if sent := cadenceDeliveries(ft); len(sent) != 1 {
		t.Fatalf("the cadence change made the stream deliver %d message(s); a window cadence delivers on its window, not at a boundary", len(sent))
	}
	idsAfter := uniqueIDs(cadenceDraftIDsSeen(ft))
	if len(idsAfter) != len(idsBefore) {
		t.Fatalf("the cadence change closed a draft of its own accord: %v became %v", idsBefore, idsAfter)
	}
	b.bufferMu.Lock()
	var buffered int
	if bs := b.bufferStates[14]; bs != nil {
		buffered = len(bs.Blocks)
	}
	b.bufferMu.Unlock()
	if buffered == 0 {
		t.Fatal("a chat that switched to windows accumulates nothing: the switch did not reach the delivery path")
	}
}

// --- 4.2: the chat's detail menu carries the control, and a tap lands -------------------------

// menuRows reads the keyboard the last menu-carrying send carried, in the order the reader sees it.
func menuRows(ft *fakeTransport) [][]map[string]any {
	ft.mu.Lock()
	defer ft.mu.Unlock()
	rows, ok := ft.lastMarkup["inline_keyboard"].([][]map[string]any)
	if !ok {
		return nil
	}
	return rows
}

// menuButtonByCallback finds the button whose callback is the one the test asked about.
func menuButtonByCallback(rows [][]map[string]any, callback string) (map[string]any, bool) {
	for _, row := range rows {
		for _, btn := range row {
			if data, _ := btn["callback_data"].(string); data == callback {
				return btn, true
			}
		}
	}
	return nil, false
}

// newMenuCadenceBot is a bridge wired with everything a settings menu reads, and a delivery door the test
// holds: the menu has to show the cadence the stream is keeping, so both halves read one door.
func newMenuCadenceBot(t *testing.T, mode manager.Cadence) (*Bot, *fakeTransport, *mutableCadence, context.Context) {
	t.Helper()
	ft := &fakeTransport{}
	h := &stubAgent{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, h)
	door := &mutableCadence{mode: mode}
	b.cadence = door
	return b, ft, door, context.Background()
}

// TestDetailMenuCarriesTheDeliveryControl is the row the reader asked for: the choice lives beside the
// statusline and the stream levels, in the chat's own menu, not in a file he has to open.
func TestDetailMenuCarriesTheDeliveryControl(t *testing.T) {
	b, ft, _, ctx := newMenuCadenceBot(t, manager.CadenceEachBlock)

	if err := b.SendDetailMenu(ctx, 42, nil); err != nil {
		t.Fatalf("SendDetailMenu: %v", err)
	}
	btn, ok := menuButtonByCallback(menuRows(ft), CadenceActionCallback())
	if !ok {
		t.Fatalf("the chat's detail menu offers no delivery control: %v", menuRows(ft))
	}
	text, _ := btn["text"].(string)
	if text != Sentence(CadenceSubmenu) {
		t.Errorf("the delivery control reads %q, want the table's %q", text, Sentence(CadenceSubmenu))
	}
	// The header names the cadence the chat holds, so the reader knows what he is about to change
	// without opening the control first. The menu reaches the chat as a rich message now
	// (every-menu-redrawn-in-its-message, decision 3), so the header is read out of that message.
	ft.mu.Lock()
	header := richMessageText(ft.finalizes[len(ft.finalizes)-1].rm)
	ft.mu.Unlock()
	if !strings.Contains(header, "Delivery") {
		t.Errorf("the detail menu's own text does not name the delivery setting: %q", header)
	}
}

// TestCadenceControlOffersBothCadencesAndMarksTheHeldOne pins what the control shows: both cadences in
// full, the one this chat holds marked, each carrying the cadence the tap puts the chat into.
func TestCadenceControlOffersBothCadencesAndMarksTheHeldOne(t *testing.T) {
	b, ft, _, ctx := newMenuCadenceBot(t, manager.CadenceWindows)

	if err := b.SendCadenceMenu(ctx, 42, nil); err != nil {
		t.Fatalf("SendCadenceMenu: %v", err)
	}
	rows := menuRows(ft)
	held, ok := menuButtonByCallback(rows, CadenceSetActionCallback(string(manager.CadenceWindows)))
	if !ok {
		t.Fatalf("the submenu offers no way back to windows: %v", rows)
	}
	other, ok := menuButtonByCallback(rows, CadenceSetActionCallback(string(manager.CadenceEachBlock)))
	if !ok {
		t.Fatalf("the submenu offers no way to each-block delivery: %v", rows)
	}
	heldText, _ := held["text"].(string)
	otherText, _ := other["text"].(string)
	// The mark is the box in front of the words the reader taps, the same mark a question's options carry
	// (change every-menu-redrawn-in-its-message, row 1.2). It used to be a tick standing after the word.
	if !strings.HasPrefix(heldText, ControlMark(true)) {
		t.Errorf("the cadence the chat holds is not marked: %q", heldText)
	}
	if !strings.HasPrefix(otherText, ControlMark(false)) {
		t.Errorf("the cadence the chat does not hold is not left unmarked: %q", otherText)
	}
}

// TestCadenceControlTapStoresItAndMovesTheMark is the tap end to end: the callback a press arrives with
// goes through the router, the value reaches the centre, and the menu the reader is shown again marks the
// choice he just made.
func TestCadenceControlTapStoresItAndMovesTheMark(t *testing.T) {
	b, ft, door, ctx := newMenuCadenceBot(t, manager.CadenceEachBlock)

	cb := &telegram.TelegramCallbackQuery{
		ID:   "cadence-tap-1",
		Data: CadenceSetActionCallback(string(manager.CadenceWindows)),
		Message: &telegram.TelegramMessage{
			ID:   601,
			Chat: telegram.TelegramChat{ID: 42},
		},
	}
	if err := b.HandleNavCallback(ctx, cb); err != nil {
		t.Fatalf("the cadence press was not handled: %v", err)
	}
	if len(door.taps) != 1 || door.taps[0] != string(manager.CadenceWindows) {
		t.Fatalf("the tap stored %v, want the one cadence the reader pressed", door.taps)
	}
	if got := door.CadenceMode(42); got != manager.CadenceWindows {
		t.Fatalf("the stream would now read %q from the same door the tap wrote", got)
	}

	rows := menuRows(ft)
	held, ok := menuButtonByCallback(rows, CadenceSetActionCallback(string(manager.CadenceWindows)))
	if !ok {
		t.Fatalf("after the tap the submenu offers no windows row: %v", rows)
	}
	heldText, _ := held["text"].(string)
	if !strings.HasPrefix(heldText, ControlMark(true)) {
		t.Errorf("the mark did not move with the tap: %q", heldText)
	}
}

// TestAValueNamingNoCadenceIsNotAbsorbedIntoTheDefault keeps a bad press from becoming a silent choice:
// the submenu is offered again and nothing is stored.
func TestAValueNamingNoCadenceIsNotAbsorbedIntoTheDefault(t *testing.T) {
	b, _, door, ctx := newMenuCadenceBot(t, manager.CadenceEachBlock)

	cb := &telegram.TelegramCallbackQuery{
		ID:   "cadence-tap-2",
		Data: CadenceSetActionCallback("whenever-the-moon-is-full"),
		Message: &telegram.TelegramMessage{
			ID:   602,
			Chat: telegram.TelegramChat{ID: 42},
		},
	}
	if err := b.HandleNavCallback(ctx, cb); err != nil {
		t.Fatalf("the cadence press was not handled: %v", err)
	}
	if len(door.taps) != 0 {
		t.Fatalf("a press naming no cadence stored %v", door.taps)
	}
	if got := door.CadenceMode(42); got != manager.CadenceEachBlock {
		t.Fatalf("the cadence moved to %q on a press that named none", got)
	}
}

// --- 4.3: leaving the control still sends valid Telegram MarkdownV2 text ----------------------

// TestTheDeliverySubmenuReachesTheReaderWithAWayOut owns both halves of the way out of the submenu: the words
// the chat is given are the table's own sentences - the cadence sentences carry a dash and a comma, which are
// MarkdownV2 characters and must not be read as markup - and the way back leaves the submenu for the detail
// menu it sits in, instead of re-offering the screen the reader is standing on.
//
// The words reach him in the rich shape now (every-menu-redrawn-in-its-message, decision 3), which is why the
// assertion reads the blocks rather than a MarkdownV2 string: in that shape the escaping is structural, and the
// sentence the reader reads is the sentence the table holds. The plain shape still has to escape correctly - it
// is the second rung of the redraw ladder - and TestThePlainRungOfARedrawCarriesTelegramSafeText owns that.
func TestTheDeliverySubmenuReachesTheReaderWithAWayOut(t *testing.T) {
	b, ft, _, ctx := newMenuCadenceBot(t, manager.CadenceWindows)

	if err := b.SendCadenceMenu(ctx, 42, nil); err != nil {
		t.Fatalf("SendCadenceMenu: %v", err)
	}
	ft.mu.Lock()
	last := ft.finalizes[len(ft.finalizes)-1]
	ft.mu.Unlock()
	text := richMessageText(last.rm)
	for _, want := range []string{Sentence(CadenceWindows), Sentence(CadenceEachBlock)} {
		if !strings.Contains(text, want) {
			t.Errorf("the submenu the reader is given does not name the cadence %q: %q", want, text)
		}
	}
	for _, bad := range []string{"\n\n", "\x00"} {
		if strings.Contains(text, bad) {
			t.Fatalf("the submenu text carries %q, which Telegram will not render", bad)
		}
	}

	rows := menuRows(ft)
	back, ok := menuButtonByCallback(rows, BackCallback(ScreenDetail))
	if !ok {
		t.Fatalf("the delivery submenu has no row back to the chat's detail menu: %v", rows)
	}
	if text, _ := back["text"].(string); text != Sentence(BackShort) {
		t.Errorf("the back row reads %q, want the table's %q", text, Sentence(BackShort))
	}
}

// TestThePlainRungOfARedrawCarriesTelegramSafeText is the second rung of the redraw ladder: when the rich edit
// of the pressed message is refused, the screen goes over as a plain MarkdownV2 edit, and there the escaping is
// not structural - the cadence sentences carry a dash and a comma, and an unescaped one is a message Telegram
// answers with an error. This is the guarantee the menu screens used to lean on for every send, and it lives on
// in the rung that still sends plain text.
func TestThePlainRungOfARedrawCarriesTelegramSafeText(t *testing.T) {
	b, ft, _, ctx := newMenuCadenceBot(t, manager.CadenceWindows)

	// The press names the message the submenu was drawn on, which is the message the redraw rewrites.
	press := &telegram.TelegramCallbackQuery{
		ID:   "1",
		Data: CadenceActionCallback(),
		Message: &telegram.TelegramMessage{
			ID:   601,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			Date: 1,
			Text: "Detail",
		},
	}
	// The first rung is refused, the way Telegram refuses a rich edit on a message it will not take that
	// shape for: the bridge moves to the plain rung without being told to.
	ft.editRichErrs = []error{&telegram.APIError{Method: "editMessageTextRich", Code: 400, Description: "Bad Request: can't parse entities"}}

	if err := b.HandleCallbackQuery(ctx, press); err != nil {
		t.Fatalf("HandleCallbackQuery(cadence-menu): %v", err)
	}
	ft.mu.Lock()
	plain := ft.plainEdits[len(ft.plainEdits)-1]
	refused := ft.refusedRichEdits
	ft.mu.Unlock()
	if len(refused) != 1 || refused[0] != 601 {
		t.Fatalf("the rich refusal was not answered on the message it named: %v", refused)
	}
	if plain.parseMode != "MarkdownV2" {
		t.Fatalf("the plain rung was sent with parse mode %q, want MarkdownV2", plain.parseMode)
	}
	if plain.text != ToTelegram(CadenceMenu(CadenceWindows)) {
		t.Fatalf("the plain rung is not the table's sentence escaped once:\n got %q\nwant %q", plain.text, ToTelegram(CadenceMenu(CadenceWindows)))
	}
	for _, bad := range []string{"\n\n", "\x00"} {
		if strings.Contains(plain.text, bad) {
			t.Fatalf("the plain rung carries %q, which Telegram will not render", bad)
		}
	}
	if plain.markup == nil {
		t.Fatal("the plain rung lost the submenu's controls")
	}
}

// --- 5.1, 5.2: the typing indicator keeps quiet while the reader is the one being asked -------

// heldQuestionDoor is the centre's question ledger as a test holds it: the questions it names are the
// questions the reader still owes an answer to, they belong to the chat that was asked, and every ask is
// counted - so a test can prove which fact the bridge decided from, not only what it did with it.
type heldQuestionDoor struct {
	byChat map[int64][]manager.OpenDialog
	asks   int
}

func (d *heldQuestionDoor) hold(chatID int64, prompt string) {
	if d.byChat == nil {
		d.byChat = map[int64][]manager.OpenDialog{}
	}
	d.byChat[chatID] = append(d.byChat[chatID], manager.OpenDialog{
		Token:  "q-" + prompt,
		Prompt: prompt,
		Kind:   agent.DialogText,
	})
}

func (d *heldQuestionDoor) AnswerDialogIndex(chatID int64, token string, index int) bool {
	open := d.byChat[chatID]
	if index < 0 || index >= len(open) {
		return false
	}
	d.byChat[chatID] = append(open[:index], open[index+1:]...)
	return true
}

func (d *heldQuestionDoor) RefuseDialog(chatID int64, token string) bool {
	open := d.byChat[chatID]
	for i, one := range open {
		if one.Token == token {
			d.byChat[chatID] = append(open[:i], open[i+1:]...)
			return true
		}
	}
	return false
}

func (d *heldQuestionDoor) AnswerSoleQuestion(chatID int64, value string) (manager.OpenDialog, bool) {
	open := d.byChat[chatID]
	if len(open) != 1 {
		return manager.OpenDialog{}, false
	}
	one := open[0]
	d.byChat[chatID] = nil
	return one, true
}

func (d *heldQuestionDoor) OpenAnswerableQuestionCount(chatID int64) int {
	return len(d.byChat[chatID])
}

func (d *heldQuestionDoor) OpenAnswerableQuestions(chatID int64) []manager.OpenDialog {
	d.asks++
	return d.byChat[chatID]
}

// newTypingBot is a bridge with two live run streams and a question ledger in front of them, with the
// renewal interval short enough that a test drives the same loop the ticker drives. Both drafts leave
// this helper with a fresh indicator of their own - putting one up is what the run's start does - so a
// test measures only the turns of the loop it asks for.
func newTypingBot(t *testing.T) (*Bot, *fakeTransport, *heldQuestionDoor, context.Context) {
	t.Helper()
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft, typingRenew: 10 * time.Millisecond}
	door := &heldQuestionDoor{}
	// The seam's dialog door is filled by the adapter over this stand-in: the stand-in keeps answering
	// questions under the names the orchestration declares, and the bridge asks it the conversation question
	// (row 1.7 of the-bridge-asks-the-centre-where-it-asks-the-orchestration).
	b.dialogs = seamDialogs{ports: door}
	ctx := context.Background()
	b.StreamStartHandler(ctx, 15)
	b.StreamStartHandler(ctx, 16)
	ageTypingIndicators(b)
	return b, ft, door, ctx
}

// ageTypingIndicators takes the indicators of every live draft past the renewal interval, which is what
// the passage of that interval does on its own: the next turn of the loop finds them due.
func ageTypingChat(b *Bot, chatID int64) {
	b.draftMu.Lock()
	if ds := b.drafts[chatID]; ds != nil {
		ds.LastTyping = time.Now().Add(-time.Hour)
	}
	b.draftMu.Unlock()
}

// keepTypingFresh marks one chat's indicator as put up just now, which is the state the loop's own
// renewal leaves behind: the next turn finds it not due yet and leaves that chat alone.
func ageTypingIndicators(b *Bot) {
	b.draftMu.Lock()
	for _, ds := range b.drafts {
		if ds != nil {
			ds.LastTyping = time.Now().Add(-time.Hour)
		}
	}
	b.draftMu.Unlock()
}

// TestTypingStopsWhileTheReaderHoldsTheAnswer is the reader's observation of 2026-11-10: he was being
// asked something, and the chat still said the agent was typing. A run parked on an answer only the
// reader can give is not working, and the indicator says that it is.
func TestTypingStopsWhileTheReaderHoldsTheAnswer(t *testing.T) {
	b, ft, door, ctx := newTypingBot(t)
	door.hold(15, "which shape should this take")
	// Chat 16 is asked nothing and has no indicator standing: the only action this turn of the loop can
	// produce would be the parked chat's.
	b.draftMu.Lock()
	if ds := b.drafts[16]; ds != nil {
		ds.LastTyping = time.Now()
	}
	b.draftMu.Unlock()

	before := ft.typingCount()
	b.keepTypingAlive(ctx)
	if put := ft.typingCount() - before; put != 0 {
		t.Fatalf("the bridge put the typing indicator up %d time(s) while its reader held the answer", put)
	}

	// The reader answers. The run is working again, and the next turn of the same loop puts the
	// indicator back: it was never cleared, only held back.
	if _, ok := door.AnswerSoleQuestion(15, "the recommended one"); !ok {
		t.Fatal("the answer could not be placed on the open question")
	}
	ageTypingChat(b, 15)
	b.keepTypingAlive(ctx)
	if put := ft.typingCount() - before; put != 1 {
		t.Fatalf("the turn after the answer renewed %d chat(s), want the one whose reader answered", put)
	}
	if renewed := ft.lastTypingChat(); renewed != 15 {
		t.Fatalf("the chat that got its indicator back is %d, want the one whose reader answered", renewed)
	}
}

// TestAQuestionInOneChatLeavesAnotherChatAlone is the same rule from the other chat's side: one reader's
// unanswered question does not hush a second run that is genuinely working.
func TestAQuestionInOneChatLeavesAnotherChatAlone(t *testing.T) {
	b, ft, door, ctx := newTypingBot(t)
	door.hold(15, "asked of chat 15 only")

	before := ft.typingCount()
	b.keepTypingAlive(ctx)
	put := ft.typingCount() - before
	if put != 1 {
		t.Fatalf("the loop renewed %d chat(s), want the one working chat only", put)
	}
	if renewed := ft.lastTypingChat(); renewed == 15 {
		t.Fatalf("the chat whose reader holds the answer was the one renewed: %d", renewed)
	}
}

// TestTypingRuleAsksTheCentreAndNamesNoTool is the shape of the rule, not only its effect: the bridge
// asks the centre whether this chat holds an open question, and reaches for no tool name of the agent's
// to decide it. Which tool happens to wait on a human is not the bridge's business, and a rule written
// against one tool name breaks the day an agent asks its reader a question some other way.
func TestTypingRuleAsksTheCentreAndNamesNoTool(t *testing.T) {
	b, _, door, ctx := newTypingBot(t)

	ageTypingIndicators(b)
	b.keepTypingAlive(ctx)
	if door.asks == 0 {
		t.Fatal("the renewal loop decided about a question without ever asking the centre for one")
	}
	ageTypingIndicators(b)
	b.keepTypingAlive(ctx)
	if door.asks < 2 {
		t.Fatalf("the loop asked the centre %d time(s) across two turns, so the decision is not made from the ledger", door.asks)
	}
}

// typingCount and lastTypingChat read the indicator traffic through the transport's own lock, so a test
// measures the turn of the loop it asked for rather than the run's start with it.
func (f *fakeTransport) typingCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.chatActions
}

func (f *fakeTransport) lastTypingChat() int64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.lastChatActionChatID
}

// --- 4.1: the cadence a chat never chose, seen from the bridge --------------------------------

// TestCadenceModeDefaultForAChatThatNeverChose is the bridge's half of the setting: a chat that chose
// nothing is delivered the cadence the centre states for a chat that chose nothing, and that is true both
// when no centre answers the question at all and when a centre answers it with its own default. A bridge
// that answered "windows" to a missing door would be answering a question nobody asked it - and a bridge
// that guessed per-block when the centre said windows would be ignoring the reader's tap.
func TestCadenceModeDefaultForAChatThatNeverChose(t *testing.T) {
	noDoor, ftNoDoor, ctxNoDoor := newCadenceBot(t)
	withDefaultDoor, ftDefaultDoor, ctxDefaultDoor := newCadenceBot(t)
	withDefaultDoor.cadence = &mutableCadence{}

	for name, pair := range map[string]struct {
		b   *Bot
		ft  *fakeTransport
		ctx context.Context
	}{
		"no centre behind the question":  {noDoor, ftNoDoor, ctxNoDoor},
		"a centre answering its default": {withDefaultDoor, ftDefaultDoor, ctxDefaultDoor},
	} {
		t.Run(name, func(t *testing.T) {
			pair.b.StreamStartHandler(pair.ctx, 19)
			pair.b.StreamUpdateHandler(pair.ctx, 19, streamBlockForTag("thinking", "one block"))
			boundaryIsOld(pair.b, 19)
			pair.b.StreamUpdateHandler(pair.ctx, 19, streamBlockForTag("thinking", "the next block"))

			sent := cadenceDeliveries(pair.ft)
			if len(sent) != 1 {
				t.Fatalf("a chat that never chose got %d message(s) at the first boundary; the default the centre states is one block per message", len(sent))
			}
			if !strings.Contains(sent[0].text, "one block") {
				t.Fatalf("the delivered message is not the block the boundary closed: %q", sent[0].text)
			}
		})
	}
}

// TestBufferCadenceStillGathersBlocksIntoTheWindow is row 3.2 with the other cadence selected: a chat the
// reader put into windows keeps having its interim blocks gathered and sent on the window, exactly as
// before the switch existed. The draft is aged past the floor between blocks so the boundary rule is
// visibly not consulted in this cadence - a block boundary is a per-block thing, not a fact that follows
// every stream.
func TestBufferCadenceStillGathersBlocksIntoTheWindow(t *testing.T) {
	b, ft, ctx := newCadenceBot(t)
	b.cadence = &mutableCadence{mode: manager.CadenceWindows}
	b.bufferStates = map[int64]*BufferWindow{20: {}}

	b.StreamStartHandler(ctx, 20)
	for i := 0; i < 4; i++ {
		b.StreamUpdateHandler(ctx, 20, streamBlockForTag("thinking", "an interim block of the run"))
		boundaryIsOld(b, 20)
	}

	if sent := cadenceDeliveries(ft); len(sent) != 0 {
		t.Fatalf("window cadence delivered %d message(s) at block boundaries; the cadence the reader chose did not reach the delivery path", len(sent))
	}
	if ids := uniqueIDs(cadenceDraftIDsSeen(ft)); len(ids) != 1 {
		t.Fatalf("window cadence ran the stream through %d drafts %v, want the run's one live draft", len(ids), ids)
	}
	b.bufferMu.Lock()
	var buffered int
	if bs := b.bufferStates[20]; bs != nil {
		buffered = len(bs.Blocks)
	}
	b.bufferMu.Unlock()
	if buffered == 0 {
		t.Fatal("a chat in window cadence accumulated nothing: the window stopped running for a chat that asked for it")
	}

	backdateBufferWindow(b, 20)
	b.emitBufferMessages(ctx)
	sent := cadenceDeliveries(ft)
	if len(sent) != 1 {
		t.Fatalf("the window flush delivered %d message(s), want the one window message", len(sent))
	}
	if !strings.Contains(sent[0].text, "an interim block of the run") {
		t.Fatalf("the window message does not carry the blocks the window gathered: %q", sent[0].text)
	}
}

// --- the journal fact the live rows read back -------------------------------------------------

// TestAClosedDraftNamesBothEndsInTheJournal guards the instrument the live rows measure with: how many
// drafts a run went through is a fact about the bridge's own decisions, and a live row that had to infer
// it from the order of deliveries would be reading the bridge's mind from its footprints. So the mint is
// written down - the draft that ended, the one that follows it, and whether content went with the closing.
func TestAClosedDraftNamesBothEndsInTheJournal(t *testing.T) {
	b, _, ctx := newCadenceBot(t)

	var logged bytes.Buffer
	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)

	b.StreamStartHandler(ctx, 21)
	b.StreamUpdateHandler(ctx, 21, streamBlockForTag("thinking", "one block of the run"))
	boundaryIsOld(b, 21)
	b.StreamUpdateHandler(ctx, 21, streamBlockForTag("thinking", "the block that closes it"))
	log.SetOutput(os.Stderr)

	line := logged.String()
	if !strings.Contains(line, "draft closed chat 21:") {
		t.Fatalf("the boundary wrote no line naming the drafts it moved between: %q", line)
	}
	if !strings.Contains(line, "outcome=taken") {
		t.Fatalf("the closing line does not say what its send came back as: %q", line)
	}
	// The count names what the closed message carried - rendered blocks, the run's working marker among
	// them - so a live row can read the message's size off the journal without counting the transport.
	at := strings.Index(line, "blocks=")
	if at < 0 {
		t.Fatalf("the mint line names no block count: %q", line)
	}
	count := strings.Fields(line[at:])[0][len("blocks="):]
	if count == "" || count == "0" {
		t.Fatalf("a closing that delivered claims it carried %q blocks: %q", count, line)
	}
	// The two ends of the swap are named, and they are different drafts.
	marker := "draft closed chat 21: "
	after := line[strings.Index(line, marker)+len(marker):]
	ends := strings.Fields(after)
	if len(ends) < 3 || ends[1] != "->" {
		t.Fatalf("the mint line does not read as <the closed draft> -> <the draft after it>: %q", line)
	}
	closedID, openedID := ends[0], ends[2]
	if closedID == "" || openedID == "" || closedID == openedID {
		t.Fatalf("the mint line names %q and %q as the two ends of one swap", closedID, openedID)
	}
}
