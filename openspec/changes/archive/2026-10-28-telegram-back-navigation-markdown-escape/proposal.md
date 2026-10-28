# Proposal

## Why

The Telegram bot's start-screen back navigation failed with
`Bad Request: can't parse entities: Character '-' is reserved and must be
escaped with the preceding '\'` (Telegram `editMessageText` error 400). The back
button from the detail-levels settings menu rewrites the current message
through the start screen, but the raw help text (containing `-`) was sent with
`parse_mode: MarkdownV2` without going through the MarkdownV2 converter, so
Telegram rejected the edit and the user could not return to the main screen.

## What Changes

- Route back-navigation message edits through the Telegram MarkdownV2
  converter so markdown-significant characters are escaped before sending.

## Capabilities

### New Capabilities

### Modified Capabilities

- `chat-detail-settings`: the start-screen menu back navigation SHALL send
  edits with valid Telegram MarkdownV2 text.

### Modified Capabilities

## Impact

- `internal/bot/bot.go`: `editToStartMenu` and `editToProjectList` pass text
  through `format.ToTelegram` before editing.
