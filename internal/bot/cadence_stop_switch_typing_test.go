package bot

// The three live rows of send-each-block-as-its-own-message, held by tests instead of by the reader.
//
// Rows 6.3, 6.4 and 6.5 of this change were written to be measured in a live run, which meant asking the
// reader to press a stop control mid-run, switch his chat's cadence twice, and wait for a run that asks a
// question. He refused that on 2026-11-10, and he is right on the principle: a fact the bridge can produce
// in front of a stand-in transport is a fact a test owns, and a manual drill proves it once, to one person,
// on one morning. The tests below are the same three claims with a clock the test can move and a transport
// that records everything, so the claim is checked on every run of the battery rather than when someone
// happens to be at the keyboard.
//
// Row 6.1 and 6.2 stay live for the reason the reader's rule does not reach them: they are facts about the
// installed process - which commit is running, and what the journal of that process said - and no stand-in
// can answer for a machine.

import (
	"bytes"
	"context"
	"log"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
	"github.com/brom/pibot/internal/pi"
	"github.com/brom/pibot/internal/telegram"
	tui "github.com/brom/pibot/internal/ui/telegram"
)

// --- 6.3: a stop keeps what the reader was shown, and the run notifies once ------------------

// newStoppedCadenceBot is a bridge wired with everything a stop needs - the centre that answers what came
// back from the cut, the ports the menu re-registration reads - and left in the cadence the reader gets
// before he chooses anything.
func newStoppedCadenceBot(t *testing.T) (*Bot, *fakeTransport, *stubAgent, context.Context) {
	t.Helper()
	ft := &fakeTransport{}
	h := &stubAgent{cutOutcome: contract.RunStopAcknowledged}
	b := &Bot{
		cfg:          &config.Config{WorkingDir: "/tmp"},
		tg:           ft,
		drafts:       map[int64]*tui.Draft{},
		batches:      map[int64]*tui.BatchRun{},
		bufferStates: map[int64]*tui.BufferWindow{42: {}},
		stoppedChats: map[int64]bool{},
	}
	wireAllPorts(b, h)
	return b, ft, h, context.Background()
}

// notifyingSends counts the messages this run was allowed exactly one of.
func notifyingSends(ft *fakeTransport) int {
	ft.mu.Lock()
	defer ft.mu.Unlock()
	notifies := 0
	for _, p := range ft.plainSends {
		if !p.disableNotif {
			notifies++
		}
	}
	for _, f := range ft.finalizes {
		if !f.disableNotif && !f.refused {
			notifies++
		}
	}
	return notifies
}

// TestTheReadersStopKeepsWhatWasDeliveredAndNotifiesOnce is the stop seen from the chat's side. The blocks
// he was watching already arrived as messages of their own while the run streamed; his stop owes him
// keeping them, the block that was still streaming too, and exactly one notifying line saying what the stop
// turned out to be - and it owes him no copy of anything.
func TestTheReadersStopKeepsWhatWasDeliveredAndNotifiesOnce(t *testing.T) {
	b, ft, h, ctx := newStoppedCadenceBot(t)

	b.StreamStartHandler(ctx, 42)
	b.StreamUpdateHandler(ctx, 42, streamBlockForTag("thinking", "the first block of the run"))
	boundaryIsOld(b, 42)
	b.StreamUpdateHandler(ctx, 42, streamBlockForTag("thinking", "the second block of the run"))
	boundaryIsOld(b, 42)
	b.StreamUpdateHandler(ctx, 42, streamBlockForTag("thinking", "the third block of the run"))
	boundaryIsOld(b, 42)
	b.StreamUpdateHandler(ctx, 42, streamBlockForTag("thinking", "the block still streaming when he pressed"))

	deliveredBefore := cadenceDeliveries(ft)
	if len(deliveredBefore) != 3 {
		t.Fatalf("the run delivered %d message(s) before the stop, want three closed blocks", len(deliveredBefore))
	}
	pushesBefore := len(cadenceDraftIDsSeen(ft))

	// The control he presses, not the function behind it: the stop button on the streamed message and the
	// /stop line reach this handler through the same door a reader's press arrives at.
	dispatchCallback(b, "nav:action:stop")

	sent := cadenceDeliveries(ft)
	if len(sent) != 4 {
		t.Fatalf("after the stop the chat holds %d silent message(s), want the three closed blocks plus the one that was still streaming: %v", len(sent), sent)
	}
	if !strings.Contains(sent[3].text, "the block still streaming when he pressed") {
		t.Fatalf("the stop did not keep the content the reader was watching: %q", sent[3].text)
	}
	for i := 0; i < 3; i++ {
		if sent[i].notifies {
			t.Errorf("interim message %d notifies; the stop notice is this run's one notifying message", i)
		}
	}
	// Nothing he already saw is sent a second time: the messages carry different blocks, and no block of
	// the run sits in two of them.
	texts := []string{sent[0].text, sent[1].text, sent[2].text, sent[3].text}
	for name, needle := range map[string]string{
		"first":  "the first block of the run",
		"second": "the second block of the run",
		"third":  "the third block of the run",
		"last":   "the block still streaming when he pressed",
	} {
		holds := 0
		for _, text := range texts {
			if strings.Contains(text, needle) {
				holds++
			}
		}
		if holds != 1 {
			t.Errorf("the %s block sits in %d of the four messages, so the reader got a copy of it twice", name, holds)
		}
	}

	// One notifying message for the whole run, and it is the sentence about his stop.
	if got := notifyingSends(ft); got != 1 {
		t.Fatalf("the run sent %d notifying message(s), want the stop notice alone", got)
	}
	pushesAfter := len(cadenceDraftIDsSeen(ft))
	ft.mu.Lock()
	notice := ""
	for _, p := range ft.plainSends {
		if !p.disableNotif {
			notice = p.text
		}
	}
	ft.mu.Unlock()
	if notice == "" || notice == tui.ToTelegram(tui.StopNotice(contract.RunStopFact{Outcome: contract.RunStopNothingInFlight})) {
		t.Fatalf("the one notifying line is %q; the reader's stop was acknowledged as %q, and a stop that stopped nothing would be the wrong thing to say here", notice, h.cutOutcome)
	}

	// The stopped run streams on nothing: no draft is tracked, and the stop itself added no draft push.
	b.draftMu.Lock()
	left := len(b.drafts)
	b.draftMu.Unlock()
	if left != 0 {
		t.Fatalf("the stop left %d draft(s) tracked; a stopped run streaming again is a message the reader was not shown", left)
	}
	if pushesAfter != pushesBefore {
		t.Fatalf("the stop pushed %d new draft message(s); the run is over, and its previews are", pushesAfter-pushesBefore)
	}

	t.Logf("stop: %d silent messages before the press and %d after it, notifying sends over the run %d, draft ids pushed %d before and %d after", len(deliveredBefore), len(sent), notifyingSends(ft), pushesBefore, pushesAfter)
	// And the content does not arrive a third time on the flushers' timer: in this cadence nothing was
	// accumulating in the two windows to be sent later.
	backdateBufferWindow(b, 42)
	b.emitBufferMessages(ctx)
	b.flushExpiredBatches(ctx)
	if again := len(cadenceDeliveries(ft)); again != 4 {
		t.Fatalf("the window flushers delivered %d message(s) after a stopped run: the content sat in an accumulator as well as in the messages", again)
	}
}

// --- 6.4: a chat switched to windows gets windows, and the way back is a tap too -------------

// TestATapToWindowsDeliversWindowsAndTheTapBackGivesBlocksBack is the switch taken through the control the
// reader presses, in both directions, over one run that is never stopped or restarted. The window half is
// measured on a window older than the 30-second interval - the helper moves it back 31 seconds, which is
// the span a live run would have to wait out.
func TestATapToWindowsDeliversWindowsAndTheTapBackGivesBlocksBack(t *testing.T) {
	b, ft, door, ctx := newMenuCadenceBot(t, manager.CadenceEachBlock)
	b.bufferStates = map[int64]*tui.BufferWindow{42: {}}

	var logged bytes.Buffer
	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)

	b.StreamStartHandler(ctx, 42)
	b.StreamUpdateHandler(ctx, 42, streamBlockForTag("thinking", "the block delivered as its own message"))
	boundaryIsOld(b, 42)
	b.StreamUpdateHandler(ctx, 42, streamBlockForTag("thinking", "the block that closed it"))

	sentBlocks := cadenceDeliveries(ft)
	if len(sentBlocks) != 1 {
		t.Fatalf("the run delivered %d message(s) before the switch, want the one closed block", len(sentBlocks))
	}

	// The press: the reader opens the submenu in his chat's detail menu and taps the other cadence. The
	// run in flight is not asked, stopped or restarted - the next block is simply delivered the new way.
	dispatchCallback(b, tui.CadenceSetActionCallback(string(manager.CadenceWindows)))
	if got := door.CadenceMode(42); got != manager.CadenceWindows {
		t.Fatalf("the press stored %q, want windows", got)
	}

	for i := 0; i < 3; i++ {
		b.StreamUpdateHandler(ctx, 42, streamBlockForTag("thinking", "a block gathered into the window"))
		boundaryIsOld(b, 42)
	}
	if got := len(cadenceDeliveries(ft)); got != 1 {
		t.Fatalf("a chat in windows cadence delivered %d message(s) at block boundaries; the press did not reach the delivery path", got)
	}
	backdateBufferWindow(b, 42)
	b.bufferMu.Lock()
	var span time.Duration
	var gathered int
	if bs := b.bufferStates[42]; bs != nil {
		gathered = len(bs.Blocks)
		span = time.Since(bs.WindowStart)
	}
	b.bufferMu.Unlock()
	if gathered == 0 {
		t.Fatal("a chat switched to windows accumulates nothing")
	}
	if span <= 30*time.Second {
		t.Fatalf("the flushed window spans %v, which is not the interval the reader waits out in this cadence", span)
	}

	b.emitBufferMessages(ctx)
	sentWindow := cadenceDeliveries(ft)
	if len(sentWindow) != 2 {
		t.Fatalf("the window flush delivered %d message(s) on top of the block message, want one window message", len(sentWindow)-1)
	}
	if !strings.Contains(sentWindow[1].text, "a block gathered into the window") {
		t.Fatalf("the window message does not carry what the window gathered: %q", sentWindow[1].text)
	}
	if sentWindow[1].notifies {
		t.Error("the window message notifies; the run's answer is its notifying message")
	}

	// And the way back is a press too, on the same two buttons.
	dispatchCallback(b, tui.CadenceSetActionCallback(string(manager.CadenceEachBlock)))
	if got := door.CadenceMode(42); got != manager.CadenceEachBlock {
		t.Fatalf("the press back stored %q, want each block", got)
	}
	b.StreamUpdateHandler(ctx, 42, streamBlockForTag("thinking", "the first block back in per-block cadence"))
	boundaryIsOld(b, 42)
	b.StreamUpdateHandler(ctx, 42, streamBlockForTag("thinking", "the block that closes it back"))

	sentBack := cadenceDeliveries(ft)
	if len(sentBack) != 3 {
		t.Fatalf("after the press back the chat holds %d message(s), want the block's message the boundary just closed", len(sentBack))
	}
	if !strings.Contains(sentBack[2].text, "the first block back in per-block cadence") {
		t.Fatalf("the press back did not put the next block into a message of its own: %q", sentBack[2].text)
	}
	log.SetOutput(os.Stderr)

	// The drafts this run went through are read off the journal line the bridge writes for each swap, not
	// inferred from the order of the deliveries: the switch both mints drafts and stops minting them, and
	// the two kinds of closing are told apart by what they open.
	lines := strings.Split(logged.String(), "\n")
	var minted, boundary, marker int
	for _, line := range lines {
		if !strings.Contains(line, "bot: draft closed chat 42:") {
			continue
		}
		minted++
		if strings.Contains(line, "marker=true") {
			marker++
		} else {
			boundary++
		}
	}
	if boundary < 2 || marker < 1 {
		t.Fatalf("this run closed %d drafts at block boundaries and %d behind a window flush (minted %d); both switches should be visible in the journal line", boundary, marker, minted)
	}
	ids := uniqueIDs(cadenceDraftIDsSeen(ft))
	if len(ids) != minted+1 {
		t.Fatalf("the transport saw %d distinct draft ids while the bridge minted %d swaps: the two accounts of the same run disagree", len(ids), minted)
	}
	t.Logf("drafts: %d minted by this run (%d at block boundaries, %d behind a window flush); %d distinct ids seen by the transport, counting the run's first draft", minted, boundary, marker, len(ids))
}

// --- 6.5: the indicator stands while the agent works and keeps quiet behind a question -------

// TestTheIndicatorGoesQuietBehindTheQuestionTheChatWasShown and answers the live claim with the two halves
// the reader sees: the question rendered to his chat is the question the centre holds, so the pause follows
// the message rather than a flag someone remembered to clear; and the tap that answers it puts the
// indicator back on the same turn of the same loop.
func TestTheIndicatorGoesQuietBehindTheQuestionTheChatWasShown(t *testing.T) {
	b, ft, door, ctx := newTypingBot(t)
	// The interval is widened here so "fresh" and "due" cannot flip under a loaded test machine: what the
	// test cares about is which chat the loop chose, not how fast the ticker runs.
	b.typingRenew = time.Minute

	// The agent asks, the chat is shown the question with its controls, and the centre holds the token the
	// controls carry. This test holds that ledger by the handle the question was rendered under.
	b.renderQuestion(ctx, 15, "q-15", "Which shape should this take?", []string{"the recommended one", "the other"}, "the recommended one")
	door.byChat = map[int64][]pi.OpenDialog{15: {{Token: "q-15", Prompt: "Which shape should this take?", Kind: agent.DialogText}}}

	// Only the chat that is being asked is due for a renewal: the second chat's indicator is fresh, so
	// anything the loop puts up this turn would be the parked chat's.
	b.draftMu.Lock()
	if ds := b.drafts[16]; ds != nil {
		ds.LastTyping = time.Now()
	}
	b.draftMu.Unlock()
	ageTypingChat(b, 15)
	before := ft.typingCount()
	b.keepTypingAlive(ctx)
	if put := ft.typingCount() - before; put != 0 {
		t.Fatalf("the loop put the indicator up %d time(s) behind a question this chat was shown and never answered", put)
	}

	// The reader taps one of the controls the question message carries.
	cb := &telegram.TelegramCallbackQuery{
		ID:   "answer-1",
		Data: tui.QuestionCallback("q-15", 0),
		Message: &telegram.TelegramMessage{
			ID:   701,
			Chat: telegram.TelegramChat{ID: 15, Type: "private"},
		},
	}
	if err := b.HandleDialogCallback(ctx, cb); err != nil {
		t.Fatalf("the answer press was not handled: %v", err)
	}
	if len(door.OpenAnswerableQuestions(15)) != 0 {
		t.Fatal("the centre still holds the question the reader answered")
	}

	ageTypingChat(b, 15)
	b.keepTypingAlive(ctx)
	if put := ft.typingCount() - before; put != 1 {
		t.Fatalf("after the answer the loop renewed %d chat(s), want the one whose reader answered", put)
	}
	if renewed := ft.lastTypingChat(); renewed != 15 {
		t.Fatalf("the indicator came back on chat %d, not on the one that was parked", renewed)
	}
}
