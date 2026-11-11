# Design

## Context

The run stream path delivers interim content while a run is in flight. The
`StreamUpdateHandler` forwards each interim block to `sendStreamBlock`, which
calls `tg.SendRichMessage` with `disableNotification=false` — so every interim
block (thinking and tool action) is sent as a standalone rich message with a user
notification. The final answer is delivered by `StreamFinaliseHandler` via
`finalizeDraft`, which sends the final blocks with `disableNotification=false`
(notification on).

The `telegram-bridge` specification already requires silent thinking delivery, so
the interim path is currently out of contract.

## Goals / Non-Goals

**Goals:**

- Deliver interim thinking and tool-action blocks without user notifications.
- Deliver the final answer of a run with the notification enabled — the only
  notifying message of a run.

**Non-Goals:**

- Draft placeholder behaviour (drafts do not produce notifications).
- Plain-text fallback messages (`/stop`, `/status`, start-screen replies).
- Retry/backoff and rate-limit handling (covered by the answer-delivery change).

## Decisions

### Decision: interim blocks are sent with notifications disabled

`sendStreamBlock` passes `disableNotification: true` to `SendRichMessage`, which
the Telegram client maps to the `disable_notification` body field. Interim
blocks therefore arrive silently; the user sees progress only through the final
answer.

### Decision: final answer notifies

`finalizeDraft` keeps sending the final blocks with `disableNotification: false`,
so the final answer of a run is the only notifying delivery.

### Decision: no draft-path change

The thinking placeholder lives in the ephemeral draft
(`SendRichMessageDraft`), which carries no notification semantics; no change
is needed there.

## Risks / Trade-offs

- [Risk] Telegram may reject or ignore `disable_notification` on
  `sendRichMessage`. → Mitigation: observe API errors in tests and runtime
  logs; the fallback is to surface the error rather than silently notifying.

- [Risk] Rich-message `disable_notification` support may lag the Bot API. →
  Mitigation: keep the flag plumbed through `SendRich`/`SendRichMessage` so the
  policy lives in one place.

## Migration Plan

Not applicable — behaviour fix. Rollback is reverting the flag in
`sendStreamBlock`.

## Open Questions

None deferrable: the notification policy (interim silent, final answer notifies)
is fixed by the user requirement and the `telegram-bridge` delta spec.
