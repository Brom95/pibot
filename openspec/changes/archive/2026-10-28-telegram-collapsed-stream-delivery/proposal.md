# Proposal

## Why

The user reports that agent thoughts (thinking) and tool actions are not
reaching the Telegram chat, and wants the ones that do surface to arrive in a
collapsed form, without notifications, the moment they are ready.

The streaming pipeline itself is implemented (agent events → manager → output
bus → stream handlers → Telegram rich messages), but two behaviours need to be
made explicit and reliable:

1. Interim stream blocks (thinking, tool actions) must be delivered as soon as
   they are finalised/emitted, silently, and already collapsed.
2. The final answer must still be delivered as the notifying final message.

## What Changes

- Deliver each interim stream block (thinking, tool action) as its own rich
  message, immediately when the block finalises, with notifications disabled.
- Render thinking and tool actions as **collapsed** blocks by default (summary
  only; content behind an expand), so a run reads as compact, expandable
  sections.
- Deliver the final answer as the single notifying final rich message after the
  interim blocks.

## Capabilities

### New Capabilities

- none

### Modified Capabilities

- `agent-message-streaming`: interim block delivery contract changes — interim
  blocks are delivered silently and collapsed, final answer remains the
  notifying final delivery.

- `telegram-bridge`: thinking/tool delivery requirements are tightened to
  collapsed, silent, interim-as-ready behaviour.

## Impact

- `internal/pi/manager.go` — stream emission (thinking/tool/answer) and finalise.
- `internal/bot/bot.go` — stream handlers, block rendering (`details`, collapse).
- `internal/telegram/types.go` — rich block wire shapes (details/collapse).
- `internal/pi/detail.go` — detail-level gating for thinking/tool streams.

## Open Questions

- Whether the thinking placeholder at run start should also be collapsed/silent.
- Whether tool-action summaries should be truncated or kept verbatim when collapsed.
