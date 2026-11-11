# Design

## Context

The streaming pipeline (`internal/bot/bot.go`) delivers rich messages in three phases: `StreamStartHandler` creates a draft with a thinking block, `StreamUpdateHandler` delivers interim blocks (thinking, tool actions) as separate rich messages, and `StreamFinaliseHandler` delivers the final answer via `sendRichMessage`. The `RichBlockFooter` helper already exists in `internal/telegram/types.go`. The chat detail menu exposes thinking and tool-action level toggles; the statusline toggle is added there.

## Goals / Non-Goals

**Goals:**
- Render a footer statusline on every agent message when the chat's statusline toggle is enabled.
- Add a statusline toggle to the bot detail sub-menu, next to the thinking and tooling settings, persisted per chat.
- Update statusline text on streaming to reflect current state.

**Non-Goals:**
- Global env/config toggle (per-chat menu toggle is the configuration surface).
- Rich-text formatting inside the footer (plain statusline text).
- Changing the interim block delivery semantics.

## Decisions

- **Append footer to each blocks array**: The statusline is added by appending `RichBlockFooter(statusLineText)` to the blocks in `StreamStartHandler`, `StreamUpdateHandler`, and `StreamFinaliseHandler`. This keeps the footer attached to each message without changing the delivery mechanism.
- **Statusline text construction via a helper**: A new `statusLineBlock(ds, chatID, state)` helper builds the footer block from current state, project, engine, and tokens, gated by the chat's statusline enabled state.
- **Menu-based per-chat toggle**: The statusline toggle is added to the chat detail menu near thinking/tooling settings, stored in chat state (persistent). No global env config.

## Risks / Trade-offs

- **Repetition**: The footer appears on every interim message, including thinking and tool blocks. → Acceptable; the statusline is meant to be visible on each message.
- **Draft vs interim inconsistency**: The start draft uses `sendRichMessageDraft` while interim blocks use `sendRichMessage`. → Both paths append the footer identically via the helper.
- **Statusline text length**: Overly long statusline could exceed Telegram limits. → State/project/engine/token text is bounded and truncated if needed by the existing statusline logic.

## Migration Plan

No migration needed. The feature is additive and enabled by default per chat; users toggle it off via the detail menu if desired.

## Open Questions

None.
