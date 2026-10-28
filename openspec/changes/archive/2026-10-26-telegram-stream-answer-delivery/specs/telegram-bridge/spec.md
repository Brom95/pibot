# telegram-bridge — Delta Requirements

These are additive/modified requirements for the `telegram-bridge` capability.
All existing requirements remain in force.

## REQ: Answer sent as a separate message

### The system SHALL send the agent's final answer as its own message rather
than appending it to the accumulated streaming message.

- The streaming message (thinking + tool_call blocks) is finalized and sent as
  one message when the run ends.
- If the run produced a non-empty answer, a second, separate message carrying
  only the answer is sent after the streaming message.
- If the answer is empty, no second message is sent.

#### Scenario: run with an answer

- WHEN the run ends and the answer text is non-empty
- THEN the system finalizes the stream message (with the `<tg-thinking>`
  placeholder dropped) and then sends the answer as a separate message.

#### Scenario: run without an answer

- WHEN the run ends and the answer text is empty
- THEN the system finalizes the stream message and sends no second message.

## REQ: Stream is bounded

### The system SHALL bound the accumulated stream (thinking + tool_call blocks)
### so a single running message cannot grow without limit.

- The accumulated stream text is kept within a fixed maximum.
- When adding a block would exceed the maximum, the oldest thinking block is
  dropped first; if no thinking block can be dropped and the maximum is still
  exceeded, the new block is not added.

#### Scenario: long run

- WHEN the accumulated stream text exceeds the maximum during a run
- THEN the system drops the oldest thinking block(s) so the stream message
  stays within the maximum.

## REQ: 429 / retry-after handled

### The system SHALL respect Telegram's `Retry-After` guidance on HTTP 429.

- WHEN an API call returns HTTP 429 (Too Many Requests)
- THEN the client waits for the `Retry-After` delay reported by Telegram
  (parsed from the response description) and retries, up to a bounded number of
  attempts.
- WHEN the `Retry-After` delay is not available it falls back to the existing
  exponential backoff.

#### Scenario: rate limited

- WHEN Telegram responds with 429 and `retry after 20`
- THEN the client waits ~20 seconds and retries instead of failing after a
  fixed 1–8 second delay.
