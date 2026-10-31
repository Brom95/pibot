# Design

## Context

Interim stream blocks (thinking, tool actions) are delivered via `sendRichMessage` with structured rich blocks using `telegram.RichBlock*` builders and `richBlocksFromMarkdown`. The final answer, however, is delivered by `StreamFinaliseHandler` via `SendEntities` — plain text plus a `MessageEntity` array — which does not produce native Telegram rich blocks for paragraphs, headings, lists, or code.

## Goals / Non-Goals

**Goals:**
- Deliver the final answer via `sendRichMessage` with structured rich blocks, matching interim block delivery.
- Render markdown constructs (paragraphs, headings, lists, code blocks, tables) as native Telegram rich blocks.

**Non-Goals:**
- Change interim block delivery (already uses rich blocks).
- Remove the `SendEntities` path used by non-streaming paths (kept for compatibility).

## Decisions

- **Convert final answer to blocks**: Use the existing `richBlocksFromMarkdown(answerText, true)` to convert the final answer markdown into `[]map[string]any` blocks. This function already handles headings, lists, fenced code, tables, and prose paragraphs.
- **Deliver via SendRich**: Call `b.SendRich(ctx, chatID, richMessage(blocks), false)` to deliver with notifications enabled, mirroring `finalizeDraft`'s non-silent delivery.
- **Keep SendEntities**: Leave `SendEntities` intact for non-streaming paths; it is no longer used by the streaming finalise handler.

## Risks / Trade-offs

- **Empty blocks**: If `richBlocksFromMarkdown` returns an empty block list (empty answer), `SendRich` should not send an empty message. `finalizeDraft` already guards with `len(blocks) == 0`; apply the same guard in `StreamFinaliseHandler`.
- **Block splitting**: `richBlocksFromMarkdown` splits over-long prose into multiple paragraph blocks; ensure chunking respects Telegram's message size limits without truncating content.
