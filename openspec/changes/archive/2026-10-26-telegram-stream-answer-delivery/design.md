# Design: Send the Telegram answer as a separate message

## Context

The run output is rendered by `Bot.consumeOutput` (`internal/bot/bot.go`),
which subscribes to `pi.outputBus` and dispatches to three stream handlers:

- `StreamStartHandler` — creates a draft (`SendRichMessage` draft) with a
  `<tg-thinking>` placeholder.
- `StreamUpdateHandler` — maps each `RunBlock` to a rich block and calls
  `saveDraft`, which edits the **same** draft on every block.
- `StreamFinaliseHandler` — drops the `<tg-thinking>` placeholder, appends the
  answer block, and sends the whole thing as one regular message.

Because the answer is baked into that one growing message, any failure of the
final send loses the answer too, and a long run can exceed Telegram's rich
message limit.

## Decision: separate the answer from the stream

In `StreamFinaliseHandler`:

1. Finalize the streaming message first: drop the `<tg-thinking>` placeholder
   block, keep the remaining thinking + tool_call blocks, and `finalizeDraft`
   them as one message.
2. Then, if the answer text is non-empty, send it as a **separate** rich
   message containing only the `answer` block.

This way the answer is a small, independent message. If the stream message
fails, the answer is not lost with it.

## Decision: bound the stream

In `StreamUpdateHandler`, before appending a block, track the accumulated
stream text length. If adding the block would exceed `streamTextCap`
(constant in `internal/bot/bot.go`, conservative and tunable), drop the oldest
`thinking` block first; if none can be dropped and the cap is still exceeded,
skip adding the new block. This keeps the running message within Telegram's
limit even for very long runs.

## Decision: 429 / Retry-After in the client

`callEnvelope` currently returns a plain `fmt.Errorf`. It is changed to return
a typed `*telegramAPIError` carrying the HTTP `error_code` and `description`.
`Call` detects HTTP 429 and, on that case, waits the `Retry-After` delay parsed
from the description (regex `retry after (\d+)`), capped at a maximum, and
retries. When `Retry-After` is absent it falls back to the existing exponential
backoff. The existing string-based checks in `Send` (503/409/429) still work
because `Error()` keeps the description.

## Failure modes / risks

- Telegram's exact rich message limit is not asserted here; `streamTextCap` is
  set conservatively. If Telegram's limit turns out to be smaller, lower the
  constant.
- `Retry-After` parsing relies on Telegram's English description wording
  ("retry after N"); if it changes, the fallback backoff applies.
