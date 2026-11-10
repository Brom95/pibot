package bot

// The message gives up its decoration, not its content.
//
// The journal line the previous change added named the shapes of a refused payload, and the answer was
// immediate: measured 2026-11-10 15:16:11 in chat 123456789, the payload the transport refused held
// `paragraph, divider, thinking, details, footer`, and the run's content is only `paragraph`, `thinking`,
// `details`. The decoration is the bridge's own doing - the statusline it lays over every message - and it is
// the part the final-message method will not take, while the draft method takes it in the same run.
//
// So the second offer carries the same content without that decoration. The tests below stand the transport in
// the live posture: it refuses a payload for carrying the decoration and takes the same content without it.
//
// openspec/changes/a-refused-message-gives-up-its-decoration, rows 1.1-1.4, 2.1-2.3.

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
	tui "github.com/brom/pibot/internal/ui/telegram"
)

// --- the parts these tests read the transport for ---------------------------------------------

// refusalSend is one rich message the bridge made: the kinds of block it carried, and the prose that came with
// them, read from every region of the message so the assertion does not depend on where the words landed.
type refusalSend struct {
	kinds []string
	text  string
}

func refusalSends(ft *fakeTransport) []refusalSend {
	ft.mu.Lock()
	defer ft.mu.Unlock()
	out := make([]refusalSend, 0, len(ft.finalizes))
	for _, capture := range ft.finalizes {
		out = append(out, refusalSend{kinds: payloadKinds(capture.rm), text: cadenceRichText(capture.rm)})
	}
	return out
}

// draftPushKinds reads the kinds of block of every draft push in order: the reader's live view is what a test
// of "the draft keeps the decoration" has to read, and it reads nothing else.
func draftPushKinds(ft *fakeTransport) [][]string {
	ft.mu.Lock()
	defer ft.mu.Unlock()
	out := make([][]string, 0, len(ft.drafts))
	for _, capture := range ft.drafts {
		out = append(out, payloadKinds(capture.rm))
	}
	return out
}

func carriesKind(kinds []string, kind string) bool {
	for _, held := range kinds {
		if held == kind {
			return true
		}
	}
	return false
}

func decorated(kinds []string) bool {
	return carriesKind(kinds, "divider") || carriesKind(kinds, "footer")
}

// newDecoratedRefusalBot is a bridge whose chat has the statusline on the way the live reader has it - one
// element in the header, which lays the statusline paragraph and its divider, the rest in the footer - with the
// centre a stop and a cadence answer for. With windows false the chat gets the cadence a chat that chose nothing
// gets: each block as a message of its own.
func newDecoratedRefusalBot(t *testing.T, chatID int64, windows bool) (*Bot, *fakeTransport, context.Context) {
	t.Helper()
	ft := &fakeTransport{}
	h := newStatusLineHarness("working", map[string]string{"state": "header"})
	h.cutOutcome = contract.RunStopAcknowledged
	// The session name is what puts a footer block under the message: the live chat of 2026-11-10 carries both
	// the header divider and the footer, and this fixture is meant to be that shape.
	h.sessionName = "the session the reader named"
	b := &Bot{
		cfg:          &config.Config{WorkingDir: "/tmp"},
		tg:           ft,
		drafts:       map[int64]*tui.Draft{},
		batches:      map[int64]*tui.BatchRun{},
		bufferStates: map[int64]*tui.BufferWindow{chatID: {}},
		stoppedChats: map[int64]bool{},
	}
	wireAllPorts(b, h)
	if windows {
		b.cadence = &mutableCadence{mode: manager.CadenceWindows}
	}
	return b, ft, context.Background()
}

// --- 1.1: the second offer carries the content without the decoration --------------------------

// TestADeliveredMessageGivesUpItsDecoration is the live shape measured at 15:16:11, stood in front of the
// bridge: the decorated message is refused, the same content without the bridge's own structure is taken, and
// the reader is left holding the prose of the run instead of nothing at all.
func TestADeliveredMessageGivesUpItsDecoration(t *testing.T) {
	b, ft, ctx := newDecoratedRefusalBot(t, 81, false)
	ft.richRefuseBlockKinds = []string{"divider", "footer"}
	logged := captureJournal(t)

	b.StreamStartHandler(ctx, 81)
	b.StreamUpdateHandler(ctx, 81, streamBlockForTag("thinking", "the prose the reader was nearly denied"))
	boundaryIsOld(b, 81)
	b.StreamUpdateHandler(ctx, 81, streamBlockForTag("thinking", "the block that closed it"))
	b.StreamFinaliseHandler(ctx, 81, "the answer of the run", "stop")

	sends := refusalSends(ft)
	if len(sends) < 2 {
		t.Fatalf("the bridge made %d rich send(s), want the decorated offer and the undecorated one: %+v", len(sends), sends)
	}
	first, second := sends[0], sends[1]
	if !carriesKind(first.kinds, "divider") || !carriesKind(first.kinds, "footer") {
		t.Fatalf("the message the transport refused did not carry the decoration at all, so this is not the live shape: %v", first.kinds)
	}
	if decorated(second.kinds) {
		t.Fatalf("the second offer still carried the decoration the transport would not take: %v", second.kinds)
	}
	if !strings.Contains(second.text, "the prose the reader was nearly denied") {
		t.Fatalf("the message the transport took does not carry the run's content: %q", second.text)
	}
	answer := sends[len(sends)-1]
	if !strings.Contains(answer.text, "the answer of the run") {
		t.Fatalf("the run's answer did not arrive: %+v", sends)
	}
	for _, s := range sends {
		if strings.Contains(s.text, "refused by the transport") {
			t.Fatalf("a message that arrived was spoken of as lost: %q", s.text)
		}
	}
	if got := notifyingSends(ft); got != 1 {
		t.Fatalf("the run notified %d time(s), want its answer alone", got)
	}
	if strings.Contains(logged.String(), "after 2 attempts") {
		t.Fatalf("a message the transport took on the second shape was recorded as lost:\n%s", logged.String())
	}
}

// --- 1.2: every door that sends the run's content inherits the second shape --------------------

// TestEveryDoorThatSendsRunContentTakesTheUndecoratedShape walks the doors the run's content leaves the bridge
// by - the block boundary, the buffer window, the batch and the run's answer - and shows that none of them
// carries the rule itself: all four get the undecorated offer from the one place that makes the send.
func TestEveryDoorThatSendsRunContentTakesTheUndecoratedShape(t *testing.T) {
	const prose = "the content every door must be able to send undecorated"

	undecoratedTaken := func(t *testing.T, ft *fakeTransport, door string) {
		t.Helper()
		sends := refusalSends(ft)
		for _, s := range sends {
			if strings.Contains(s.text, prose) && !decorated(s.kinds) {
				return
			}
		}
		t.Fatalf("%s: the chat never got that content without the decoration: %+v", door, sends)
	}

	t.Run("the block boundary", func(t *testing.T) {
		b, ft, ctx := newDecoratedRefusalBot(t, 91, false)
		ft.richRefuseBlockKinds = []string{"divider", "footer"}
		b.StreamStartHandler(ctx, 91)
		b.StreamUpdateHandler(ctx, 91, streamBlockForTag("thinking", prose))
		boundaryIsOld(b, 91)
		b.StreamUpdateHandler(ctx, 91, streamBlockForTag("thinking", "the block that closed it"))
		undecoratedTaken(t, ft, "the block boundary")
	})

	t.Run("the buffer window", func(t *testing.T) {
		b, ft, ctx := newDecoratedRefusalBot(t, 92, true)
		ft.richRefuseBlockKinds = []string{"divider", "footer"}
		b.StreamStartHandler(ctx, 92)
		b.StreamUpdateHandler(ctx, 92, streamBlockForTag("thinking", prose))
		backdateBufferWindow(b, 92)
		b.emitBufferMessages(ctx)
		undecoratedTaken(t, ft, "the buffer window")
	})

	t.Run("the batch", func(t *testing.T) {
		b, ft, ctx := newDecoratedRefusalBot(t, 93, true)
		ft.richRefuseBlockKinds = []string{"divider", "footer"}
		b.StreamStartHandler(ctx, 93)
		b.StreamUpdateHandler(ctx, 93, streamBlockForTag("thinking", prose))
		// The safety net sends when the live stream no longer does, which is what a chat that went quiet
		// means: the draft stopped being refreshed an interval ago, and the batch outlived it.
		streamIsOld(b, 93)
		batchIsOld(b, 93)
		b.flushExpiredBatches(ctx)
		undecoratedTaken(t, ft, "the batch")
	})

	t.Run("the run's answer", func(t *testing.T) {
		b, ft, ctx := newDecoratedRefusalBot(t, 94, false)
		ft.richRefuseBlockKinds = []string{"divider", "footer"}
		b.StreamStartHandler(ctx, 94)
		b.StreamFinaliseHandler(ctx, 94, prose, "stop")
		undecoratedTaken(t, ft, "the run's answer")
		if got := notifyingSends(ft); got != 1 {
			t.Fatalf("the run notified %d time(s), want the answer alone, decoration given up or not", got)
		}
	})
}

// --- 1.3: nothing to give up, and the second knock still happens -------------------------------

// TestAMessageWithNothingToGiveUpIsOfferedAsItWasBuilt is D4: where the bridge laid no decoration over the
// content, the second offer is the same payload, the reader is told about a loss only after two offers, and
// that sentence is not a claim about a second knock that never happened.
func TestAMessageWithNothingToGiveUpIsOfferedAsItWasBuilt(t *testing.T) {
	b, ft, ctx := newRefusalBot(t, 95)
	ft.richSendErrs = []error{blockRefused(), blockRefused()}
	logged := captureJournal(t)

	b.StreamStartHandler(ctx, 95)
	b.StreamUpdateHandler(ctx, 95, streamBlockForTag("thinking", "a block of a chat that shows no statusline"))
	boundaryIsOld(b, 95)
	b.StreamUpdateHandler(ctx, 95, streamBlockForTag("thinking", "the block that closed it"))
	b.StreamFinaliseHandler(ctx, 95, "the answer of that run", "stop")

	sends := refusalSends(ft)
	if len(sends) < 2 {
		t.Fatalf("the bridge made %d rich send(s), want two offers of the refused message: %+v", len(sends), sends)
	}
	if strings.Join(sends[0].kinds, ",") != strings.Join(sends[1].kinds, ",") || sends[0].text != sends[1].text {
		t.Fatalf("with nothing to take off the second offer was not the payload it was built as:\nfirst: %+v\nsecond: %+v", sends[0], sends[1])
	}
	lineWith(t, logged, "offering it once more")
	answer := sends[len(sends)-1]
	if !strings.Contains(answer.text, "One message of this run was refused by the transport twice") {
		t.Fatalf("the run did not tell its reader what it lost: %q", answer.text)
	}
}

// --- 1.4: the live draft is not the place this happens -----------------------------------------

// TestTheLiveDraftKeepsWhatTheMessageHadToGiveUp holds the other half of the requirement: a message that had to
// shed its decoration says nothing about the drafts the reader watched, which carry the statusline his chat
// configured, refusal or no refusal.
func TestTheLiveDraftKeepsWhatTheMessageHadToGiveUp(t *testing.T) {
	b, ft, ctx := newDecoratedRefusalBot(t, 96, false)
	ft.richRefuseBlockKinds = []string{"divider", "footer"}
	captureJournal(t)

	b.StreamStartHandler(ctx, 96)
	b.StreamUpdateHandler(ctx, 96, streamBlockForTag("thinking", "a block of the run"))
	boundaryIsOld(b, 96)
	b.StreamUpdateHandler(ctx, 96, streamBlockForTag("thinking", "the block that closed it"))
	b.StreamFinaliseHandler(ctx, 96, "the answer of the run", "stop")

	// The refusal happened, and a message arrived without its decoration.
	takenUndecorated := false
	for _, s := range refusalSends(ft) {
		if !decorated(s.kinds) && strings.Contains(s.text, "a block of the run") {
			takenUndecorated = true
			break
		}
	}
	if !takenUndecorated {
		t.Fatalf("the run never delivered that content undecorated, so there is nothing to compare the drafts against: %+v", refusalSends(ft))
	}

	pushes := draftPushKinds(ft)
	if len(pushes) < 2 {
		t.Fatalf("the run pushed %d draft message(s), want the streamed view of at least two blocks", len(pushes))
	}
	for i, kinds := range pushes {
		if !decorated(kinds) {
			t.Fatalf("draft push %d was streamed without the statusline decoration the chat configured: %v", i, kinds)
		}
	}
}

// --- 2.1 and 2.2: what the journal says ---------------------------------------------------------

// TestTheJournalNamesTheDecorationItTookOff is the fact the previous change made readable, now carried one
// step further: the record names the kinds the bridge removed, so the kind the final-message method refuses is
// read off the journal rather than guessed from which messages came through.
func TestTheJournalNamesTheDecorationItTookOff(t *testing.T) {
	b, ft, ctx := newDecoratedRefusalBot(t, 82, false)
	ft.richRefuseBlockKinds = []string{"divider", "footer"}
	logged := captureJournal(t)

	b.StreamStartHandler(ctx, 82)
	b.StreamUpdateHandler(ctx, 82, streamBlockForTag("thinking", "a block whose decoration the transport refused"))
	boundaryIsOld(b, 82)
	b.StreamUpdateHandler(ctx, 82, streamBlockForTag("thinking", "the block that closed it"))

	line := lineWith(t, logged, "offering the same content without its statusline decoration")
	at := strings.Index(line, "taken_off=")
	if at < 0 {
		t.Fatalf("the record does not name what was taken off: %q", line)
	}
	fields := strings.Fields(line[at:])
	takenOff := fields[0][len("taken_off="):]
	for _, kind := range []string{"divider", "footer"} {
		if !strings.Contains(takenOff, kind) {
			t.Fatalf("the record does not name the %q block it took off: %q", kind, takenOff)
		}
	}
	if !strings.Contains(line, "kinds_offered=") {
		t.Fatalf("the record does not say what the refused payload held: %q", line)
	}
}

// TestTheJournalSaysWhichShapeArrived holds both readings: after a refusal and a taken second shape, one line
// says so plainly; and on a run the transport took everything of, no such line is written and every send still
// leaves one record.
func TestTheJournalSaysWhichShapeArrived(t *testing.T) {
	b, ft, ctx := newDecoratedRefusalBot(t, 83, false)
	ft.richRefuseBlockKinds = []string{"divider", "footer"}
	logged := captureJournal(t)

	b.StreamStartHandler(ctx, 83)
	b.StreamUpdateHandler(ctx, 83, streamBlockForTag("thinking", "a block delivered without its decoration"))
	boundaryIsOld(b, 83)
	b.StreamUpdateHandler(ctx, 83, streamBlockForTag("thinking", "the block that closed it"))

	lineWith(t, logged, "undecorated message taken chat 83")

	clean, cleanFT, cleanCtx := newDecoratedRefusalBot(t, 84, false)
	cleanLogged := captureJournal(t)
	clean.StreamStartHandler(cleanCtx, 84)
	clean.StreamUpdateHandler(cleanCtx, 84, streamBlockForTag("thinking", "a block the transport simply took"))
	boundaryIsOld(clean, 84)
	clean.StreamUpdateHandler(cleanCtx, 84, streamBlockForTag("thinking", "the block that closed it"))

	if strings.Contains(cleanLogged.String(), "undecorated message taken") {
		t.Fatalf("a run the transport took whole still speaks of shapes: \n%s", cleanLogged.String())
	}
	if got, sends := strings.Count(cleanLogged.String(), "bot: send chat 84 method=sendRichMessage"), richSends(cleanFT); got != sends {
		t.Fatalf("the journal carries %d records of the run's sends, want one per send (%d)", got, sends)
	}
}

// --- 2.3: a loss names content, never decoration ------------------------------------------------

// TestALostMessageNamesItsContentNotItsDecoration is D5: when both shapes are refused, the reader is told what
// he did not get, and the kinds named are those of what was offered last. A decoration the bridge gave up for
// that last offer is not something he lost - he has it in every other message of the run.
func TestALostMessageNamesItsContentNotItsDecoration(t *testing.T) {
	b, ft, ctx := newDecoratedRefusalBot(t, 85, false)
	// The decoration is taken; the run's thinking content is refused in either shape, so both offers fail.
	ft.richRefuseBlockKinds = []string{"details"}
	logged := captureJournal(t)

	b.StreamStartHandler(ctx, 85)
	b.StreamUpdateHandler(ctx, 85, streamBlockForTag("thinking", "a block the transport would not take in any shape"))
	boundaryIsOld(b, 85)
	b.StreamUpdateHandler(ctx, 85, streamBlockForTag("paragraph", "the block that closed it"))
	b.StreamFinaliseHandler(ctx, 85, "the answer that reports the loss", "stop")

	lineWith(t, logged, "after 2 attempts")
	sends := refusalSends(ft)
	answer := sends[len(sends)-1]
	if !strings.Contains(answer.text, "refused by the transport twice") {
		t.Fatalf("the answer does not report the loss: %q", answer.text)
	}
	if !strings.Contains(answer.text, "what they held:") {
		t.Fatalf("the loss line names no kinds at all: %q", answer.text)
	}
	after := answer.text[strings.Index(answer.text, "what they held:"):]
	for _, kind := range []string{"divider", "footer"} {
		if strings.Contains(after, kind) {
			t.Fatalf("the loss line blames the bridge for a %q block the reader was not owed: %q", kind, after)
		}
	}
}

// batchIsOld puts the batch's own clock behind the flush interval, which is the span a live run would wait out.
func batchIsOld(b *Bot, chatID int64) {
	b.batchMu.Lock()
	if bt := b.batches[chatID]; bt != nil {
		bt.Start = time.Now().Add(-31 * time.Second)
	}
	b.batchMu.Unlock()
}

// streamIsOld puts the live draft's last refresh behind the interval the safety net reads it against: the batch
// sends only where the real-time stream no longer does, which is a chat the reader went quiet on.
func streamIsOld(b *Bot, chatID int64) {
	b.draftMu.Lock()
	if ds := b.drafts[chatID]; ds != nil {
		ds.LastUpdated = time.Now().Add(-31 * time.Second)
	}
	b.draftMu.Unlock()
}
