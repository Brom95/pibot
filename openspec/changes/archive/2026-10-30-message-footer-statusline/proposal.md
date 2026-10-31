# Proposal

## Why

The agent's streaming messages currently surface thinking, tool actions, and the final answer, but there is no persistent status indicator attached to the messages. Users need an at-a-glance view of the agent's current state, project, engine, and progress without parsing the streamed content.

## What Changes

- Render a footer statusline via `RichBlockFooter` on every rich message in the streaming pipeline: the start draft, each interim stream block, and the final answer.
- Add a statusline toggle to the bot detail sub-menu, positioned next to the thinking and tooling level settings, so users can turn the status line on or off per chat (persisted in chat state).
- Statusline text shows the agent state, project, engine, and token progress, with streaming updates reflecting the current state at each message.

## Capabilities

### New Capabilities

- `message-footer-statusline`: renders a footer statusline on every agent message showing current agent state and context (state · project · engine · tokens).

### Modified Capabilities

- `chat-detail-settings`: adds a statusline toggle to the bot detail sub-menu, next to the thinking and tooling level settings, persisted per chat.
- `agent-message-streaming`: interim stream blocks and final answer messages now include the footer statusline block (when the chat's statusline setting is enabled).

## Impact

- `internal/bot/bot.go`: `StreamStartHandler`, `StreamUpdateHandler`, `StreamFinaliseHandler` append footer blocks when the chat's statusline setting is enabled.
- `internal/bot/menu.go` (or chat-detail-settings module): statusline toggle added to the detail sub-menu near thinking/tooling settings, persisted in chat state.
- `internal/telegram/types.go`: `RichBlockFooter` already exists and is reused.
