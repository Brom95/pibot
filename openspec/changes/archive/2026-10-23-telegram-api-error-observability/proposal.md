# Proposal

## Why

The previous inline-keyboard defect was only found through investigation because Telegram API failures were logged without method-level detail. Without full error logging, similar future misconfigurations would surface as generic failures and be hard to diagnose.

## What Changes

- Extend the Telegram bridge client error path to log the full Telegram API error envelope (method, error_code, description, ok).
- Log callback answer failures with action context.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `telegram-bridge`: The system SHALL log Telegram API errors with method and error detail.

## Impact

- Affected code: `internal/telegram/client.go`, `internal/bot/bot.go`.
- Tests: `internal/telegram/client_test.go`, `internal/bot/bot_test.go`.
- Deployment: restart the `pibot` systemd service after the fix.
