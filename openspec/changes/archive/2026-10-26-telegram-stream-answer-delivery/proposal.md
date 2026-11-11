# Change: Send the Telegram answer as a separate message

## Why

Two delivery problems were reported for the Telegram bridge:

1. Sometimes the agent's answer never reaches the user.
2. Part of the answer is sometimes lost.

Both have the same root cause. The whole run — thinking + tool calls + answer —
is accumulated into **one** rich message that is edited on every block and sent
in full when the run ends. Two things go wrong:

- A long run makes that one message grow until it exceeds Telegram's rich
  message limit, so the final send fails and everything (including the answer)
  is lost.
- Failed sends are logged and dropped; there is no handling of Telegram's 429
  `Retry-After`, so rate limiting can silently lose the message.

## What

- Send the answer as a **separate** message when the run ends, so it is never
  part of the large accumulated stream.
- Bound the accumulated stream so it cannot grow without limit.
- Handle HTTP 429 by respecting `Retry-After`.

## Impact

- `internal/bot/bot.go` — `StreamFinaliseHandler`, `StreamUpdateHandler`.
- `internal/telegram/client.go` — `Call` / `callEnvelope`.
