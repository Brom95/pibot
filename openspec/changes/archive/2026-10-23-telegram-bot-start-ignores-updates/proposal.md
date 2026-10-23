# Proposal

## Why

The user installed and launched the Telegram bot bridge, then sent `/start` and received no reply. Investigation showed the bot process itself was healthy (running, polling connection open, token valid, no crash), but the `Client.GetUpdates` implementation mis-parsed the Telegram Bot API `getUpdates` response: the API returns `result` as an array of updates, while the code asserted it to a map and silently returned an empty update list. As a result the bot never received or processed any update, and commands such as `/start` were ignored.

## What Changes

- Fix the `getUpdates` response parsing in the Telegram bridge client so returned updates are surfaced to the update handler.
- Localize user-facing Telegram bot messages to English.
- Add an install-time smoke-check that verifies the bot is reachable and responsive after startup.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `telegram-bridge`: the "Provide Telegram bot commands" requirement changes. The system must receive Telegram updates through polling and reply to commands such as `/start` with the command help text.

## Impact

- `internal/telegram/client.go`: `GetUpdates` response envelope parsing.
- Bot user-facing message sources (help text and related replies): localization to English.
- `install.sh` / service startup path: post-start smoke-check.
- Tests: `internal/telegram/client_test.go`, bot-level tests.

## Problem Statement

A freshly installed Telegram bot did not respond to `/start`, with no crash, no error, and a healthy process state. The silence was traced to a silent empty-result path in update retrieval.
