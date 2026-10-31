# Proposal

## Why

The current streaming design delivers every interim block (thinking, tool action, text message, report) as its own rich message the moment it finalises. For long agent runs this produces a rapid-fire wall of messages that is hard to read and noisy on Telegram. Coalescing mid-run content into fixed 30-second slots groups bursts of output into readable chunks, preserving structure while improving the chat experience.

## What Changes

- Accumulate all mid-run stream content (thinking, tool actions, text messages, reports) into per-chat 30-second slots.
- A slot's 30-second clock starts when the first piece of content arrives; the slot flushes exactly 30 seconds after that first message.
- Content arriving within the open 30-second window joins the current slot.
- On flush, render all accumulated blocks for the slot as one rich message containing multiple blocks, with the footer statusline attached.
- If the run completes (`agent_end`) before the 30-second window closes, flush the active slot immediately instead of waiting.

## Capabilities

### New Capabilities

- `message-slot-coalescing`: coalesce mid-run stream blocks into fixed 30-second slots, flushing accumulated blocks as one rich message per slot.

### Modified Capabilities

- `agent-message-streaming`: interim delivery now groups blocks into 30-second slots before sending, rather than sending each block immediately as it finalises.

## Impact

- `internal/bot/bot.go`: `StreamUpdateHandler` and `StreamFinaliseHandler` gain slot-buffering logic and a per-slot timer.
- `internal/pi/manager.go`: no changes to block emission; the bot layer handles coalescing.
- Telegram UX: runs produce ~10 readable 30s-slot messages instead of many fragmented messages.
