# Design

## Context

The manager → output bus → ui → Telegram draft chain is in place from the
`manager-ui-layering` work: the manager emits universal blocks
(`thinking`, `tool_call`, `answer`, `heading`) and the bot maps them onto
Telegram rich blocks.

Current mapping in `internal/bot`:

- thinking → `expandable_blockquote` with `is_collapsed: true`
- tool action → `details` with `summary` + nested `blocks` + `is_open`
- answer → `paragraph` with `format.StripMarkdown(answerText)`
- heading → `heading` with `size: 2`

Telegram Bot API block contracts (see `reference/telegram-richmessage/api.md`):

- `Paragraph`: `type: "paragraph"`, `text` (RichText)
- `SectionHeading`: `type: "heading"`, `text`, `size` (1-6)
- `Preformatted`: `type: "pre"`, `text`, optional `language`
- `BlockQuote`: `type: "blockquote"`, `blocks`, optional `credit`
- `ExpandableBlockQuotation`: `type: "expandable_blockquote"`, `text`, optional
  `credit` — no collapse field
- `Details`: `type: "details"`, `summary`, `blocks`, optional `is_open`
- `Thinking`: `type: "thinking"`, `text` (drafts only)

## Goals / Non-Goals

**Goals:**

- Final answer finalised as a rich block (rich text: bold / headings / code)
  instead of stripped plain text.
- Thinking rendered as a collapsible details-style block (summary + content),
  same shape as tool action blocks.

**Non-Goals:**

- Changing tool action rendering (already rich via `details`).
- Changing error delivery (plain text by design).
- Changing draft mechanics.

## Decisions

### D1: Final answer renders as rich block

The final answer keeps its position as the last block of the final message but
carries rich text instead of stripped plain text. The bot stops applying
`format.StripMarkdown` to the final answer and passes the answer through as
Telegram rich text (bold / headings / code) via the paragraph rich text.

Alternative considered: wrap the answer in a `details` block — rejected, the answer
is a first-class content block, not an action disclosure.

### D2: Thinking renders as details-like block

Thinking is rendered with the same `details` shape tools use: `summary` (short
lead) + nested content block(s), with `is_open` controlling default visibility.
Thinking no longer uses `expandable_blockquote` / collapse semantics.

Alternative considered: keep blockquote and fix the shape — rejected, the
owner asked for thinking as detailed as tool blocks.

### D3: Mapping stays in the ui layer

The manager keeps emitting universal blocks; the ui owns Telegram block shapes.
No change to the universal vocabulary in this change.

## Risks / Trade-offs

- [Risk] Telegram rich text support for bold/code inside paragraph may lag the
  Bot API version. → [Mitigation] verify against `reference/telegram-richmessage/api.md`
  and adjust to `Preformatted`/`SectionHeading` when needed.
- [Risk] Thinking summary generation (lead paragraph) needs care to stay under
  display limits. → [Mitigation] reuse existing truncation helpers.

## Migration Plan

No data migration. Behaviour change only; draft/final delivery updated in the
ui layer, spec delta accompanies the change.

## Open Questions

None blocking: the target rendering for final answer and thinking is decided
above; implementation details stay in tasks.
