package telegram

import (
	"context"
	"log"

	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
)

// warmMenusAtStartup hands every chat the centre remembers the menu it would have had,
// rather than only the one chat this process happened to be talking to before it stopped.
// Measured on 2026-11-03, the restart path was keyed on the bridge's own memory of the
// last chat - a field that dies with the process - and the journal recorded the result as
// "menu registered chat=123456789 total=11 bot=11 agent=0": the declared half of the menu
// and none of the agent's commands, because the one menu application a restart performs
// happened while no agent process existed for the chat.
//
// The centre's state file is what this loop acts on: it names the project each chat was
// bound to and the session it was working in. A chat the file remembers without a session
// is not warmed at all - there is nothing to resume and no agent to raise for it - and a
// warm that fails is said out loud and then left alone: the reader still gets the menu the
// interface declares for itself, which is the half this bridge can always advertise.
func (b *Bot) warmMenusAtStartup(ctx context.Context) {
	chats := b.sessions.ChatSessionBindings()
	if len(chats) == 0 {
		// The state file remembered nobody. Fall back to the chat this process already
		// knows, which is the whole of what the startup did before this existed.
		b.draftMu.Lock()
		lastChat := b.lastChat
		b.draftMu.Unlock()
		if lastChat != 0 {
			chats = []manager.PersistedChat{{ConvID: contract.ConversationIDFromInt64(lastChat)}}
		}
	}
	for _, chat := range chats {
		chatID, isNumber := chat.ConvID.Int64()
		if !isNumber {
			// A remembered conversation with no chat number cannot be warmed by this bridge: the menu door it
			// would set takes a Telegram chat number. The skip is said in the journal rather than answered with
			// a chat that does not exist.
			log.Printf("pibot: startup warm skipped for conversation %s: this bridge names a chat by number", chat.ConvID)
			continue
		}
		if chat.Session != "" {
			if err := b.commands.WarmCommands(ctx, chat.ConvID); err != nil {
				log.Printf("pibot: startup warm failed for chat=%d: %v", chatID, pollFailureReason(err))
			}
		}
		if err := b.applyMenuCommands(ctx, chatID); err != nil {
			// A menu that could not be set is not a reason to refuse to run: the menu is set
			// again on the next delivery, and a bridge that sits down here serves nobody.
			log.Printf("pibot: menu commands could not be set at startup for chat=%d: %v", chatID, pollFailureReason(err))
		}
	}
}
