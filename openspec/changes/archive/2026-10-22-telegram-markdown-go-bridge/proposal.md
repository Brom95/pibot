# Proposal

## Why

The pi agent runs in a terminal and is invisible to the user outside of it. There is no path from a Telegram chat to the agent, and no path from the agent back to a Telegram chat. The user therefore cannot observe agent work, send it new tasks, or receive its answers in the environment they already use.

## What Changes

- Add a Go module (`github.com/brom/pibot`) that implements a Telegram bridge to the pi agent.
- Add a Telegram Bot API client (getUpdates polling, sendMessage, getFile, file downloads).
- Add a pi agent RPC client and session manager (sessions, final handler, abort, compact, state).
- Add a Telegram MarkdownV2 formatter: entity conversion (bold, italic, underline, strikethrough, spoiler, inline code, pre-formatted code, block quote, inline link) plus character escaping.
- Add outgoing message chunking at the Telegram 4096-character limit.
- Add bot commands: /start, /new, /stop, /status, /compact, /dir.

## Capabilities

### New Capabilities

- `telegram-bridge`: The system relays agent responses and user prompts between the Telegram chat and the pi agent, formatting outgoing agent text with Telegram MarkdownV2 and enforcing Telegram message limits.

### Modified Capabilities

- None.

## Impact

- New Go package layout: internal/telegram, internal/pi, internal/format, internal/bot, internal/config, main.
- New runtime dependency: Go 1.22 toolchain.
- Existing pi CLI protocol surface consumed via JSON-RPC style calls (prompt, abort, compact, state, sessions).
