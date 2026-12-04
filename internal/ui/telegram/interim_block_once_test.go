package telegram

// One interim block of a run enters the chat history once.
//
// A chat whose cadence gathers a window keeps two accumulators of the same interim blocks: the window
// buffer holds the rendered copy, the safety net holds the block that rendering was made from
// (bot.go:4624-4644). Neither door asked what the other delivered, and the door that closes a live stream
// before the chat is asked something sent the draft blocks and then the buffer copy of the very same maps
// (bot.go:1290-1315, bot.go:1190-1228). These tests are that duplicate and the naming its fix rests on.
//
// openspec/changes/the-run-stream-stays-live-and-each-block-is-sent-once, rows 3.1 and 3.2.

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/manager"
)

// windows15Cadence is the cadence door of a chat that chose the 15-second window the reader asked for on
// 2026-12-03. A delivery test names the cadence it runs under instead of leaning on the answer a chat that
// chose nothing gets.
type windows15Cadence struct{}

func (windows15Cadence) CadenceMode(int64) manager.Cadence  { return manager.CadenceWindows15 }
func (windows15Cadence) SetCadenceMode(int64, string) error { return nil }

func inWindows15Cadence(b *Bot) { b.cadence = seamCadence{ports: windows15Cadence{}} }

// TestAQuestionClosesTheStreamWithoutSendingABlockTwice holds one thinking block of one run and asks how
// many delivered messages carried it. The thinking text is copied out of the live journal of 2026-12-03 at
// 12:00:55 for chat 123456789 - the run_block record naming a thinking block of 8976 runes that begins He
// says: commit, install, restart - so the fixture is a record and not a sentence invented for the test.
func TestAQuestionClosesTheStreamWithoutSendingABlockTwice(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	inWindows15Cadence(b)
	ctx := context.Background()

	const thought = "He says: commit, install, restart."

	b.StreamStartHandler(ctx, 15)
	b.StreamUpdateHandler(ctx, 15, streamBlockForTag("thinking", thought))

	b.closeStreamForQuestion(ctx, 15)

	sent := cadenceDeliveries(ft)
	var carriers []string
	for _, s := range sent {
		if strings.Contains(s.text, thought) {
			carriers = append(carriers, s.text)
		}
	}
	if len(carriers) != 1 {
		t.Fatalf("one thinking block of one run reached the chat %d times when its stream was closed for a question, want once; messages carrying it: %q", len(carriers), carriers)
	}
}

// TestOneInterimBlockCarriesOneOrdinalAcrossBothAccumulators is the naming the delivery account rests on.
// The draft holds a rendered map, the window buffer holds that same map, and the safety net holds the block
// the rendering was made from. One block of the run has to answer one ordinal from all three, or no door can
// tell that another door already sent it.
func TestOneInterimBlockCarriesOneOrdinalAcrossBothAccumulators(t *testing.T) {
	b, _, ctx := newCadenceBot(t)
	inWindows15Cadence(b)

	const thought = "one block, three copies of it"
	b.StreamStartHandler(ctx, 16)
	b.StreamUpdateHandler(ctx, 16, streamBlockForTag("thinking", thought))

	b.bufferMu.Lock()
	bs := b.bufferStates[16]
	b.bufferMu.Unlock()
	if bs == nil || bs.Deliveries == nil {
		t.Fatal("the run opened no account of its interim blocks, so no door can answer what the chat already received")
	}
	if len(bs.Blocks) == 0 {
		t.Fatal("the window accumulated nothing for a chat in window cadence, so this test has no copy to name")
	}
	windowCopy := bs.Blocks[len(bs.Blocks)-1]

	b.batchMu.Lock()
	bt := b.batches[16]
	b.batchMu.Unlock()
	if bt == nil || len(bt.Blocks) == 0 {
		t.Fatalf("the safety net holds no copy of the block for a chat in window cadence: %v", bt)
	}

	b.draftMu.Lock()
	var draftCopy map[string]any
	if ds := b.drafts[16]; ds != nil {
		for _, blk := range ds.Blocks {
			if richBlockIsSame(blk, windowCopy) {
				draftCopy = blk
			}
		}
	}
	b.draftMu.Unlock()
	if draftCopy == nil {
		t.Fatal("the draft and the window do not hold one and the same rendered block, so no block is shared by the two")
	}

	fromDraft := bs.Deliveries.OrdinalOf(nil, draftCopy)
	fromWindow := bs.Deliveries.OrdinalOf(nil, windowCopy)
	fromBatch := bs.Deliveries.OrdinalOf(bt.Blocks[0], nil)
	if fromDraft == 0 || fromDraft != fromWindow || fromDraft != fromBatch {
		t.Fatalf("one interim block answered %d from the draft, %d from the window buffer and %d from the safety net: the three copies of one block have to name one ordinal", fromDraft, fromWindow, fromBatch)
	}
	t.Logf("one interim block carries ordinal %d in the draft, in the window buffer and in the safety net", fromDraft)
}

// TestAFinishedCallKeepsTheOrdinalOfItsOpenLine is the arrival rule the account states: one tool call is
// reported twice, open and then with its result, and the second arrival fills the line the first opened
// instead of becoming a second block the chat is owed.
func TestAFinishedCallKeepsTheOrdinalOfItsOpenLine(t *testing.T) {
	b, _, ctx := newCadenceBot(t)
	inWindows15Cadence(b)

	const arguments = "codemode\ncode = await tools.read({ path: cadence.go })"
	b.StreamStartHandler(ctx, 17)
	open := batchScriptCall("call_open_once", arguments, "", 0)
	b.StreamUpdateHandler(ctx, 17, open)
	finished := batchScriptCall("call_open_once", arguments, "package telegram", 40)
	b.StreamUpdateHandler(ctx, 17, finished)

	b.bufferMu.Lock()
	bs := b.bufferStates[17]
	b.bufferMu.Unlock()
	if bs == nil || bs.Deliveries == nil {
		t.Fatal("the run opened no account of its interim blocks, so the two arrivals of one call cannot be compared")
	}
	openOrdinal := bs.Deliveries.OrdinalOf(open, nil)
	if openOrdinal == 0 {
		t.Fatal("the open line of a tool call carries no ordinal: its finished rendering would count as a block the chat was never shown")
	}
	finishedOrdinal := bs.Deliveries.OrdinalOf(finished, nil)
	if finishedOrdinal != openOrdinal {
		t.Fatalf("the finished rendering of one call answered ordinal %d where its open line answered %d: one call would count as two blocks owed to the chat", finishedOrdinal, openOrdinal)
	}
	t.Logf("one tool call answers ordinal %d from its open line and from its result", openOrdinal)
}

// TestTheAccountOfWhatWasSentSurvivesADraftRestart is where the account stands. A draft is replaced by the
// per-block boundary, by every window flush and by a question, and those are exactly the moments a duplicate
// becomes possible - so the account of what the chat already received cannot live on the draft. The window
// accumulator outlives them all, and this test names the ordinals that survive two draft restarts.
func TestTheAccountOfWhatWasSentSurvivesADraftRestart(t *testing.T) {
	b, _, ctx := newCadenceBot(t)
	inWindows15Cadence(b)

	b.StreamStartHandler(ctx, 18)
	first := streamBlockForTag("thinking", "the block the chat was shown once")
	b.StreamUpdateHandler(ctx, 18, first)

	b.bufferMu.Lock()
	bs := b.bufferStates[18]
	b.bufferMu.Unlock()
	if bs == nil || bs.Deliveries == nil {
		t.Fatal("the run opened no account of its interim blocks")
	}
	account := bs.Deliveries
	firstOrdinal := account.OrdinalOf(first, nil)
	if firstOrdinal == 0 {
		t.Fatal("the first block of the run carries no ordinal")
	}
	if len(bs.Blocks) == 0 {
		t.Fatal("the window holds no copy of the block this test follows")
	}
	account.Taken([]map[string]any{bs.Blocks[len(bs.Blocks)-1]})

	b.closeAndRestartDraft(ctx, 18)
	b.StreamUpdateHandler(ctx, 18, streamBlockForTag("thinking", "a block that arrives after the restart"))
	b.closeAndRestartDraft(ctx, 18)

	b.bufferMu.Lock()
	after := b.bufferStates[18]
	b.bufferMu.Unlock()
	if after == nil || after.Deliveries != account {
		t.Fatal("the draft restarts left the chat account of what it sent behind: the window account this run opened is not the one the doors now hold")
	}
	if !account.Carried(first) {
		t.Fatalf("the block carried by the draft that closed twice is owed again: ordinal %d is not recorded as delivered", firstOrdinal)
	}

	b.batchMu.Lock()
	bt := b.batches[18]
	b.batchMu.Unlock()
	if bt != nil && bt.Deliveries != account {
		t.Fatal("the safety net keeps its own answer about what the chat received instead of the run account")
	}

	second := streamBlockForTag("thinking", "a block that arrives after the second restart")
	b.StreamUpdateHandler(ctx, 18, second)
	secondOrdinal := account.OrdinalOf(second, nil)
	if secondOrdinal == 0 || secondOrdinal == firstOrdinal {
		t.Fatalf("a block arriving after the restarts answered ordinal %d where the first block answered %d: one run cannot name two interim blocks the same", secondOrdinal, firstOrdinal)
	}
	t.Logf("the run account survived two draft restarts: ordinal %d stays delivered, ordinal %d is a block of its own", firstOrdinal, secondOrdinal)
}

// TestTheSafetyNetDoesNotResendWhatTheWindowDelivered is the two doors of one run read in both orders. The
// window message goes out first and the safety net is then asked to flush; and the safety net delivers
// first, with the draft too stale to answer for the stream, and the buffer is then drained. One interim
// block of one run reaches the chat in either order once - and the guard the safety net had before this
// change (Draft.StreamedRecently, cadence.go) measured the draft alone, so neither half was held.
func TestTheSafetyNetDoesNotResendWhatTheWindowDelivered(t *testing.T) {
	b, ft, ctx := newCadenceBot(t)
	inWindows15Cadence(b)

	const firstThought = "the thought the window carried"
	b.StreamStartHandler(ctx, 19)
	b.StreamUpdateHandler(ctx, 19, streamBlockForTag("thinking", firstThought))
	b.bufferMu.Lock()
	if bs := b.bufferStates[19]; bs != nil {
		bs.WindowStart = timeNowForWindowTest()
	}
	b.bufferMu.Unlock()
	b.emitBufferMessages(ctx)
	b.flushExpiredBatches(ctx)
	if got := countingDeliveries(ft, firstThought); got != 1 {
		t.Fatalf("the window delivered a thinking block and the safety net delivered it %d times more: the batch guard answered the draft clock and not the window", got-1)
	}

	const secondThought = "the thought the safety net sent first"
	b.StreamUpdateHandler(ctx, 19, streamBlockForTag("thinking", secondThought))
	b.draftMu.Lock()
	if ds := b.drafts[19]; ds != nil {
		ds.LastUpdated = ds.LastUpdated.Add(-40 * time.Second)
	}
	b.draftMu.Unlock()
	b.flushBatch(ctx, 19)
	b.sendBufferIfActive(ctx, 19)
	if got := countingDeliveries(ft, secondThought); got != 1 {
		t.Fatalf("the safety net delivered a thinking block and the drained buffer delivered it %d times more: ordinal and content both went out twice", got-1)
	}
}

// countingDeliveries answers how many rich messages that actually reached the chat carry the given text.
// A send the transport refused is not a delivery and is not counted: the transport records it, and the
// bridge counts what arrived. A thinking block reaching a message is rewritten by WithoutDraftOnlyBlocks
// (render_blocks.go) into a details block with its text intact, so this counts the content the reader was
// shown rather than the kind the draft carried it in.
func countingDeliveries(ft *fakeTransport, text string) int {
	ft.mu.Lock()
	defer ft.mu.Unlock()
	count := 0
	for _, f := range ft.finalizes {
		if f.refused {
			continue
		}
		if strings.Contains(cadenceRichText(f.rm), text) {
			count++
		}
	}
	return count
}

// timeNowForWindowTest puts a window start far enough back that the window this test flushes is expired on
// any machine running the suite.
func timeNowForWindowTest() time.Time { return time.Now().Add(-31 * time.Second) }

// TestARefusedWindowCopyLeavesTheBlockOwed is the half the draft clock cannot answer. The window message
// was refused twice, so the chat never received the block, and the draft was pushed a moment ago - which is
// exactly the state in which the safety net used to stay silent, because its whole guard was
// Draft.StreamedRecently (cadence.go). The block is owed, and the door still holding a copy of it owes it
// out loud.
func TestARefusedWindowCopyLeavesTheBlockOwed(t *testing.T) {
	b, ft, ctx := newCadenceBot(t)
	inWindows15Cadence(b)

	const thought = "the thought the window was refused"
	b.StreamStartHandler(ctx, 20)
	b.StreamUpdateHandler(ctx, 20, streamBlockForTag("thinking", thought))

	ft.mu.Lock()
	ft.richSendErrs = []error{
		errors.New("400 RICH_MESSAGE_BLOCK_UNSUPPORTED: first offer"),
		errors.New("400 RICH_MESSAGE_BLOCK_UNSUPPORTED: second offer"),
	}
	ft.mu.Unlock()

	b.bufferMu.Lock()
	if bs := b.bufferStates[20]; bs != nil {
		bs.WindowStart = timeNowForWindowTest()
	}
	b.bufferMu.Unlock()
	b.emitBufferMessages(ctx)

	if got := countingDeliveries(ft, thought); got != 0 {
		t.Fatalf("the window message was refused twice and the block reached the chat %d times anyway", got)
	}

	b.flushBatch(ctx, 20)
	if got := countingDeliveries(ft, thought); got != 1 {
		t.Fatalf("the transport refused the window copy of a thinking block and the safety net delivered it %d times: a refused delivery leaves the block owed, whatever the draft clock says", got)
	}
	t.Logf("the refused window copy left one thinking block owed, and the safety net delivered it once")
}
