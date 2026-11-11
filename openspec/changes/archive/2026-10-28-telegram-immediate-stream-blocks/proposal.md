# Proposal

## Why

The owner wants to review the agent's reasoning in Telegram retroactively, while
the run is in flight. The current streaming delivery chain accumulates every
interim block (thinking chunks, tool actions) into a single rich-message draft and
flushes them as separate messages only at run finalisation; the final answer is
then sent as its own notifying message.

The owner wants: each block to become its own chat message **as soon as it is
clear the block has ended** — a thinking block on close, a tool action on
invocation — so the reasoning trail can be read live during the run and reviewed
afterwards.

## What Changes

- Interim thinking blocks are delivered as their own rich message (silent) as
  soon as the thinking block finalises, instead of accumulating into the run
  draft.
- Interim tool action blocks are delivered as their own rich message (silent)
  when the tool action is emitted; a tool invocation also flushes any pending
  thinking block as its own message.
- The final answer keeps its delivery: finalise the stream and send the answer
  as the notifying final message.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `agent-message-streaming`: interim stream blocks are delivered as their own
  messages when they finalise (immediate delivery) instead of being accumulated
  into the run draft and flushed at finalisation.

## Impact

- `internal/bot/bot.go`: `StreamUpdateHandler`, `sendStreamBlock`,
  `StreamFinaliseHandler` delivery paths.
- `internal/pi/manager.go`: thinking / tool emission timing.
- `internal/pi/vocabulary.go`, `internal/pi/detail.go`: universal block mapping
  consumed by the immediate delivery.
- `openspec/specs/agent-message-streaming/spec.md`: delta for the modified
  capability.
