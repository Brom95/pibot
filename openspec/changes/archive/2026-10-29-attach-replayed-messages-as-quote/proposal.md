# Proposal

## Why

When a user sends a Telegram message with a reply (quoted message via `reply_to_message`), the pibot currently discards the replied-to message context. The agent should receive the replied-to message as a multiline codeblock (``` on start and end) in the prompt, and if the replied-to message contains media (photo/document), that media should be downloaded and attached so the agent can reason about it. This enables coherent multi-turn interactions where the user references prior messages.

## What Changes

- Add `ReplyToMessage *TelegramMessage` field to the `TelegramMessage` struct and parse it in `TelegramMessageFromMap`.
- In `Bot.HandlePrompt`, when a message has `reply_to_message`:
  - Extract images/attachments from the replied-to message (downloading photos/documents).
  - Build a quoted text block:
    - Has text: `\n\n```\n` + text + `\n```\n`, preserving newlines.
    - Has photo: `\n\n> [quoted photo]`.
    - Has document: `\n\n> [quoted document: filename]`.
  - Merge the replied-to images/attachments with the current message's images/attachments.
  - Append the quoted text to the prompt text sent to the pi agent.
- Only process the direct `reply_to_message` (no nested reply chains).

## Capabilities

### New Capabilities

- (none)

### Modified Capabilities

- `telegram-bridge`: adds a requirement to attach replied-to messages as a multiline codeblock (``` on start and end) in the agent prompt, including media extraction when the replied-to message contains photos or documents.

## Impact

- `internal/telegram/types.go`: `TelegramMessage` struct and `TelegramMessageFromMap` parser.
- `internal/bot/bot.go`: `HandlePrompt` and `Extract` (reuse for `reply_to_message`).
- `internal/pi/manager.go`: `Manager.SendPrompt` receives text with the blockquote and merged images/attachments (no signature change; the message string includes the quote).
