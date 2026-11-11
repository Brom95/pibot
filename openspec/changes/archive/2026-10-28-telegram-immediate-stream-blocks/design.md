# Design

## Context

The manager → output bus → ui → Telegram draft chain is in place. The bot maps
universal blocks onto Telegram rich blocks and currently keeps interim content
in the run draft (`StreamUpdateHandler` → `sendStreamBlock` → `saveDraft`);
`StreamFinaliseHandler` flushes the accumulated thinking / tool blocks as
separate messages and then sends the final answer.

The owner reviewed the resulting UX and asked for immediate delivery: the user
wants to see each reasoning / tool block as its own chat message while the agent
is still working, not only after the run ends.

## Goals / Non-Goals

**Goals:**

- Deliver each interim stream block (thinking, tool action) as its own rich
  message, sent when the block is finalised.
- Keep interim deliveries silent (no notification); the final answer notifies.

**Non-Goals:**

- Changing the block shapes themselves (details / preformatted mapping stays as
  finalised by `telegram-rich-message-rendering`).
- Changing error delivery.
- Changing the final answer shape.

## Decisions

### D1: Interim thinking is sent on block finalisation

WHEN the thinking block finalises (the manager emits a complete thinking block),
the bot sends it immediately via `finalizeDraft` with
`disableNotification=true`, instead of appending to the run draft.

Alternative considered: keep accumulating in the draft and flush on tool start —
rejected, thinking blocks already arrive complete at finalisation time and the
owner asked for delivery as soon as the block is known to be finished.

### D2: Interim tool actions are sent on emission, pending thinking is flushed

WHEN a tool action block is emitted, the bot sends it immediately via
`finalizeDraft` with `disableNotification=true`. A tool invocation also flushes
any pending thinking block as its own message before the tool block, so the
reasoning trail is never lost between thinking and action.

### D3: Final answer delivery is unchanged

The final answer keeps being finalised via the run draft and sent with
`disableNotification=false` (notify).

## Implementation notes

- Tool body: raw JSON payload is rendered as a **multiline code block with JSON
  syntax** (`pre` block with `language: "json"`), replacing the plain paragraph
  nested block.
- Tool summary: the block title carries only the tool name (no arguments).

## Risks / Trade-offs

- [Risk] More chat messages during a run (one per thinking chunk / tool action).
  → [Mitigation] interim sends are silent and bounded by existing stream limits.

## Migration Plan

Behaviour change only; no data migration.

## Open Questions

None blocking.
