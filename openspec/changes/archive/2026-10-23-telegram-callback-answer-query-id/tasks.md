# Tasks

## 1. Fix Telegram callback answer payload

- [x] 1.1 Change the `answerCallbackQuery` payload key from `callback_id` to `callback_query_id` in `internal/telegram/client.go`, then run the Telegram client tests
- [x] 1.2 Verify that callback handling in `internal/bot/bot.go` forwards the Telegram-supplied callback query identifier, then run the bot tests

## 2. Verify runtime callback behavior

- [x] 2.1 Restart the `pibot` systemd service and confirm inline keyboard callbacks are answered

## Workflow follow-up

- Archive the change after the project's review requirements are satisfied.
- Verify the archived result.
