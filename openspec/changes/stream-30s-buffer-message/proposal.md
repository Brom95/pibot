# Proposal

## Why

The current 30-second buffer behavior relaunches the stream draft in-place via the Telegram Draft API. Drafts only surface to private chats and do not create new visible messages; when a draft is not being delivered or the user leaves the chat, they see no intermediate progress. The Master needs the buffer to stream as a **new separated message** every ~30 seconds when no new block arrives, with the 💬 symbol as a visible mark prefix on non-thinking/tool/report messages, so progress is always visible even if the draft path is silent.

## What Changes

- Replace the draft-relaunch buffer behavior with a **stream-buffer-as-message** behavior: when no new block arrives within ~30 seconds, send a new separated rich message containing the current accumulated buffer, then reset/create a new buffer stream.
- Prefix buffered messages with the 💬 symbol, matching the existing "💬 prefix for common (paragraph) messages" rule: the 💬 marks messages that are NOT thinking, tool, or report blocks.
- The buffer message is delivered via `sendRichMessage` silently (`disable_notification=true`, because only the run's final message notifies), not via `sendRichMessageDraft`, so it is a real visible message regardless of chat type.
- Update the streaming spec requirement "Relaunch stream draft every 30 seconds" to the new "Stream buffer message every ~30 seconds" behavior.

## Capabilities

### New Capabilities
- (none)

### Modified Capabilities
- `agent-message-streaming`: the "Relaunch stream draft every 30 seconds" requirement is replaced with "Stream buffer message every ~30 seconds", changing draft-in-place relaunch to a new separated message with 💬 prefix.

## Impact

- `internal/bot/bot.go`: `relaunchExpiredDrafts` / `startBatchTicker` buffer logic; add buffer-message emission logic that sends a new rich message every ~30s and resets the buffer.
- `internal/bot/bot_test.go`: tests for the new buffer-message behavior.
- `openspec/specs/agent-message-streaming/spec.md`: requirement update for the 30s buffer.
