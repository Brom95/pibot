# Design

## Context

The Telegram bridge streams interim blocks (thinking, tool actions) and the final answer as separate rich messages via `sendRichMessage`. Between the user's message and the first streamed block — or during long tool executions — no visual indicator is shown. `internal/telegram/client.go` already defines `SendChatAction(ctx, chatID, action)`, but it is currently unused.

## Goals / Non-Goals

**Goals:**
- Show the Telegram typing indicator (`sendChatAction("typing")`) while the agent processes, starting when the prompt begins and stopping when the first stream block/draft is delivered or the run completes/errors.
- Respect Telegram's `sendChatAction` rate limits and honor `FLOOD_WAIT` cooldowns.

**Non-Goals:**
- Change the streaming message delivery path (discrete rich messages per block remain).
- Implement draft-based incremental streaming or bot forums.
- Add typing status to non-private chats (streaming is private-chat only by construction).

## Decisions

**When to start the typing indicator:**
- Start `sendChatAction("typing")` in the prompt entry path (`StreamStartHandler` or the handler that creates the run), before any stream block or draft is emitted.
- *Alternative:* start it in the transport layer on first update. Chose `StreamStartHandler` because it is the single, well-defined entry point for a run and already has the chat ID and draft state.

**When to clear the typing indicator:**
- Clear when the first stream block or draft is delivered (in `StreamUpdateHandler` when the first block is sent, and in `StreamStartHandler`'s draft path if the draft itself is the first visible signal).
- Clear unconditionally on run completion (`StreamFinaliseHandler`) and on error (`StreamErrorHandler`).
- *Alternative:* rely on Telegram to auto-clear. Chose explicit clear to avoid stale typing states if the agent stalls.

**Rate limiting:**
- Reuse the existing 429 retry logic in `internal/telegram/client.go` (`callEnvelope`), which already handles `Retry-After` for 429 responses. `sendChatAction` returns the same error shape, so it inherits the retry behavior.
- *Alternative:* implement a dedicated throttler for typing actions. Chose reuse to avoid duplication.

## Risks / Trade-offs

- [Typing action floods if the first block is delayed for a long time] → Mitigation: the indicator is cleared as soon as the first block/draft arrives; no continuous polling, only a single start + clear pair per run.
- [sendChatAction rate limits hit across many concurrent chats] → Mitigation: the client's 429 retry with `Retry-After` handles cooldowns; per-peer limits mean concurrent chats are naturally isolated.
- [Typing indicator set for non-private chats] → Mitigation: streaming is private-chat only by construction; the message handler rejects non-private chats before a run starts, so the entry path only runs for private chats.

## Migration Plan

- No migration needed: `SendChatAction` is additive and the API shape is unchanged.
- Rollback: if typing status causes issues, the code path is isolated to `StreamStartHandler`/stream handlers; the change can be reverted without affecting streaming delivery.

## Open Questions

- Should the typing indicator be set for runs that have no expected streaming content (e.g., empty answers)? The spec says set on prompt start and clear on first block/finalise; an empty run clears on finalise. No action needed.
