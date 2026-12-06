package telegram

// The reader's first item of 2026-11-19: an answer must reach the chat as a reply to the message of his that it
// answers. Asked which message that is, he answered in his own words: «то, что успело дойти до тебя» — the newest
// of his messages that reached this bridge. Telegram carries the reply as reply_parameters, a sibling of
// rich_message in the request body and not a key inside it
// (reference/telegram/core_telegram_org_bots_api_methods_sendrichmessage.md), so the fake transport records it as
// its own value and every assertion here reads what the transport was actually asked for.
//
// Rows 1.1, 1.2 and 2.1 of answers-reply-to-the-readers-message.

import (
	"bytes"
	"context"
	"errors"
	"log"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/telegram"
)

const replyChat = int64(42)

// readerWritesTwice puts two of the reader's messages through the door a Telegram update is worked at: the first
// opens the run of the chat, the second joins it while it works. The ids are the point, so the tests read them
// back off the sends the bridge makes afterwards.
func readerWritesTwice(t *testing.T, b *Bot, h *stubAgent, ctx context.Context) {
	t.Helper()
	b.handleUpdate(ctx, &telegram.TelegramUpdate{UpdateID: 901, Message: &telegram.TelegramMessage{
		ID: 41, Chat: telegram.TelegramChat{ID: replyChat, Type: "private"}, Date: 3, Text: "work the delivery layer",
	}})
	b.handleUpdate(ctx, &telegram.TelegramUpdate{UpdateID: 902, Message: &telegram.TelegramMessage{
		ID: 52, Chat: telegram.TelegramChat{ID: replyChat, Type: "private"}, Date: 4, Text: "and take the tests",
	}})
	if len(h.promptCalls) != 2 {
		t.Fatalf("the reader's two messages never reached the agent side, so the reply target below measures nothing: %+v", h.promptCalls)
	}
}

// replyBridgeOf builds the bridge these tests run on: the reader's messages travel through handleUpdate, the run's
// deliveries through the stream handlers, and every send is recorded by the fake transport.
func replyBridgeOf(t *testing.T) (*Bot, *fakeTransport, *stubAgent) {
	t.Helper()
	ft := &fakeTransport{}
	h := &stubAgent{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, h)
	b.runs = newRunLedger(filepath.Join(t.TempDir(), "reply-ledger.json"))
	return b, ft, h
}

// TestTheAnswerCarriesAReplyToTheReadersNewestMessage is row 1.1: the answer replies to the reader's newest
// message, the one that joined the run in flight, and not to the message that opened the run.
func TestTheAnswerCarriesAReplyToTheReadersNewestMessage(t *testing.T) {
	b, ft, h := replyBridgeOf(t)
	ctx := context.Background()
	readerWritesTwice(t, b, h, ctx)

	b.StreamStartHandler(ctx, replyChat)
	b.StreamFinaliseHandler(ctx, replyChat, "done: the layer is examined", "end_turn")

	answerIdx := -1
	for i := range ft.finalizes {
		if ft.finalizes[i].disableNotif {
			continue
		}
		if !strings.Contains(messageTextOf(ft.finalizes[i].rm), "done: the layer is examined") {
			continue
		}
		answerIdx = i
		break
	}
	if answerIdx < 0 {
		t.Fatalf("the run's notifying answer never reached the chat, so there is no reply to read: %d rich sends", len(ft.finalizes))
	}
	got := ft.finalizes[answerIdx].replyTo
	if got != 52 {
		t.Fatalf("the answer carried reply_to=%d, want 52 - the reader's message that last reached this bridge; every rich send of the run carried reply_to=%v",
			got, replyTosOf(ft))
	}
}

// TestInterimBlocksCarryNoReplyToTheReader is row 1.2: only the doors that answer the reader name a reply, so the
// run's working text - the live drafts and the messages that close them - quotes nothing.
func TestInterimBlocksCarryNoReplyToTheReader(t *testing.T) {
	b, ft, h := replyBridgeOf(t)
	ctx := context.Background()
	readerWritesTwice(t, b, h, ctx)

	b.StreamStartHandler(ctx, replyChat)
	b.StreamUpdateHandler(ctx, replyChat, streamBlockForTag("thinking", "looking at where delivery lives"))
	b.StreamUpdateHandler(ctx, replyChat, streamBlockForTag("preformatted", "bash: go test ./internal/ui/telegram"))
	b.StreamFinaliseHandler(ctx, replyChat, "done: the layer is examined", "end_turn")

	for i := range ft.drafts {
		if ft.drafts[i].replyTo != 0 {
			t.Fatalf("a draft carried reply_to=%d: the live view quotes nothing", ft.drafts[i].replyTo)
		}
	}
	answered := 0
	for i := range ft.finalizes {
		text := messageTextOf(ft.finalizes[i].rm)
		if strings.Contains(text, "done: the layer is examined") {
			answered++
			continue
		}
		if ft.finalizes[i].replyTo != 0 {
			t.Fatalf("a message of the run's working text carried reply_to=%d, want 0: text %q",
				ft.finalizes[i].replyTo, snippetOf(text))
		}
	}
	if answered == 0 {
		t.Fatalf("the run's answer never reached the chat: %d rich sends", len(ft.finalizes))
	}
}

// TestARefusedAnswerSendGivesUpTheReply is row 2.1: the reply is what a refusal costs, never the answer's own
// blocks, and the journal names it.
func TestARefusedAnswerSendGivesUpTheReply(t *testing.T) {
	b, ft, h := replyBridgeOf(t)
	ctx := context.Background()
	readerWritesTwice(t, b, h, ctx)

	var logged bytes.Buffer
	out := log.Writer()
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(out) })

	refusal := errors.New("telegram call failed: method=sendRichMessage status=400 description=Bad Request: message to reply not found")
	ft.richSendErrs = []error{refusal, nil}
	b.sendAnswerBlocks(ctx, replyChat, "the answer is ready", true)

	withAnswer := []int{}
	for i := range ft.finalizes {
		if strings.Contains(messageTextOf(ft.finalizes[i].rm), "the answer is ready") {
			withAnswer = append(withAnswer, i)
		}
	}
	if len(withAnswer) != 2 {
		t.Fatalf("the refused answer was not offered twice: %d carries of that text, reply_to=%v", len(withAnswer), replyTosOf(ft))
	}
	first, second := ft.finalizes[withAnswer[0]], ft.finalizes[withAnswer[1]]
	if first.replyTo != 52 {
		t.Fatalf("the first offer carried reply_to=%d, want the reader's 52", first.replyTo)
	}
	if second.replyTo != 0 {
		t.Fatalf("the second offer still carried reply_to=%d, want 0 - the reply is what a refusal costs, not the answer", second.replyTo)
	}
	if !strings.Contains(logged.String(), "taken_off=reply") {
		t.Fatalf("the journal never named the reply as what the refusal cost, with taken_off=reply: %q", logged.String())
	}
}

// TestTheClosingLineCarriesAReplyToTheReader is the other half of row 1.1: a run that produced no answer words
// still closes with a line of its own, and that line is what answers the reader, so it carries his reply too.
func TestTheClosingLineCarriesAReplyToTheReader(t *testing.T) {
	b, ft, h := replyBridgeOf(t)
	ctx := context.Background()
	readerWritesTwice(t, b, h, ctx)

	b.StreamStartHandler(ctx, replyChat)
	b.StreamFinaliseHandler(ctx, replyChat, "", contract.RunEndingWithoutAnswerWords)

	seen := 0
	for _, p := range ft.plainSends {
		if p.disableNotif {
			continue
		}
		seen++
		if p.replyTo != 52 {
			t.Fatalf("the closing line of an answer-less run carried reply_to=%d, want 52; plain sends seen: %+v", p.replyTo, ft.plainSends)
		}
	}
	if seen == 0 {
		t.Fatalf("the run left no answer words and never closed with a notifying line of its own: plain sends %+v", ft.plainSends)
	}
}

// replyTosOf answers what reply_to each recorded rich send carried, in the order they went out: the shape a
// failure of the tests above reads as one line instead of a hunt.
func replyTosOf(ft *fakeTransport) []int64 {
	out := []int64{}
	for i := range ft.finalizes {
		out = append(out, ft.finalizes[i].replyTo)
	}
	return out
}
