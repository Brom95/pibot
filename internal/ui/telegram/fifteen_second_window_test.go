package telegram

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
)

// Row 3.1 of the-chat-chooses-15-or-30-second-delivery-windows: the length of a chat's delivery window is
// the length of the cadence that chat holds. The reader chose the 15-second window on 2026-12-03; today the
// bridge compares every chat's window against one fixed 30 (const batchFlushInterval, bot.go:855), so a
// chat the reader put into 15-second windows is still held for 30.

// ageBufferWindow back-dates this chat's window to an age the two cadences are measured at.
func ageBufferWindow(b *Bot, chatID int64, age time.Duration) {
	b.bufferMu.Lock()
	if bs := b.bufferStates[chatID]; bs != nil {
		bs.WindowStart = time.Now().Add(-age)
	}
	b.bufferMu.Unlock()
}

// openBufferedRun streams one interim block for a chat whose run is in flight, which is the shape a window
// has when it has something to send.
func openBufferedRun(ctx context.Context, b *Bot, chatID int64) {
	b.bufferStates = map[int64]*BufferWindow{chatID: {}}
	b.StreamStartHandler(ctx, chatID)
	b.StreamUpdateHandler(ctx, chatID, streamBlockForTag("thinking", "an interim block gathered at the window's start"))
	b.deliveryWindows.Set(contract.ConversationIDFromInt64(chatID), true)
}

// TestFifteenSecondWindowSendsItsBufferWhenFifteenSecondsHaveRun: the window the reader asked for runs its
// own length.
func TestFifteenSecondWindowSendsItsBufferWhenFifteenSecondsHaveRun(t *testing.T) {
	b, ft, ctx := newCadenceBot(t)
	b.cadence = &mutableCadence{mode: manager.CadenceWindows15}
	openBufferedRun(ctx, b, 30)

	ageBufferWindow(b, 30, 16*time.Second)
	b.emitBufferMessages(ctx)

	sent := cadenceDeliveries(ft)
	if len(sent) != 1 {
		t.Fatalf("a chat holding the 15-second window was sent %d window message(s) 16 seconds after its window opened: the bridge still compares every chat against the one fixed 30", len(sent))
	}
	if !strings.Contains(sent[0].text, "an interim block gathered at the window's start") {
		t.Fatalf("the window message does not carry what the 15-second window gathered: %q", sent[0].text)
	}
}

// TestFifteenSecondWindowDoesNotMoveTheChatHoldingTheStandingWindow: adding a shorter window may not shorten
// the one a chat chose. The same chat is measured at 16 seconds (nothing owed yet) and at 31 (its own window
// has run).
func TestFifteenSecondWindowDoesNotMoveTheChatHoldingTheStandingWindow(t *testing.T) {
	b, ft, ctx := newCadenceBot(t)
	b.cadence = &mutableCadence{mode: manager.CadenceWindows}
	openBufferedRun(ctx, b, 31)

	ageBufferWindow(b, 31, 16*time.Second)
	b.emitBufferMessages(ctx)
	if sent := cadenceDeliveries(ft); len(sent) != 0 {
		t.Fatalf("a chat holding the 30-second window was sent %d window message(s) after 16 seconds; the window that chat chose was moved by the one another reader asked for", len(sent))
	}

	ageBufferWindow(b, 31, 31*time.Second)
	b.emitBufferMessages(ctx)
	sent := cadenceDeliveries(ft)
	if len(sent) != 1 {
		t.Fatalf("a chat holding the 30-second window was sent %d window message(s) after 31 seconds, want its one window message", len(sent))
	}
	if !strings.Contains(sent[0].text, "an interim block gathered at the window's start") {
		t.Fatalf("the window message does not carry what the 30-second window gathered: %q", sent[0].text)
	}
}
