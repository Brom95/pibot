# Proposal

## Why

Interim stream blocks — agent thinking and tool-action chunks — are delivered to
the Telegram chat as standalone rich messages while a run is in flight, and each
of them is currently sent with a user notification enabled. The
`telegram-bridge` specification already mandates silent thinking delivery
(`Deliver silent agent thinking`: thinking is delivered with notifications
disabled), so the current behaviour contradicts the spec. The session rule added
to the project additionally requires that interim thoughts and tool calls arrive
without notifications, with a notification only on the final answer.

## What Changes

- Interim thinking and tool-action stream blocks are delivered with
  notifications disabled (silent).
- The final answer of a run is delivered with the notification enabled (the only
  notifying message of a run).

## Capabilities

### New Capabilities

### Modified Capabilities

- `telegram-bridge`: notification policy for streamed interim blocks and for
  the final answer of a run.

## Impact

- `internal/bot/bot.go` — `StreamUpdateHandler` / `sendStreamBlock` deliver
  interim blocks; `StreamFinaliseHandler` / `finalizeDraft` deliver the final
  answer.
- `internal/bot/bot_test.go` — stream handler tests around interim delivery and
  final delivery.
