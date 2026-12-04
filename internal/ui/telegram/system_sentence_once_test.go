package telegram

import (
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
)

// TestASystemSentenceReachesTheChatOnce counts, for one ask of one chat, how many messages the chat is left
// holding for each piece of content the bridge delivers: the interim text the run streamed, the sentence the
// bridge words about its own run, the news the agent side told about itself, and the run's finished answer.
//
// The bridge holds several copies of the same content at once - the live draft the reader watches, the window
// buffer its blocks are drained from, and the safety-net batch that keeps the block the rendering was made
// from (bot.go:4624-4644) - and only the count of what actually reached the chat can say whether a copy was
// delivered a second time. A draft is not a copy of a message: Telegram's own text calls the streamed draft an
// ephemeral preview that has to be persisted by a send (reference/telegram/core_telegram_org_bots_api_methods_sendrichmessagedraft.md),
// so this count is taken over the messages the bridge sent, not over the pushes that painted the preview.
//
// Both cadences a chat can hold are measured: the window cadence, where one accumulator drains into a message
// while the draft is still open, and the per-block cadence the reader asked for on 2026-11-10, where every
// closed draft delivers its own blocks.
//
// The sentences are taken from this interface's own table at run time, so the test reads what the bridge
// words today and not a copy of it frozen in the test.
//
// openspec/changes/the-bridge-says-everything-in-english-and-says-less-on-a-restart, row 6.1.
func TestASystemSentenceReachesTheChatOnce(t *testing.T) {
	sentence := ReportLine(contract.ReportInfo{Kind: contract.ReportContextCompacting})
	if sentence == "" {
		t.Fatalf("this interface words no sentence for the compaction announcement")
	}
	notice := ReportLine(contract.ReportInfo{Kind: contract.ReportAgentNotice, Detail: "the agent side told the reader this"})

	cases := []struct {
		name   string
		cadence manager.Cadence
		chat   int64
	}{
		{name: "window cadence", cadence: manager.CadenceWindows, chat: 41},
		{name: "per-block cadence", cadence: manager.CadenceWindows15, chat: 42},
	}
	for _, tc := range cases {
		b, ft, ctx := newCadenceBot(t)
		b.cadence = &mutableCadence{mode: tc.cadence}
		b.bufferStates = map[int64]*BufferWindow{tc.chat: {}}
		b.deliveryWindows.Set(contract.ConversationIDFromInt64(tc.chat), true)

		const interim = "the interim text this run streamed"
		const answer = "the finished answer this run wrote"

		b.StreamStartHandler(ctx, tc.chat)
		b.StreamUpdateHandler(ctx, tc.chat, streamBlockForTag("thinking", interim))
		b.StreamUpdateHandler(ctx, tc.chat, &contract.Block{Kind: contract.BlockReport, Report: contract.ReportInfo{Kind: contract.ReportContextCompacting}})
		// A window that has run its length drains its accumulator while the run is still going: this is the
		// moment two doors hold the same blocks.
		ageBufferWindow(b, tc.chat, 31*time.Second)
		b.emitBufferMessages(ctx)
		// The news the agent side told about its own run, said while the same run is in flight.
		b.renderAgentReport(ctx, tc.chat, &contract.Block{Kind: contract.BlockReport, Report: contract.ReportInfo{Kind: contract.ReportAgentNotice, Detail: "the agent side told the reader this"}})
		b.StreamUpdateHandler(ctx, tc.chat, streamBlockForTag("paragraph", answer))
		b.StreamFinaliseHandler(ctx, tc.chat, answer, "end_turn")

		ft.mu.Lock()
		var posted []string
		for _, f := range ft.finalizes {
			if f.refused {
				continue
			}
			posted = append(posted, messageTextOf(f.rm))
		}
		ft.mu.Unlock()

		for _, want := range []struct {
			what  string
			text  string
		}{
			{what: "the interim text the run streamed", text: interim},
			{what: "the sentence the bridge words about its own run", text: sentence},
			{what: "the news the agent side told about itself", text: notice},
			{what: "the finished answer of the run", text: answer},
		} {
			at := 0
			for _, text := range posted {
				if strings.Contains(text, want.text) {
					at++
				}
			}
			if at != 1 {
				t.Fatalf("%s (%s): %s reached this chat in %d sent message(s), want exactly 1. Sent messages in order:%s",
					tc.name, t.Name(), want.what, at, listMessages(posted))
			}
		}
	}
}

// listMessages spells the messages a chat was sent so a failure names the copy it found.
func listMessages(posted []string) string {
	var sb strings.Builder
	for _, text := range posted {
		sb.WriteString("\n  " + text)
	}
	return sb.String()
}
