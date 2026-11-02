# Proposal

## Why

Measured live on 2026-11-02, from the daemon journal and the Telegram responses it logged:

- The reader tapped four different controls of one question message (`dlg:3:1`, `dlg:3:2`, `dlg:3:-1`, `dlg:3:0`) between 19:23:56 and 19:23:59. Every tap was logged as `dialog tap ... resolved=false` - the dialog behind those controls was closed long before (that question resolved at 18:37:42), and the process that held it had been restarted twice since. The reader's words for it: "I cannot press any of the buttons".
- The daemon did tell the truth: eight messages saying "this question is no longer open, the run that asked it has ended, nobody waits for an answer" were sent in that same window. But the **dead controls stayed on the screen**, one tap after another, each tap inviting the reader to try again. `HandleDialogCallback` (internal/bot/dialogs.go:57) names the reason in a new message and leaves the question message exactly as it was, and `TestATapThatAnsweredNothingLeavesTheQuestionMessageAlone` guards that as intended behaviour.
- All eight `answerCallbackQuery` calls in that window failed with `Bad Request: query is too old and response timeout expired or query ID is invalid`, so on the reader side every tap kept spinning. In the 150 seconds from 19:21:54 to 19:23:56 the daemon logged only two `getUpdates` calls: the update loop was held by other work while Telegram queued the taps. `GetUpdates` is called from `Bot.Run` (internal/bot/bot.go:1207) and `HandleCallbackQuery` is reached from `HandleUpdate` (internal/bot/bot.go:2846 -> 2851), one serial path.
- The clearing itself already works live: the refusal edit of message 16148 at 19:14:34 returned a message with **no `reply_markup`** and carried the mark text, which is why a question answered by the current binary loses its buttons. What is missing is the closed-question path.

## What Changes

- A tap that lands on a question which is no longer open keeps its explanatory word **and** loses its controls: the same keyboard-clearing path the answered tap already uses is applied to the closed question, so the dead buttons die on the first tap instead of outliving the run.
- The daemon answers a callback query as fast as it can and does not sit on the answer while run work holds the update loop. Which stage holds the loop is measured first (journal timestamps and a live tap made while a run works), and only then is the shape of the fix chosen.
- The two keyboard helpers that build the same empty keyboard (`EmptyKeyboard`, internal/ui/telegram/keyboard.go:37 and `ClearInlineKeyboard`, same file line 67) are consolidated into one, per the project rule against duplication.
- Out of scope: a callback Telegram had already expired before the daemon could see it cannot be answered - only the daemon's own delay is in scope; no new dialog semantics, no change to how an answer reaches the asking side.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities
- `telegram-bridge`: controls of a question that can no longer be answered are taken away, and a callback answer is issued without waiting behind run work.
