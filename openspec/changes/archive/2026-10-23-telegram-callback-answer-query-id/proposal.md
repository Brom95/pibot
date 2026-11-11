# Proposal

## Why

Inline keyboard buttons on the Telegram start screen appeared dead: tapping a button produced no observable effect. The bot's callback handling path was found to send an invalid payload key when answering the Telegram callback query, so Telegram rejected the answer and the interaction never completed.

## What Changes

- Fix the `answerCallbackQuery` payload sent by the Telegram bridge client to use the `callback_query_id` identifier supplied by Telegram.
- Keep the existing callback dispatch to action handlers unchanged.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `telegram-bridge`: The system SHALL answer Telegram callback queries using the callback query identifier supplied by Telegram.

## Impact

- Affected code: `internal/telegram/client.go` (`AnswerCallbackQuery` payload), `internal/bot/bot.go` (callback dispatch).
- Tests: `internal/telegram/client_test.go`, `internal/bot/bot_test.go`.
- Deployment: restart the `pibot` systemd service after the fix.
