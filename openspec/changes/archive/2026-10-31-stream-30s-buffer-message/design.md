# Design

## Context

The streaming pipeline in `internal/bot/bot.go` currently relaunches an active stream draft in-place via `relaunchExpiredDrafts` and `startBatchTicker`, which uses `SendRichMessageDraft` with `canStop=true`. Drafts only surface to private chats and do not create new visible messages. The buffer must instead be emitted as a new separated rich message.

## Goals / Non-Goals

**Goals:**
- Emit a buffer message approximately every 30 seconds when no new block arrives.
- Deliver the buffer message via `sendRichMessage` with `disable_notification=true`, so it is visible for all chat types while only the run's final message notifies.
- Prefix buffer messages with 💬 as a common paragraph message mark.
- Reset/create a fresh buffer stream immediately after the buffer message is sent.

**Non-Goals:**
- Keep the draft-in-place relaunch behavior (removed).
- Change the interim stream block delivery path (thinking, tool, report, answer).

## Decisions

- **Buffer timing mechanism**: Replace the draft-relaunch loop with a buffer-timer per active chat that tracks the time since the last block. When elapsed >= ~30s, emit the buffer message and reset the timer.
- **Buffer content**: The buffer message contains the accumulated blocks so far, rendered as a paragraph rich message with the 💬 prefix applied to the text.
- **Chat type handling**: Unlike the draft path, the buffer message uses `sendRichMessage` unconditionally, so it works for private and non-private chats alike.

## Risks / Trade-offs

- [Buffer timing races with new blocks] → Mitigation: reset the timer on every block arrival; only emit when the timer fires with no intervening block.
- [Buffer message could duplicate or overlap with final answer] → Mitigation: only emit buffer messages while the run is active; after run_end, the final answer path takes over and buffer emission stops.
- [💬 prefix formatting on buffer content] → Mitigation: reuse the existing `proseRichText` formatting and prefix logic applied to paragraph messages.

## Migration Plan

- Update `internal/bot/bot.go`: remove `relaunchExpiredDrafts` buffer logic from `startBatchTicker`, add buffer-message emission logic on a per-chat timer.
- Update `internal/bot/bot_test.go`: replace draft-relaunch tests with buffer-message tests.
- Archive the change and sync the spec delta into `openspec/specs/agent-message-streaming/spec.md`.
