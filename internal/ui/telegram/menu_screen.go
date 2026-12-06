package telegram

import (
	"context"
	"log"
	"strings"

	"github.com/brom/pibot/internal/telegram"
)

// richMenuMessage is the body of a menu message: the screen's words in the shape the transport carries a rich
// message in. SendRichMenu sends it into a new message, the redraw of a pressed message edits it in place, and
// both take it from here, so a screen cannot reach the reader in two shapes from two builders.
func richMenuMessage(text string) map[string]any {
	blocks := RichBlocksFromMarkdown(text, true, richTextLimit)
	if len(blocks) == 0 {
		blocks = []map[string]any{RichBlockParagraph(ProseRichText(strings.TrimSpace(text)))}
	}
	return map[string]any{"blocks": blocks}
}

// drawMenuScreen is the one door every menu screen of the bridge goes out by (change
// every-menu-redrawn-in-its-message, decision 3). The text and the keyboard of a screen are built by the screen
// itself, and this decides where the screen belongs:
//
//   - The reader pressed a control. The callback query names the message that control was drawn on, and that
//     message is rewritten. He asked for another state of the screen he is already looking at; putting a second
//     copy of it in front of him is what he said the bridge must stop doing (Master, 2026-11-14: «меню должны
//     редактировать то сообщение, с которого их вызвали»). Nothing is remembered to make this work — the press
//     carries the id — so it survives a daemon restart, and it works on an older copy of a screen the chat has
//     been holding since before this change.
//   - He typed his way to the screen, or the bridge is answering /start. There is no message of his to rewrite,
//     so the screen gets one of its own.
//
// When the rewrite is refused — the message is gone, the chat moved, or the shape of a message drawn before this
// change is not the shape the rich edit wants — the screen still reaches him: as a message of its own, with its
// controls. The message id that would not take the edit is named in the journal, because how often that happens
// is a fact the next reading should be able to measure instead of guess.
// The budget is the last argument, and it travels with the keyboard through both rungs of the redraw and the
// message of its own, so a screen is measured against the same budget whichever way it was drawn.
func (b *Bot) drawMenuScreen(ctx context.Context, cb *telegram.TelegramCallbackQuery, chatID int64, text string, rows []Row, budget ...int) error {
	if cb == nil || cb.Message == nil || cb.Message.ID == 0 {
		return b.SendRichMenu(ctx, chatID, text, rows, budget...)
	}
	if err := b.editMenuScreen(ctx, chatID, cb.Message.ID, text, rows, budget...); err != nil {
		log.Printf("pibot: menu redraw refused chat=%d message=%d: %v; the screen goes to the reader in a message of its own", chatID, cb.Message.ID, err)
		return b.SendRichMenu(ctx, chatID, text, rows, budget...)
	}
	return nil
}

// editMenuScreen is the ladder inside the redraw: the rich edit first, then the plain MarkdownV2 edit. The
// second rung is not decoration. A menu message that has been sitting in the chat since before this change was
// drawn in the plain shape, and the bridge keeps no memory of which shape a message in the chat holds — a
// restart would empty any such memory, and it would be wrong for exactly the messages it was written for. So the
// shape is tried rather than remembered. An error out of this function is the failure of the last rung: the
// caller logs it once and falls back to a message of its own.
func (b *Bot) editMenuScreen(ctx context.Context, chatID int64, messageID int64, text string, rows []Row, budget ...int) error {
	markup := b.replyMarkup(rows, budget...)
	richErr := b.tg.EditMessageTextRich(ctx, chatID, messageID, richMenuMessage(text), markup)
	if richErr == nil {
		return nil
	}
	plainErr := b.tg.EditMessageTextWithMarkup(ctx, chatID, messageID, ToTelegram(text), "MarkdownV2", markup)
	if plainErr == nil {
		log.Printf("pibot: menu redraw chat=%d message=%d took the plain edit: the rich edit was refused with %v", chatID, messageID, richErr)
		return nil
	}
	log.Printf("pibot: menu redraw chat=%d message=%d refused twice: rich edit %v, plain edit %v", chatID, messageID, richErr, plainErr)
	return plainErr
}
