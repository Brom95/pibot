# Proposal

## Why

Currently, mid-run `BlockAnswer` text is held back in `ds.midRunAnswer` and never streamed live; the user only sees thinking and tooling in real-time, then the final answer. Mid-run answer text should be surfaced as its own message so the user sees it incrementally without waiting for the run to finalise.

## What Changes

- When a mid-run `BlockAnswer` arrives, hold it as the newest undelivered answer; a later answer block proves it was mid-run and runs the cycle: close the current draft stream, flush the 30s buffer, deliver the held answer using the final-message pattern (`sendAnswerBlocks`, 💬 for prose), restart the draft for subsequent blocks.
- The newest held answer is delivered at finalise as the run's final answer, so no mid-run text is appended to it and it is never sent twice.
- **Only the run's final message notifies**: buffer messages, released mid-run answers and safety-net batch sends are delivered with `disable_notification=true`; the final answer is the single notifying message of the run.

## Capabilities

### New Capabilities
- (none)

### Modified Capabilities
- `agent-message-streaming`: the mid-run answer delivery requirement is changing from "hold back at finalise, deduplicated with final answer" to "stream live as its own message after the buffer, final answer stays clean".

## Impact

- `internal/bot/bot.go`: `StreamUpdateHandler` (handle `pi.BlockAnswer` live), `StreamFinaliseHandler` (remove mid-run answer hold-back), buffer emission logic.
- `internal/bot/bot_test.go`: tests for mid-run answer streaming behavior.
