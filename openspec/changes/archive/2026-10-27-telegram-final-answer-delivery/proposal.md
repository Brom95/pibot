# Proposal

## Why

Two delivery defects in the Telegram bridge leave users without the agent's final
answer, and leave streamed reasoning out of the persisted history:

1. The final agent answer is treated as an optional byproduct of an accumulated
   rich message. When text extraction from the run's message list yields nothing
   usable, no final delivery is attempted at all, so the answer the inference
   engine did produce is never sent to the chat.
2. Per-block content (thinking blocks and tool-action blocks) accumulated in the
   in-flight draft is discarded when the final answer replaces the accumulated
   stream, so the streamed thoughts and tool calls never persist as history.

## What Changes

- The final agent response is always delivered to the chat when a run ends, even
  when no streamable text was accumulated during the run, and it is delivered as a
  persisted final message rather than only as an in-place draft edit.
- Thinking and tool-action blocks accumulated during a run are finalised and persisted
  as their own delivered blocks instead of being dropped when the final answer is
  emitted.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `telegram-bridge`: the final agent response delivery requirement gains scenarios
  for unconditional delivery and persisted final delivery, and the thinking /
  tool-action persistence requirements gain coverage that every accumulated block is
  finalised.

## Impact

- `internal/bot/bot.go` — `StreamFinaliseHandler`, `StreamUpdateHandler`,
  draft finalisation.
- `internal/pi/manager.go` — run end event handling, block accumulation.
- `internal/telegram/` — rich message send path.
- Tests: `internal/bot/bot_test.go`, `internal/pi/manager_test.go`.
