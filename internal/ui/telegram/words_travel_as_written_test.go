package telegram

// Row 2.2 of the-bridge-stops-translating-in-both-directions: the words a reader writes reach the agent side
// exactly as he wrote them, and the text an agent wrote is what the reader is shown. The bridge runs no
// translation service, so neither door rewrites what travels through it.
//
// Run: go test ./internal/ui/telegram/ -run WordsTravel

import (
	"context"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/telegram"
)

func TestTheReadersWordsTravelToTheAgentSideAsHeWroteThem(t *testing.T) {
	b, _, h := replyBridgeOf(t)
	ctx := context.Background()
	written := "Проверь, что делает это расширение, и ответь коротко."
	update := telegram.TelegramUpdate{
		UpdateID: 71,
		Message: &telegram.TelegramMessage{
			ID:   71,
			Chat: telegram.TelegramChat{ID: replyChat, Type: "private"},
			Date: 71,
			Text: written,
		},
	}
	b.handleUpdate(ctx, &update)
	if len(h.promptCalls) != 1 {
		t.Fatalf("the reader's message produced %d prompt calls, want exactly one: %+v", len(h.promptCalls), h.promptCalls)
	}
	if h.promptCalls[0].text != written {
		t.Fatalf("the agent side was handed %q for the message the reader wrote %q - this bridge translates nothing", h.promptCalls[0].text, written)
	}
}

func TestTheAnswerTheAgentWroteIsWhatTheReaderIsShown(t *testing.T) {
	b, ft, _ := replyBridgeOf(t)
	ctx := context.Background()
	written := "The extension lists the files it was asked about, in the words the agent wrote them."
	b.sendAnswerBlocks(ctx, replyChat, written, true)
	ft.mu.Lock()
	defer ft.mu.Unlock()
	for i := range ft.finalizes {
		if strings.Contains(messageTextOf(ft.finalizes[i].rm), written) {
			return
		}
	}
	carried := make([]string, 0, len(ft.finalizes))
	for i := range ft.finalizes {
		carried = append(carried, messageTextOf(ft.finalizes[i].rm))
	}
	t.Fatalf("the reader was never shown the words the agent wrote: %d rich sends carried %q", len(ft.finalizes), strings.Join(carried, " | "))
}
