# Design

## Context

See `proposal.md` — Why.

The Telegram bridge accumulates an in-flight draft (`internal/bot/bot.go`,
`StreamUpdateHandler` → `saveDraft`) and finalises it in `StreamFinaliseHandler`
(`finaliseDraft`). The final answer is derived from the run's assistant messages
(`extractAssistantText`) and emitted via `EmitRunEnd` → `sendRichMessage`.

Two failure modes were observed in the field:

- No final delivery happens when the extracted answer text is empty, so a produced
  answer is silently lost.
- Accumulated thinking/tool blocks are not carried into the final persisted output.

## Goals / Non-Goals

**Goals:**

- The final agent response is always delivered when a run finalises, with
  notifications enabled.
- Every block accumulated during a run (thinking, tool actions) is finalised and
  persisted before the final answer is emitted.

**Non-Goals:**

- Rich formatting redesign of the final answer.
- Retry/backoff policy beyond the existing Telegram 429 handling.

## Decisions

### D1: Answer delivery is unconditional on run end

The final answer is delivered from the run-end event payload, not from an optional
extraction result. When the extracted text is empty the manager falls back to the
session's last assistant text before finalisation, so a produced answer is never
silently dropped.

Alternative considered: emitting an error run event when no answer exists — rejected
because a produced answer can legitimately be empty.

### D2: Final answer is persisted as its own message

The final answer is sent through the persisted rich-message path
(`sendRichMessage`) instead of only editing the ephemeral draft, so the answer
survives the run and is not bound to a 30-second ephemeral draft.

Alternative considered: streaming the answer into the draft only — rejected because
ephemeral drafts expire and the answer would be lost.

### D3: Accumulated blocks are finalised before the final answer

Thinking and tool-action blocks accumulated in the draft are finalised (sent) before
the final answer is emitted, so they persist as history instead of being discarded.

## Risks / Trade-offs

- [Risk] Final answer sent while a thinking block is still in flight → Mitigation:
  finalise blocks before emitting the answer.

- [Risk] Sending accumulated blocks when the user disabled thinking/tool detail
  levels → Mitigation: only finalise blocks whose detail level permits delivery.

## Migration Plan

None required; behaviour change only.

## Open Questions

None.
