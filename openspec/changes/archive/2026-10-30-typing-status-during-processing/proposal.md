# Proposal

## Why

The Telegram bridge currently streams interim blocks (thinking, tools) and the final answer as separate rich messages, but between the user's message and the first streamed block — or during long tool executions — there is no visual indicator that the bot is working. Users see nothing until the first block arrives, which feels like latency. Setting the typing status (`sendChatAction: "typing"`) during processing gaps fills this void.

## What Changes

- Send `sendChatAction` with action `"typing"` when a prompt begins processing, before the first stream block or draft is emitted.
- Clear/stop the typing indicator when the first stream block or draft is delivered, or when the run completes.
- Respect Telegram's `sendChatAction` rate limits (same limits as `messages.setTyping`: 20 calls/5s, 40 calls/30s per peer).
- No change to existing streaming message delivery; typing status is additive and only covers processing gaps.

## Capabilities

### New Capabilities
- `telegram-typing-status`: Introduces the ability to set the Telegram typing indicator (`sendChatAction: "typing"`) during agent processing gaps (initial delay, tool execution), and clear it once streaming begins or the run completes.

### Modified Capabilities
- `agent-message-streaming`: Extends the streaming contract to note that a typing indicator is shown while the first block is pending; the streaming message delivery itself is unchanged.

## Impact

- `internal/telegram/client.go`: `SendChatAction` (already defined, currently unused) becomes active.
- `internal/bot/bot.go`: `StreamStartHandler` (or the prompt entry path) sends `sendChatAction("typing")`; stream handlers clear it when the first block/draft arrives or on finalise/error.
- No API shape changes; no breaking changes.
