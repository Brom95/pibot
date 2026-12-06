package telegram

// The window drain is the door that made the two sends the journal of 2026-12-04 06:07:41 and 06:09:06
// recorded (row 6.2 of the-bridge-says-everything-in-english-and-says-less-on-a-restart: blocks=61
// chars=34155 parts=2, each part followed by bot: send chat ... notify=false outcome=taken, then the
// draft-closed line of the same act). It drains the window buffer through the same send door the other
// doors go through, and it was the one door of the run that did this without asking the run's account of
// what it had already delivered: sendBufferIfActive asks bs.Deliveries.Undelivered (bot.go:1215),
// flushBatch holds the same account as its guard, and the door that closes a stream for a question records
// what it sent before draining the buffer. The window drain copied the buffer whole and sent the copy.
//
// The order this test works is the order the live journal shows for a run whose draft went quiet: the
// safety net delivers the interim blocks, the window runs its length afterwards. The other order is held by
// TestTheSafetyNetDoesNotResendWhatTheWindowDelivered (rows 3.1-3.2 of the archived
// the-run-stream-stays-live-and-each-block-is-sent-once); this is the half that door left unheld.
//
// Row 6.3 of the-bridge-says-everything-in-english-and-says-less-on-a-restart.

import (
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

// TestAWindowDrainDoesNotSendWhatTheSafetyNetAlreadyCarried asks one system sentence of one run how many
// messages carried it, with the two doors that hold its copy walked in the order the live journal shows.
func TestAWindowDrainDoesNotSendWhatTheSafetyNetAlreadyCarried(t *testing.T) {
	b, ft, ctx := newCadenceBot(t)
	inWindows15Cadence(b)

	sentence := ReportLine(contract.ReportInfo{Kind: contract.ReportContextCompacting})
	if sentence == "" {
		t.Fatal("this interface words no sentence for the compaction announcement")
	}
	const interim = "the interim text this run streamed before its draft went quiet"

	b.StreamStartHandler(ctx, 21)
	b.StreamUpdateHandler(ctx, 21, streamBlockForTag("thinking", interim))
	b.StreamUpdateHandler(ctx, 21, &contract.Block{Kind: contract.BlockReport, Report: contract.ReportInfo{Kind: contract.ReportContextCompacting}})
	b.deliveryWindows.Set(contract.ConversationIDFromInt64(21), true)

	// The draft went quiet: its clock no longer answers for the live stream, so the safety net is the door
	// that delivers the interim blocks the run has produced.
	b.draftMu.Lock()
	if ds := b.drafts[21]; ds != nil {
		ds.LastUpdated = ds.LastUpdated.Add(-40 * time.Second)
	}
	b.draftMu.Unlock()
	b.flushBatch(ctx, 21)
	if got := countingDeliveries(ft, sentence); got != 1 {
		t.Fatalf("the safety net itself carried the sentence %d times; this test is about the door that comes after it", got)
	}

	// The window of the same run then runs its length, which is the moment the drain takes the buffer.
	ageBufferWindow(b, 21, 31*time.Second)
	b.emitBufferMessages(ctx)

	ft.mu.Lock()
	var posted []string
	for _, f := range ft.finalizes {
		if f.refused {
			continue
		}
		posted = append(posted, cadenceRichText(f.rm))
	}
	ft.mu.Unlock()

	for _, want := range []struct{ what, text string }{
		{what: "the sentence the bridge words about its own run", text: sentence},
		{what: "the interim text the run streamed", text: interim},
	} {
		at := 0
		var carriers []string
		for _, text := range posted {
			if strings.Contains(text, want.text) {
				at++
				carriers = append(carriers, text)
			}
		}
		if at != 1 {
			t.Fatalf("%s reached this chat %d times, want once: the safety net carried it once and the window drain of the same run carried it again. Messages carrying it: %v", want.what, at, carriers)
		}
	}
}
