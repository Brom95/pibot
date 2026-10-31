# Proposal

## Why

The final answer delivered by `StreamFinaliseHandler` uses the old entities approach (`SendEntities` → plain text + `MessageEntity` array), while interim stream blocks (thinking, tool actions) are delivered via the Rich Message API (`sendRichMessage` with structured blocks like paragraph, heading, preformatted, details, list). This inconsistency means the final answer paragraphs, headings, lists, and code blocks do not render as native Telegram rich blocks, degrading formatting quality and contradicting the streaming and telegram-bridge specs.

## What Changes

- Route the final answer in `StreamFinaliseHandler` through `richBlocksFromMarkdown` and `SendRich` (the `sendRichMessage` API) to deliver it as structured rich blocks, matching interim block delivery.
- Remove the dead entities path: `SendEntities`, `SendMessageEntities`, `format.Convert`, and the entities files (`entities.go`, `entities_test.go`, `inline_test.go`), since they are no longer used after the streaming finalise handler switches to rich blocks.

## Capabilities

### New Capabilities
<!-- None -->

### Modified Capabilities
- `agent-message-streaming`: final answer delivery path now uses `sendRichMessage` with rich blocks instead of plain-text + `MessageEntity` entities.
- `telegram-bridge`: final answer renders markdown constructs (paragraphs, headings, lists, code, tables) as native Telegram rich blocks instead of plain text with entities.

## Impact

- Affected code: `internal/bot/bot.go` (`StreamFinaliseHandler`, `SendRich`, `SendEntities`), `internal/telegram/client.go` (`SendMessageEntities`), `internal/format/entities.go` (entities converter).
- Removed: entities formatter code (`SendEntities`, `SendMessageEntities`, `format.Convert`, `entities.go`, `entities_test.go`, `inline_test.go`).
- No new dependencies; uses existing `richBlocksFromMarkdown` and `telegram.RichBlock*` builders.
